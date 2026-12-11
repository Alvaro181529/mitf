package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"mitfv2/internal/database"
	"mitfv2/internal/parser"
	"mitfv2/internal/sshclient"
)

// Constante con el nombre del archivo de logs por defecto
const GesysCT99LogFile = "gesys_ct99.log"

// parsedLogCacheEntry almacena en memoria el archivo parseado con TTL corto para navegación y filtrado fluido (US-14).
type parsedLogCacheEntry struct {
	records      []parser.GELogRecord
	fileMeta     parser.FileTraceMeta
	alarmSummary parser.AlarmCategoryCounts
	mriStats     *parser.MRILogStats
	expiresAt    time.Time
}

const parsedLogCacheTTL = 30 * time.Second

// LogHandler maneja las peticiones HTTP relacionadas con logs y SSH.
type LogHandler struct {
	client     *sshclient.SSHClient
	repo       *database.DBRepository
	logStorage *database.LogStorageRepository
	cacheMu    sync.RWMutex
	parseCache map[string]parsedLogCacheEntry
}

// NewLogHandler instancia el handler con el cliente SSH y repositorio de configuraciones opcional.
func NewLogHandler(client *sshclient.SSHClient, repo *database.DBRepository) *LogHandler {
	var storage *database.LogStorageRepository
	if repo != nil && repo.GetDB() != nil {
		storage = database.NewLogStorageRepository(repo.GetDB())
	}
	return &LogHandler{
		client:     client,
		repo:       repo,
		logStorage: storage,
		parseCache: make(map[string]parsedLogCacheEntry),
	}
}

// getClientForRequest determina el cliente SSH a usar según el parámetro ?server_id o ?mode, o la configuración global/activa.
func (h *LogHandler) getClientForRequest(r *http.Request) (*sshclient.SSHClient, *database.ServerConfig, error) {
	modeOverride := r.URL.Query().Get("mode")

	if sIDStr := r.URL.Query().Get("server_id"); sIDStr != "" && h.repo != nil {
		sID, err := strconv.ParseInt(sIDStr, 10, 64)
		if err != nil || sID <= 0 {
			return nil, nil, fmt.Errorf("parámetro 'server_id' inválido: %s", sIDStr)
		}
		cfg, err := h.repo.GetByID(sID)
		if err != nil {
			return nil, nil, fmt.Errorf("servidor con ID %d no encontrado: %w", sID, err)
		}
		sshMode := cfg.SSHMode
		if modeOverride != "" {
			sshMode = modeOverride
		}
		target := sshclient.ServerTarget{
			SSHHost:          cfg.SSHHost,
			SSHPort:          cfg.SSHPort,
			SSHUser:          cfg.SSHUser,
			SSHPassword:      cfg.SSHPassword,
			SSHKeyPath:       cfg.SSHKeyPath,
			SSHKeyPassphrase: cfg.SSHKeyPassphrase,
			SSHMode:          sshMode,
			RemoteLogPath:    cfg.RemoteLogPath,
		}
		return sshclient.NewSSHClientForTarget(target), cfg, nil
	}

	if modeOverride != "" && h.client != nil {
		target := h.client.GetTarget()
		target.SSHMode = modeOverride
		return sshclient.NewSSHClientForTarget(target), nil, nil
	}

	return h.client, nil, nil
}

// JSONResponse estructura estándar auxiliar para respuestas simples.
type JSONResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func sendJSON(w http.ResponseWriter, status int, resp interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}

// GetLogsHandler procesa la búsqueda, filtrado y paginación de logs del sistema.
// Endpoint: GET /api/logs?severity=3&host=tgp&search=STOP%20SCAN&page=1&limit=20&server_id=1
func (h *LogHandler) GetLogsHandler(w http.ResponseWriter, r *http.Request) {
	filterOpts := parser.ParseFilterOptions(r)

	client, serverCfg, err := h.getClientForRequest(r)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	target := client.GetTarget()
	isMRITarget := (serverCfg != nil && (serverCfg.Modality == "MRI" || strings.Contains(serverCfg.RemoteLogPath, "resonador"))) ||
		strings.Contains(target.RemoteLogPath, "resonador")

	targetFile := r.URL.Query().Get("file")
	if targetFile == "" {
		if isMRITarget {
			targetFile = "gesys_lx-mr.log"
		} else {
			targetFile = GesysCT99LogFile
		}
	}

	lines := 0 // 0 = lectura íntegra del archivo para trazabilidad SHA-256 y conteos exactos (US-01)
	if lStr := r.URL.Query().Get("lines"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l >= 0 {
			lines = l
		}
	}

	forceRefresh := strings.EqualFold(r.URL.Query().Get("refresh"), "1") ||
		strings.EqualFold(r.URL.Query().Get("refresh"), "true")
	cacheKey := fmt.Sprintf("%s:%d:%s:%s:%d", target.SSHHost, target.SSHPort, target.RemoteLogPath, targetFile, lines)

	var records []parser.GELogRecord
	var fileMeta parser.FileTraceMeta
	var alarmSummary parser.AlarmCategoryCounts
	var mriStats *parser.MRILogStats
	cacheHit := false

	if !forceRefresh && h.parseCache != nil {
		h.cacheMu.RLock()
		if entry, ok := h.parseCache[cacheKey]; ok && time.Now().Before(entry.expiresAt) {
			records = entry.records
			fileMeta = entry.fileMeta
			alarmSummary = entry.alarmSummary
			mriStats = entry.mriStats
			cacheHit = true
		}
		h.cacheMu.RUnlock()
	}

	if !cacheHit {
		var content string
		if lines > 0 {
			content, err = client.ReadLogFile(targetFile, lines)
		} else {
			content, err = client.ReadFullLogFile(targetFile)
		}
		if err != nil {
			sendJSON(w, http.StatusInternalServerError, map[string]interface{}{
				"error": fmt.Sprintf("Error al leer archivo de log %s: %v", targetFile, err),
				"data":  []parser.GELogRecord{},
				"pagination": parser.PaginationMeta{
					TotalRecords: 0,
					CurrentPage:  filterOpts.Page,
					Limit:        filterOpts.Limit,
					TotalPages:   0,
					HasNext:      false,
					HasPrev:      false,
				},
			})
			return
		}

		records, fileMeta, alarmSummary, err = parser.ParseCT99WithMeta(content, targetFile, 0)
		if err != nil {
			sendJSON(w, http.StatusInternalServerError, map[string]interface{}{
				"error": fmt.Sprintf("Error parseando contenido de log: %v", err),
				"data":  []parser.GELogRecord{},
				"pagination": parser.PaginationMeta{
					TotalRecords: 0,
					CurrentPage:  filterOpts.Page,
					Limit:        filterOpts.Limit,
					TotalPages:   0,
					HasNext:      false,
					HasPrev:      false,
				},
			})
			return
		}

		// Persistir los logs parseados en PostgreSQL evitando duplicados y actualizando auditoría de sincronización
		if h.logStorage != nil && len(records) > 0 {
			var sID int64 = 1
			if serverCfg != nil && serverCfg.ID > 0 {
				sID = serverCfg.ID
			}
			go func(id int64, recs []parser.GELogRecord, file, rawContent, checksum string, linesRead int) {
				newInserted, _ := h.logStorage.SaveParsedLogs(id, recs)
				_ = h.logStorage.RecordFileSyncStatus(id, file, "", fmt.Sprintf("%d bytes", len(rawContent)), "", checksum, linesRead, len(recs), newInserted)
			}(sID, records, targetFile, content, fileMeta.FileSHA256, lines)
		}

		// Estadísticas de eventos MRI (antes de filtrar para mostrar totales globales del archivo)
		if isMRITarget || strings.Contains(targetFile, "gesys_lx-mr") {
			stats := parser.ComputeMRILogStats(records)
			mriStats = &stats
			// Ordenar más recientes primero para diagnóstico inmediato
			for i, j := 0, len(records)-1; i < j; i, j = i+1, j-1 {
				records[i], records[j] = records[j], records[i]
			}
		}

		h.cacheMu.Lock()
		if h.parseCache == nil {
			h.parseCache = make(map[string]parsedLogCacheEntry)
		}
		h.parseCache[cacheKey] = parsedLogCacheEntry{
			records:      records,
			fileMeta:     fileMeta,
			alarmSummary: alarmSummary,
			mriStats:     mriStats,
			expiresAt:    time.Now().Add(parsedLogCacheTTL),
		}
		h.cacheMu.Unlock()
	}

	// 1. Aplicar filtros en memoria
	filtered := parser.ApplyFilters(records, filterOpts)

	// 2. Aplicar paginación segura
	paged, paginationMeta := parser.PaginateRecords(filtered, filterOpts.Page, filterOpts.Limit)
	if paged == nil {
		paged = []parser.GELogRecord{}
	}

	serverInfo := map[string]interface{}{
		"host":         target.SSHHost,
		"port":         target.SSHPort,
		"user":         target.SSHUser,
		"current_file": targetFile,
		"modality":     "CT",
	}
	if isMRITarget {
		serverInfo["modality"] = "MRI"
	}
	if serverCfg != nil {
		serverInfo["id"] = serverCfg.ID
		serverInfo["name"] = serverCfg.Name
		if serverCfg.Modality != "" {
			serverInfo["modality"] = serverCfg.Modality
		}
	}

	// 3. Respuesta JSON esperada por Next.js
	response := map[string]interface{}{
		"data":          paged,
		"pagination":    paginationMeta,
		"server_info":   serverInfo,
		"current_file":  targetFile,
		"file_meta":     fileMeta,
		"alarm_summary": alarmSummary,
	}
	if mriStats != nil {
		response["mri_stats"] = mriStats
	}

	sendJSON(w, http.StatusOK, response)
}

// HealthHandler devuelve el estado del backend y la configuración actual.
// Soporta ?server_id=X para verificar el estado de un servidor en específico.
func (h *LogHandler) HealthHandler(w http.ResponseWriter, r *http.Request) {
	client, serverCfg, err := h.getClientForRequest(r)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, JSONResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	t := client.GetTarget()
	data := map[string]interface{}{
		"ssh_host":        t.SSHHost,
		"ssh_port":        t.SSHPort,
		"ssh_user":        t.SSHUser,
		"remote_log_path": t.RemoteLogPath,
		"auth_method": func() string {
			if t.SSHKeyPath != "" {
				return "private_key"
			}
			if t.SSHPassword != "" {
				return "password"
			}
			return "none"
		}(),
	}
	if serverCfg != nil {
		data["server_id"] = serverCfg.ID
		data["server_name"] = serverCfg.Name
		data["is_active"] = serverCfg.IsActive
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Message: "Backend Go MITFV2 activo",
		Data:    data,
	})
}

// TestSSHHandler verifica la conexión SSH contra el servidor Linux.
// Soporta ?server_id=X para verificar cualquier servidor registrado.
func (h *LogHandler) TestSSHHandler(w http.ResponseWriter, r *http.Request) {
	client, serverCfg, err := h.getClientForRequest(r)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, JSONResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	t := client.GetTarget()
	output, err := client.TestConnection()
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Fallo de conexión SSH con %s@%s:%d: %v", t.SSHUser, t.SSHHost, t.SSHPort, err),
		})
		return
	}

	dataResp := map[string]interface{}{
		"server_info": output,
		"ssh_host":    t.SSHHost,
		"ssh_port":    t.SSHPort,
		"ssh_user":    t.SSHUser,
		"ssh_mode":    client.GetMode(),
	}
	if serverCfg != nil {
		dataResp["server_id"] = serverCfg.ID
		dataResp["server_name"] = serverCfg.Name
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Message: fmt.Sprintf("Conexión SSH exitosa con %s (%s@%s:%d)", func() string {
			if serverCfg != nil {
				return serverCfg.Name
			}
			return t.SSHHost
		}(), t.SSHUser, t.SSHHost, t.SSHPort),
		Data: dataResp,
	})
}

// LsHandler ejecuta un 'ls' en la ruta remota configurada o en un subpath.
// Soporta ?server_id=X para explorar el filesystem de un servidor específico.
func (h *LogHandler) LsHandler(w http.ResponseWriter, r *http.Request) {
	client, serverCfg, err := h.getClientForRequest(r)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, JSONResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	subpath := r.URL.Query().Get("path")
	listing, err := client.ListDirectory(subpath)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error ejecutando ls: %v", err),
		})
		return
	}

	t := client.GetTarget()
	dataResp := map[string]interface{}{
		"base_path":   t.RemoteLogPath,
		"subpath":     subpath,
		"remote_path": listing.RemotePath,
		"total_items": listing.TotalItems,
		"files":       listing.Entries,
		"ssh_host":    t.SSHHost,
	}
	if serverCfg != nil {
		dataResp["server_id"] = serverCfg.ID
		dataResp["server_name"] = serverCfg.Name
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Message: "Listado de archivos remoto completado",
		Data:    dataResp,
	})
}

// GesysCT99LogHandler procesa la lectura y parseo directo de gesys_ct99.log
func (h *LogHandler) GesysCT99LogHandler(w http.ResponseWriter, r *http.Request) {
	client, serverCfg, err := h.getClientForRequest(r)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, JSONResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	content, err := client.ReadLogFile(GesysCT99LogFile, 0)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error al leer %s: %v", GesysCT99LogFile, err),
		})
		return
	}

	records, err := parser.ParseCT99String(content, 0)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error parseando %s: %v", GesysCT99LogFile, err),
		})
		return
	}

	if h.logStorage != nil && len(records) > 0 {
		var sID int64 = 1
		if serverCfg != nil && serverCfg.ID > 0 {
			sID = serverCfg.ID
		}
		go func(id int64, recs []parser.GELogRecord, rawContent string) {
			checksum := database.ComputeChecksum(rawContent)
			newInserted, _ := h.logStorage.SaveParsedLogs(id, recs)
			_ = h.logStorage.RecordFileSyncStatus(id, GesysCT99LogFile, "", fmt.Sprintf("%d bytes", len(rawContent)), "", checksum, 0, len(recs), newInserted)
		}(sID, records, content)
	}

	t := client.GetTarget()
	dataResp := map[string]interface{}{
		"total_records": len(records),
		"records":       records,
		"ssh_host":      t.SSHHost,
	}
	if serverCfg != nil {
		dataResp["server_id"] = serverCfg.ID
		dataResp["server_name"] = serverCfg.Name
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Message: fmt.Sprintf("Log %s parseado exitosamente", GesysCT99LogFile),
		Data:    dataResp,
	})
}

// ParseRawTextHandler endpoint POST que recibe texto crudo de log y lo retorna filtrado/parseado a JSON.
func (h *LogHandler) ParseRawTextHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendJSON(w, http.StatusMethodNotAllowed, JSONResponse{
			Success: false,
			Error:   "Método no permitido. Utiliza POST.",
		})
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, JSONResponse{
			Success: false,
			Error:   "Error al leer cuerpo de la petición",
		})
		return
	}
	defer r.Body.Close()

	records, err := parser.ParseCT99String(string(bodyBytes), 0)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error parseando texto: %v", err),
		})
		return
	}

	filterOpts := parser.ParseFilterOptions(r)
	filtered := parser.ApplyFilters(records, filterOpts)
	paged, paginationMeta := parser.PaginateRecords(filtered, filterOpts.Page, filterOpts.Limit)
	if paged == nil {
		paged = []parser.GELogRecord{}
	}

	sendJSON(w, http.StatusOK, parser.PaginatedLogsResponse{
		Data:       paged,
		Pagination: paginationMeta,
	})
}

// ListLogsHandler lista los archivos de log disponibles en la ruta remota.
// Soporta ?server_id=X.
func (h *LogHandler) ListLogsHandler(w http.ResponseWriter, r *http.Request) {
	client, serverCfg, err := h.getClientForRequest(r)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, JSONResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	files, err := client.ListLogFiles()
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error al listar archivos de logs: %v", err),
		})
		return
	}

	t := client.GetTarget()
	dataResp := map[string]interface{}{
		"remote_path": t.RemoteLogPath,
		"total":       len(files),
		"files":       files,
		"ssh_host":    t.SSHHost,
	}
	if serverCfg != nil {
		dataResp["server_id"] = serverCfg.ID
		dataResp["server_name"] = serverCfg.Name
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Message: "Archivos de logs obtenidos",
		Data:    dataResp,
	})
}

// ReadLogHandler lee un archivo arbitrario mediante query param ?file=xxx.
// Soporta ?server_id=X.
func (h *LogHandler) ReadLogHandler(w http.ResponseWriter, r *http.Request) {
	fileName := r.URL.Query().Get("file")
	if fileName == "" {
		sendJSON(w, http.StatusBadRequest, JSONResponse{
			Success: false,
			Error:   "Parámetro requerido faltante: ?file=<nombre_del_log>",
		})
		return
	}

	client, serverCfg, err := h.getClientForRequest(r)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, JSONResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	lines := 0
	if lStr := r.URL.Query().Get("lines"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l >= 0 {
			lines = l
		}
	}

	content, err := client.ReadLogFile(fileName, lines)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error leyendo archivo %s: %v", fileName, err),
		})
		return
	}

	t := client.GetTarget()
	dataResp := map[string]interface{}{
		"file":       fileName,
		"lines":      lines,
		"content":    content,
		"ssh_host":   t.SSHHost,
		"remote_dir": t.RemoteLogPath,
	}
	if serverCfg != nil {
		dataResp["server_id"] = serverCfg.ID
		dataResp["server_name"] = serverCfg.Name
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Message: fmt.Sprintf("Archivo %s leído exitosamente", fileName),
		Data:    dataResp,
	})
}

// StreamLogHandler realiza streaming o tail de un archivo de logs vía Server-Sent Events (SSE) o sondeo por líneas.
// Soporta ?server_id=X.
func (h *LogHandler) StreamLogHandler(w http.ResponseWriter, r *http.Request) {
	fileName := r.URL.Query().Get("file")
	if fileName == "" {
		fileName = GesysCT99LogFile
	}

	client, _, err := h.getClientForRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	lines := 50
	if lStr := r.URL.Query().Get("lines"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 {
			lines = l
		}
	}

	content, err := client.ReadLogFile(fileName, lines)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error leyendo log: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(content))
}

// SyncStatusHandler expone el historial de sincronización y fechas de actualización de los archivos de log.
// Endpoint: GET /api/v1/logs/sync-status?server_id=1
func (h *LogHandler) SyncStatusHandler(w http.ResponseWriter, r *http.Request) {
	if h.logStorage == nil {
		sendJSON(w, http.StatusOK, map[string]interface{}{
			"status":  "success",
			"message": "Almacenamiento en base de datos no configurado",
			"data":    []interface{}{},
		})
		return
	}

	var serverID int64 = 0
	if sIDStr := r.URL.Query().Get("server_id"); sIDStr != "" {
		if id, err := strconv.ParseInt(sIDStr, 10, 64); err == nil && id > 0 {
			serverID = id
		}
	}

	statusList, err := h.logStorage.GetAllLogFileSyncStatus(serverID)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"status":  "error",
			"message": fmt.Sprintf("Error consultando estado de sincronización: %v", err),
		})
		return
	}

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"status":    "success",
		"server_id": serverID,
		"total":     len(statusList),
		"data":      statusList,
	})
}

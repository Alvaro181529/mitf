package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"mitfv2/internal/database"
	"mitfv2/internal/sshclient"
	"mitfv2/services"
)

// MRIHandler expone los endpoints HTTP REST para la telemetría del Resonador Magnético (MRI).
type MRIHandler struct {
	client     *sshclient.SSHClient
	repo       *database.DBRepository
	mriService *services.MRIService
}

// NewMRIHandler crea una nueva instancia del handler de resonador.
func NewMRIHandler(client *sshclient.SSHClient, repo *database.DBRepository) *MRIHandler {
	return &MRIHandler{
		client:     client,
		repo:       repo,
		mriService: services.NewMRIService(),
	}
}

// getClientForRequest determina el cliente SSH a usar según el parámetro ?server_id o la configuración activa.
func (h *MRIHandler) getRepo() *database.DBRepository {
	if h.repo != nil && h.repo.GetDB() != nil && h.repo.GetDB().Ping() == nil {
		return h.repo
	}
	repo := database.GetRepository()
	if repo != nil {
		h.repo = repo
	}
	return h.repo
}

func (h *MRIHandler) getClientForRequest(r *http.Request) (*sshclient.SSHClient, *database.ServerConfig, error) {
	modeOverride := r.URL.Query().Get("mode")
	repo := h.getRepo()

	if sIDStr := r.URL.Query().Get("server_id"); sIDStr != "" && repo != nil {
		sID, err := strconv.ParseInt(sIDStr, 10, 64)
		if err != nil || sID <= 0 {
			return nil, nil, fmt.Errorf("parámetro 'server_id' inválido: %s", sIDStr)
		}
		cfg, err := repo.GetByID(sID)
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

	// Si no se pasó server_id, intentar buscar si hay un servidor de resonador registrado en BD
	if repo != nil {
		all, err := repo.GetAll()
		if err == nil {
			for _, cfg := range all {
				if cfg.Modality == "MRI" || cfg.RemoteLogPath == "/home/server/resonador" {
					target := sshclient.ServerTarget{
						SSHHost:          cfg.SSHHost,
						SSHPort:          cfg.SSHPort,
						SSHUser:          cfg.SSHUser,
						SSHPassword:      cfg.SSHPassword,
						SSHKeyPath:       cfg.SSHKeyPath,
						SSHKeyPassphrase: cfg.SSHKeyPassphrase,
						SSHMode:          cfg.SSHMode,
						RemoteLogPath:    cfg.RemoteLogPath,
					}
					return sshclient.NewSSHClientForTarget(target), &cfg, nil
				}
			}
		}
	}

	return h.client, nil, nil
}

// SummaryHandler responde con la vista 360° consolidada del resonador.
// GET /api/v1/mri/summary?server_id=X
func (h *MRIHandler) SummaryHandler(w http.ResponseWriter, r *http.Request) {
	client, _, _ := h.getClientForRequest(r)
	summary, err := h.mriService.GetMRISummary(client)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error generando resumen de resonador: %v", err),
		})
		return
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Data:    summary,
	})
}

// ThermalHandler responde con la telemetría de pcft.log (temperatura y ventilador).
// GET /api/v1/mri/thermal?lines=100&server_id=X
func (h *MRIHandler) ThermalHandler(w http.ResponseWriter, r *http.Request) {
	client, _, _ := h.getClientForRequest(r)
	lines := 100
	if l := r.URL.Query().Get("lines"); l != "" {
		if val, err := strconv.Atoi(l); err == nil && val > 0 {
			lines = val
		}
	}

	records, summary, err := h.mriService.GetCabinetThermalTelemetry(client, lines)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error leyendo telemetría térmica: %v", err),
		})
		return
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Data: map[string]interface{}{
			"summary": summary,
			"records": records,
		},
	})
}

// PrescanHandler responde con los parámetros físicos de prescan multi-log (scn.out* + MxTraceFile.log*).
// GET /api/v1/mri/prescan?server_id=X
func (h *MRIHandler) PrescanHandler(w http.ResponseWriter, r *http.Request) {
	client, _, _ := h.getClientForRequest(r)
	resp, err := h.mriService.GetMultiLogPrescanTelemetry(client)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error leyendo prescans multi-log: %v", err),
		})
		return
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Data:    resp,
	})
}

// SessionsHandler responde con el historial de exámenes y secuencias ejecutadas.
// GET /api/v1/mri/sessions?lines=2000&server_id=X
func (h *MRIHandler) SessionsHandler(w http.ResponseWriter, r *http.Request) {
	client, _, _ := h.getClientForRequest(r)
	lines := 2000
	if l := r.URL.Query().Get("lines"); l != "" {
		if val, err := strconv.Atoi(l); err == nil && val > 0 {
			lines = val
		}
	}

	events, summary, err := h.mriService.GetScnOutTelemetry(client, lines)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error leyendo sesiones de consola: %v", err),
		})
		return
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Data: map[string]interface{}{
			"summary": summary,
			"events":  events,
		},
	})
}

// CoilsHandler responde con el estado de conectores y bobinas activas de coilid.log.
// GET /api/v1/mri/coils?server_id=X
func (h *MRIHandler) CoilsHandler(w http.ResponseWriter, r *http.Request) {
	client, _, _ := h.getClientForRequest(r)
	events, summary, err := h.mriService.GetCoilsTelemetry(client, 500)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error leyendo bobinas: %v", err),
		})
		return
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Data: map[string]interface{}{
			"summary": summary,
			"events":  events,
		},
	})
}

// EPICSequenceErrorsHandler responde con los errores de secuencias de psd_syserr.log.
// GET /api/v1/mri/epic-errors?server_id=X
func (h *MRIHandler) EPICSequenceErrorsHandler(w http.ResponseWriter, r *http.Request) {
	client, _, _ := h.getClientForRequest(r)
	records, summary, err := h.mriService.GetEPICSequenceErrors(client, 1000)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error leyendo errores EPIC: %v", err),
		})
		return
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Data: map[string]interface{}{
			"summary": summary,
			"records": records,
		},
	})
}

// NoiseMonitorHandler responde con los barridos de ruido y jaula Faraday de tns.log.
// GET /api/v1/mri/noise-monitor?server_id=X
func (h *MRIHandler) NoiseMonitorHandler(w http.ResponseWriter, r *http.Request) {
	client, _, _ := h.getClientForRequest(r)
	records, summary, err := h.mriService.GetRFNoiseTelemetry(client, 200)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error leyendo monitor de ruido: %v", err),
		})
		return
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Data: map[string]interface{}{
			"summary": summary,
			"records": records,
		},
	})
}

// RemoteServiceHandler responde con el registro de comandos de servicio de remote_access.log.
// GET /api/v1/mri/remote-service?server_id=X
func (h *MRIHandler) RemoteServiceHandler(w http.ResponseWriter, r *http.Request) {
	client, _, _ := h.getClientForRequest(r)
	records, err := h.mriService.GetRemoteAccessTelemetry(client, 100)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error leyendo accesos de servicio: %v", err),
		})
		return
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Data:    records,
	})
}

// StorageIMSHandler responde con las métricas del pool de almacenamiento de imágenes de IMS.state.log.
// GET /api/v1/mri/storage-ims?server_id=X
func (h *MRIHandler) StorageIMSHandler(w http.ResponseWriter, r *http.Request) {
	client, _, _ := h.getClientForRequest(r)
	records, err := h.mriService.GetStorageIMSTelemetry(client, 200)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error leyendo almacenamiento IMS: %v", err),
		})
		return
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Data:    records,
	})
}

// VxWorksCrashesHandler lista los dumps de excepción de tarjetas VxWorks (vxExLg-*).
// GET /api/v1/mri/vxworks-crashes?server_id=X
func (h *MRIHandler) VxWorksCrashesHandler(w http.ResponseWriter, r *http.Request) {
	client, _, _ := h.getClientForRequest(r)
	dumps, err := h.mriService.ListVxWorksExceptionDumps(client)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error listando excepciones VxWorks: %v", err),
		})
		return
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Data: map[string]interface{}{
			"total_dumps": len(dumps),
			"files":       dumps,
		},
	})
}

// AutoTableHandler responde con la telemetría e historial de la mesa del paciente (AutoTable.log).
// GET /api/v1/mri/autotable?lines=200&server_id=X
func (h *MRIHandler) AutoTableHandler(w http.ResponseWriter, r *http.Request) {
	client, _, _ := h.getClientForRequest(r)
	lines := 200
	if l := r.URL.Query().Get("lines"); l != "" {
		if val, err := strconv.Atoi(l); err == nil && val > 0 {
			lines = val
		}
	}

	records, summary, err := h.mriService.GetAutoTableTelemetry(client, lines)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error leyendo telemetría de mesa AutoTable: %v", err),
		})
		return
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Data: map[string]interface{}{
			"summary": summary,
			"records": records,
		},
	})
}

// HardwareMagnetHandler responde con la telemetría del imán 1.5T, placa UTNS, gradientes y auditoría MRconfig.cfg.
// GET /api/v1/mri/hardware-magnet?server_id=X
func (h *MRIHandler) HardwareMagnetHandler(w http.ResponseWriter, r *http.Request) {
	client, _, _ := h.getClientForRequest(r)
	summary, err := h.mriService.GetHardwareMagnetTelemetry(client)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error leyendo telemetría de imán y hardware MRI: %v", err),
		})
		return
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Data:    summary,
	})
}
// CrashesOverviewHandler lista traceSCexception*.txt, vxExLg-* y core.dbwserver.* con KPIs forenses.
// GET /api/v1/mri/crashes?server_id=X
func (h *MRIHandler) CrashesOverviewHandler(w http.ResponseWriter, r *http.Request) {
	client, _, _ := h.getClientForRequest(r)
	overview, err := h.mriService.GetCrashOverview(client)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error listando excepciones y volcados MRI: %v", err),
		})
		return
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Data:    overview,
	})
}

// CrashInspectHandler realiza análisis forense y búsqueda de stack traces sobre un archivo específico.
// GET /api/v1/mri/crashes/inspect?file=vxExLg-14670&q=error&section=Conditions&server_id=X
func (h *MRIHandler) CrashInspectHandler(w http.ResponseWriter, r *http.Request) {
	client, _, _ := h.getClientForRequest(r)
	filename := r.URL.Query().Get("file")
	if filename == "" {
		sendJSON(w, http.StatusBadRequest, JSONResponse{
			Success: false,
			Error:   "El parámetro file es obligatorio",
		})
		return
	}
	query := r.URL.Query().Get("q")
	section := r.URL.Query().Get("section")

	insp, err := h.mriService.InspectCrashFile(client, filename, query, section)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, JSONResponse{
			Success: false,
			Error:   fmt.Sprintf("Error inspeccionando %s: %v", filename, err),
		})
		return
	}

	sendJSON(w, http.StatusOK, JSONResponse{
		Success: true,
		Data:    insp,
	})
}

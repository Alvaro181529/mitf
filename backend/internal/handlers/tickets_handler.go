package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"mitfv2/internal/database"
	"mitfv2/models"
)

// TicketsHandler gestiona el flujo unificado de Órdenes de Trabajo (manual + automática CT/MRI)
// y el registro rápido de avances/intervenciones para la PWA móvil (US-21 y US-22).
type TicketsHandler struct {
	repo database.FieldServiceRepository
	auth *AuthHandler
}

func NewTicketsHandler(repo database.FieldServiceRepository, auth *AuthHandler) *TicketsHandler {
	return &TicketsHandler{repo: repo, auth: auth}
}

func (h *TicketsHandler) canAccessTicket(user *models.User, wo *models.WorkOrder) bool {
	if user == nil || wo == nil {
		return false
	}
	if models.HasPermission(user.Role, models.PermWorkOrdersReadAll) {
		return true
	}
	if wo.ExternalAssigneeID != nil && *wo.ExternalAssigneeID == user.ID {
		return true
	}
	if wo.PrimaryAssigneeID != nil && *wo.PrimaryAssigneeID == user.ID {
		return true
	}
	return false
}

// TicketsRouter despacha /api/v1/tickets, /api/v1/tickets/summary, /api/v1/tickets/{id}
// y /api/v1/tickets/{id}/interventions.
func (h *TicketsHandler) TicketsRouter(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	for _, prefix := range []string{"/api/v1/tickets", "/api/tickets", "/tickets"} {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			path = strings.TrimPrefix(path, prefix)
			break
		}
	}
	path = strings.Trim(path, "/")

	if path == "" {
		switch r.Method {
		case http.MethodGet:
			h.auth.RequireAuth(h.listTickets)(w, r)
		case http.MethodPost:
			h.auth.RequirePermission(models.PermWorkOrdersCreate, h.createTicket)(w, r)
		default:
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Método no permitido"})
		}
		return
	}

	if path == "summary" {
		if r.Method != http.MethodGet {
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite GET en /tickets/summary"})
			return
		}
		h.auth.RequireAuth(h.ticketsSummary)(w, r)
		return
	}

	parts := strings.Split(path, "/")
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || id <= 0 {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "ID de orden de trabajo inválido"})
		return
	}

	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			h.auth.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
				h.getTicket(w, r, id)
			})(w, r)
		case http.MethodPatch:
			h.auth.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
				h.updateTicket(w, r, id)
			})(w, r)
		default:
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Método no permitido"})
		}
		return
	}

	if len(parts) == 2 && (parts[1] == "interventions" || parts[1] == "aportes") {
		switch r.Method {
		case http.MethodGet:
			h.auth.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
				h.listInterventions(w, r, id)
			})(w, r)
		case http.MethodPost:
			h.auth.RequirePermission(models.PermWorkOrdersIntervene, func(w http.ResponseWriter, r *http.Request) {
				h.createIntervention(w, r, id)
			})(w, r)
		default:
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Método no permitido"})
		}
		return
	}

	sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Ruta de tickets no encontrada"})
}

// RecentInterventionsHandler atiende GET /api/v1/interventions/recent para la pestaña Avances móvil.
func (h *TicketsHandler) RecentInterventionsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite GET"})
		return
	}
	ac := GetAuthContext(r)
	var restrictUID *int64
	if !models.HasPermission(ac.User.Role, models.PermWorkOrdersReadAll) {
		uid := ac.User.ID
		restrictUID = &uid
	}
	limit := 30
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	list, err := h.repo.ListRecentInterventions(restrictUID, limit)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	list = filterInterventionAttachmentsForRole(ac.User.Role, list)
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"total": len(list),
		"data":  list,
	})
}

func (h *TicketsHandler) buildListFilter(r *http.Request, user *models.User) database.WorkOrderFilter {
	q := r.URL.Query()
	filter := database.WorkOrderFilter{
		Origin:             q.Get("origin"),
		Priority:           q.Get("priority"),
		Status:             q.Get("status"),
		Modality:           q.Get("modality"),
		OnlyCritical:       q.Get("critical") == "true" || q.Get("critical") == "1",
		OnlyOverdue:        q.Get("overdue") == "true" || q.Get("overdue") == "1",
		OnlyPendingConsult: q.Get("pending_consultation") == "true" || q.Get("pending_consultation") == "1",
		Search:             q.Get("search"),
	}
	if rawAsset := strings.TrimSpace(q.Get("asset_id")); rawAsset != "" {
		if v, err := strconv.ParseInt(rawAsset, 10, 64); err == nil && v > 0 {
			filter.AssetID = &v
		}
	}
	if q.Get("mine") == "true" || q.Get("mine") == "1" {
		uid := user.ID
		filter.MineUserID = &uid
	}
	if !models.HasPermission(user.Role, models.PermWorkOrdersReadAll) {
		uid := user.ID
		filter.RestrictExternalUID = &uid
	}
	return filter
}

func (h *TicketsHandler) listTickets(w http.ResponseWriter, r *http.Request) {
	ac := GetAuthContext(r)
	if !models.HasPermission(ac.User.Role, models.PermWorkOrdersReadAll) &&
		!models.HasPermission(ac.User.Role, models.PermWorkOrdersReadAssigned) {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{
			"error": "Su rol no tiene permiso para consultar órdenes de trabajo",
		})
		return
	}
	filter := h.buildListFilter(r, ac.User)
	list, err := h.repo.ListWorkOrders(filter)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"total": len(list),
		"data":  list,
	})
}

func (h *TicketsHandler) ticketsSummary(w http.ResponseWriter, r *http.Request) {
	ac := GetAuthContext(r)
	filter := database.WorkOrderFilter{}
	if !models.HasPermission(ac.User.Role, models.PermWorkOrdersReadAll) {
		uid := ac.User.ID
		filter.RestrictExternalUID = &uid
	}
	all, err := h.repo.ListWorkOrders(filter)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	summary := models.WorkOrderSummary{
		TotalAll:   len(all),
		ByOrigin:   map[string]int{"manual": 0, "telemetry_ct": 0, "telemetry_mri": 0},
		ByStatus:   map[string]int{},
		ByPriority: map[string]int{"P1": 0, "P2": 0, "P3": 0, "P4": 0},
	}
	uid := ac.User.ID
	for _, wo := range all {
		summary.ByOrigin[wo.Origin]++
		summary.ByStatus[wo.Status]++
		summary.ByPriority[wo.Priority]++
		if wo.Status != "cerrada" {
			summary.TotalOpen++
		}
		isMine := (wo.PrimaryAssigneeID != nil && *wo.PrimaryAssigneeID == uid) ||
			(wo.BackupAssigneeID != nil && *wo.BackupAssigneeID == uid) ||
			(wo.ExternalAssigneeID != nil && *wo.ExternalAssigneeID == uid)
		if isMine && wo.Status != "cerrada" {
			summary.MyTickets++
		}
		if wo.Priority == "P1" && wo.Status != "cerrada" {
			summary.CriticalP1++
		}
		if wo.IsOverdue {
			summary.Overdue++
		}
		if wo.Status == "en_revision" || wo.Status == "pendiente_decision" {
			summary.PendingConsultations++
		}
	}

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"data": summary,
	})
}

type createTicketRequest struct {
	OperationUUID      string `json:"operation_uuid"`
	IdempotencyKey     string `json:"idempotency_key"`
	AssetID            int64  `json:"asset_id"`
	Site               string `json:"site"`
	ClientName         string `json:"client_name"`
	Modality           string `json:"modality"`
	Manufacturer       string `json:"manufacturer"`
	Model              string `json:"model"`
	SerialNumber       string `json:"serial_number"`
	Origin             string `json:"origin"` // manual, telemetry_ct, telemetry_mri
	SourceIncidentID   string `json:"source_incident_id"`
	SourceFile         string `json:"source_file"`
	SourceSHA256       string `json:"source_sha256"`
	SourceLogRef       string `json:"source_log_ref"`
	Title              string `json:"title"`
	Description        string `json:"description"`
	FaultCode          string `json:"fault_code"`
	Priority           string `json:"priority"` // P1, P2, P3, P4
	OperationalStatus  string `json:"operational_status"`
	PrimaryAssigneeID  *int64 `json:"primary_assignee_id"`
	BackupAssigneeID   *int64 `json:"backup_assignee_id"`
	ExternalAssigneeID *int64 `json:"external_assignee_id"`
	NextAction         string `json:"next_action"`
	DueAt              string `json:"due_at"`
}

func (h *TicketsHandler) createTicket(w http.ResponseWriter, r *http.Request) {
	ac := GetAuthContext(r)
	var req createTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON de orden de trabajo inválido"})
		return
	}

	// 1. Clave de idempotencia (body operation_uuid / idempotency_key o header X-Idempotency-Key)
	idempKey := strings.TrimSpace(req.OperationUUID)
	if idempKey == "" {
		idempKey = strings.TrimSpace(req.IdempotencyKey)
	}
	if idempKey == "" {
		idempKey = strings.TrimSpace(r.Header.Get("X-Idempotency-Key"))
	}
	if idempKey != "" {
		if existing, err := h.repo.GetWorkOrderByIdempotencyKey(idempKey); err == nil && existing != nil {
			sendJSON(w, http.StatusOK, map[string]interface{}{
				"message":           "Operación idempotente: se retorna la OT ya registrada",
				"idempotent_replay": true,
				"data":              existing,
			})
			return
		}
	}

	// 2. Validación de campos obligatorios y prioridad P1–P4
	title := strings.TrimSpace(req.Title)
	if title == "" {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "El título o resumen de la falla es obligatorio"})
		return
	}
	priority := strings.ToUpper(strings.TrimSpace(req.Priority))
	if priority == "" {
		priority = "P3"
	}
	if !models.IsValidPriority(priority) {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Prioridad inválida: use P1, P2, P3 o P4"})
		return
	}

	// 3. Regla de continuidad: titular y respaldo deben ser distintos
	if req.PrimaryAssigneeID != nil && *req.PrimaryAssigneeID > 0 &&
		req.BackupAssigneeID != nil && *req.BackupAssigneeID > 0 &&
		*req.PrimaryAssigneeID == *req.BackupAssigneeID {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "El responsable principal (titular) y el respaldo deben ser personas distintas",
		})
		return
	}

	// Validar que los usuarios asignados existan y estén activos
	for label, uidPtr := range map[string]*int64{
		"titular":  req.PrimaryAssigneeID,
		"respaldo": req.BackupAssigneeID,
		"externo":  req.ExternalAssigneeID,
	} {
		if uidPtr != nil && *uidPtr > 0 {
			u, err := h.repo.GetUserByID(*uidPtr)
			if err != nil || !u.IsActive {
				sendJSON(w, http.StatusBadRequest, map[string]interface{}{
					"error": "Usuario asignado como " + label + " no existe o está inactivo",
				})
				return
			}
		}
	}

	// 4. Autocompletado de equipo desde catálogo de activos (si asset_id > 0)
	site := strings.TrimSpace(req.Site)
	clientName := strings.TrimSpace(req.ClientName)
	modality := strings.ToUpper(strings.TrimSpace(req.Modality))
	manufacturer := strings.TrimSpace(req.Manufacturer)
	modelName := strings.TrimSpace(req.Model)
	serial := strings.TrimSpace(req.SerialNumber)

	if req.AssetID > 0 {
		asset, err := h.repo.GetAssetByID(req.AssetID)
		if err != nil {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "El activo (asset_id) seleccionado no existe"})
			return
		}
		if site == "" {
			site = asset.Site
		}
		if clientName == "" {
			clientName = asset.ClientName
		}
		if modality == "" {
			modality = asset.Modality
		}
		if manufacturer == "" {
			manufacturer = asset.Manufacturer
		}
		if modelName == "" {
			modelName = asset.Model
		}
		if serial == "" {
			serial = asset.SerialNumber
		}
	}

	if req.AssetID <= 0 && site == "" && modelName == "" {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "Seleccione un activo del catálogo o indique al menos sitio y modelo del equipo",
		})
		return
	}
	if clientName == "" {
		clientName = "SIGNA"
	}
	if modality == "" {
		modality = "CT"
	}

	// 5. Fecha límite UTC (parseo explícito o meta automática por prioridad P1–P4)
	now := time.Now().UTC()
	var dueAt time.Time
	if strings.TrimSpace(req.DueAt) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(req.DueAt))
		if err != nil {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Formato de due_at inválido (use ISO-8601 / RFC3339)"})
			return
		}
		dueAt = parsed.UTC()
	} else {
		dueAt = models.DefaultDueAtForPriority(priority, now)
	}

	opStatus := strings.ToUpper(strings.TrimSpace(req.OperationalStatus))
	if opStatus == "" {
		if priority == "P1" {
			opStatus = "DOWN"
		} else {
			opStatus = "DEGRADED"
		}
	}

	origin := models.NormalizeWorkOrderOrigin(req.Origin)
	status := "recibida"
	if req.PrimaryAssigneeID != nil && *req.PrimaryAssigneeID > 0 {
		status = "asignada"
	}

	createdBy := ac.User.ID
	wo := &models.WorkOrder{
		AssetID:            req.AssetID,
		Site:               site,
		ClientName:         clientName,
		Modality:           modality,
		Manufacturer:       manufacturer,
		Model:              modelName,
		SerialNumber:       serial,
		Origin:             origin,
		SourceIncidentID:   strings.TrimSpace(req.SourceIncidentID),
		SourceFile:         strings.TrimSpace(req.SourceFile),
		SourceSHA256:       strings.TrimSpace(req.SourceSHA256),
		SourceLogRef:       strings.TrimSpace(req.SourceLogRef),
		Title:              title,
		Description:        strings.TrimSpace(req.Description),
		FaultCode:          strings.TrimSpace(req.FaultCode),
		Priority:           priority,
		OperationalStatus:  opStatus,
		Status:             status,
		PrimaryAssigneeID:  cleanPositivePtr(req.PrimaryAssigneeID),
		BackupAssigneeID:   cleanPositivePtr(req.BackupAssigneeID),
		ExternalAssigneeID: cleanPositivePtr(req.ExternalAssigneeID),
		NextAction:         strings.TrimSpace(req.NextAction),
		DueAt:              &dueAt,
		IdempotencyKey:     idempKey,
		CreatedBy:          &createdBy,
	}

	created, err := h.repo.CreateWorkOrder(wo)
	if err != nil {
		if errors.Is(err, database.ErrDuplicate) && created != nil {
			sendJSON(w, http.StatusOK, map[string]interface{}{
				"message":           "Operación idempotente: se retorna la OT ya registrada",
				"idempotent_replay": true,
				"data":              created,
			})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	h.auth.recordAudit(r, ac.User, "work_order", strconv.FormatInt(created.ID, 10), "create", map[string]interface{}{
		"code":               created.Code,
		"origin":             created.Origin,
		"priority":           created.Priority,
		"status":             created.Status,
		"asset_id":           created.AssetID,
		"source_incident_id": created.SourceIncidentID,
		"idempotency_key":    created.IdempotencyKey,
	})

	sendJSON(w, http.StatusCreated, map[string]interface{}{
		"message":           "Orden de trabajo creada correctamente",
		"idempotent_replay": false,
		"data":              created,
	})
}

func (h *TicketsHandler) getTicket(w http.ResponseWriter, r *http.Request, id int64) {
	ac := GetAuthContext(r)
	wo, err := h.repo.GetWorkOrderByID(id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Orden de trabajo no encontrada"})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	if !h.canAccessTicket(ac.User, wo) {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{
			"error": "Acceso denegado: no tiene autorización para consultar esta orden de trabajo",
		})
		return
	}

	interventions, err := h.repo.ListInterventionsByWorkOrder(id)
	if err != nil {
		interventions = []models.Intervention{}
	}
	interventions = filterInterventionAttachmentsForRole(ac.User.Role, interventions)
	woID := id
	rawAtts, err := h.repo.ListAttachments(database.AttachmentFilter{WorkOrderID: &woID})
	if err != nil {
		rawAtts = []models.Attachment{}
	}
	atts := make([]models.Attachment, 0, len(rawAtts))
	for _, a := range rawAtts {
		if ac.User.Role == models.RoleExterno && !a.SharedWithExternal {
			continue
		}
		atts = append(atts, a)
	}

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"data":          wo,
		"interventions": interventions,
		"attachments":   atts,
	})
}

type updateTicketRequest struct {
	Version            int    `json:"version"`
	Title              string `json:"title"`
	Description        string `json:"description"`
	FaultCode          string `json:"fault_code"`
	Priority           string `json:"priority"`
	OperationalStatus  string `json:"operational_status"`
	Status             string `json:"status"`
	PrimaryAssigneeID  *int64 `json:"primary_assignee_id"`
	BackupAssigneeID   *int64 `json:"backup_assignee_id"`
	ExternalAssigneeID *int64 `json:"external_assignee_id"`
	NextAction         string `json:"next_action"`
	DueAt              string `json:"due_at"`
}

func (h *TicketsHandler) updateTicket(w http.ResponseWriter, r *http.Request, id int64) {
	ac := GetAuthContext(r)
	if !models.HasPermission(ac.User.Role, models.PermWorkOrdersAssign) &&
		!models.HasPermission(ac.User.Role, models.PermWorkOrdersIntervene) {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{"error": "Sin permiso para actualizar órdenes de trabajo"})
		return
	}

	existing, err := h.repo.GetWorkOrderByID(id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Orden de trabajo no encontrada"})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	if !h.canAccessTicket(ac.User, existing) {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{"error": "Acceso denegado a esta OT"})
		return
	}

	var req updateTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON de actualización inválido"})
		return
	}
	if req.Priority != "" && !models.IsValidPriority(req.Priority) {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Prioridad inválida: use P1, P2, P3 o P4"})
		return
	}
	if req.Status != "" && !models.IsValidWorkOrderStatus(req.Status) {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Estado de OT inválido"})
		return
	}

	// Evaluar titular y respaldo resultantes para mantener la invariante titular != respaldo
	finalPrimary := existing.PrimaryAssigneeID
	if req.PrimaryAssigneeID != nil {
		finalPrimary = cleanPositivePtr(req.PrimaryAssigneeID)
	}
	finalBackup := existing.BackupAssigneeID
	if req.BackupAssigneeID != nil {
		finalBackup = cleanPositivePtr(req.BackupAssigneeID)
	}
	if finalPrimary != nil && finalBackup != nil && *finalPrimary == *finalBackup {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "El responsable principal (titular) y el respaldo deben ser personas distintas",
		})
		return
	}

	var dueAtPtr *time.Time
	if strings.TrimSpace(req.DueAt) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(req.DueAt))
		if err != nil {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Formato de due_at inválido (use RFC3339)"})
			return
		}
		t := parsed.UTC()
		dueAtPtr = &t
	}

	patch := &models.WorkOrder{
		Title:              req.Title,
		Description:        req.Description,
		FaultCode:          req.FaultCode,
		Priority:           req.Priority,
		OperationalStatus:  req.OperationalStatus,
		Status:             req.Status,
		PrimaryAssigneeID:  req.PrimaryAssigneeID,
		BackupAssigneeID:   req.BackupAssigneeID,
		ExternalAssigneeID: req.ExternalAssigneeID,
		NextAction:         req.NextAction,
		DueAt:              dueAtPtr,
	}

	updated, err := h.repo.UpdateWorkOrder(id, req.Version, patch)
	if err != nil {
		if errors.Is(err, database.ErrVersionConflict) {
			sendJSON(w, http.StatusConflict, map[string]interface{}{
				"error":           err.Error(),
				"current_version": existing.Version,
			})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	h.auth.recordAudit(r, ac.User, "work_order", strconv.FormatInt(updated.ID, 10), "update", map[string]interface{}{
		"code":        updated.Code,
		"status":      updated.Status,
		"priority":    updated.Priority,
		"version":     updated.Version,
		"next_action": updated.NextAction,
	})

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Orden de trabajo actualizada",
		"data":    updated,
	})
}

func (h *TicketsHandler) listInterventions(w http.ResponseWriter, r *http.Request, workOrderID int64) {
	ac := GetAuthContext(r)
	wo, err := h.repo.GetWorkOrderByID(workOrderID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Orden de trabajo no encontrada"})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	if !h.canAccessTicket(ac.User, wo) {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{"error": "Acceso denegado a esta OT"})
		return
	}
	list, err := h.repo.ListInterventionsByWorkOrder(workOrderID)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	list = filterInterventionAttachmentsForRole(ac.User.Role, list)
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"total": len(list),
		"data":  list,
	})
}

type createInterventionRequest struct {
	OperationUUID         string   `json:"operation_uuid"`
	IdempotencyKey        string   `json:"idempotency_key"`
	Type                  string   `json:"type"`
	Description           string   `json:"description"`
	Result                string   `json:"result"`
	NextAction            string   `json:"next_action"`
	NextDueAt             string   `json:"next_due_at"`
	EvidenceJustification string   `json:"evidence_justification"`
	AttachmentIDs         []string `json:"attachment_ids"`
	NewStatus             string   `json:"new_status"`
}

func (h *TicketsHandler) createIntervention(w http.ResponseWriter, r *http.Request, workOrderID int64) {
	ac := GetAuthContext(r)
	wo, err := h.repo.GetWorkOrderByID(workOrderID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Orden de trabajo no encontrada"})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	if !h.canAccessTicket(ac.User, wo) {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{"error": "Acceso denegado a esta OT"})
		return
	}

	var req createInterventionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON de avance inválido"})
		return
	}

	// Idempotencia opcional (evita duplicados ante reintentos desde celular)
	idempKey := strings.TrimSpace(req.OperationUUID)
	if idempKey == "" {
		idempKey = strings.TrimSpace(req.IdempotencyKey)
	}
	if idempKey == "" {
		idempKey = strings.TrimSpace(r.Header.Get("X-Idempotency-Key"))
	}
	if idempKey != "" {
		if existing, err := h.repo.GetInterventionByIdempotencyKey(idempKey); err == nil && existing != nil {
			latestWO, _ := h.repo.GetWorkOrderByID(existing.WorkOrderID)
			filtered := filterInterventionAttachmentsForRole(ac.User.Role, []models.Intervention{*existing})
			sendJSON(w, http.StatusOK, map[string]interface{}{
				"message":           "Operación idempotente: se retorna el avance ya registrado",
				"idempotent_replay": true,
				"data":              filtered[0],
				"work_order":        latestWO,
			})
			return
		}
	}

	ivType := "observacion"
	if strings.TrimSpace(req.Type) != "" {
		norm, ok := models.NormalizeInterventionType(req.Type)
		if !ok {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{
				"error": "Tipo de avance inválido: use prueba, observacion, accion, consulta, conclusion o verificacion",
			})
			return
		}
		ivType = norm
	}

	desc := strings.TrimSpace(req.Description)
	if desc == "" {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "La descripción del avance es obligatoria"})
		return
	}

	// Validar y deduplicar attachment_ids enviados desde la carga previa en bóveda privada (US-20)
	seenAtt := map[string]bool{}
	validAttachmentIDs := make([]string, 0, len(req.AttachmentIDs))
	for _, rawID := range req.AttachmentIDs {
		aid := strings.TrimSpace(rawID)
		if aid == "" || seenAtt[aid] {
			continue
		}
		att, err := h.repo.GetAttachmentByID(aid)
		if err != nil {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{
				"error": "La evidencia adjunta '" + aid + "' no existe en el servidor",
			})
			return
		}
		if att.WorkOrderID != nil && *att.WorkOrderID != workOrderID {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{
				"error": "La evidencia adjunta '" + aid + "' pertenece a otra orden de trabajo",
			})
			return
		}
		if ac.User.Role == models.RoleExterno && !att.SharedWithExternal && att.UploadedBy != ac.User.ID {
			sendJSON(w, http.StatusForbidden, map[string]interface{}{
				"error": "No tiene autorización sobre la evidencia '" + aid + "'",
			})
			return
		}
		seenAtt[aid] = true
		validAttachmentIDs = append(validAttachmentIDs, aid)
	}

	// Regla US-23: evidencia obligatoria para pruebas, acciones y verificaciones salvo justificación explícita
	justification := strings.TrimSpace(req.EvidenceJustification)
	if models.InterventionRequiresEvidence(ivType) && len(validAttachmentIDs) == 0 && len(justification) < 5 {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "Los avances de tipo prueba, acción o verificación requieren al menos una evidencia adjunta (foto/log) o una justificación explícita (mín. 5 caracteres)",
		})
		return
	}

	var nextDuePtr *time.Time
	if strings.TrimSpace(req.NextDueAt) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(req.NextDueAt))
		if err != nil {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Formato de next_due_at inválido (use RFC3339)"})
			return
		}
		t := parsed.UTC()
		nextDuePtr = &t
	}

	// Transición automática coherente con el flujo operativo SIGNA
	nextStatus := strings.ToLower(strings.TrimSpace(req.NewStatus))
	if nextStatus != "" && !models.IsValidWorkOrderStatus(nextStatus) {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Estado destino de OT inválido"})
		return
	}
	if nextStatus == "" {
		if ivType == "consulta" && wo.Status != "cerrada" {
			nextStatus = "en_revision"
		} else if wo.Status == "recibida" || wo.Status == "asignada" {
			nextStatus = "en_diagnostico"
		}
	}

	iv := &models.Intervention{
		WorkOrderID:           workOrderID,
		AuthorID:              ac.User.ID,
		Type:                  ivType,
		Description:           desc,
		Result:                strings.TrimSpace(req.Result),
		NextAction:            strings.TrimSpace(req.NextAction),
		NextDueAt:             nextDuePtr,
		EvidenceJustification: justification,
		IdempotencyKey:        idempKey,
	}

	createdIv, updatedWO, err := h.repo.CreateIntervention(iv, nextStatus, validAttachmentIDs)
	if err != nil {
		if errors.Is(err, database.ErrDuplicate) && createdIv != nil {
			filtered := filterInterventionAttachmentsForRole(ac.User.Role, []models.Intervention{*createdIv})
			sendJSON(w, http.StatusOK, map[string]interface{}{
				"message":           "Operación idempotente: se retorna el avance ya registrado",
				"idempotent_replay": true,
				"data":              filtered[0],
				"work_order":        updatedWO,
			})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	h.auth.recordAudit(r, ac.User, "intervention", strconv.FormatInt(createdIv.ID, 10), "create", map[string]interface{}{
		"work_order_id":     workOrderID,
		"work_order_code":   wo.Code,
		"type":              createdIv.Type,
		"new_status":        updatedWO.Status,
		"attachments_count": len(createdIv.Attachments),
		"has_justification": justification != "",
	})

	filtered := filterInterventionAttachmentsForRole(ac.User.Role, []models.Intervention{*createdIv})
	sendJSON(w, http.StatusCreated, map[string]interface{}{
		"message":           "Avance registrado correctamente",
		"idempotent_replay": false,
		"data":              filtered[0],
		"work_order":        updatedWO,
	})
}

func filterInterventionAttachmentsForRole(role models.UserRole, list []models.Intervention) []models.Intervention {
	if role != models.RoleExterno {
		return list
	}
	out := make([]models.Intervention, len(list))
	for i, iv := range list {
		cp := iv
		if len(iv.Attachments) > 0 {
			shared := make([]models.Attachment, 0, len(iv.Attachments))
			for _, a := range iv.Attachments {
				if a.SharedWithExternal {
					shared = append(shared, a)
				}
			}
			cp.Attachments = shared
		}
		out[i] = cp
	}
	return out
}

func cleanPositivePtr(v *int64) *int64 {
	if v == nil || *v <= 0 {
		return nil
	}
	cp := *v
	return &cp
}

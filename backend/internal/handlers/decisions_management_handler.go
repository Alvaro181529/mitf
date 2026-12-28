package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"mitfv2/internal/database"
	"mitfv2/models"
)

// ============================================================================
// US-28: Decisiones Versionadas y Autoridad Delegada (AC03)
// US-29: Notificaciones Internas y Panel Gerencial de Dirección (AC03, AC04)
// ============================================================================

func (h *TicketsHandler) notifyUsers(userIDs []int64, tpl models.InternalNotification) {
	seen := make(map[int64]bool)
	for _, uid := range userIDs {
		if uid <= 0 || seen[uid] {
			continue
		}
		seen[uid] = true
		n := tpl
		n.UserID = uid
		_, _ = h.repo.CreateNotification(&n)
	}
}

func (h *TicketsHandler) findDirectionUserIDs() []int64 {
	users, err := h.repo.ListUsers()
	if err != nil {
		return nil
	}
	ids := make([]int64, 0, 2)
	for _, u := range users {
		if u.IsActive && (u.Role == models.RoleDireccion || u.Role == models.RoleSuperAdmin) {
			ids = append(ids, u.ID)
		}
	}
	return ids
}

func (h *TicketsHandler) findDelegatedApproverIDs() []int64 {
	ids := make([]int64, 0, 2)
	if u, err := h.repo.FindFirstUserByRole(models.RoleCampo); err == nil && u != nil {
		ids = append(ids, u.ID)
	}
	if u, err := h.repo.FindFirstUserByRole(models.RoleContinuidad); err == nil && u != nil {
		ids = append(ids, u.ID)
	}
	return ids
}

// GET /api/v1/tickets/{id}/decisions
func (h *TicketsHandler) listTicketDecisions(w http.ResponseWriter, r *http.Request, workOrderID int64) {
	ac := GetAuthContext(r)
	if ac.User.Role == models.RoleExterno {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{
			"error": "Acceso denegado: el módulo de decisiones técnicas no está disponible para cuentas externas",
		})
		return
	}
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
	woID := workOrderID
	list, err := h.repo.ListDecisions(&woID, "")
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	deleg, _ := h.repo.GetDelegationSettings()
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"total":      len(list),
		"delegation": deleg,
		"data":       list,
	})
}

type createDecisionRequest struct {
	ConsultationID        *int64 `json:"consultation_id"`
	Proposal              string `json:"proposal"`
	Scope                 string `json:"scope"` // tecnica, economica, excepcion
	Conditions            string `json:"conditions"`
	VerificationCriteria  string `json:"verification_criteria"`
	ExecutorUserID        *int64 `json:"executor_user_id"`
	ExecutionDueAt        string `json:"execution_due_at"`
	RequiresFinancialAuth bool   `json:"requires_financial_auth"`
}

// POST /api/v1/tickets/{id}/decisions
func (h *TicketsHandler) createTicketDecision(w http.ResponseWriter, r *http.Request, workOrderID int64) {
	ac := GetAuthContext(r)
	if ac.User.Role == models.RoleExterno || !models.HasPermission(ac.User.Role, models.PermDecisionsPropose) {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{
			"error": "Su rol no tiene permiso para proponer decisiones técnicas o económicas",
		})
		return
	}
	wo, err := h.repo.GetWorkOrderByID(workOrderID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Orden de trabajo no encontrada"})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	if wo.Status == "cerrada" {
		sendJSON(w, http.StatusUnprocessableEntity, map[string]interface{}{
			"error": "No se puede proponer una decisión sobre una OT cerrada",
		})
		return
	}

	var req createDecisionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON de decisión inválido"})
		return
	}
	proposal := strings.TrimSpace(req.Proposal)
	if len(proposal) < 5 {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "La propuesta de decisión es obligatoria (mín. 5 caracteres)",
		})
		return
	}
	scope, ok := models.NormalizeDecisionScope(req.Scope)
	if !ok {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "Alcance inválido: use 'tecnica', 'economica' o 'excepcion'",
		})
		return
	}

	var execDue *time.Time
	if strings.TrimSpace(req.ExecutionDueAt) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(req.ExecutionDueAt))
		if err != nil {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Formato de execution_due_at inválido (use RFC3339)"})
			return
		}
		t := parsed.UTC()
		execDue = &t
	}
	if req.ExecutorUserID != nil && *req.ExecutorUserID > 0 {
		u, err := h.repo.GetUserByID(*req.ExecutorUserID)
		if err != nil || !u.IsActive || u.Role == models.RoleExterno {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "El ejecutor asignado no existe o es externo"})
			return
		}
	}

	reqFin := req.RequiresFinancialAuth || scope == "economica" || scope == "excepcion"
	dec := &models.Decision{
		WorkOrderID:           workOrderID,
		ConsultationID:        cleanPositivePtr(req.ConsultationID),
		Proposal:              proposal,
		Scope:                 scope,
		Conditions:            strings.TrimSpace(req.Conditions),
		VerificationCriteria:  strings.TrimSpace(req.VerificationCriteria),
		ExecutorUserID:        cleanPositivePtr(req.ExecutorUserID),
		ExecutionDueAt:        execDue,
		RequiresFinancialAuth: reqFin,
		CreatedBy:             ac.User.ID,
	}

	created, updatedWO, err := h.repo.CreateDecision(dec, true)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	h.auth.recordAudit(r, ac.User, "decision", strconv.FormatInt(created.ID, 10), "create", map[string]interface{}{
		"work_order_id":           workOrderID,
		"work_order_code":         wo.Code,
		"version":                 created.Version,
		"scope":                   created.Scope,
		"requires_financial_auth": created.RequiresFinancialAuth,
	})

	// Notificar a Dirección y a los aprobadores delegados si aplica
	recipients := h.findDirectionUserIDs()
	if !created.Summary.RequiresDirectionOnly {
		recipients = append(recipients, h.findDelegatedApproverIDs()...)
	}
	woID := workOrderID
	h.notifyUsers(recipients, models.InternalNotification{
		Category:    "decision",
		Severity:    "warning",
		Title:       fmt.Sprintf("Nueva decisión pendiente v%d — %s", created.Version, wo.Code),
		Message:     fmt.Sprintf("%s propuso (%s): %s", ac.User.FullName, created.Scope, created.Proposal),
		EntityType:  "decision",
		EntityID:    strconv.FormatInt(created.ID, 10),
		WorkOrderID: &woID,
		LinkPath:    fmt.Sprintf("/field/tickets/%d", workOrderID),
	})

	sendJSON(w, http.StatusCreated, map[string]interface{}{
		"message":    "Propuesta de decisión versionada (v1) creada",
		"data":       created,
		"work_order": updatedWO,
	})
}

// DecisionsRouter despacha:
//   - GET  /api/v1/decisions
//   - GET/PATCH /api/v1/decisions/delegation
//   - GET/PATCH /api/v1/decisions/{id}
//   - POST /api/v1/decisions/{id}/approvals (alias /aprobaciones)
func (h *TicketsHandler) DecisionsRouter(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	for _, prefix := range []string{"/api/v1/decisions", "/api/decisions", "/decisions", "/api/v1/decisiones", "/decisiones"} {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			path = strings.TrimPrefix(path, prefix)
			break
		}
	}
	path = strings.Trim(path, "/")

	if path == "" {
		if r.Method != http.MethodGet {
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite GET en /decisions"})
			return
		}
		h.auth.RequireAuth(h.listGlobalDecisions)(w, r)
		return
	}

	if path == "delegation" || path == "delegacion" {
		switch r.Method {
		case http.MethodGet:
			h.auth.RequireAuth(h.getDelegationSettings)(w, r)
		case http.MethodPatch, http.MethodPut:
			h.auth.RequirePermission(models.PermDecisionsDelegate, h.updateDelegationSettings)(w, r)
		default:
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Método no permitido en /decisions/delegation"})
		}
		return
	}

	parts := strings.Split(path, "/")
	decID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || decID <= 0 {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "ID de decisión inválido"})
		return
	}

	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			h.auth.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
				h.getDecision(w, r, decID)
			})(w, r)
		case http.MethodPatch, http.MethodPut:
			h.auth.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
				h.editDecisionProposal(w, r, decID)
			})(w, r)
		default:
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Método no permitido en /decisions/{id}"})
		}
		return
	}

	if len(parts) == 2 && (parts[1] == "approvals" || parts[1] == "aprobaciones") {
		if r.Method != http.MethodPost {
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite POST en /approvals"})
			return
		}
		h.auth.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
			h.postDecisionApproval(w, r, decID)
		})(w, r)
		return
	}

	sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Ruta de decisiones no encontrada"})
}

func (h *TicketsHandler) listGlobalDecisions(w http.ResponseWriter, r *http.Request) {
	ac := GetAuthContext(r)
	if ac.User.Role == models.RoleExterno {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{"error": "Acceso denegado a decisiones internas"})
		return
	}
	var woID *int64
	if raw := strings.TrimSpace(r.URL.Query().Get("work_order_id")); raw != "" {
		if v, err := strconv.ParseInt(raw, 10, 64); err == nil && v > 0 {
			woID = &v
		}
	}
	list, err := h.repo.ListDecisions(woID, r.URL.Query().Get("status"))
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	deleg, _ := h.repo.GetDelegationSettings()
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"total":      len(list),
		"delegation": deleg,
		"data":       list,
	})
}

func (h *TicketsHandler) getDecision(w http.ResponseWriter, r *http.Request, decID int64) {
	ac := GetAuthContext(r)
	if ac.User.Role == models.RoleExterno {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{"error": "Acceso denegado a decisiones internas"})
		return
	}
	d, err := h.repo.GetDecisionByID(decID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Decisión no encontrada"})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{"data": d})
}

func (h *TicketsHandler) getDelegationSettings(w http.ResponseWriter, r *http.Request) {
	ac := GetAuthContext(r)
	if ac.User.Role == models.RoleExterno {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{"error": "Acceso denegado a configuración de delegación"})
		return
	}
	deleg, err := h.repo.GetDelegationSettings()
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{"data": deleg})
}

func (h *TicketsHandler) updateDelegationSettings(w http.ResponseWriter, r *http.Request) {
	ac := GetAuthContext(r)
	var req struct {
		Active              bool   `json:"active"`
		Reason              string `json:"reason"`
		ValidUntil          string `json:"valid_until"`
		TechnicalLimitNotes string `json:"technical_limit_notes"`
		EconomicLimitNotes  string `json:"economic_limit_notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON de delegación inválido"})
		return
	}
	var validUntil *time.Time
	if strings.TrimSpace(req.ValidUntil) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(req.ValidUntil))
		if err != nil {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Formato de valid_until inválido (use RFC3339)"})
			return
		}
		t := parsed.UTC()
		validUntil = &t
	}
	uid := ac.User.ID
	saved, err := h.repo.UpdateDelegationSettings(models.DelegationSettings{
		Active:              req.Active,
		ActivatedBy:         &uid,
		Reason:              strings.TrimSpace(req.Reason),
		ValidUntil:          validUntil,
		TechnicalLimitNotes: strings.TrimSpace(req.TechnicalLimitNotes),
		EconomicLimitNotes:  strings.TrimSpace(req.EconomicLimitNotes),
	})
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	h.auth.recordAudit(r, ac.User, "delegation_settings", "1", "update", map[string]interface{}{
		"active":      saved.Active,
		"reason":      saved.Reason,
		"valid_until": saved.ValidUntil,
	})

	stateLabel := "desactivada"
	if saved.Active {
		stateLabel = "ACTIVADA (consenso dual Jhonathan + Walter habilitado dentro de límites técnicos)"
	}
	h.notifyUsers(h.findDelegatedApproverIDs(), models.InternalNotification{
		Category:   "decision",
		Severity:   "info",
		Title:      "Cambio de Autoridad Delegada — Dirección SIGNA",
		Message:    fmt.Sprintf("%s configuró la delegación como %s. %s", ac.User.FullName, stateLabel, saved.Reason),
		EntityType: "delegation_settings",
		EntityID:   "1",
		LinkPath:   "/field",
	})

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Configuración de autoridad delegada actualizada",
		"data":    saved,
	})
}

// PATCH /api/v1/decisions/{id}
// Regla US-28 / AC03: editar una propuesta incrementa version e INVALIDA todas las aprobaciones previas.
func (h *TicketsHandler) editDecisionProposal(w http.ResponseWriter, r *http.Request, decID int64) {
	ac := GetAuthContext(r)
	if ac.User.Role == models.RoleExterno || !models.HasPermission(ac.User.Role, models.PermDecisionsPropose) {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{
			"error": "Su rol no tiene permiso para editar propuestas de decisión",
		})
		return
	}
	var req struct {
		ExpectedVersion       int    `json:"expected_version"`
		Version               int    `json:"version"`
		Proposal              string `json:"proposal"`
		Scope                 string `json:"scope"`
		Conditions            string `json:"conditions"`
		VerificationCriteria  string `json:"verification_criteria"`
		ExecutorUserID        *int64 `json:"executor_user_id"`
		ExecutionDueAt        string `json:"execution_due_at"`
		RequiresFinancialAuth bool   `json:"requires_financial_auth"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON de edición inválido"})
		return
	}
	if strings.TrimSpace(req.Proposal) != "" && len(strings.TrimSpace(req.Proposal)) < 5 {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "La propuesta debe tener al menos 5 caracteres"})
		return
	}
	scope := ""
	if strings.TrimSpace(req.Scope) != "" {
		norm, ok := models.NormalizeDecisionScope(req.Scope)
		if !ok {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Alcance inválido: use tecnica, economica o excepcion"})
			return
		}
		scope = norm
	}
	var execDue *time.Time
	if strings.TrimSpace(req.ExecutionDueAt) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(req.ExecutionDueAt))
		if err != nil {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Formato de execution_due_at inválido"})
			return
		}
		t := parsed.UTC()
		execDue = &t
	}
	expectedVer := req.ExpectedVersion
	if expectedVer == 0 {
		expectedVer = req.Version
	}

	patch := &models.Decision{
		Proposal:              strings.TrimSpace(req.Proposal),
		Scope:                 scope,
		Conditions:            strings.TrimSpace(req.Conditions),
		VerificationCriteria:  strings.TrimSpace(req.VerificationCriteria),
		ExecutorUserID:        cleanPositivePtr(req.ExecutorUserID),
		ExecutionDueAt:        execDue,
		RequiresFinancialAuth: req.RequiresFinancialAuth,
	}

	updated, invalidatedCount, err := h.repo.UpdateDecisionProposal(decID, expectedVer, patch)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Decisión no encontrada"})
			return
		}
		if errors.Is(err, database.ErrVersionConflict) {
			sendJSON(w, http.StatusConflict, map[string]interface{}{"error": err.Error()})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	h.auth.recordAudit(r, ac.User, "decision", strconv.FormatInt(updated.ID, 10), "edit_invalidate_approvals", map[string]interface{}{
		"work_order_id":         updated.WorkOrderID,
		"new_version":           updated.Version,
		"invalidated_approvals": invalidatedCount,
	})

	woID := updated.WorkOrderID
	recipients := append(h.findDirectionUserIDs(), h.findDelegatedApproverIDs()...)
	h.notifyUsers(recipients, models.InternalNotification{
		Category:    "decision",
		Severity:    "warning",
		Title:       fmt.Sprintf("Decisión editada a v%d (%d aprob. invalidadas) — %s", updated.Version, invalidatedCount, updated.WorkOrderCode),
		Message:     fmt.Sprintf("%s modificó la propuesta; se requieren nuevas aprobaciones explícitas sobre la versión v%d.", ac.User.FullName, updated.Version),
		EntityType:  "decision",
		EntityID:    strconv.FormatInt(updated.ID, 10),
		WorkOrderID: &woID,
		LinkPath:    fmt.Sprintf("/field/tickets/%d", updated.WorkOrderID),
	})

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"message":               fmt.Sprintf("Propuesta actualizada a v%d (%d aprobaciones previas invalidadas)", updated.Version, invalidatedCount),
		"invalidated_approvals": invalidatedCount,
		"data":                  updated,
	})
}

// POST /api/v1/decisions/{id}/approvals
// Valida en servidor la autoridad real (Dirección vs Delegación Dual Jhonathan+Walter sobre la misma versión).
func (h *TicketsHandler) postDecisionApproval(w http.ResponseWriter, r *http.Request, decID int64) {
	ac := GetAuthContext(r)
	if ac.User.Role == models.RoleExterno || ac.User.Role == models.RoleDesarrollo {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{
			"error": "Su rol no puede aprobar ni rechazar decisiones clínicas, técnicas o económicas (regla SIGNA)",
		})
		return
	}
	if !models.HasPermission(ac.User.Role, models.PermDecisionsApproveTechnical) &&
		!models.HasPermission(ac.User.Role, models.PermDecisionsApproveFinancial) {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{
			"error": "Su rol no cuenta con autoridad de aprobación sobre decisiones",
		})
		return
	}

	dec, err := h.repo.GetDecisionByID(decID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Decisión no encontrada"})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	if dec.Status == "approved" || dec.Status == "rejected" {
		sendJSON(w, http.StatusConflict, map[string]interface{}{
			"error": "Esta decisión ya se encuentra cerrada (" + dec.Status + "); edite la propuesta para abrir una nueva versión",
		})
		return
	}

	var req struct {
		Version    int    `json:"version"`
		Resolution string `json:"resolution"` // approved, rejected
		Comment    string `json:"comment"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON de aprobación inválido"})
		return
	}
	// Control de versión estricto: prohibido aprobar una versión desactualizada (409 Conflict)
	if req.Version > 0 && req.Version != dec.Version {
		sendJSON(w, http.StatusConflict, map[string]interface{}{
			"error":           fmt.Sprintf("Conflicto de versión: intenta aprobar v%d pero la versión vigente es v%d", req.Version, dec.Version),
			"current_version": dec.Version,
		})
		return
	}

	resolution := strings.ToLower(strings.TrimSpace(req.Resolution))
	if resolution != "approved" && resolution != "rejected" {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "Resolución inválida: use 'approved' o 'rejected'",
		})
		return
	}
	comment := strings.TrimSpace(req.Comment)
	if resolution == "rejected" && len(comment) < 5 {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "El rechazo o desacuerdo requiere un motivo técnico documentado (mín. 5 caracteres)",
		})
		return
	}

	// Evitar doble voto del mismo usuario sobre la misma versión vigente
	for _, existingApp := range dec.Approvals {
		if !existingApp.Invalidated && existingApp.DecisionVersion == dec.Version && existingApp.ApproverID == ac.User.ID {
			sendJSON(w, http.StatusConflict, map[string]interface{}{
				"error": "Ya registró su pronunciamiento sobre la versión vigente v" + strconv.Itoa(dec.Version),
			})
			return
		}
	}

	isDirection := ac.User.Role == models.RoleDireccion || ac.User.Role == models.RoleSuperAdmin
	deleg, _ := h.repo.GetDelegationSettings()
	delegActive := deleg.IsEffectivelyActive(time.Now().UTC())

	// Caso A: Autoridad directa de Dirección (Manuel) o SuperAdmin
	if isDirection {
		newStatus := "approved"
		moveExec := true
		if resolution == "rejected" {
			newStatus = "rejected"
			moveExec = false
		}
		app := &models.DecisionApproval{
			DecisionID: dec.ID,
			ApproverID: ac.User.ID,
			Resolution: resolution,
			Comment:    comment,
			Delegated:  false,
		}
		createdApp, updatedDec, updatedWO, err := h.repo.RecordDecisionApproval(app, newStatus, false, moveExec)
		if err != nil {
			sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
			return
		}
		h.auth.recordAudit(r, ac.User, "decision_approval", strconv.FormatInt(createdApp.ID, 10), resolution, map[string]interface{}{
			"decision_id":      dec.ID,
			"decision_version": dec.Version,
			"work_order_id":    dec.WorkOrderID,
			"authority":        "direccion",
			"new_status":       updatedDec.Status,
		})
		woID := dec.WorkOrderID
		notifyTargets := h.findDelegatedApproverIDs()
		if updatedDec.ExecutorUserID != nil {
			notifyTargets = append(notifyTargets, *updatedDec.ExecutorUserID)
		}
		h.notifyUsers(notifyTargets, models.InternalNotification{
			Category:    "decision",
			Severity:    "info",
			Title:       fmt.Sprintf("Dirección %s decisión v%d — %s", map[string]string{"approved": "APROBÓ", "rejected": "RECHAZÓ"}[resolution], dec.Version, updatedWO.Code),
			Message:     fmt.Sprintf("%s registró resolución '%s' sobre: %s", ac.User.FullName, resolution, dec.Proposal),
			EntityType:  "decision",
			EntityID:    strconv.FormatInt(dec.ID, 10),
			WorkOrderID: &woID,
			LinkPath:    fmt.Sprintf("/field/tickets/%d", dec.WorkOrderID),
		})
		sendJSON(w, http.StatusOK, map[string]interface{}{
			"message":    fmt.Sprintf("Decisión v%d %s por Dirección", dec.Version, resolution),
			"approval":   createdApp,
			"decision":   updatedDec,
			"work_order": updatedWO,
		})
		return
	}

	// Caso B: Autoridad Delegada Dual (AC03 — Campo Jhonathan + Continuidad Walter)
	if !delegActive {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{
			"error": "Delegación no activa: con Dirección disponible solo Manuel (Dirección) puede aprobar o rechazar decisiones",
		})
		return
	}
	if dec.Scope != "tecnica" || dec.RequiresFinancialAuth {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{
			"error": "Compras, compromisos comerciales o excepciones fuera del alcance técnico requieren autorización expresa de Dirección (Manuel)",
		})
		return
	}
	if ac.User.Role != models.RoleCampo && ac.User.Role != models.RoleContinuidad {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{
			"error": "Solo Ingeniería de Campo (Jhonathan) y Continuidad Técnica (Walter) pueden ejercer la doble aprobación delegada",
		})
		return
	}
	if dec.Status == "escalated_disagreement" {
		sendJSON(w, http.StatusConflict, map[string]interface{}{
			"error": "Existe un desacuerdo escalado a Dirección; solo Dirección puede resolver o edite la propuesta a una nueva versión",
		})
		return
	}

	// Desacuerdo bajo delegación -> NO permitir aprobación unilateral, escalar a Dirección
	if resolution == "rejected" {
		app := &models.DecisionApproval{
			DecisionID: dec.ID,
			ApproverID: ac.User.ID,
			Resolution: "rejected",
			Comment:    comment,
			Delegated:  true,
		}
		createdApp, updatedDec, updatedWO, err := h.repo.RecordDecisionApproval(app, "escalated_disagreement", true, false)
		if err != nil {
			sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
			return
		}
		h.auth.recordAudit(r, ac.User, "decision_approval", strconv.FormatInt(createdApp.ID, 10), "disagreement_escalated", map[string]interface{}{
			"decision_id":      dec.ID,
			"decision_version": dec.Version,
			"work_order_id":    dec.WorkOrderID,
			"comment":          comment,
		})
		woID := dec.WorkOrderID
		h.notifyUsers(h.findDirectionUserIDs(), models.InternalNotification{
			Category:    "decision",
			Severity:    "critical",
			Title:       fmt.Sprintf("Desacuerdo en delegación escalado a Dirección — %s", updatedWO.Code),
			Message:     fmt.Sprintf("%s rechazó la propuesta v%d bajo delegación (%s). Requiere resolución de Dirección.", ac.User.FullName, dec.Version, comment),
			EntityType:  "decision",
			EntityID:    strconv.FormatInt(dec.ID, 10),
			WorkOrderID: &woID,
			LinkPath:    fmt.Sprintf("/field/tickets/%d", dec.WorkOrderID),
		})
		sendJSON(w, http.StatusOK, map[string]interface{}{
			"message":    "Desacuerdo registrado: no se permite aprobación unilateral; caso escalado a Dirección",
			"approval":   createdApp,
			"decision":   updatedDec,
			"work_order": updatedWO,
		})
		return
	}

	// Aprobación explícita delegada: verificar si ya existe aprobación válida del par (campo + continuidad) en la MISMA versión
	hasCampo := ac.User.Role == models.RoleCampo
	hasContinuidad := ac.User.Role == models.RoleContinuidad
	for _, a := range dec.Approvals {
		if a.Invalidated || a.DecisionVersion != dec.Version || a.Resolution != "approved" {
			continue
		}
		if a.ApproverRole == string(models.RoleCampo) {
			hasCampo = true
		}
		if a.ApproverRole == string(models.RoleContinuidad) {
			hasContinuidad = true
		}
	}

	dualConsensusReached := hasCampo && hasContinuidad
	newStatus := "pending_approval"
	moveExec := false
	msg := fmt.Sprintf("1/2 aprobación delegada registrada en v%d: falta la segunda aprobación explícita (Campo + Continuidad) para habilitar ejecución", dec.Version)
	if dualConsensusReached {
		newStatus = "approved"
		moveExec = true
		msg = fmt.Sprintf("Consenso dual (2/2) completado en v%d bajo delegación: ejecución habilitada", dec.Version)
	}

	app := &models.DecisionApproval{
		DecisionID: dec.ID,
		ApproverID: ac.User.ID,
		Resolution: "approved",
		Comment:    comment,
		Delegated:  true,
	}
	createdApp, updatedDec, updatedWO, err := h.repo.RecordDecisionApproval(app, newStatus, true, moveExec)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	h.auth.recordAudit(r, ac.User, "decision_approval", strconv.FormatInt(createdApp.ID, 10), "delegated_approve", map[string]interface{}{
		"decision_id":            dec.ID,
		"decision_version":       dec.Version,
		"dual_consensus_reached": dualConsensusReached,
		"new_status":             updatedDec.Status,
	})

	woID := dec.WorkOrderID
	if dualConsensusReached {
		targets := append(h.findDirectionUserIDs(), h.findDelegatedApproverIDs()...)
		if updatedDec.ExecutorUserID != nil {
			targets = append(targets, *updatedDec.ExecutorUserID)
		}
		h.notifyUsers(targets, models.InternalNotification{
			Category:    "decision",
			Severity:    "info",
			Title:       fmt.Sprintf("Consenso dual 2/2 aprobado (v%d) — %s", dec.Version, updatedWO.Code),
			Message:     fmt.Sprintf("Jhonathan y Walter aprobaron la decisión v%d bajo autoridad delegada. OT en ejecución.", dec.Version),
			EntityType:  "decision",
			EntityID:    strconv.FormatInt(dec.ID, 10),
			WorkOrderID: &woID,
			LinkPath:    fmt.Sprintf("/field/tickets/%d", dec.WorkOrderID),
		})
	} else {
		// Avisar al segundo aprobador pendiente
		otherRole := models.RoleContinuidad
		if ac.User.Role == models.RoleContinuidad {
			otherRole = models.RoleCampo
		}
		if peer, err := h.repo.FindFirstUserByRole(otherRole); err == nil && peer != nil {
			h.notifyUsers([]int64{peer.ID}, models.InternalNotification{
				Category:    "decision",
				Severity:    "warning",
				Title:       fmt.Sprintf("Pendiente 2da aprobación delegada (1/2) — %s", updatedWO.Code),
				Message:     fmt.Sprintf("%s aprobó la decisión v%d. Se requiere tu aprobación explícita para habilitar ejecución.", ac.User.FullName, dec.Version),
				EntityType:  "decision",
				EntityID:    strconv.FormatInt(dec.ID, 10),
				WorkOrderID: &woID,
				LinkPath:    fmt.Sprintf("/field/tickets/%d", dec.WorkOrderID),
			})
		}
	}

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"message":                msg,
		"dual_consensus_reached": dualConsensusReached,
		"approval":               createdApp,
		"decision":               updatedDec,
		"work_order":             updatedWO,
	})
}

// ============================================================================
// US-29: Bandeja de Notificaciones Internas (/api/v1/notifications)
// ============================================================================

func (h *TicketsHandler) NotificationsRouter(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	for _, prefix := range []string{"/api/v1/notifications", "/api/notifications", "/notifications"} {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			path = strings.TrimPrefix(path, prefix)
			break
		}
	}
	path = strings.Trim(path, "/")

	if path == "" {
		if r.Method != http.MethodGet {
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite GET en /notifications"})
			return
		}
		h.auth.RequireAuth(h.listMyNotifications)(w, r)
		return
	}

	if path == "read-all" {
		if r.Method != http.MethodPost {
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite POST en /notifications/read-all"})
			return
		}
		h.auth.RequireAuth(h.markAllMyNotificationsRead)(w, r)
		return
	}

	parts := strings.Split(path, "/")
	if len(parts) == 2 && parts[1] == "read" {
		if r.Method != http.MethodPost {
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite POST"})
			return
		}
		notifID, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil || notifID <= 0 {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "ID de notificación inválido"})
			return
		}
		h.auth.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
			ac := GetAuthContext(r)
			if err := h.repo.MarkNotificationRead(ac.User.ID, notifID); err != nil {
				if errors.Is(err, database.ErrNotFound) {
					sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Notificación no encontrada"})
					return
				}
				sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
				return
			}
			sendJSON(w, http.StatusOK, map[string]interface{}{"message": "Notificación marcada como leída"})
		})(w, r)
		return
	}

	sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Ruta de notificaciones no encontrada"})
}

func (h *TicketsHandler) listMyNotifications(w http.ResponseWriter, r *http.Request) {
	ac := GetAuthContext(r)
	q := r.URL.Query()
	unreadOnly := q.Get("unread_only") == "true" || q.Get("unread_only") == "1"
	limit := 50
	if raw := strings.TrimSpace(q.Get("limit")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			limit = v
		}
	}
	list, unread, err := h.repo.ListUserNotifications(ac.User.ID, unreadOnly, limit)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"unread_count": unread,
		"total":        len(list),
		"data":         list,
	})
}

func (h *TicketsHandler) markAllMyNotificationsRead(w http.ResponseWriter, r *http.Request) {
	ac := GetAuthContext(r)
	count, err := h.repo.MarkAllNotificationsRead(ac.User.ID)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"message":      "Todas las notificaciones fueron marcadas como leídas",
		"marked_count": count,
	})
}

// ============================================================================
// US-29: Panel Gerencial de Dirección (/api/v1/management/dashboard)
// ============================================================================

func (h *TicketsHandler) ManagementDashboardHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite GET"})
		return
	}
	now := time.Now().UTC()
	policies := h.loadPoliciesMap()
	deleg, _ := h.repo.GetDelegationSettings()

	allWOs, err := h.repo.ListWorkOrders(database.WorkOrderFilter{})
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	allDecisions, _ := h.repo.ListDecisions(nil, "")
	allEscalations, _ := h.repo.ListEscalations(nil, nil, "")
	allConsultations, _ := h.repo.ListConsultations(nil, nil, "open")

	byStatus := map[string]int{}
	byPriority := map[string]int{"P1": 0, "P2": 0, "P3": 0, "P4": 0}
	byOrigin := map[string]int{"manual": 0, "telemetry_ct": 0, "telemetry_mri": 0}

	kpis := models.ManagementKPIs{
		TotalTickets:           len(allWOs),
		OpenConsultationsCount: len(allConsultations),
	}

	var firstRespSumMin float64
	var firstRespCount int
	var resSumHours float64
	var resCount int
	attention := make([]models.ManagementAttentionTicket, 0)

	for _, wo := range allWOs {
		byStatus[wo.Status]++
		byPriority[wo.Priority]++
		byOrigin[wo.Origin]++

		ivs, _ := h.repo.ListInterventionsByWorkOrder(wo.ID)
		if len(ivs) > 0 {
			// Primera intervención (las intervenciones pueden venir ordenadas DESC o ASC; buscar el mínimo CreatedAt)
			earliest := ivs[0].CreatedAt
			for _, iv := range ivs[1:] {
				if iv.CreatedAt.Before(earliest) {
					earliest = iv.CreatedAt
				}
			}
			diffMin := earliest.Sub(wo.CreatedAt).Minutes()
			if diffMin < 0 {
				diffMin = 0
			}
			firstRespSumMin += diffMin
			firstRespCount++
		}
		if wo.Status == "cerrada" && wo.ClosedAt != nil {
			diffH := wo.ClosedAt.Sub(wo.CreatedAt).Hours()
			if diffH < 0 {
				diffH = 0
			}
			resSumHours += diffH
			resCount++
			continue
		}

		if wo.Status != "cerrada" {
			kpis.ActiveTickets++
		}
		if wo.Priority == "P1" {
			kpis.CriticalP1Tickets++
		}
		if wo.IsOverdue {
			kpis.OverdueTickets++
		}

		woID := wo.ID
		woEscs, _ := h.repo.ListEscalations(&woID, nil, "")
		sla, _ := computeTicketSLAWithAnchor(&wo, ivs, woEscs, policies, now)
		if sla.ResponseBreached || sla.EscalationBreached {
			kpis.SLABreachedCount++
		}

		noFollowup := len(ivs) == 0 || strings.TrimSpace(wo.NextAction) == ""
		if noFollowup {
			kpis.NoFollowupTickets++
		}

		reasons := make([]string, 0, 4)
		if wo.Priority == "P1" {
			reasons = append(reasons, "Crítica P1")
		}
		if wo.IsOverdue {
			reasons = append(reasons, "Plazo vencido")
		}
		if sla.EscalationBreached {
			reasons = append(reasons, "Sin avance > meta SLA")
		} else if sla.ResponseBreached {
			reasons = append(reasons, "Respuesta inicial vencida")
		}
		if noFollowup {
			reasons = append(reasons, "Sin seguimiento / próxima acción")
		}
		if len(reasons) > 0 {
			attention = append(attention, models.ManagementAttentionTicket{
				WorkOrder:        wo,
				SLAStatus:        sla,
				HasNoFollowup:    noFollowup,
				AttentionReasons: reasons,
			})
		}
	}

	if firstRespCount > 0 {
		kpis.AvgFirstResponseMinutes = math.Round((firstRespSumMin/float64(firstRespCount))*10) / 10
	}
	if resCount > 0 {
		kpis.AvgResolutionHours = math.Round((resSumHours/float64(resCount))*10) / 10
	}

	pendingDecisions := make([]models.Decision, 0)
	for _, d := range allDecisions {
		if d.Status == "pending_approval" || d.Status == "escalated_disagreement" {
			pendingDecisions = append(pendingDecisions, d)
			kpis.PendingDecisionsCount++
			if d.Status == "escalated_disagreement" {
				kpis.EscalatedDisagreements++
			}
		}
	}

	openEscalations := make([]models.WorkOrderEscalation, 0)
	for _, e := range allEscalations {
		if e.Status == "open" || e.Status == "acknowledged" {
			openEscalations = append(openEscalations, e)
			kpis.OpenEscalationsCount++
		}
	}

	// Priorizar OT de atención urgente (P1 primero, luego vencidas, luego más antiguas)
	sort.Slice(attention, func(i, j int) bool {
		if attention[i].WorkOrder.Priority != attention[j].WorkOrder.Priority {
			return attention[i].WorkOrder.Priority < attention[j].WorkOrder.Priority
		}
		if attention[i].WorkOrder.IsOverdue != attention[j].WorkOrder.IsOverdue {
			return attention[i].WorkOrder.IsOverdue
		}
		return attention[i].WorkOrder.CreatedAt.Before(attention[j].WorkOrder.CreatedAt)
	})

	dash := models.ManagementDashboard{
		GeneratedAt:      now,
		Delegation:       deleg,
		KPIs:             kpis,
		ByStatus:         byStatus,
		ByPriority:       byPriority,
		ByOrigin:         byOrigin,
		PendingDecisions: pendingDecisions,
		OpenEscalations:  openEscalations,
		AttentionTickets: attention,
	}

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"data": dash,
	})
}

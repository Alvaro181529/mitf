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

// ============================================================================
// US-27: Mesa Técnica (Consultas y Opiniones — AC03, silencio ≠ aprobación)
// ============================================================================

// GET /api/v1/tickets/{id}/consultations
func (h *TicketsHandler) listTicketConsultations(w http.ResponseWriter, r *http.Request, workOrderID int64) {
	ac := GetAuthContext(r)
	if ac.User.Role == models.RoleExterno {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{
			"error": "Acceso denegado: la Mesa Técnica interna no está disponible para cuentas externas",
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
	list, err := h.repo.ListConsultations(&woID, nil, "")
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"total": len(list),
		"data":  list,
	})
}

type createConsultationRequest struct {
	Question              string   `json:"question"`
	Proposal              string   `json:"proposal"`
	Alternatives          []string `json:"alternatives"`
	Rationale             string   `json:"rationale"`
	Risks                 string   `json:"risks"`
	EvidenceAttachmentIDs []string `json:"evidence_attachment_ids"`
	ParticipantUserIDs    []int64  `json:"participant_user_ids"`
	DueAt                 string   `json:"due_at"`
}

// POST /api/v1/tickets/{id}/consultations
func (h *TicketsHandler) createTicketConsultation(w http.ResponseWriter, r *http.Request, workOrderID int64) {
	ac := GetAuthContext(r)
	if ac.User.Role == models.RoleExterno || !models.HasPermission(ac.User.Role, models.PermDecisionsPropose) {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{
			"error": "Su rol no tiene permiso para abrir consultas en la Mesa Técnica",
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
			"error": "No se puede abrir una consulta técnica sobre una OT cerrada",
		})
		return
	}

	var req createConsultationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON de consulta técnica inválido"})
		return
	}

	question := strings.TrimSpace(req.Question)
	if len(question) < 5 {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "La pregunta o problema a decidir es obligatoria (mín. 5 caracteres)",
		})
		return
	}

	// Limpiar alternativas
	alts := make([]string, 0, len(req.Alternatives))
	for _, a := range req.Alternatives {
		trimmed := strings.TrimSpace(a)
		if trimmed != "" {
			alts = append(alts, trimmed)
		}
	}

	// Plazo de respuesta UTC (por defecto +24h si no se especifica)
	var dueAt time.Time
	if strings.TrimSpace(req.DueAt) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(req.DueAt))
		if err != nil {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{
				"error": "Formato de plazo (due_at) inválido; use ISO-8601 / RFC3339",
			})
			return
		}
		dueAt = parsed.UTC()
	} else {
		dueAt = time.Now().UTC().Add(24 * time.Hour)
	}

	// Validar evidencias vinculadas (opcionales — regla SIGNA: consultas no se bloquean por falta de foto)
	validEvIDs := make([]string, 0, len(req.EvidenceAttachmentIDs))
	seenEv := make(map[string]bool)
	for _, rawID := range req.EvidenceAttachmentIDs {
		aid := strings.TrimSpace(rawID)
		if aid == "" || seenEv[aid] {
			continue
		}
		att, err := h.repo.GetAttachmentByID(aid)
		if err != nil || att.WorkOrderID == nil || *att.WorkOrderID != workOrderID {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{
				"error": "La evidencia vinculada (" + aid + ") no pertenece a esta OT",
			})
			return
		}
		seenEv[aid] = true
		validEvIDs = append(validEvIDs, aid)
	}

	// Resolver participantes consultados: explícitos o por defecto Campo (Jhonathan) + Continuidad (Walter)
	partIDs := make([]int64, 0)
	if len(req.ParticipantUserIDs) > 0 {
		for _, uid := range req.ParticipantUserIDs {
			u, err := h.repo.GetUserByID(uid)
			if err != nil || !u.IsActive || u.Role == models.RoleExterno {
				sendJSON(w, http.StatusBadRequest, map[string]interface{}{
					"error": "Participante inválido, inactivo o externo en la Mesa Técnica",
				})
				return
			}
			partIDs = append(partIDs, u.ID)
		}
	} else {
		if jhon, err := h.repo.FindFirstUserByRole(models.RoleCampo); err == nil && jhon != nil {
			partIDs = append(partIDs, jhon.ID)
		}
		if walter, err := h.repo.FindFirstUserByRole(models.RoleContinuidad); err == nil && walter != nil {
			partIDs = append(partIDs, walter.ID)
		}
	}

	consult := &models.Consultation{
		WorkOrderID:           workOrderID,
		CreatedBy:             ac.User.ID,
		Question:              question,
		Proposal:              strings.TrimSpace(req.Proposal),
		Alternatives:          alts,
		Rationale:             strings.TrimSpace(req.Rationale),
		Risks:                 strings.TrimSpace(req.Risks),
		EvidenceAttachmentIDs: validEvIDs,
		DueAt:                 &dueAt,
		Status:                "open",
	}

	created, updatedWO, err := h.repo.CreateConsultation(consult, partIDs, true)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	h.auth.recordAudit(r, ac.User, "consultation", strconv.FormatInt(created.ID, 10), "create", map[string]interface{}{
		"work_order_id":        workOrderID,
		"work_order_code":      wo.Code,
		"participants_count":   len(created.Participants),
		"alternatives_count":   len(created.Alternatives),
		"due_at":               dueAt.Format(time.RFC3339),
		"new_work_order_status": updatedWO.Status,
	})

	woID := workOrderID
	partNotify := make([]int64, 0, len(created.Participants))
	for _, p := range created.Participants {
		partNotify = append(partNotify, p.UserID)
	}
	h.notifyUsers(partNotify, models.InternalNotification{
		Category:    "consultation",
		Severity:    "info",
		Title:       "Nueva consulta en Mesa Técnica — " + wo.Code,
		Message:     ac.User.FullName + " abrió una consulta: " + created.Question,
		EntityType:  "consultation",
		EntityID:    strconv.FormatInt(created.ID, 10),
		WorkOrderID: &woID,
		LinkPath:    "/field/tickets/" + strconv.FormatInt(workOrderID, 10),
	})

	sendJSON(w, http.StatusCreated, map[string]interface{}{
		"message":    "Consulta abierta en la Mesa Técnica",
		"data":       created,
		"work_order": updatedWO,
	})
}

// ConsultationsRouter despacha:
//   - GET  /api/v1/consultations
//   - GET  /api/v1/consultations/{id}
//   - POST /api/v1/consultations/{id}/acknowledge  (confirmación de lectura ≠ aprobación)
//   - POST /api/v1/consultations/{id}/opinions     (opinión individual: conforme / discrepancia / alternativa / pendiente)
//   - POST /api/v1/consultations/{id}/resolve      (resolución visible de discrepancias)
func (h *TicketsHandler) ConsultationsRouter(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	for _, prefix := range []string{"/api/v1/consultations", "/api/consultations", "/consultations"} {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			path = strings.TrimPrefix(path, prefix)
			break
		}
	}
	path = strings.Trim(path, "/")

	if path == "" {
		if r.Method != http.MethodGet {
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite GET en /consultations"})
			return
		}
		h.auth.RequireAuth(h.listGlobalConsultations)(w, r)
		return
	}

	parts := strings.Split(path, "/")
	consultID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || consultID <= 0 {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "ID de consulta técnica inválido"})
		return
	}

	if len(parts) == 1 {
		if r.Method != http.MethodGet {
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite GET en /consultations/{id}"})
			return
		}
		h.auth.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
			h.getConsultation(w, r, consultID)
		})(w, r)
		return
	}

	if len(parts) == 2 {
		switch parts[1] {
		case "acknowledge", "lectura":
			if r.Method != http.MethodPost {
				sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite POST"})
				return
			}
			h.auth.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
				h.acknowledgeConsultation(w, r, consultID)
			})(w, r)
			return

		case "opinions", "opiniones":
			if r.Method != http.MethodPost {
				sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite POST en /opinions"})
				return
			}
			h.auth.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
				h.postConsultationOpinion(w, r, consultID)
			})(w, r)
			return

		case "resolve", "resolver":
			if r.Method != http.MethodPost {
				sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite POST en /resolve"})
				return
			}
			h.auth.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
				h.resolveConsultation(w, r, consultID)
			})(w, r)
			return
		}
	}

	sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Ruta de Mesa Técnica no encontrada"})
}

func (h *TicketsHandler) listGlobalConsultations(w http.ResponseWriter, r *http.Request) {
	ac := GetAuthContext(r)
	if ac.User.Role == models.RoleExterno {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{
			"error": "Acceso denegado: la Mesa Técnica interna no está disponible para cuentas externas",
		})
		return
	}
	q := r.URL.Query()
	var woID *int64
	if raw := strings.TrimSpace(q.Get("work_order_id")); raw != "" {
		if v, err := strconv.ParseInt(raw, 10, 64); err == nil && v > 0 {
			woID = &v
		}
	}
	var partUID *int64
	if q.Get("mine") == "true" || q.Get("mine") == "1" {
		uid := ac.User.ID
		partUID = &uid
	}
	list, err := h.repo.ListConsultations(woID, partUID, q.Get("status"))
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"total": len(list),
		"data":  list,
	})
}

func (h *TicketsHandler) getConsultation(w http.ResponseWriter, r *http.Request, consultID int64) {
	ac := GetAuthContext(r)
	if ac.User.Role == models.RoleExterno {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{"error": "Acceso denegado a la Mesa Técnica interna"})
		return
	}
	c, err := h.repo.GetConsultationByID(consultID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Consulta técnica no encontrada"})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{"data": c})
}

// POST /api/v1/consultations/{id}/acknowledge
// Regla SIGNA (US-27 / AC03): confirmación de lectura/recepción estrictamente separada de opinión y aprobación.
func (h *TicketsHandler) acknowledgeConsultation(w http.ResponseWriter, r *http.Request, consultID int64) {
	ac := GetAuthContext(r)
	if ac.User.Role == models.RoleExterno {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{"error": "Acceso denegado a la Mesa Técnica interna"})
		return
	}
	if _, err := h.repo.GetConsultationByID(consultID); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Consulta técnica no encontrada"})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	updated, err := h.repo.AcknowledgeConsultation(consultID, ac.User.ID)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	h.auth.recordAudit(r, ac.User, "consultation", strconv.FormatInt(consultID, 10), "acknowledge_read", map[string]interface{}{
		"work_order_id":         updated.WorkOrderID,
		"read_is_not_approval":  true,
		"silence_not_approval":  true,
	})

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"message":              "Recepción/lectura confirmada (no equivale a opinión ni aprobación)",
		"read_is_not_approval": true,
		"data":                 updated,
	})
}

// POST /api/v1/consultations/{id}/opinions
func (h *TicketsHandler) postConsultationOpinion(w http.ResponseWriter, r *http.Request, consultID int64) {
	ac := GetAuthContext(r)
	if ac.User.Role == models.RoleExterno {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{"error": "Acceso denegado a la Mesa Técnica interna"})
		return
	}
	c, err := h.repo.GetConsultationByID(consultID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Consulta técnica no encontrada"})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	if c.Status != "open" {
		sendJSON(w, http.StatusConflict, map[string]interface{}{
			"error": "La consulta técnica ya fue resuelta o cerrada y no admite nuevas opiniones",
		})
		return
	}

	var req struct {
		Stance              string `json:"stance"` // conforme, discrepancia, alternativa, pendiente
		Rationale           string `json:"rationale"`
		AlternativeProposal string `json:"alternative_proposal"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON de opinión inválido"})
		return
	}
	stance, ok := models.NormalizeOpinionStance(req.Stance)
	if !ok {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "Postura inválida: use 'conforme', 'discrepancia', 'alternativa' o 'pendiente'",
		})
		return
	}
	rationale := strings.TrimSpace(req.Rationale)
	altProp := strings.TrimSpace(req.AlternativeProposal)

	if stance == "discrepancia" && len(rationale) < 5 {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "Una discrepancia fundamentada requiere explicar el motivo técnico (mín. 5 caracteres)",
		})
		return
	}
	if stance == "alternativa" && len(altProp) < 5 && len(rationale) < 5 {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "Una propuesta alternativa requiere describir la alternativa o su fundamento técnico (mín. 5 caracteres)",
		})
		return
	}

	op := &models.ConsultationOpinion{
		ConsultationID:      consultID,
		AuthorID:            ac.User.ID,
		Stance:              stance,
		Rationale:           rationale,
		AlternativeProposal: altProp,
	}
	createdOp, updatedC, err := h.repo.RecordConsultationOpinion(op)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	h.auth.recordAudit(r, ac.User, "consultation_opinion", strconv.FormatInt(createdOp.ID, 10), "create", map[string]interface{}{
		"consultation_id": consultID,
		"work_order_id":   c.WorkOrderID,
		"stance":          createdOp.Stance,
		"has_discrepancy": updatedC.Summary.HasDiscrepancy,
	})

	sendJSON(w, http.StatusCreated, map[string]interface{}{
		"message":      "Opinión técnica registrada en la Mesa Técnica",
		"opinion":      createdOp,
		"consultation": updatedC,
	})
}

// POST /api/v1/consultations/{id}/resolve
// Registra resolución visible de discrepancias y opcionalmente avanza la OT a pendiente_decision.
func (h *TicketsHandler) resolveConsultation(w http.ResponseWriter, r *http.Request, consultID int64) {
	ac := GetAuthContext(r)
	if ac.User.Role == models.RoleExterno || ac.User.Role == models.RoleDesarrollo {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{
			"error": "Su rol no está autorizado para resolver discrepancias clínicas o técnicas de la Mesa Técnica",
		})
		return
	}
	if !models.HasPermission(ac.User.Role, models.PermDecisionsPropose) {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{
			"error": "Sin permiso para resolver esta consulta técnica",
		})
		return
	}
	c, err := h.repo.GetConsultationByID(consultID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Consulta técnica no encontrada"})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	if c.Status != "open" {
		sendJSON(w, http.StatusConflict, map[string]interface{}{"error": "La consulta ya fue resuelta anteriormente"})
		return
	}

	var req struct {
		ResolutionNotes       string `json:"resolution_notes"`
		MoveToPendingDecision bool   `json:"move_to_pending_decision"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON de resolución inválido"})
		return
	}
	notes := strings.TrimSpace(req.ResolutionNotes)
	if len(notes) < 5 {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "Debe documentar la resolución visible de la consulta/discrepancias (mín. 5 caracteres)",
		})
		return
	}

	// Si existen discrepancias sin resolver, priorizar Dirección/SuperAdmin o dejar constancia explícita
	updatedC, updatedWO, err := h.repo.ResolveConsultation(consultID, ac.User.ID, notes, req.MoveToPendingDecision)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	h.auth.recordAudit(r, ac.User, "consultation", strconv.FormatInt(consultID, 10), "resolve", map[string]interface{}{
		"work_order_id":            c.WorkOrderID,
		"resolution_notes":         notes,
		"had_discrepancy":          c.Summary.HasDiscrepancy,
		"move_to_pending_decision": req.MoveToPendingDecision,
		"new_work_order_status":    updatedWO.Status,
	})

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"message":    "Consulta resuelta con constancia visible en la Mesa Técnica",
		"data":       updatedC,
		"work_order": updatedWO,
	})
}

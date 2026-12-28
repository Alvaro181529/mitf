package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"mitfv2/internal/database"
	"mitfv2/models"
)

// ============================================================================
// US-26: Escalamiento Técnico (Daniel / SERVITRONIC) y Temporizadores P1–P4
// Criterios de aceptación: AC04 y AC07
// ============================================================================

func isGEOrPhilipsAsset(wo *models.WorkOrder) bool {
	if wo == nil {
		return false
	}
	haystack := strings.ToUpper(strings.TrimSpace(
		wo.Manufacturer + " " + wo.Model + " " + wo.Title,
	))
	for _, token := range []string{
		"GE ", "GE/", "GE-", "GENERAL ELECTRIC", "GE HEALTHCARE",
		"PHILIPS", "REVOLUTION", "OPTIMA", "SIGNA", "CT99",
		"INGENIA", "BRILLIANCE", "INCISIVE", "BRIGHTSPEED", "LIGHTSPEED",
	} {
		if strings.Contains(haystack, token) {
			return true
		}
	}
	return strings.EqualFold(strings.TrimSpace(wo.Manufacturer), "GE")
}

func (h *TicketsHandler) loadPoliciesMap() map[string]models.EscalationPolicy {
	policies, err := h.repo.ListEscalationPolicies()
	if err != nil || len(policies) == 0 {
		policies = models.DefaultEscalationPolicies()
	}
	m := make(map[string]models.EscalationPolicy, len(policies))
	for _, p := range policies {
		m[strings.ToUpper(strings.TrimSpace(p.Priority))] = p
	}
	return m
}

func computeTicketSLAWithAnchor(
	wo *models.WorkOrder,
	interventions []models.Intervention,
	escalations []models.WorkOrderEscalation,
	policies map[string]models.EscalationPolicy,
	now time.Time,
) (models.TicketSLAStatus, time.Time) {
	pr := strings.ToUpper(strings.TrimSpace(wo.Priority))
	pol, ok := policies[pr]
	if !ok {
		pol = models.EscalationPolicy{Priority: pr, ResponseMinutes: 120, EscalationMinutes: 1440, AutoEscalateGEPhilips: true}
	}

	lastActivity := wo.CreatedAt
	for _, iv := range interventions {
		if iv.CreatedAt.After(lastActivity) {
			lastActivity = iv.CreatedAt
		}
	}

	minCreated := int(now.Sub(wo.CreatedAt).Minutes())
	if minCreated < 0 {
		minCreated = 0
	}
	minLast := int(now.Sub(lastActivity).Minutes())
	if minLast < 0 {
		minLast = 0
	}

	suspended := false
	suspReason := ""
	for _, esc := range escalations {
		if strings.EqualFold(esc.Status, "suspended") {
			suspended = true
			suspReason = esc.SuspensionReason
			break
		}
	}

	respBreached := false
	escBreached := false
	if wo.Status != "cerrada" && !suspended {
		if len(interventions) == 0 && minCreated >= pol.ResponseMinutes {
			respBreached = true
		}
		if minLast >= pol.EscalationMinutes {
			escBreached = true
		}
	}

	return models.TicketSLAStatus{
		Priority:                 pol.Priority,
		ResponseTargetMinutes:    pol.ResponseMinutes,
		EscalationTargetMinutes:  pol.EscalationMinutes,
		MinutesSinceCreated:      minCreated,
		MinutesSinceLastActivity: minLast,
		ResponseBreached:         respBreached,
		EscalationBreached:       escBreached,
		TimerSuspended:           suspended,
		SuspensionReason:         suspReason,
	}, lastActivity
}

// GET /api/v1/tickets/{id}/escalations
func (h *TicketsHandler) listTicketEscalations(w http.ResponseWriter, r *http.Request, workOrderID int64) {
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

	var targetUID *int64
	if ac.User.Role == models.RoleExterno {
		uid := ac.User.ID
		targetUID = &uid
	}
	woID := workOrderID
	list, err := h.repo.ListEscalations(&woID, targetUID, "")
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"total": len(list),
		"data":  list,
	})
}

type createEscalationRequest struct {
	Level                string   `json:"level"` // nivel2, externo
	TargetUserID         *int64   `json:"target_user_id"`
	Reason               string   `json:"reason"`
	PreviousTestsSummary string   `json:"previous_tests_summary"`
	Question             string   `json:"question"`
	SharedAttachmentIDs  []string `json:"shared_attachment_ids"`
}

// POST /api/v1/tickets/{id}/escalations (US-26: manual a Daniel Nivel 2 o SERVITRONIC Externo)
func (h *TicketsHandler) createTicketEscalation(w http.ResponseWriter, r *http.Request, workOrderID int64) {
	ac := GetAuthContext(r)
	if !models.HasPermission(ac.User.Role, models.PermWorkOrdersEscalate) {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{
			"error": "Su rol no tiene permiso para escalar órdenes de trabajo",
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
			"error": "No se puede escalar una OT cerrada; reábrala primero con motivo obligatorio",
		})
		return
	}

	var req createEscalationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON de escalamiento inválido"})
		return
	}

	level := strings.ToLower(strings.TrimSpace(req.Level))
	if level != "nivel2" && level != "externo" {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "Nivel de escalamiento inválido: use 'nivel2' (Daniel) o 'externo' (SERVITRONIC)",
		})
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if len(reason) < 5 {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "Debe indicar el motivo del escalamiento (mín. 5 caracteres)",
		})
		return
	}

	// Resolver destinatario (por ID explícito o cuenta por defecto del rol)
	var targetUser *models.User
	if req.TargetUserID != nil && *req.TargetUserID > 0 {
		u, err := h.repo.GetUserByID(*req.TargetUserID)
		if err != nil || !u.IsActive {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{
				"error": "El especialista destinatario seleccionado no existe o está inactivo",
			})
			return
		}
		targetUser = u
	} else {
		wantRole := models.RoleNivel2
		if level == "externo" {
			wantRole = models.RoleExterno
		}
		u, err := h.repo.FindFirstUserByRole(wantRole)
		if err != nil {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{
				"error": "No se encontró una cuenta activa para el nivel seleccionado (" + level + ")",
			})
			return
		}
		targetUser = u
	}

	// Validar coherencia de rol destinatario (AC07)
	if level == "externo" && targetUser.Role != models.RoleExterno {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "El escalamiento externo debe dirigirse a una cuenta con rol 'externo' (SERVITRONIC)",
		})
		return
	}
	if level == "nivel2" && targetUser.Role != models.RoleNivel2 && targetUser.Role != models.RoleDireccion && targetUser.Role != models.RoleSuperAdmin {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "El escalamiento Nivel 2 debe dirigirse a un especialista Nivel 2 (Daniel) o Dirección",
		})
		return
	}

	// Validar evidencias explícitamente seleccionadas para compartir con externo (AC07)
	validShared := make([]string, 0, len(req.SharedAttachmentIDs))
	if level == "externo" && len(req.SharedAttachmentIDs) > 0 {
		if !models.HasPermission(ac.User.Role, models.PermAttachmentsShareExternal) {
			sendJSON(w, http.StatusForbidden, map[string]interface{}{
				"error": "Su rol no está autorizado para compartir evidencias con soporte externo",
			})
			return
		}
		seen := make(map[string]bool)
		for _, rawID := range req.SharedAttachmentIDs {
			aid := strings.TrimSpace(rawID)
			if aid == "" || seen[aid] {
				continue
			}
			att, err := h.repo.GetAttachmentByID(aid)
			if err != nil {
				sendJSON(w, http.StatusBadRequest, map[string]interface{}{
					"error": "La evidencia seleccionada (" + aid + ") no existe",
				})
				return
			}
			if att.WorkOrderID == nil || *att.WorkOrderID != workOrderID {
				sendJSON(w, http.StatusBadRequest, map[string]interface{}{
					"error": "Solo se pueden compartir evidencias que pertenezcan a esta misma OT",
				})
				return
			}
			seen[aid] = true
			validShared = append(validShared, aid)
		}
	}

	esc := &models.WorkOrderEscalation{
		WorkOrderID:          workOrderID,
		Level:                level,
		TriggerType:          "manual",
		TargetUserID:         targetUser.ID,
		RequestedBy:          ac.User.ID,
		Reason:               reason,
		PreviousTestsSummary: strings.TrimSpace(req.PreviousTestsSummary),
		Question:             strings.TrimSpace(req.Question),
		SharedAttachmentIDs:  validShared,
		Status:               "open",
	}

	created, updatedWO, err := h.repo.CreateEscalation(esc, level == "externo", validShared, true)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	h.auth.recordAudit(r, ac.User, "work_order_escalation", strconv.FormatInt(created.ID, 10), "create", map[string]interface{}{
		"work_order_id":         workOrderID,
		"work_order_code":       wo.Code,
		"level":                 created.Level,
		"trigger_type":          created.TriggerType,
		"target_user_id":        created.TargetUserID,
		"target_user_name":      created.TargetUserName,
		"shared_attachments":    validShared,
		"new_work_order_status": updatedWO.Status,
	})

	woID := workOrderID
	notifyIDs := append([]int64{created.TargetUserID}, h.findDirectionUserIDs()...)
	h.notifyUsers(notifyIDs, models.InternalNotification{
		Category:    "escalation",
		Severity:    "critical",
		Title:       fmt.Sprintf("Escalamiento %s — %s", strings.ToUpper(created.Level), wo.Code),
		Message:     fmt.Sprintf("%s escaló %s a %s: %s", ac.User.FullName, wo.Code, created.TargetUserName, created.Reason),
		EntityType:  "work_order_escalation",
		EntityID:    strconv.FormatInt(created.ID, 10),
		WorkOrderID: &woID,
		LinkPath:    fmt.Sprintf("/field/tickets/%d", workOrderID),
	})

	sendJSON(w, http.StatusCreated, map[string]interface{}{
		"message":    fmt.Sprintf("OT escalada a %s (%s)", created.TargetUserName, created.Level),
		"data":       created,
		"work_order": updatedWO,
	})
}

// POST /api/v1/tickets/{id}/escalations/{escId}/acknowledge|respond|suspend
func (h *TicketsHandler) handleEscalationAction(w http.ResponseWriter, r *http.Request, workOrderID int64, escID int64, action string) {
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

	esc, err := h.repo.GetEscalationByID(escID)
	if err != nil || esc.WorkOrderID != workOrderID {
		sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Escalamiento no encontrado en esta OT"})
		return
	}

	var req struct {
		ResponseText          string `json:"response_text"`
		RecommendedNextAction string `json:"recommended_next_action"`
		SuspensionReason      string `json:"suspension_reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	isTarget := esc.TargetUserID == ac.User.ID
	isAdmin := ac.User.Role == models.RoleSuperAdmin || ac.User.Role == models.RoleDireccion

	switch action {
	case "acknowledge":
		if !isTarget && !isAdmin {
			sendJSON(w, http.StatusForbidden, map[string]interface{}{
				"error": "Solo el especialista destinatario o Dirección puede confirmar recepción del escalamiento",
			})
			return
		}
		updated, err := h.repo.UpdateEscalationStatus(escID, "acknowledged", ac.User.ID, "", "")
		if err != nil {
			sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
			return
		}
		h.auth.recordAudit(r, ac.User, "work_order_escalation", strconv.FormatInt(escID, 10), "acknowledge", map[string]interface{}{
			"work_order_id": workOrderID,
			"level":         esc.Level,
		})
		sendJSON(w, http.StatusOK, map[string]interface{}{
			"message": "Recepción del escalamiento confirmada",
			"data":    updated,
		})
		return

	case "respond":
		if !isTarget && !isAdmin {
			sendJSON(w, http.StatusForbidden, map[string]interface{}{
				"error": "Solo el especialista destinatario (Daniel / SERVITRONIC) o Dirección puede responder este escalamiento",
			})
			return
		}
		respText := strings.TrimSpace(req.ResponseText)
		if len(respText) < 5 {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{
				"error": "La respuesta técnica del escalamiento es obligatoria (mín. 5 caracteres)",
			})
			return
		}
		updatedEsc, err := h.repo.UpdateEscalationStatus(escID, "responded", ac.User.ID, respText, "")
		if err != nil {
			sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
			return
		}

		// Publicar la respuesta automáticamente como intervención vinculada en la bitácora de la OT (AC04)
		levelLabel := "Nivel 2"
		if esc.Level == "externo" {
			levelLabel = "Externo SERVITRONIC"
		}
		nextStatus := ""
		if wo.Status == "escalada" && models.CanTransitionWorkOrder(wo.Status, "en_diagnostico") {
			nextStatus = "en_diagnostico"
		}
		iv := &models.Intervention{
			WorkOrderID: workOrderID,
			AuthorID:    ac.User.ID,
			Type:        "observacion",
			Description: fmt.Sprintf("[Respuesta Escalamiento %s] %s", levelLabel, respText),
			Result:      "Recomendación técnica registrada desde escalamiento #" + strconv.FormatInt(escID, 10),
			NextAction:  strings.TrimSpace(req.RecommendedNextAction),
		}
		createdIv, updatedWO, ivErr := h.repo.CreateIntervention(iv, nextStatus, nil)
		if ivErr != nil {
			updatedWO = wo
		}

		h.auth.recordAudit(r, ac.User, "work_order_escalation", strconv.FormatInt(escID, 10), "respond", map[string]interface{}{
			"work_order_id":         workOrderID,
			"work_order_code":       wo.Code,
			"level":                 esc.Level,
			"new_work_order_status": updatedWO.Status,
		})

		woID := workOrderID
		respTargets := append([]int64{esc.RequestedBy}, h.findDirectionUserIDs()...)
		if wo.PrimaryAssigneeID != nil {
			respTargets = append(respTargets, *wo.PrimaryAssigneeID)
		}
		h.notifyUsers(respTargets, models.InternalNotification{
			Category:    "escalation",
			Severity:    "info",
			Title:       fmt.Sprintf("Respuesta de escalamiento — %s", wo.Code),
			Message:     fmt.Sprintf("%s respondió en %s: %s", ac.User.FullName, wo.Code, respText),
			EntityType:  "work_order_escalation",
			EntityID:    strconv.FormatInt(escID, 10),
			WorkOrderID: &woID,
			LinkPath:    fmt.Sprintf("/field/tickets/%d", workOrderID),
		})

		sendJSON(w, http.StatusOK, map[string]interface{}{
			"message":      "Respuesta técnica publicada y vinculada a la bitácora de la OT",
			"data":         updatedEsc,
			"intervention": createdIv,
			"work_order":   updatedWO,
		})
		return

	case "suspend":
		if !models.HasPermission(ac.User.Role, models.PermWorkOrdersEscalate) && !isAdmin {
			sendJSON(w, http.StatusForbidden, map[string]interface{}{
				"error": "Sin permiso para suspender el temporizador de escalamiento",
			})
			return
		}
		suspReason := strings.TrimSpace(req.SuspensionReason)
		if len(suspReason) < 5 {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{
				"error": "Debe registrar un motivo obligatorio de suspensión del temporizador (mín. 5 caracteres)",
			})
			return
		}
		updated, err := h.repo.UpdateEscalationStatus(escID, "suspended", ac.User.ID, "", suspReason)
		if err != nil {
			sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
			return
		}
		h.auth.recordAudit(r, ac.User, "work_order_escalation", strconv.FormatInt(escID, 10), "suspend", map[string]interface{}{
			"work_order_id":     workOrderID,
			"suspension_reason": suspReason,
		})
		sendJSON(w, http.StatusOK, map[string]interface{}{
			"message": "Temporizador de escalamiento suspendido con motivo auditable",
			"data":    updated,
		})
		return
	}

	sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Acción de escalamiento no soportada"})
}

// EvaluateTimersResult resume el resultado de una corrida del motor de temporizadores P1–P4.
type EvaluateTimersResult struct {
	EvaluatedAt         time.Time                    `json:"evaluated_at"`
	OpenTicketsChecked  int                          `json:"open_tickets_checked"`
	AlertsCreated       int                          `json:"alerts_created"`
	AlertsSkippedDedup  int                          `json:"alerts_skipped_dedup"`
	EscalationsCreated  int                          `json:"escalations_created"`
	NewAlerts           []models.EscalationAlert     `json:"new_alerts"`
	NewEscalations      []models.WorkOrderEscalation `json:"new_escalations"`
}

// EvaluateTimersAt evalúa todas las OT abiertas frente a las políticas P1–P4 configuradas
// garantizando cero alertas ni escalamientos duplicados mediante claves deterministas (dedup_key).
func (h *TicketsHandler) EvaluateTimersAt(now time.Time, actor *models.User, r *http.Request) (*EvaluateTimersResult, error) {
	now = now.UTC()
	policies := h.loadPoliciesMap()
	allWOs, err := h.repo.ListWorkOrders(database.WorkOrderFilter{})
	if err != nil {
		return nil, err
	}

	res := &EvaluateTimersResult{
		EvaluatedAt:    now,
		NewAlerts:      make([]models.EscalationAlert, 0),
		NewEscalations: make([]models.WorkOrderEscalation, 0),
	}

	nivel2User, _ := h.repo.FindFirstUserByRole(models.RoleNivel2)

	for i := range allWOs {
		wo := &allWOs[i]
		if wo.Status == "cerrada" {
			continue
		}
		res.OpenTicketsChecked++

		ivs, _ := h.repo.ListInterventionsByWorkOrder(wo.ID)
		woID := wo.ID
		escs, _ := h.repo.ListEscalations(&woID, nil, "")
		sla, lastActivity := computeTicketSLAWithAnchor(wo, ivs, escs, policies, now)

		if sla.TimerSuspended {
			continue
		}

		// 1. Alerta de tiempo de respuesta inicial sin intervención
		if sla.ResponseBreached {
			dedup := fmt.Sprintf("resp:%d:%d", wo.ID, wo.CreatedAt.Unix())
			alert := &models.EscalationAlert{
				WorkOrderID:   wo.ID,
				WorkOrderCode: wo.Code,
				AlertType:     "response_sla_breached",
				DedupKey:      dedup,
				TargetUserID:  wo.PrimaryAssigneeID,
				Message: fmt.Sprintf("[%s] OT %s (%s) superó meta de respuesta (%d min; transcurridos %d min)",
					wo.Priority, wo.Code, wo.Title, sla.ResponseTargetMinutes, sla.MinutesSinceCreated),
			}
			created, saved, err := h.repo.CreateEscalationAlertIfNew(alert)
			if err == nil {
				if created {
					res.AlertsCreated++
					res.NewAlerts = append(res.NewAlerts, *saved)
				} else {
					res.AlertsSkippedDedup++
				}
			}
		}

		// 2. Alerta y escalamiento automático sin avance (AC04: GE / Philips -> Daniel Nivel 2)
		if sla.EscalationBreached {
			dedup := fmt.Sprintf("noprog:%d:%d", wo.ID, lastActivity.Unix())
			var targetID *int64
			if nivel2User != nil {
				uid := nivel2User.ID
				targetID = &uid
			}
			alert := &models.EscalationAlert{
				WorkOrderID:   wo.ID,
				WorkOrderCode: wo.Code,
				AlertType:     "no_progress_escalation",
				DedupKey:      dedup,
				TargetUserID:  targetID,
				Message: fmt.Sprintf("[%s] OT %s (%s %s) sin avance por %d min (umbral %d min)",
					wo.Priority, wo.Code, wo.Manufacturer, wo.Model, sla.MinutesSinceLastActivity, sla.EscalationTargetMinutes),
			}
			created, saved, err := h.repo.CreateEscalationAlertIfNew(alert)
			if err == nil {
				if created {
					res.AlertsCreated++
					res.NewAlerts = append(res.NewAlerts, *saved)
				} else {
					res.AlertsSkippedDedup++
				}
			}

			pol := policies[strings.ToUpper(wo.Priority)]
			if pol.AutoEscalateGEPhilips && isGEOrPhilipsAsset(wo) && nivel2User != nil {
				reqBy := nivel2User.ID
				if actor != nil {
					reqBy = actor.ID
				} else if wo.PrimaryAssigneeID != nil {
					reqBy = *wo.PrimaryAssigneeID
				}
				escDedup := fmt.Sprintf("autoesc:%d:%d", wo.ID, lastActivity.Unix())
				autoEsc := &models.WorkOrderEscalation{
					WorkOrderID:   wo.ID,
					Level:         "nivel2",
					TriggerType:   "auto_no_progress",
					TargetUserID:  nivel2User.ID,
					RequestedBy:   reqBy,
					Reason:        fmt.Sprintf("Escalamiento automático por umbral %s sin avance (%d min >= %d min)", wo.Priority, sla.MinutesSinceLastActivity, sla.EscalationTargetMinutes),
					Question:      fmt.Sprintf("Caso %s %s (%s) requiere revisión Nivel 2 por falta de avance.", wo.Manufacturer, wo.Model, wo.Code),
					Status:        "open",
					AlertDedupKey: escDedup,
				}
				createdEsc, _, err := h.repo.CreateEscalation(autoEsc, false, nil, true)
				if err == nil && createdEsc != nil {
					res.EscalationsCreated++
					res.NewEscalations = append(res.NewEscalations, *createdEsc)
					woIDCopy := wo.ID
					h.notifyUsers(append([]int64{nivel2User.ID}, h.findDirectionUserIDs()...), models.InternalNotification{
						Category:    "sla",
						Severity:    "critical",
						Title:       fmt.Sprintf("Auto-escalamiento %s sin avance — %s", wo.Priority, wo.Code),
						Message:     autoEsc.Reason,
						EntityType:  "work_order_escalation",
						EntityID:    strconv.FormatInt(createdEsc.ID, 10),
						WorkOrderID: &woIDCopy,
						LinkPath:    fmt.Sprintf("/field/tickets/%d", wo.ID),
					})
					if r != nil {
						h.auth.recordAudit(r, actor, "work_order_escalation", strconv.FormatInt(createdEsc.ID, 10), "auto_escalate", map[string]interface{}{
							"work_order_id":  wo.ID,
							"work_order_code": wo.Code,
							"priority":       wo.Priority,
							"target_user_id": nivel2User.ID,
							"dedup_key":      escDedup,
						})
					}
				}
			}
		}
	}

	return res, nil
}

// EscalationsRouter despacha:
//   - GET  /api/v1/escalations
//   - GET/PATCH /api/v1/escalations/policies
//   - POST /api/v1/escalations/evaluate
//   - GET  /api/v1/escalations/alerts
func (h *TicketsHandler) EscalationsRouter(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	for _, prefix := range []string{"/api/v1/escalations", "/api/escalations"} {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			path = strings.TrimPrefix(path, prefix)
			break
		}
	}
	path = strings.Trim(path, "/")

	switch path {
	case "":
		if r.Method != http.MethodGet {
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite GET en /escalations"})
			return
		}
		h.auth.RequireAuth(h.listGlobalEscalations)(w, r)
		return

	case "policies":
		switch r.Method {
		case http.MethodGet:
			h.auth.RequireAuth(h.getEscalationPolicies)(w, r)
		case http.MethodPatch, http.MethodPut:
			h.auth.RequirePermission(models.PermUsersManage, h.updateEscalationPolicy)(w, r)
		default:
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Método no permitido en /escalations/policies"})
		}
		return

	case "evaluate":
		if r.Method != http.MethodPost {
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite POST en /escalations/evaluate"})
			return
		}
		h.auth.RequirePermission(models.PermWorkOrdersReadAll, h.evaluateEscalationsHandler)(w, r)
		return

	case "alerts":
		if r.Method != http.MethodGet {
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite GET en /escalations/alerts"})
			return
		}
		h.auth.RequirePermission(models.PermWorkOrdersReadAll, h.listEscalationAlertsHandler)(w, r)
		return
	}

	sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Ruta de escalamientos no encontrada"})
}

func (h *TicketsHandler) listGlobalEscalations(w http.ResponseWriter, r *http.Request) {
	ac := GetAuthContext(r)
	q := r.URL.Query()
	var targetUID *int64
	if ac.User.Role == models.RoleExterno || q.Get("mine") == "true" || q.Get("mine") == "1" {
		uid := ac.User.ID
		targetUID = &uid
	}
	level := q.Get("level")
	list, err := h.repo.ListEscalations(nil, targetUID, level)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	statusFilter := strings.ToLower(strings.TrimSpace(q.Get("status")))
	if statusFilter != "" {
		filtered := make([]models.WorkOrderEscalation, 0, len(list))
		for _, e := range list {
			if strings.EqualFold(e.Status, statusFilter) {
				filtered = append(filtered, e)
			}
		}
		list = filtered
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"total": len(list),
		"data":  list,
	})
}

func (h *TicketsHandler) getEscalationPolicies(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.ListEscalationPolicies()
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"data": list,
	})
}

func (h *TicketsHandler) updateEscalationPolicy(w http.ResponseWriter, r *http.Request) {
	ac := GetAuthContext(r)
	var req struct {
		Priority              string `json:"priority"`
		ResponseMinutes       int    `json:"response_minutes"`
		EscalationMinutes     int    `json:"escalation_minutes"`
		AutoEscalateGEPhilips *bool  `json:"auto_escalate_ge_philips"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON de política de escalamiento inválido"})
		return
	}
	pr := strings.ToUpper(strings.TrimSpace(req.Priority))
	if !models.IsValidPriority(pr) {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Prioridad inválida: use P1, P2, P3 o P4"})
		return
	}
	if req.ResponseMinutes <= 0 || req.EscalationMinutes <= 0 {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Los tiempos de respuesta y escalamiento deben ser mayores a 0 minutos"})
		return
	}
	if req.EscalationMinutes < req.ResponseMinutes {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "El umbral de escalamiento debe ser mayor o igual al tiempo de respuesta"})
		return
	}
	autoGE := true
	if req.AutoEscalateGEPhilips != nil {
		autoGE = *req.AutoEscalateGEPhilips
	}
	saved, err := h.repo.UpsertEscalationPolicy(models.EscalationPolicy{
		Priority:              pr,
		ResponseMinutes:       req.ResponseMinutes,
		EscalationMinutes:     req.EscalationMinutes,
		AutoEscalateGEPhilips: autoGE,
	})
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	h.auth.recordAudit(r, ac.User, "escalation_policy", pr, "update", map[string]interface{}{
		"response_minutes":         saved.ResponseMinutes,
		"escalation_minutes":       saved.EscalationMinutes,
		"auto_escalate_ge_philips": saved.AutoEscalateGEPhilips,
	})
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Política de temporizador actualizada",
		"data":    saved,
	})
}

func (h *TicketsHandler) evaluateEscalationsHandler(w http.ResponseWriter, r *http.Request) {
	ac := GetAuthContext(r)
	now := time.Now().UTC()
	res, err := h.EvaluateTimersAt(now, ac.User, r)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Evaluación de temporizadores P1–P4 completada",
		"data":    res,
	})
}

func (h *TicketsHandler) listEscalationAlertsHandler(w http.ResponseWriter, r *http.Request) {
	var woID *int64
	if raw := strings.TrimSpace(r.URL.Query().Get("work_order_id")); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed > 0 {
			woID = &parsed
		}
	}
	list, err := h.repo.ListEscalationAlerts(woID, 50)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"total": len(list),
		"data":  list,
	})
}

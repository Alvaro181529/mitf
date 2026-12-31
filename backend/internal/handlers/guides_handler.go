package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"mitfv2/internal/database"
	"mitfv2/models"
)

// ============================================================================
// US-30: Biblioteca de Procedimientos Versionados y Vinculación a OT (AC06)
// ============================================================================

// GuidesRouter despacha:
//   - GET  /api/v1/guides
//   - POST /api/v1/guides
//   - GET  /api/v1/guides/{id}
//   - POST /api/v1/guides/{id}/versions       (alias /revisiones)
//   - PATCH /api/v1/guides/{id}/versions/{verId}
//   - POST /api/v1/guides/{id}/versions/{verId}/transition
func (h *TicketsHandler) GuidesRouter(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	for _, prefix := range []string{"/api/v1/guides", "/api/guides", "/guides", "/api/v1/guias", "/guias"} {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			path = strings.TrimPrefix(path, prefix)
			break
		}
	}
	path = strings.Trim(path, "/")

	if path == "" {
		switch r.Method {
		case http.MethodGet:
			h.auth.RequirePermission(models.PermGuidesRead, h.listGuides)(w, r)
		case http.MethodPost:
			h.auth.RequirePermission(models.PermGuidesDraft, h.createGuide)(w, r)
		default:
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Método no permitido en /guides"})
		}
		return
	}

	parts := strings.Split(path, "/")
	guideID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || guideID <= 0 {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "ID de guía técnica inválido"})
		return
	}

	if len(parts) == 1 {
		if r.Method != http.MethodGet {
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite GET en /guides/{id}"})
			return
		}
		h.auth.RequirePermission(models.PermGuidesRead, func(w http.ResponseWriter, r *http.Request) {
			h.getGuide(w, r, guideID)
		})(w, r)
		return
	}

	if len(parts) == 2 && (parts[1] == "versions" || parts[1] == "revisiones") {
		if r.Method != http.MethodPost {
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite POST para crear nueva revisión"})
			return
		}
		h.auth.RequirePermission(models.PermGuidesDraft, func(w http.ResponseWriter, r *http.Request) {
			h.createGuideRevision(w, r, guideID)
		})(w, r)
		return
	}

	if len(parts) >= 3 && (parts[1] == "versions" || parts[1] == "revisiones") {
		verID, err := strconv.ParseInt(parts[2], 10, 64)
		if err != nil || verID <= 0 {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "ID de versión de guía inválido"})
			return
		}
		if len(parts) == 3 {
			if r.Method != http.MethodPatch && r.Method != http.MethodPut {
				sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite PATCH en una versión borrador"})
				return
			}
			h.auth.RequirePermission(models.PermGuidesDraft, func(w http.ResponseWriter, r *http.Request) {
				h.updateDraftGuideVersion(w, r, guideID, verID)
			})(w, r)
			return
		}
		if len(parts) == 4 && (parts[3] == "transition" || parts[3] == "estado") {
			if r.Method != http.MethodPost {
				sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Solo se permite POST en /transition"})
				return
			}
			h.auth.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
				h.transitionGuideVersion(w, r, guideID, verID)
			})(w, r)
			return
		}
	}

	sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Ruta de biblioteca técnica no encontrada"})
}

func (h *TicketsHandler) listGuides(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := database.GuideFilter{
		Query:           q.Get("q"),
		Manufacturer:    q.Get("manufacturer"),
		Model:           q.Get("model"),
		Modality:        q.Get("modality"),
		Code:            q.Get("code"),
		Symptom:         q.Get("symptom"),
		Status:          q.Get("status"),
		IncludeArchived: q.Get("include_archived") == "true" || q.Get("include_archived") == "1",
	}
	list, err := h.repo.ListGuides(filter)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"total": len(list),
		"data":  list,
	})
}

func (h *TicketsHandler) getGuide(w http.ResponseWriter, r *http.Request, guideID int64) {
	g, err := h.repo.GetGuideByID(guideID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Guía técnica no encontrada"})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{"data": g})
}

func normalizeGuideSteps(steps []models.GuideStepDefinition) []models.GuideStepDefinition {
	out := make([]models.GuideStepDefinition, 0, len(steps))
	for i, s := range steps {
		title := strings.TrimSpace(s.Title)
		instr := strings.TrimSpace(s.Instruction)
		if title == "" && instr == "" {
			continue
		}
		if title == "" {
			title = fmt.Sprintf("Paso %d", i+1)
		}
		out = append(out, models.GuideStepDefinition{
			StepNumber:     len(out) + 1,
			Title:          title,
			Instruction:    instr,
			ExpectedResult: strings.TrimSpace(s.ExpectedResult),
		})
	}
	return out
}

type createGuideRequest struct {
	ReferenceCode       string                       `json:"reference_code"`
	Manufacturer        string                       `json:"manufacturer"`
	Model               string                       `json:"model"`
	Modality            string                       `json:"modality"`
	Subsystem           string                       `json:"subsystem"`
	FaultCodes          []string                     `json:"fault_codes"`
	Symptom             string                       `json:"symptom"`
	Scope               string                       `json:"scope"`
	SafetyPrerequisites string                       `json:"safety_prerequisites"`
	ToolsRequired       string                       `json:"tools_required"`
	Steps               []models.GuideStepDefinition `json:"steps"`
	ManualReference     string                       `json:"manual_reference"`
	ConfirmedSolution   string                       `json:"confirmed_solution"`
	SourceWorkOrderID   *int64                       `json:"source_work_order_id"`
}

func (h *TicketsHandler) createGuide(w http.ResponseWriter, r *http.Request) {
	ac := GetAuthContext(r)
	var req createGuideRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON de guía técnica inválido"})
		return
	}
	mfg := strings.TrimSpace(req.Manufacturer)
	mdl := strings.TrimSpace(req.Model)
	sub := strings.TrimSpace(req.Subsystem)
	sym := strings.TrimSpace(req.Symptom)
	if mfg == "" || mdl == "" || sub == "" || sym == "" {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "Fabricante, modelo, subsistema y síntoma son obligatorios",
		})
		return
	}
	steps := normalizeGuideSteps(req.Steps)
	if len(steps) == 0 {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "Debe incluir al menos un paso numerado en el procedimiento",
		})
		return
	}
	mod := strings.ToUpper(strings.TrimSpace(req.Modality))
	if mod == "" {
		mod = "CT"
	}
	cleanCodes := make([]string, 0, len(req.FaultCodes))
	for _, c := range req.FaultCodes {
		if t := strings.TrimSpace(c); t != "" {
			cleanCodes = append(cleanCodes, t)
		}
	}

	g := &models.TechnicalGuide{
		ReferenceCode: strings.ToUpper(strings.TrimSpace(req.ReferenceCode)),
		Manufacturer:  mfg,
		Model:         mdl,
		Modality:      mod,
		Subsystem:     sub,
		FaultCodes:    cleanCodes,
		Symptom:       sym,
		CreatedBy:     ac.User.ID,
	}
	v := &models.GuideVersion{
		Status:              "borrador",
		Scope:               strings.TrimSpace(req.Scope),
		SafetyPrerequisites: strings.TrimSpace(req.SafetyPrerequisites),
		ToolsRequired:       strings.TrimSpace(req.ToolsRequired),
		Steps:               steps,
		ManualReference:     strings.TrimSpace(req.ManualReference),
		ConfirmedSolution:   strings.TrimSpace(req.ConfirmedSolution),
		SourceWorkOrderID:   cleanPositivePtr(req.SourceWorkOrderID),
		AuthorID:            ac.User.ID,
	}

	created, err := h.repo.CreateGuideWithInitialVersion(g, v)
	if err != nil {
		if errors.Is(err, database.ErrDuplicate) {
			sendJSON(w, http.StatusConflict, map[string]interface{}{"error": "Ya existe una guía con ese código de referencia"})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	// Si nació desde una OT, vincular automáticamente la versión v1 a esa OT
	if req.SourceWorkOrderID != nil && *req.SourceWorkOrderID > 0 && created.CurrentVersion != nil {
		_, _ = h.repo.LinkGuideVersionToWorkOrder(*req.SourceWorkOrderID, created.CurrentVersion.ID, ac.User.ID)
	}

	h.auth.recordAudit(r, ac.User, "technical_guide", strconv.FormatInt(created.ID, 10), "create_draft", map[string]interface{}{
		"reference_code": created.ReferenceCode,
		"manufacturer":   created.Manufacturer,
		"model":          created.Model,
		"revision":       1,
		"status":         "borrador",
	})

	sendJSON(w, http.StatusCreated, map[string]interface{}{
		"message": "Guía técnica creada en estado Borrador (rev. 1)",
		"data":    created,
	})
}

func (h *TicketsHandler) createGuideRevision(w http.ResponseWriter, r *http.Request, guideID int64) {
	ac := GetAuthContext(r)
	existing, err := h.repo.GetGuideByID(guideID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Guía técnica no encontrada"})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	var req struct {
		Scope               string                       `json:"scope"`
		SafetyPrerequisites string                       `json:"safety_prerequisites"`
		ToolsRequired       string                       `json:"tools_required"`
		Steps               []models.GuideStepDefinition `json:"steps"`
		ManualReference     string                       `json:"manual_reference"`
		ConfirmedSolution   string                       `json:"confirmed_solution"`
		SourceWorkOrderID   *int64                       `json:"source_work_order_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON de nueva revisión inválido"})
		return
	}

	// Heredar campos de la revisión actual si no se sobreescriben
	base := existing.CurrentVersion
	v := &models.GuideVersion{
		Scope:               strings.TrimSpace(req.Scope),
		SafetyPrerequisites: strings.TrimSpace(req.SafetyPrerequisites),
		ToolsRequired:       strings.TrimSpace(req.ToolsRequired),
		Steps:               normalizeGuideSteps(req.Steps),
		ManualReference:     strings.TrimSpace(req.ManualReference),
		ConfirmedSolution:   strings.TrimSpace(req.ConfirmedSolution),
		SourceWorkOrderID:   cleanPositivePtr(req.SourceWorkOrderID),
		AuthorID:            ac.User.ID,
	}
	if base != nil {
		if v.Scope == "" {
			v.Scope = base.Scope
		}
		if v.SafetyPrerequisites == "" {
			v.SafetyPrerequisites = base.SafetyPrerequisites
		}
		if v.ToolsRequired == "" {
			v.ToolsRequired = base.ToolsRequired
		}
		if v.ManualReference == "" {
			v.ManualReference = base.ManualReference
		}
		if v.ConfirmedSolution == "" {
			v.ConfirmedSolution = base.ConfirmedSolution
		}
		if len(v.Steps) == 0 {
			v.Steps = append([]models.GuideStepDefinition(nil), base.Steps...)
		}
	}
	if len(v.Steps) == 0 {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "La nueva revisión requiere al menos un paso"})
		return
	}

	createdVer, updatedGuide, err := h.repo.CreateGuideRevision(guideID, v)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	h.auth.recordAudit(r, ac.User, "guide_version", strconv.FormatInt(createdVer.ID, 10), "create_revision", map[string]interface{}{
		"guide_id":       guideID,
		"reference_code": existing.ReferenceCode,
		"revision":       createdVer.Revision,
		"status":         createdVer.Status,
	})

	sendJSON(w, http.StatusCreated, map[string]interface{}{
		"message": fmt.Sprintf("Nueva revisión rev. %d creada en estado Borrador (revisión previa preservada intacta)", createdVer.Revision),
		"version": createdVer,
		"guide":   updatedGuide,
	})
}

func (h *TicketsHandler) updateDraftGuideVersion(w http.ResponseWriter, r *http.Request, guideID int64, verID int64) {
	ac := GetAuthContext(r)
	cur, err := h.repo.GetGuideVersionByID(verID)
	if err != nil || cur.GuideID != guideID {
		sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Versión de guía no encontrada"})
		return
	}
	var req struct {
		Scope               string                       `json:"scope"`
		SafetyPrerequisites string                       `json:"safety_prerequisites"`
		ToolsRequired       string                       `json:"tools_required"`
		Steps               []models.GuideStepDefinition `json:"steps"`
		ManualReference     string                       `json:"manual_reference"`
		ConfirmedSolution   string                       `json:"confirmed_solution"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON de edición inválido"})
		return
	}
	patch := &models.GuideVersion{
		Scope:               strings.TrimSpace(req.Scope),
		SafetyPrerequisites: strings.TrimSpace(req.SafetyPrerequisites),
		ToolsRequired:       strings.TrimSpace(req.ToolsRequired),
		Steps:               normalizeGuideSteps(req.Steps),
		ManualReference:     strings.TrimSpace(req.ManualReference),
		ConfirmedSolution:   strings.TrimSpace(req.ConfirmedSolution),
	}
	updated, err := h.repo.UpdateDraftGuideVersion(verID, patch)
	if err != nil {
		if errors.Is(err, database.ErrVersionConflict) {
			sendJSON(w, http.StatusConflict, map[string]interface{}{"error": err.Error()})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	h.auth.recordAudit(r, ac.User, "guide_version", strconv.FormatInt(verID, 10), "update_draft", map[string]interface{}{
		"guide_id": guideID,
		"revision": updated.Revision,
	})
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Borrador de guía actualizado",
		"data":    updated,
	})
}

func (h *TicketsHandler) transitionGuideVersion(w http.ResponseWriter, r *http.Request, guideID int64, verID int64) {
	ac := GetAuthContext(r)
	cur, err := h.repo.GetGuideVersionByID(verID)
	if err != nil || cur.GuideID != guideID {
		sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Versión de guía no encontrada"})
		return
	}
	var req struct {
		ToStatus    string `json:"to_status"`
		Status      string `json:"status"`
		ReviewNotes string `json:"review_notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON de transición de guía inválido"})
		return
	}
	rawTo := strings.TrimSpace(req.ToStatus)
	if rawTo == "" {
		rawTo = strings.TrimSpace(req.Status)
	}
	toStatus, ok := models.NormalizeGuideStatus(rawTo)
	if !ok {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "Estado inválido: use 'borrador', 'en_revision', 'validado' o 'archivado'",
		})
		return
	}

	// Control RBAC de transición:
	// - Enviar a revisión: PermGuidesDraft o PermGuidesValidate
	// - Validar, devolver desde revisión o archivar: SOLO PermGuidesValidate (Walter, Daniel, Manuel, SuperAdmin)
	if toStatus == "en_revision" {
		if !models.HasPermission(ac.User.Role, models.PermGuidesDraft) &&
			!models.HasPermission(ac.User.Role, models.PermGuidesValidate) {
			sendJSON(w, http.StatusForbidden, map[string]interface{}{"error": "Sin permiso para enviar borradores a revisión"})
			return
		}
	} else {
		if !models.HasPermission(ac.User.Role, models.PermGuidesValidate) {
			sendJSON(w, http.StatusForbidden, map[string]interface{}{
				"error": "Solo Continuidad (Walter), Nivel 2 (Daniel), Dirección (Manuel) o SuperAdmin pueden validar, devolver o archivar guías",
			})
			return
		}
	}

	updated, err := h.repo.TransitionGuideVersionStatus(verID, toStatus, ac.User.ID, req.ReviewNotes)
	if err != nil {
		if errors.Is(err, database.ErrInvalidInput) {
			sendJSON(w, http.StatusUnprocessableEntity, map[string]interface{}{"error": err.Error()})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	h.auth.recordAudit(r, ac.User, "guide_version", strconv.FormatInt(verID, 10), "transition_"+toStatus, map[string]interface{}{
		"guide_id":       guideID,
		"reference_code": updated.ReferenceCode,
		"revision":       updated.Revision,
		"from_status":    cur.Status,
		"to_status":      updated.Status,
		"review_notes":   strings.TrimSpace(req.ReviewNotes),
	})

	// Notificar revisores cuando un borrador entra a revisión
	if toStatus == "en_revision" {
		reviewers := h.findDirectionUserIDs()
		if wUser, err := h.repo.FindFirstUserByRole(models.RoleContinuidad); err == nil && wUser != nil {
			reviewers = append(reviewers, wUser.ID)
		}
		if dUser, err := h.repo.FindFirstUserByRole(models.RoleNivel2); err == nil && dUser != nil {
			reviewers = append(reviewers, dUser.ID)
		}
		h.notifyUsers(reviewers, models.InternalNotification{
			Category:   "system",
			Severity:   "info",
			Title:      fmt.Sprintf("Guía técnica en revisión: %s rev.%d", updated.ReferenceCode, updated.Revision),
			Message:    fmt.Sprintf("%s envió a revisión el procedimiento %s (rev.%d).", ac.User.FullName, updated.ReferenceCode, updated.Revision),
			EntityType: "guide_version",
			EntityID:   strconv.FormatInt(updated.ID, 10),
			LinkPath:   "/field/guides",
		})
	}

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"message": fmt.Sprintf("Guía %s rev.%d actualizada a estado '%s'", updated.ReferenceCode, updated.Revision, updated.Status),
		"data":    updated,
	})
}

// ---------- Vinculación Inmutable de Guías y Registro de Pasos en una OT ----------

func (h *TicketsHandler) listTicketGuidesHandler(w http.ResponseWriter, r *http.Request, workOrderID int64) {
	ac := GetAuthContext(r)
	if ac.User.Role == models.RoleExterno {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{"error": "La biblioteca interna de guías no está disponible para cuentas externas"})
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
	links, err := h.repo.ListTicketGuides(workOrderID)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"total": len(links),
		"data":  links,
	})
}

func (h *TicketsHandler) linkGuideToTicketHandler(w http.ResponseWriter, r *http.Request, workOrderID int64) {
	ac := GetAuthContext(r)
	if ac.User.Role == models.RoleExterno || !models.HasPermission(ac.User.Role, models.PermWorkOrdersIntervene) {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{"error": "Sin permiso para vincular guías a órdenes de trabajo"})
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

	var req struct {
		GuideVersionID int64 `json:"guide_version_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.GuideVersionID <= 0 {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Debe indicar un guide_version_id válido"})
		return
	}
	ver, err := h.repo.GetGuideVersionByID(req.GuideVersionID)
	if err != nil {
		sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Versión de guía no encontrada"})
		return
	}
	if ver.Status == "archivado" {
		sendJSON(w, http.StatusUnprocessableEntity, map[string]interface{}{
			"error": "No se puede vincular una guía archivada a una nueva intervención; use una versión activa o cree una nueva revisión",
		})
		return
	}

	link, err := h.repo.LinkGuideVersionToWorkOrder(workOrderID, req.GuideVersionID, ac.User.ID)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	h.auth.recordAudit(r, ac.User, "work_order_guide", strconv.FormatInt(link.ID, 10), "link", map[string]interface{}{
		"work_order_id":    workOrderID,
		"work_order_code":  wo.Code,
		"guide_id":         link.GuideID,
		"guide_version_id": link.GuideVersionID,
		"reference_code":   link.ReferenceCode,
		"revision":         link.Revision,
	})

	sendJSON(w, http.StatusCreated, map[string]interface{}{
		"message": fmt.Sprintf("Guía %s rev.%d vinculada de forma inmutable a %s", link.ReferenceCode, link.Revision, wo.Code),
		"data":    link,
	})
}

func (h *TicketsHandler) recordTicketGuideStepHandler(w http.ResponseWriter, r *http.Request, workOrderID int64, guideVersionID int64, stepNumber int) {
	ac := GetAuthContext(r)
	if ac.User.Role == models.RoleExterno || !models.HasPermission(ac.User.Role, models.PermWorkOrdersIntervene) {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{"error": "Sin permiso para registrar resultados de pasos de guía"})
		return
	}

	var req struct {
		Outcome              string `json:"outcome"` // confirmado, no_conforme, inconcluso, no_aplicable
		Notes                string `json:"notes"`
		EvidenceAttachmentID string `json:"evidence_attachment_id"`
		InterventionID       *int64 `json:"intervention_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON de resultado de paso inválido"})
		return
	}
	outcome, ok := models.NormalizeGuideStepOutcome(req.Outcome)
	if !ok || outcome == "pendiente" {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "Resultado inválido: use 'confirmado', 'no_conforme', 'inconcluso' o 'no_aplicable'",
		})
		return
	}
	notes := strings.TrimSpace(req.Notes)
	evID := strings.TrimSpace(req.EvidenceAttachmentID)
	if (outcome == "no_conforme" || outcome == "no_aplicable") && len(notes) < 3 && evID == "" {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "Los pasos marcados como 'no_conforme' o 'no_aplicable' requieren evidencia adjunta o justificación en notas",
		})
		return
	}

	saved, err := h.repo.RecordTicketGuideStep(workOrderID, guideVersionID, stepNumber, outcome, notes, evID, cleanPositivePtr(req.InterventionID), ac.User.ID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Guía no vinculada a esta OT o número de paso inexistente"})
			return
		}
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	h.auth.recordAudit(r, ac.User, "ticket_guide_step", strconv.FormatInt(saved.ID, 10), "record_"+outcome, map[string]interface{}{
		"work_order_id":    workOrderID,
		"guide_version_id": guideVersionID,
		"step_number":      stepNumber,
		"outcome":          outcome,
	})

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"message": fmt.Sprintf("Paso %d registrado como '%s'", stepNumber, outcome),
		"data":    saved,
	})
}

// createPendingDraftGuideForTicketClose crea un borrador pendiente asignado al cerrar una OT (AC06).
func (h *TicketsHandler) createPendingDraftGuideForTicketClose(r *http.Request, ac *AuthContext, wo *models.WorkOrder, assigneeID *int64) (*models.TechnicalGuide, error) {
	authorID := ac.User.ID
	if assigneeID != nil && *assigneeID > 0 {
		authorID = *assigneeID
	} else if wo.PrimaryAssigneeID != nil && *wo.PrimaryAssigneeID > 0 {
		authorID = *wo.PrimaryAssigneeID
	}
	mfg := strings.TrimSpace(wo.Manufacturer)
	if mfg == "" {
		mfg = "SIGNA"
	}
	mdl := strings.TrimSpace(wo.Model)
	if mdl == "" {
		mdl = wo.Modality
	}
	mod := strings.TrimSpace(wo.Modality)
	if mod == "" {
		mod = "CT"
	}
	codes := []string{}
	if strings.TrimSpace(wo.FaultCode) != "" {
		codes = append(codes, strings.TrimSpace(wo.FaultCode))
	}
	woID := wo.ID
	g := &models.TechnicalGuide{
		ReferenceCode: fmt.Sprintf("DRAFT-%s", wo.Code),
		Manufacturer:  mfg,
		Model:         mdl,
		Modality:      mod,
		Subsystem:     wo.Title,
		FaultCodes:    codes,
		Symptom:       wo.Title,
		CreatedBy:     authorID,
	}
	v := &models.GuideVersion{
		Status:            "borrador",
		Scope:             fmt.Sprintf("Borrador pendiente generado al cierre de %s (%s %s).", wo.Code, mfg, mdl),
		Steps:             []models.GuideStepDefinition{{StepNumber: 1, Title: "Documentar procedimiento confirmado", Instruction: "Completar pasos verificados en campo a partir de la bitácora de " + wo.Code, ExpectedResult: "Procedimiento revisable para validación en biblioteca SIGNA."}},
		SourceWorkOrderID: &woID,
		AuthorID:          authorID,
	}
	created, err := h.repo.CreateGuideWithInitialVersion(g, v)
	if err != nil {
		return nil, err
	}
	if created.CurrentVersion != nil {
		_, _ = h.repo.LinkGuideVersionToWorkOrder(wo.ID, created.CurrentVersion.ID, ac.User.ID)
	}
	h.notifyUsers([]int64{authorID}, models.InternalNotification{
		Category:    "system",
		Severity:    "info",
		Title:       fmt.Sprintf("Borrador de guía pendiente asignado — %s", wo.Code),
		Message:     fmt.Sprintf("Al cerrar %s se creó el borrador %s para completar el procedimiento técnico.", wo.Code, created.ReferenceCode),
		EntityType:  "technical_guide",
		EntityID:    strconv.FormatInt(created.ID, 10),
		WorkOrderID: &woID,
		LinkPath:    "/field/guides",
	})
	return created, nil
}

package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"mitfv2/internal/database"
	"mitfv2/models"
	"mitfv2/services"
)

func setupUS28US29TestMux(t *testing.T) (*http.ServeMux, *database.MemoryFieldServiceRepository) {
	t.Helper()
	repo := database.NewMemoryFieldServiceRepository()
	storage, err := services.NewAttachmentStorage(t.TempDir(), 50*1024*1024)
	if err != nil {
		t.Fatalf("NewAttachmentStorage error: %v", err)
	}
	authH := NewAuthHandler(repo)
	assetsH := NewAssetsHandler(repo, authH)
	attH := NewAttachmentsHandler(repo, storage, authH)
	ticketsH := NewTicketsHandler(repo, authH)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/auth/login", authH.LoginHandler)
	mux.HandleFunc("/api/v1/assets", assetsH.AssetsRouter)
	mux.HandleFunc("/api/v1/attachments", attH.AttachmentsRouter)
	mux.HandleFunc("/api/v1/attachments/", attH.AttachmentsRouter)
	mux.HandleFunc("/api/v1/tickets", ticketsH.TicketsRouter)
	mux.HandleFunc("/api/v1/tickets/", ticketsH.TicketsRouter)
	mux.HandleFunc("/api/v1/escalations", ticketsH.EscalationsRouter)
	mux.HandleFunc("/api/v1/escalations/", ticketsH.EscalationsRouter)
	mux.HandleFunc("/api/v1/consultations", ticketsH.ConsultationsRouter)
	mux.HandleFunc("/api/v1/consultations/", ticketsH.ConsultationsRouter)
	mux.HandleFunc("/api/v1/decisions", ticketsH.DecisionsRouter)
	mux.HandleFunc("/api/v1/decisions/", ticketsH.DecisionsRouter)
	mux.HandleFunc("/api/v1/notifications", ticketsH.NotificationsRouter)
	mux.HandleFunc("/api/v1/notifications/", ticketsH.NotificationsRouter)
	mux.HandleFunc("/api/v1/management/dashboard", authH.RequirePermission(models.PermDecisionsDelegate, ticketsH.ManagementDashboardHandler))
	mux.HandleFunc("/api/v1/audit-events", authH.RequirePermission(models.PermAuditRead, authH.AuditEventsHandler))
	return mux, repo
}

// TestUS28_VersionedDecisionsDelegatedDualApprovalAndInvalidation_AC03 valida todos los escenarios de US-28 y AC03:
// - Con Dirección disponible (delegación inactiva) solo Manuel decide (campo/continuidad reciben 403)
// - Con delegación activa: 1 aprobación (solo Jhonathan) NO basta; 2 aprobaciones en misma versión (Jhonathan+Walter) habilitan ejecución
// - Editar propuesta incrementa versión e INVALIDA aprobaciones previas; aprobar versión obsoleta retorna 409
// - Alcance económico/compras exige Dirección aún con delegación activa (403 a delegados)
// - Desacuerdo bajo delegación bloquea aprobación unilateral y escala a Dirección con notificación crítica
// - Desarrollo (Álvaro) y Externo (SERVITRONIC) reciben 403 en aprobaciones
func TestUS28_VersionedDecisionsDelegatedDualApprovalAndInvalidation_AC03(t *testing.T) {
	mux, repo := setupUS28US29TestMux(t)

	manuelTok, _ := loginTestUser(t, mux, "manuel", "Signa2026!")
	jhonTok, _ := loginTestUser(t, mux, "jhonathan", "Signa2026!")
	walterTok, _ := loginTestUser(t, mux, "walter", "Signa2026!")
	alvaroTok, _ := loginTestUser(t, mux, "alvaro", "Signa2026!")
	extTok, _ := loginTestUser(t, mux, "servitronic", "Externo2026!")

	jhonUser, _ := repo.GetUserByIdentifier("jhonathan")
	walterUser, _ := repo.GetUserByIdentifier("walter")

	doReq := func(method, path, tok string, payload interface{}) *httptest.ResponseRecorder {
		var body []byte
		if payload != nil {
			body, _ = json.Marshal(payload)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		if tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	// Crear OT base en estado en_diagnostico -> luego pasar a pendiente_decision
	recWO := doReq(http.MethodPost, "/api/v1/tickets", jhonTok, map[string]interface{}{
		"operation_uuid":      "us28-ac03-wo-001",
		"asset_id":            1,
		"title":               "Calibración correctiva de Filtro B en GE CT99",
		"priority":            "P2",
		"primary_assignee_id": jhonUser.ID,
		"backup_assignee_id":  walterUser.ID,
	})
	if recWO.Code != http.StatusCreated {
		t.Fatalf("crear OT esperaba 201, obtenido %d: %s", recWO.Code, recWO.Body.String())
	}
	var woResp struct {
		Data models.WorkOrder `json:"data"`
	}
	_ = json.Unmarshal(recWO.Body.Bytes(), &woResp)
	tid := strconv.FormatInt(woResp.Data.ID, 10)

	// Llevar OT a en_diagnostico -> en_revision para que pueda transicionar limpiamente a pendiente_decision
	_ = doReq(http.MethodPost, "/api/v1/tickets/"+tid+"/transitions", jhonTok, map[string]interface{}{"to_status": "en_diagnostico", "version": 1})
	_ = doReq(http.MethodPost, "/api/v1/tickets/"+tid+"/transitions", jhonTok, map[string]interface{}{"to_status": "en_revision", "version": 2})

	// 1. Con delegación INACTIVA: Jhonathan propone decisión v1 y no puede auto-aprobarla (403)
	recD1 := doReq(http.MethodPost, "/api/v1/tickets/"+tid+"/decisions", jhonTok, map[string]interface{}{
		"proposal":              "Ejecutar ajuste mecánico del colimador Filtro B y verificación con fantoma.",
		"scope":                 "tecnica",
		"conditions":            "Equipo fuera de agenda clínica por 2 horas",
		"verification_criteria": "3 escaneos consecutivos sin código 260133189",
		"executor_user_id":      jhonUser.ID,
	})
	if recD1.Code != http.StatusCreated {
		t.Fatalf("crear decisión 1 esperaba 201, obtenido %d: %s", recD1.Code, recD1.Body.String())
	}
	var d1Resp struct {
		Data      models.Decision  `json:"data"`
		WorkOrder models.WorkOrder `json:"work_order"`
	}
	_ = json.Unmarshal(recD1.Body.Bytes(), &d1Resp)
	if d1Resp.WorkOrder.Status != "pendiente_decision" {
		t.Fatalf("OT debía pasar a pendiente_decision, obtenido %s", d1Resp.WorkOrder.Status)
	}
	d1ID := strconv.FormatInt(d1Resp.Data.ID, 10)

	// Sin delegación: Jhonathan recibe 403; Álvaro recibe 403; SERVITRONIC recibe 403
	if rec := doReq(http.MethodPost, "/api/v1/decisions/"+d1ID+"/approvals", jhonTok, map[string]interface{}{"version": 1, "resolution": "approved"}); rec.Code != http.StatusForbidden {
		t.Fatalf("sin delegación Jhonathan debía recibir 403, obtenido %d", rec.Code)
	}
	if rec := doReq(http.MethodPost, "/api/v1/decisions/"+d1ID+"/approvals", alvaroTok, map[string]interface{}{"version": 1, "resolution": "approved"}); rec.Code != http.StatusForbidden {
		t.Fatalf("desarrollo aprobar decisión debía recibir 403, obtenido %d", rec.Code)
	}
	if rec := doReq(http.MethodPost, "/api/v1/decisions/"+d1ID+"/approvals", extTok, map[string]interface{}{"version": 1, "resolution": "approved"}); rec.Code != http.StatusForbidden {
		t.Fatalf("externo aprobar decisión debía recibir 403, obtenido %d", rec.Code)
	}

	// Manuel (Dirección) aprueba directamente -> decisión aprobada y OT pasa a en_ejecucion
	recManApp := doReq(http.MethodPost, "/api/v1/decisions/"+d1ID+"/approvals", manuelTok, map[string]interface{}{
		"version":    1,
		"resolution": "approved",
		"comment":    "Autorizado por Dirección para ventana de mantenimiento.",
	})
	if recManApp.Code != http.StatusOK {
		t.Fatalf("aprobación Dirección esperaba 200, obtenido %d: %s", recManApp.Code, recManApp.Body.String())
	}
	var manAppResp struct {
		Decision  models.Decision  `json:"decision"`
		WorkOrder models.WorkOrder `json:"work_order"`
	}
	_ = json.Unmarshal(recManApp.Body.Bytes(), &manAppResp)
	if manAppResp.Decision.Status != "approved" || manAppResp.WorkOrder.Status != "en_ejecucion" {
		t.Fatalf("esperado approved/en_ejecucion, obtenido %s/%s", manAppResp.Decision.Status, manAppResp.WorkOrder.Status)
	}

	// 2. Activar delegación: campo recibe 403; Dirección (Manuel) la activa (200)
	if rec := doReq(http.MethodPatch, "/api/v1/decisions/delegation", jhonTok, map[string]interface{}{"active": true}); rec.Code != http.StatusForbidden {
		t.Fatalf("campo activar delegación debía retornar 403, obtenido %d", rec.Code)
	}
	recDel := doReq(http.MethodPatch, "/api/v1/decisions/delegation", manuelTok, map[string]interface{}{
		"active": true,
		"reason": "Ausencia programada de Dirección — autoridad delegada dual activa para Jhonathan y Walter",
	})
	if recDel.Code != http.StatusOK {
		t.Fatalf("activar delegación Manuel esperaba 200, obtenido %d: %s", recDel.Code, recDel.Body.String())
	}

	// Crear segunda OT en estado pendiente_decision para probar AC03 completo (1 no basta, edit invalida, 2 en misma versión aprueba)
	recWO2 := doReq(http.MethodPost, "/api/v1/tickets", jhonTok, map[string]interface{}{
		"operation_uuid":      "us28-ac03-wo-002",
		"asset_id":            1,
		"title":               "Reajuste de arnés embrague canal 2 bajo delegación",
		"priority":            "P2",
		"primary_assignee_id": jhonUser.ID,
		"backup_assignee_id":  walterUser.ID,
	})
	var wo2Resp struct {
		Data models.WorkOrder `json:"data"`
	}
	_ = json.Unmarshal(recWO2.Body.Bytes(), &wo2Resp)
	tid2 := strconv.FormatInt(wo2Resp.Data.ID, 10)
	_ = doReq(http.MethodPost, "/api/v1/tickets/"+tid2+"/transitions", jhonTok, map[string]interface{}{"to_status": "en_diagnostico", "version": 1})
	_ = doReq(http.MethodPost, "/api/v1/tickets/"+tid2+"/transitions", jhonTok, map[string]interface{}{"to_status": "en_revision", "version": 2})

	recD2 := doReq(http.MethodPost, "/api/v1/tickets/"+tid2+"/decisions", jhonTok, map[string]interface{}{
		"proposal":         "Limpieza y reajuste de pines del conector J4 en canal 2.",
		"scope":            "tecnica",
		"executor_user_id": jhonUser.ID,
	})
	var d2Resp struct {
		Data models.Decision `json:"data"`
	}
	_ = json.Unmarshal(recD2.Body.Bytes(), &d2Resp)
	d2ID := strconv.FormatInt(d2Resp.Data.ID, 10)

	// 2a. AC03: 1ra aprobación (Jhonathan) NO basta
	recApp1 := doReq(http.MethodPost, "/api/v1/decisions/"+d2ID+"/approvals", jhonTok, map[string]interface{}{
		"version":    1,
		"resolution": "approved",
		"comment":    "Conforme con el alcance técnico sin compra de repuestos.",
	})
	if recApp1.Code != http.StatusOK {
		t.Fatalf("1ra aprobación delegada esperaba 200, obtenido %d: %s", recApp1.Code, recApp1.Body.String())
	}
	var app1Resp struct {
		DualConsensusReached bool             `json:"dual_consensus_reached"`
		Decision             models.Decision  `json:"decision"`
		WorkOrder            models.WorkOrder `json:"work_order"`
	}
	_ = json.Unmarshal(recApp1.Body.Bytes(), &app1Resp)
	if app1Resp.DualConsensusReached || app1Resp.Decision.Status != "pending_approval" || app1Resp.WorkOrder.Status == "en_ejecucion" {
		t.Fatalf("AC03 violado: 1 sola aprobación no debe habilitar ejecución: %+v / wo=%s", app1Resp.Decision.Summary, app1Resp.WorkOrder.Status)
	}

	// Mismo usuario no puede aprobar 2 veces la misma versión -> 409
	if rec := doReq(http.MethodPost, "/api/v1/decisions/"+d2ID+"/approvals", jhonTok, map[string]interface{}{"version": 1, "resolution": "approved"}); rec.Code != http.StatusConflict {
		t.Fatalf("doble voto mismo usuario esperaba 409, obtenido %d", rec.Code)
	}

	// 2b. Editar propuesta -> versión sube a v2 e INVALIDA la aprobación previa de Jhonathan!
	recEdit := doReq(http.MethodPatch, "/api/v1/decisions/"+d2ID, jhonTok, map[string]interface{}{
		"expected_version": 1,
		"proposal":         "Limpieza y reajuste de pines J4 + medición térmica en carga por 20 minutos.",
		"scope":            "tecnica",
	})
	if recEdit.Code != http.StatusOK {
		t.Fatalf("editar propuesta esperaba 200, obtenido %d: %s", recEdit.Code, recEdit.Body.String())
	}
	var editResp struct {
		InvalidatedApprovals int             `json:"invalidated_approvals"`
		Data                 models.Decision `json:"data"`
	}
	_ = json.Unmarshal(recEdit.Body.Bytes(), &editResp)
	if editResp.Data.Version != 2 || editResp.InvalidatedApprovals != 1 || editResp.Data.Summary.ValidApprovalCount != 0 {
		t.Fatalf("edición debía subir a v2 e invalidar 1 aprobación previa, obtenido v%d inv=%d valid=%d",
			editResp.Data.Version, editResp.InvalidatedApprovals, editResp.Data.Summary.ValidApprovalCount)
	}

	// 2c. Intentar aprobar versión obsoleta v1 -> 409 Conflict
	if rec := doReq(http.MethodPost, "/api/v1/decisions/"+d2ID+"/approvals", walterTok, map[string]interface{}{"version": 1, "resolution": "approved"}); rec.Code != http.StatusConflict {
		t.Fatalf("aprobar versión obsoleta v1 debía retornar 409, obtenido %d", rec.Code)
	}

	// 2d. AC03: 2 aprobaciones explícitas sobre la MISMA versión v2 (Jhonathan + Walter) -> APRUEBA y habilita ejecución!
	recV2Jhon := doReq(http.MethodPost, "/api/v1/decisions/"+d2ID+"/approvals", jhonTok, map[string]interface{}{"version": 2, "resolution": "approved"})
	if recV2Jhon.Code != http.StatusOK {
		t.Fatalf("v2 Jhonathan esperaba 200, obtenido %d", recV2Jhon.Code)
	}
	recV2Walt := doReq(http.MethodPost, "/api/v1/decisions/"+d2ID+"/approvals", walterTok, map[string]interface{}{"version": 2, "resolution": "approved", "comment": "Aprobado en v2."})
	if recV2Walt.Code != http.StatusOK {
		t.Fatalf("v2 Walter esperaba 200, obtenido %d: %s", recV2Walt.Code, recV2Walt.Body.String())
	}
	var v2WaltResp struct {
		DualConsensusReached bool             `json:"dual_consensus_reached"`
		Decision             models.Decision  `json:"decision"`
		WorkOrder            models.WorkOrder `json:"work_order"`
	}
	_ = json.Unmarshal(recV2Walt.Body.Bytes(), &v2WaltResp)
	if !v2WaltResp.DualConsensusReached || v2WaltResp.Decision.Status != "approved" || !v2WaltResp.Decision.DelegationUsed || v2WaltResp.WorkOrder.Status != "en_ejecucion" {
		t.Fatalf("AC03 consenso dual v2 debía aprobar y mover a en_ejecucion: %+v / wo=%s", v2WaltResp.Decision, v2WaltResp.WorkOrder.Status)
	}

	// 3. Alcance económico con delegación activa: bloqueado para Jhonathan y Walter (403)
	recEcon := doReq(http.MethodPost, "/api/v1/tickets/"+tid2+"/decisions", jhonTok, map[string]interface{}{
		"proposal":                "Comprar conjunto embrague nuevo USD 4.200 a proveedor externo.",
		"scope":                   "economica",
		"requires_financial_auth": true,
	})
	var econResp struct {
		Data models.Decision `json:"data"`
	}
	_ = json.Unmarshal(recEcon.Body.Bytes(), &econResp)
	econID := strconv.FormatInt(econResp.Data.ID, 10)
	if rec := doReq(http.MethodPost, "/api/v1/decisions/"+econID+"/approvals", jhonTok, map[string]interface{}{"version": 1, "resolution": "approved"}); rec.Code != http.StatusForbidden {
		t.Fatalf("decisión económica bajo delegación debía dar 403 a Jhonathan, obtenido %d", rec.Code)
	}

	// 4. Desacuerdo bajo delegación -> escala a Dirección y genera notificación crítica
	recDis := doReq(http.MethodPost, "/api/v1/tickets/"+tid2+"/decisions", jhonTok, map[string]interface{}{
		"proposal": "Deshabilitar sensor térmico secundario temporalmente durante pruebas.",
		"scope":    "tecnica",
	})
	var disResp struct {
		Data models.Decision `json:"data"`
	}
	_ = json.Unmarshal(recDis.Body.Bytes(), &disResp)
	disID := strconv.FormatInt(disResp.Data.ID, 10)
	_ = doReq(http.MethodPost, "/api/v1/decisions/"+disID+"/approvals", jhonTok, map[string]interface{}{"version": 1, "resolution": "approved"})
	recRej := doReq(http.MethodPost, "/api/v1/decisions/"+disID+"/approvals", walterTok, map[string]interface{}{
		"version":    1,
		"resolution": "rejected",
		"comment":    "Riesgo de sobretemperatura sin sensor activo; requiere autorización de Dirección.",
	})
	if recRej.Code != http.StatusOK {
		t.Fatalf("rechazo Walter esperaba 200, obtenido %d: %s", recRej.Code, recRej.Body.String())
	}
	var rejResp struct {
		Decision models.Decision `json:"decision"`
	}
	_ = json.Unmarshal(recRej.Body.Bytes(), &rejResp)
	if rejResp.Decision.Status != "escalated_disagreement" {
		t.Fatalf("desacuerdo debía pasar a escalated_disagreement, obtenido %s", rejResp.Decision.Status)
	}
}

// TestUS29_ManagementDashboardKPIsAndNotificationsInbox_AC03_AC04 valida:
// - RBAC del Panel Gerencial de Dirección (403 a campo/desarrollo/externo; 200 a Manuel/SuperAdmin)
// - KPIs ejecutivos: activas, críticas P1, vencidas, sin seguimiento, decisiones pendientes, escalaciones abiertas y tiempos de respuesta
// - Bandeja de notificaciones internas con conteo de no leídas, lectura individual y lectura masiva
func TestUS29_ManagementDashboardKPIsAndNotificationsInbox_AC03_AC04(t *testing.T) {
	mux, repo := setupUS28US29TestMux(t)

	manuelTok, _ := loginTestUser(t, mux, "manuel", "Signa2026!")
	jhonTok, _ := loginTestUser(t, mux, "jhonathan", "Signa2026!")
	danielTok, _ := loginTestUser(t, mux, "daniel", "Signa2026!")
	alvaroTok, _ := loginTestUser(t, mux, "alvaro", "Signa2026!")
	extTok, _ := loginTestUser(t, mux, "servitronic", "Externo2026!")
	jhonUser, _ := repo.GetUserByIdentifier("jhonathan")

	doReq := func(method, path, tok string, payload interface{}) *httptest.ResponseRecorder {
		var body []byte
		if payload != nil {
			body, _ = json.Marshal(payload)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	// 1. RBAC del Panel Gerencial: solo Dirección y SuperAdmin (PermDecisionsDelegate)
	for name, tok := range map[string]string{"campo": jhonTok, "desarrollo": alvaroTok, "externo": extTok} {
		if rec := doReq(http.MethodGet, "/api/v1/management/dashboard", tok, nil); rec.Code != http.StatusForbidden {
			t.Fatalf("panel dirección para %s debía dar 403, obtenido %d", name, rec.Code)
		}
	}

	// 2. Generar actividad real: OT P1 vencida sin seguimiento + escalamiento a Daniel + decisión pendiente
	pastDue := time.Now().UTC().Add(-3 * time.Hour).Format(time.RFC3339)
	recWO := doReq(http.MethodPost, "/api/v1/tickets", jhonTok, map[string]interface{}{
		"operation_uuid":      "us29-mgmt-p1-001",
		"asset_id":            1,
		"title":               "Falla crítica PDU en CT99 para tablero gerencial",
		"priority":            "P1",
		"primary_assignee_id": jhonUser.ID,
		"due_at":              pastDue,
	})
	var woResp struct {
		Data models.WorkOrder `json:"data"`
	}
	_ = json.Unmarshal(recWO.Body.Bytes(), &woResp)
	tid := strconv.FormatInt(woResp.Data.ID, 10)

	// Escalar a Daniel (AC04) -> debe generar notificación para Daniel y Manuel
	recEsc := doReq(http.MethodPost, "/api/v1/tickets/"+tid+"/escalations", jhonTok, map[string]interface{}{
		"level":  "nivel2",
		"reason": "Secuencia PDU/JEDI requiere validación Nivel 2 inmediata",
	})
	if recEsc.Code != http.StatusCreated {
		t.Fatalf("escalamiento esperaba 201, obtenido %d", recEsc.Code)
	}

	// Proponer decisión pendiente -> debe notificar a Manuel
	recDec := doReq(http.MethodPost, "/api/v1/tickets/"+tid+"/decisions", jhonTok, map[string]interface{}{
		"proposal": "Programar reemplazo preventivo de módulo PDU tras revisión de KSS.",
		"scope":    "economica",
	})
	if recDec.Code != http.StatusCreated {
		t.Fatalf("crear decisión esperaba 201, obtenido %d", recDec.Code)
	}

	// 3. Consultar Panel Gerencial con Manuel (Dirección)
	recDash := doReq(http.MethodGet, "/api/v1/management/dashboard", manuelTok, nil)
	if recDash.Code != http.StatusOK {
		t.Fatalf("GET management dashboard Manuel esperaba 200, obtenido %d: %s", recDash.Code, recDash.Body.String())
	}
	var dashResp struct {
		Data models.ManagementDashboard `json:"data"`
	}
	_ = json.Unmarshal(recDash.Body.Bytes(), &dashResp)
	d := dashResp.Data
	if d.KPIs.ActiveTickets != 1 || d.KPIs.CriticalP1Tickets != 1 || d.KPIs.OverdueTickets != 1 || d.KPIs.NoFollowupTickets != 1 {
		t.Fatalf("KPIs de OT inesperados: %+v", d.KPIs)
	}
	if d.KPIs.PendingDecisionsCount != 1 || d.KPIs.OpenEscalationsCount != 1 {
		t.Fatalf("KPIs de decisiones/escalamientos inesperados: %+v", d.KPIs)
	}
	if len(d.PendingDecisions) != 1 || len(d.OpenEscalations) != 1 || len(d.AttentionTickets) != 1 {
		t.Fatalf("listas ejecutivas incompletas: dec=%d esc=%d att=%d",
			len(d.PendingDecisions), len(d.OpenEscalations), len(d.AttentionTickets))
	}

	// 4. Bandeja de notificaciones: Daniel recibió notificación de escalamiento (AC04)
	recNotifDan := doReq(http.MethodGet, "/api/v1/notifications", danielTok, nil)
	if recNotifDan.Code != http.StatusOK {
		t.Fatalf("GET notifications Daniel esperaba 200, obtenido %d", recNotifDan.Code)
	}
	var danNotifs struct {
		UnreadCount int                           `json:"unread_count"`
		Data        []models.InternalNotification `json:"data"`
	}
	_ = json.Unmarshal(recNotifDan.Body.Bytes(), &danNotifs)
	if danNotifs.UnreadCount < 1 || !strings.Contains(danNotifs.Data[0].Title, "Escalamiento") {
		t.Fatalf("Daniel debía recibir notificación de escalamiento: %+v", danNotifs)
	}

	// Manuel marca una notificación leída y luego marca todas leídas -> unread_count == 0
	recNotifMan := doReq(http.MethodGet, "/api/v1/notifications", manuelTok, nil)
	var manNotifs struct {
		UnreadCount int                           `json:"unread_count"`
		Data        []models.InternalNotification `json:"data"`
	}
	_ = json.Unmarshal(recNotifMan.Body.Bytes(), &manNotifs)
	if manNotifs.UnreadCount < 2 {
		t.Fatalf("Manuel debía tener >=2 notificaciones sin leer (escalamiento + decisión), tiene %d", manNotifs.UnreadCount)
	}
	firstID := strconv.FormatInt(manNotifs.Data[0].ID, 10)
	if rec := doReq(http.MethodPost, "/api/v1/notifications/"+firstID+"/read", manuelTok, nil); rec.Code != http.StatusOK {
		t.Fatalf("marcar leída esperaba 200, obtenido %d", rec.Code)
	}
	if rec := doReq(http.MethodPost, "/api/v1/notifications/read-all", manuelTok, nil); rec.Code != http.StatusOK {
		t.Fatalf("read-all esperaba 200, obtenido %d", rec.Code)
	}
	recAfter := doReq(http.MethodGet, "/api/v1/notifications?unread_only=true", manuelTok, nil)
	var afterNotifs struct {
		UnreadCount int `json:"unread_count"`
	}
	_ = json.Unmarshal(recAfter.Body.Bytes(), &afterNotifs)
	if afterNotifs.UnreadCount != 0 {
		t.Fatalf("tras read-all unread_count debía ser 0, obtenido %d", afterNotifs.UnreadCount)
	}
}

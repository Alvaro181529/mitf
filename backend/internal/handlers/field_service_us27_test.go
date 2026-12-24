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

func setupUS27TestMux(t *testing.T) (*http.ServeMux, *database.MemoryFieldServiceRepository) {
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
	mux.HandleFunc("/api/v1/consultations", ticketsH.ConsultationsRouter)
	mux.HandleFunc("/api/v1/consultations/", ticketsH.ConsultationsRouter)
	mux.HandleFunc("/api/v1/audit-events", authH.RequirePermission(models.PermAuditRead, authH.AuditEventsHandler))
	return mux, repo
}

// TestUS27_TechnicalTableConsultationsOpinionsReadVsApproval_AC03 valida US-27 y AC03:
// - Apertura de consulta con pregunta, propuesta, alternativas, fundamento, riesgos y plazo
// - Confirmación de lectura estrictamente separada de opinión/aprobación (silencio != aprobación)
// - Registro inmutable de las 4 posturas individuales (conforme, discrepancia fundamentada, alternativa, pendiente)
// - Validación de fundamento obligatorio en discrepancias/alternativas
// - Bloqueo RBAC a externo (403) y a desarrollo en resolución técnica (403)
// - Resolución visible de discrepancias y transición a pendiente_decision
func TestUS27_TechnicalTableConsultationsOpinionsReadVsApproval_AC03(t *testing.T) {
	mux, repo := setupUS27TestMux(t)

	jhonTok, _ := loginTestUser(t, mux, "jhonathan", "Signa2026!")
	walterTok, _ := loginTestUser(t, mux, "walter", "Signa2026!")
	danielTok, _ := loginTestUser(t, mux, "daniel", "Signa2026!")
	manuelTok, _ := loginTestUser(t, mux, "manuel", "Signa2026!")
	alvaroTok, _ := loginTestUser(t, mux, "alvaro", "Signa2026!")
	extTok, _ := loginTestUser(t, mux, "servitronic", "Externo2026!")

	jhonUser, _ := repo.GetUserByIdentifier("jhonathan")
	walterUser, _ := repo.GetUserByIdentifier("walter")

	// 1. Crear OT para la consulta
	createWO, _ := json.Marshal(map[string]interface{}{
		"operation_uuid":      "us27-mesa-tecnica-001",
		"asset_id":            1,
		"title":               "Decisión de reemplazo de conjunto embrague canal 2 CT99",
		"priority":            "P2",
		"primary_assignee_id": jhonUser.ID,
		"backup_assignee_id":  walterUser.ID,
	})
	reqWO := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", bytes.NewReader(createWO))
	reqWO.Header.Set("Authorization", "Bearer "+jhonTok)
	reqWO.Header.Set("Content-Type", "application/json")
	recWO := httptest.NewRecorder()
	mux.ServeHTTP(recWO, reqWO)
	if recWO.Code != http.StatusCreated {
		t.Fatalf("creación OT esperaba 201, obtenido %d: %s", recWO.Code, recWO.Body.String())
	}
	var woResp struct {
		Data models.WorkOrder `json:"data"`
	}
	_ = json.Unmarshal(recWO.Body.Bytes(), &woResp)
	tid := strconv.FormatInt(woResp.Data.ID, 10)

	// 2. Cuenta externa (SERVITRONIC) no puede abrir ni listar consultas técnicas (403)
	reqExtCreate := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tid+"/consultations", strings.NewReader(`{"question":"Consulta no autorizada"}`))
	reqExtCreate.Header.Set("Authorization", "Bearer "+extTok)
	reqExtCreate.Header.Set("Content-Type", "application/json")
	recExtCreate := httptest.NewRecorder()
	mux.ServeHTTP(recExtCreate, reqExtCreate)
	if recExtCreate.Code != http.StatusForbidden {
		t.Fatalf("SERVITRONIC abrir consulta esperaba 403, obtenido %d", recExtCreate.Code)
	}

	// 3. Jhonathan abre consulta técnica con alternativas, riesgos y plazo
	dueAt := time.Now().UTC().Add(12 * time.Hour).Format(time.RFC3339)
	consultPayload, _ := json.Marshal(map[string]interface{}{
		"question": "¿Reemplazamos el embrague electromagnético completo o primero intervenimos el arnés del canal 2?",
		"proposal": "Inspeccionar arnés y conectores del canal 2 y medir resistencia de bobina antes de ordenar repuesto.",
		"alternatives": []string{
			"Alternativa A: Inspección de cableado y medición de bobina en sitio",
			"Alternativa B: Solicitar reemplazo completo del conjunto embrague a proveedor",
		},
		"rationale": "Los 6.711 eventos 260134640/260134642 en canal 2 son indicio recurrente pero aún sin medición física confirmada.",
		"risks":     "Intervención innecesaria si la falla es por falso contacto; parada extendida si falla la bobina en operación clínica.",
		"due_at":    dueAt,
	})
	reqC := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tid+"/consultations", bytes.NewReader(consultPayload))
	reqC.Header.Set("Authorization", "Bearer "+jhonTok)
	reqC.Header.Set("Content-Type", "application/json")
	recC := httptest.NewRecorder()
	mux.ServeHTTP(recC, reqC)
	if recC.Code != http.StatusCreated {
		t.Fatalf("crear consulta esperaba 201, obtenido %d: %s", recC.Code, recC.Body.String())
	}
	var cResp struct {
		Data      models.Consultation `json:"data"`
		WorkOrder models.WorkOrder    `json:"work_order"`
	}
	_ = json.Unmarshal(recC.Body.Bytes(), &cResp)
	if cResp.WorkOrder.Status != "en_revision" {
		t.Fatalf("OT debía pasar a 'en_revision', obtenido %s", cResp.WorkOrder.Status)
	}
	if len(cResp.Data.Participants) != 2 || cResp.Data.Summary.PendingCount != 2 {
		t.Fatalf("esperados 2 participantes pendientes (Jhonathan y Walter), obtenido: %+v", cResp.Data.Summary)
	}
	if !cResp.Data.Summary.SilenceIsNotApproval || !cResp.Data.Summary.ReadIsNotApproval {
		t.Fatalf("banderas silence_is_not_approval / read_is_not_approval deben ser true")
	}
	cid := strconv.FormatInt(cResp.Data.ID, 10)

	// 4. Walter confirma lectura (acknowledge): DEBE quedar leído pero aún PENDIENTE (lectura != aprobación)
	reqAck := httptest.NewRequest(http.MethodPost, "/api/v1/consultations/"+cid+"/acknowledge", strings.NewReader(`{}`))
	reqAck.Header.Set("Authorization", "Bearer "+walterTok)
	recAck := httptest.NewRecorder()
	mux.ServeHTTP(recAck, reqAck)
	if recAck.Code != http.StatusOK {
		t.Fatalf("acknowledge Walter esperaba 200, obtenido %d: %s", recAck.Code, recAck.Body.String())
	}
	var ackResp struct {
		ReadIsNotApproval bool                `json:"read_is_not_approval"`
		Data              models.Consultation `json:"data"`
	}
	_ = json.Unmarshal(recAck.Body.Bytes(), &ackResp)
	if !ackResp.ReadIsNotApproval {
		t.Fatalf("acknowledge debía confirmar read_is_not_approval=true")
	}
	if ackResp.Data.Summary.AcknowledgedCount != 1 || ackResp.Data.Summary.ConformeCount != 0 || ackResp.Data.Summary.PendingCount != 2 {
		t.Fatalf("confirmar lectura NO debía contar como opinión ni aprobación: %+v", ackResp.Data.Summary)
	}

	// 5. Discrepancia sin argumento -> 400; Alternativa vacía -> 400
	postOpinion := func(tok string, payload map[string]interface{}) *httptest.ResponseRecorder {
		b, _ := json.Marshal(payload)
		r := httptest.NewRequest(http.MethodPost, "/api/v1/consultations/"+cid+"/opinions", bytes.NewReader(b))
		r.Header.Set("Authorization", "Bearer "+tok)
		r.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, r)
		return rec
	}

	if rec := postOpinion(walterTok, map[string]interface{}{"stance": "discrepancia", "rationale": "no"}); rec.Code != http.StatusBadRequest {
		t.Fatalf("discrepancia sin fundamento debía retornar 400, obtenido %d", rec.Code)
	}
	if rec := postOpinion(danielTok, map[string]interface{}{"stance": "alternativa", "rationale": ""}); rec.Code != http.StatusBadRequest {
		t.Fatalf("alternativa sin descripción debía retornar 400, obtenido %d", rec.Code)
	}

	// 6. Registrar las posturas individuales conservando historial (conforme, discrepancia, alternativa, pendiente)
	if rec := postOpinion(jhonTok, map[string]interface{}{
		"stance":    "conforme",
		"rationale": "Podemos medir impedancia del embrague en 30 minutos antes de cotizar repuesto.",
	}); rec.Code != http.StatusCreated {
		t.Fatalf("opinión conforme Jhonathan esperaba 201, obtenido %d: %s", rec.Code, rec.Body.String())
	}

	if rec := postOpinion(walterTok, map[string]interface{}{
		"stance":    "discrepancia",
		"rationale": "La tasa del 60% de avisos sugiere desgaste mecánico real; conviene cotizar repuesto en paralelo.",
	}); rec.Code != http.StatusCreated {
		t.Fatalf("opinión discrepancia Walter esperaba 201, obtenido %d: %s", rec.Code, rec.Body.String())
	}

	if rec := postOpinion(danielTok, map[string]interface{}{
		"stance":               "alternativa",
		"rationale":            "En GE CT99 el canal 2 suele fallar por holgura de conector J4 además de bobina.",
		"alternative_proposal": "Medir bobina en frío/caliente y revisar pines J4 con captura de log en prueba de carga.",
	}); rec.Code != http.StatusCreated {
		t.Fatalf("opinión alternativa Daniel esperaba 201, obtenido %d: %s", rec.Code, rec.Body.String())
	}

	if rec := postOpinion(alvaroTok, map[string]interface{}{
		"stance":    "pendiente",
		"rationale": "Sin comentario técnico de hardware; solo observador TI.",
	}); rec.Code != http.StatusCreated {
		t.Fatalf("opinión pendiente Álvaro esperaba 201, obtenido %d: %s", rec.Code, rec.Body.String())
	}

	// Verificar resumen en GET /tickets/{id}
	reqDet := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/"+tid, nil)
	reqDet.Header.Set("Authorization", "Bearer "+manuelTok)
	recDet := httptest.NewRecorder()
	mux.ServeHTTP(recDet, reqDet)
	var det struct {
		Consultations []models.Consultation `json:"consultations"`
	}
	_ = json.Unmarshal(recDet.Body.Bytes(), &det)
	if len(det.Consultations) != 1 {
		t.Fatalf("esperada 1 consulta en detalle OT, obtenidas %d", len(det.Consultations))
	}
	c := det.Consultations[0]
	if len(c.Opinions) != 4 {
		t.Fatalf("esperadas 4 opiniones históricas conservadas, obtenidas %d", len(c.Opinions))
	}
	if !c.Summary.HasDiscrepancy || c.Summary.ConformeCount != 1 || c.Summary.DiscrepanciaCount != 1 || c.Summary.AlternativaCount != 1 || c.Summary.PendingCount != 1 {
		t.Fatalf("resumen de posturas inesperado: %+v", c.Summary)
	}

	// 7. Desarrollo (Álvaro) NO puede resolver discrepancias técnicas (403); Dirección (Manuel) SÍ (200)
	resBody := `{"resolution_notes":"Se acuerda ejecutar medición en frío/caliente + revisión J4 (propuesta Daniel) y cotizar repuesto en paralelo.","move_to_pending_decision":true}`
	reqResAlv := httptest.NewRequest(http.MethodPost, "/api/v1/consultations/"+cid+"/resolve", strings.NewReader(resBody))
	reqResAlv.Header.Set("Authorization", "Bearer "+alvaroTok)
	reqResAlv.Header.Set("Content-Type", "application/json")
	recResAlv := httptest.NewRecorder()
	mux.ServeHTTP(recResAlv, reqResAlv)
	if recResAlv.Code != http.StatusForbidden {
		t.Fatalf("desarrollo resolver consulta esperaba 403, obtenido %d", recResAlv.Code)
	}

	reqResMan := httptest.NewRequest(http.MethodPost, "/api/v1/consultations/"+cid+"/resolve", strings.NewReader(resBody))
	reqResMan.Header.Set("Authorization", "Bearer "+manuelTok)
	reqResMan.Header.Set("Content-Type", "application/json")
	recResMan := httptest.NewRecorder()
	mux.ServeHTTP(recResMan, reqResMan)
	if recResMan.Code != http.StatusOK {
		t.Fatalf("dirección resolver consulta esperaba 200, obtenido %d: %s", recResMan.Code, recResMan.Body.String())
	}
	var resResp struct {
		Data      models.Consultation `json:"data"`
		WorkOrder models.WorkOrder    `json:"work_order"`
	}
	_ = json.Unmarshal(recResMan.Body.Bytes(), &resResp)
	if resResp.Data.Status != "resolved" || resResp.WorkOrder.Status != "pendiente_decision" {
		t.Fatalf("resolución esperaba consultation=resolved y wo=pendiente_decision, obtenido %s / %s", resResp.Data.Status, resResp.WorkOrder.Status)
	}

	// 8. Intentar opinar sobre consulta ya resuelta -> 409 Conflict
	if rec := postOpinion(jhonTok, map[string]interface{}{"stance": "conforme"}); rec.Code != http.StatusConflict {
		t.Fatalf("opinar sobre consulta resuelta debía retornar 409, obtenido %d", rec.Code)
	}
}

// TestUS27_ExpiredConsultationSilenceIsNotApproval verifica que al vencer el plazo,
// el silencio de los participantes nunca se convierte en aprobación ni conformidad.
func TestUS27_ExpiredConsultationSilenceIsNotApproval(t *testing.T) {
	mux, repo := setupUS27TestMux(t)
	jhonTok, _ := loginTestUser(t, mux, "jhonathan", "Signa2026!")
	jhonUser, _ := repo.GetUserByIdentifier("jhonathan")
	walterUser, _ := repo.GetUserByIdentifier("walter")

	createWO, _ := json.Marshal(map[string]interface{}{
		"operation_uuid":      "us27-expired-silence-001",
		"asset_id":            1,
		"title":               "Consulta vencida sin respuesta",
		"priority":            "P3",
		"primary_assignee_id": jhonUser.ID,
		"backup_assignee_id":  walterUser.ID,
	})
	reqWO := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", bytes.NewReader(createWO))
	reqWO.Header.Set("Authorization", "Bearer "+jhonTok)
	reqWO.Header.Set("Content-Type", "application/json")
	recWO := httptest.NewRecorder()
	mux.ServeHTTP(recWO, reqWO)
	var woResp struct {
		Data models.WorkOrder `json:"data"`
	}
	_ = json.Unmarshal(recWO.Body.Bytes(), &woResp)
	tid := strconv.FormatInt(woResp.Data.ID, 10)

	pastDue := time.Now().UTC().Add(-2 * time.Hour).Format(time.RFC3339)
	body, _ := json.Marshal(map[string]interface{}{
		"question": "¿Autorizamos ajuste temporal de mesa en horario nocturno?",
		"due_at":   pastDue,
	})
	reqC := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tid+"/consultations", bytes.NewReader(body))
	reqC.Header.Set("Authorization", "Bearer "+jhonTok)
	reqC.Header.Set("Content-Type", "application/json")
	recC := httptest.NewRecorder()
	mux.ServeHTTP(recC, reqC)
	if recC.Code != http.StatusCreated {
		t.Fatalf("crear consulta vencida esperaba 201, obtenido %d: %s", recC.Code, recC.Body.String())
	}
	var cResp struct {
		Data models.Consultation `json:"data"`
	}
	_ = json.Unmarshal(recC.Body.Bytes(), &cResp)
	if !cResp.Data.Summary.IsExpired {
		t.Fatalf("consulta con due_at en el pasado debía marcar is_expired=true")
	}
	if cResp.Data.Summary.ConformeCount != 0 || cResp.Data.Summary.PendingCount != 2 || !cResp.Data.Summary.SilenceIsNotApproval {
		t.Fatalf("vencimiento/silencio nunca puede aprobar: %+v", cResp.Data.Summary)
	}
}

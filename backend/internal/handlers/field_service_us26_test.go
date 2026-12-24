package handlers

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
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

func setupUS26TestMux(t *testing.T) (*http.ServeMux, *database.MemoryFieldServiceRepository, *TicketsHandler) {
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
	mux.HandleFunc("/api/v1/audit-events", authH.RequirePermission(models.PermAuditRead, authH.AuditEventsHandler))
	return mux, repo, ticketsH
}

func uploadTestAttachment(t *testing.T, mux *http.ServeMux, token string, woID int64, filename string, content []byte) models.Attachment {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("work_order_id", strconv.FormatInt(woID, 10))
	fw, err := mw.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("CreateFormFile error: %v", err)
	}
	_, _ = fw.Write(content)
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/attachments", &buf)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload %s esperaba 201, obtenido %d: %s", filename, rec.Code, rec.Body.String())
	}
	var resp struct {
		Data models.Attachment `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode attachment: %v", err)
	}
	return resp.Data
}

// TestUS26_PoliciesAndManualEscalationToDaniel_AC04 valida:
// - Políticas configurables P1–P4 (15m/2h, 30m/4h, 2h/24h, 24h/48h) y RBAC de edición
// - Escalamiento manual de caso GE a Daniel (Nivel 2)
// - Confirmación de recepción y respuesta de Daniel vinculada automáticamente en la OT (AC04)
func TestUS26_PoliciesAndManualEscalationToDaniel_AC04(t *testing.T) {
	mux, repo, _ := setupUS26TestMux(t)

	jhonTok, _ := loginTestUser(t, mux, "jhonathan", "Signa2026!")
	manuelTok, _ := loginTestUser(t, mux, "manuel", "Signa2026!")
	danielTok, _ := loginTestUser(t, mux, "daniel", "Signa2026!")
	jhonUser, _ := repo.GetUserByIdentifier("jhonathan")
	walterUser, _ := repo.GetUserByIdentifier("walter")

	// 1. Verificar políticas por defecto P1–P4
	reqPol := httptest.NewRequest(http.MethodGet, "/api/v1/escalations/policies", nil)
	reqPol.Header.Set("Authorization", "Bearer "+jhonTok)
	recPol := httptest.NewRecorder()
	mux.ServeHTTP(recPol, reqPol)
	if recPol.Code != http.StatusOK {
		t.Fatalf("GET policies esperaba 200, obtenido %d: %s", recPol.Code, recPol.Body.String())
	}
	var polResp struct {
		Data []models.EscalationPolicy `json:"data"`
	}
	_ = json.Unmarshal(recPol.Body.Bytes(), &polResp)
	if len(polResp.Data) != 4 {
		t.Fatalf("esperadas 4 políticas P1-P4, obtenidas %d", len(polResp.Data))
	}
	if polResp.Data[0].Priority != "P1" || polResp.Data[0].ResponseMinutes != 15 || polResp.Data[0].EscalationMinutes != 120 {
		t.Fatalf("política P1 inesperada: %+v", polResp.Data[0])
	}

	// 2. Campo (Jhonathan) NO puede editar políticas (403); Dirección (Manuel) SÍ puede (200)
	patchBody := `{"priority":"P1","response_minutes":10,"escalation_minutes":90,"auto_escalate_ge_philips":true}`
	reqPatchJhon := httptest.NewRequest(http.MethodPatch, "/api/v1/escalations/policies", strings.NewReader(patchBody))
	reqPatchJhon.Header.Set("Authorization", "Bearer "+jhonTok)
	reqPatchJhon.Header.Set("Content-Type", "application/json")
	recPatchJhon := httptest.NewRecorder()
	mux.ServeHTTP(recPatchJhon, reqPatchJhon)
	if recPatchJhon.Code != http.StatusForbidden {
		t.Fatalf("PATCH policy por campo esperaba 403, obtenido %d", recPatchJhon.Code)
	}

	reqPatchMan := httptest.NewRequest(http.MethodPatch, "/api/v1/escalations/policies", strings.NewReader(patchBody))
	reqPatchMan.Header.Set("Authorization", "Bearer "+manuelTok)
	reqPatchMan.Header.Set("Content-Type", "application/json")
	recPatchMan := httptest.NewRecorder()
	mux.ServeHTTP(recPatchMan, reqPatchMan)
	if recPatchMan.Code != http.StatusOK {
		t.Fatalf("PATCH policy por dirección esperaba 200, obtenido %d: %s", recPatchMan.Code, recPatchMan.Body.String())
	}

	// 3. Crear OT GE CT99 y escalar manualmente a Daniel (nivel2)
	createPayload, _ := json.Marshal(map[string]interface{}{
		"operation_uuid":      "us26-ac04-manual-001",
		"asset_id":            1, // GE Revolution CT99
		"title":               "Falla intermitente Filtro B en GE CT99",
		"priority":            "P2",
		"primary_assignee_id": jhonUser.ID,
		"backup_assignee_id":  walterUser.ID,
	})
	reqWO := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", bytes.NewReader(createPayload))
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

	escPayload := `{
		"level": "nivel2",
		"reason": "Error recurrente 260133189 en colimador Filtro B tras recalibración",
		"previous_tests_summary": "Se revisó encoder 7727 vs motor 7741",
		"question": "¿Recomiendas reemplazar servo o verificar tarjeta TGP primero?"
	}`
	reqEsc := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tid+"/escalations", strings.NewReader(escPayload))
	reqEsc.Header.Set("Authorization", "Bearer "+jhonTok)
	reqEsc.Header.Set("Content-Type", "application/json")
	recEsc := httptest.NewRecorder()
	mux.ServeHTTP(recEsc, reqEsc)
	if recEsc.Code != http.StatusCreated {
		t.Fatalf("escalamiento manual esperaba 201, obtenido %d: %s", recEsc.Code, recEsc.Body.String())
	}
	var escResp struct {
		Data      models.WorkOrderEscalation `json:"data"`
		WorkOrder models.WorkOrder           `json:"work_order"`
	}
	_ = json.Unmarshal(recEsc.Body.Bytes(), &escResp)
	if escResp.WorkOrder.Status != "escalada" {
		t.Fatalf("OT debería pasar a 'escalada', obtenido %s", escResp.WorkOrder.Status)
	}
	if escResp.Data.TargetUserRole != string(models.RoleNivel2) {
		t.Fatalf("destinatario esperado nivel2 (Daniel), obtenido %s", escResp.Data.TargetUserRole)
	}
	escID := strconv.FormatInt(escResp.Data.ID, 10)

	// 4. Daniel ve el escalamiento en su bandeja, confirma recepción y responde en la OT (AC04)
	reqListDan := httptest.NewRequest(http.MethodGet, "/api/v1/escalations?mine=true", nil)
	reqListDan.Header.Set("Authorization", "Bearer "+danielTok)
	recListDan := httptest.NewRecorder()
	mux.ServeHTTP(recListDan, reqListDan)
	if recListDan.Code != http.StatusOK {
		t.Fatalf("GET escalations Daniel esperaba 200, obtenido %d", recListDan.Code)
	}
	var listDan struct {
		Total int                          `json:"total"`
		Data  []models.WorkOrderEscalation `json:"data"`
	}
	_ = json.Unmarshal(recListDan.Body.Bytes(), &listDan)
	if listDan.Total < 1 {
		t.Fatalf("Daniel debería ver al menos 1 escalamiento asignado")
	}

	reqAck := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tid+"/escalations/"+escID+"/acknowledge", strings.NewReader(`{}`))
	reqAck.Header.Set("Authorization", "Bearer "+danielTok)
	recAck := httptest.NewRecorder()
	mux.ServeHTTP(recAck, reqAck)
	if recAck.Code != http.StatusOK {
		t.Fatalf("acknowledge Daniel esperaba 200, obtenido %d: %s", recAck.Code, recAck.Body.String())
	}

	reqResp := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tid+"/escalations/"+escID+"/respond", strings.NewReader(`{
		"response_text": "Verificar tensión 24V en driver Filtro B y ejecutar calibración mecánica según manual GE 5866660-8EN.",
		"recommended_next_action": "Medir voltaje de driver y correr prueba de filtro B en campo"
	}`))
	reqResp.Header.Set("Authorization", "Bearer "+danielTok)
	reqResp.Header.Set("Content-Type", "application/json")
	recResp := httptest.NewRecorder()
	mux.ServeHTTP(recResp, reqResp)
	if recResp.Code != http.StatusOK {
		t.Fatalf("respond Daniel esperaba 200, obtenido %d: %s", recResp.Code, recResp.Body.String())
	}

	// Verificar en GET /tickets/{id} que la respuesta quedó en interventions y OT regresó a en_diagnostico
	reqDetail := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/"+tid, nil)
	reqDetail.Header.Set("Authorization", "Bearer "+jhonTok)
	recDetail := httptest.NewRecorder()
	mux.ServeHTTP(recDetail, reqDetail)
	if recDetail.Code != http.StatusOK {
		t.Fatalf("GET detail esperaba 200, obtenido %d", recDetail.Code)
	}
	var detail struct {
		Data          models.WorkOrder             `json:"data"`
		Interventions []models.Intervention        `json:"interventions"`
		Escalations   []models.WorkOrderEscalation `json:"escalations"`
		SLAStatus     models.TicketSLAStatus       `json:"sla_status"`
	}
	_ = json.Unmarshal(recDetail.Body.Bytes(), &detail)
	if detail.Data.Status != "en_diagnostico" {
		t.Fatalf("OT tras respuesta de Daniel debía retornar a en_diagnostico, obtenido %s", detail.Data.Status)
	}
	if len(detail.Interventions) != 1 || !strings.Contains(detail.Interventions[0].Description, "Respuesta Escalamiento Nivel 2") {
		t.Fatalf("respuesta de Daniel no vinculada en bitácora: %+v", detail.Interventions)
	}
	if len(detail.Escalations) != 1 || detail.Escalations[0].Status != "responded" {
		t.Fatalf("estado de escalamiento esperado 'responded', obtenido %+v", detail.Escalations)
	}
}

// TestUS26_AutoTimersDeduplicationAndSuspension_AC04 valida:
// - Caso GE/Philips P1 sin avance supera umbral (15m respuesta / 2h escalamiento) -> alertas + auto-escalamiento a Daniel
// - Corridas repetidas del evaluador generan 0 alertas duplicadas y 0 escalamientos duplicados
// - Suspensión con motivo obligatorio detiene el temporizador y se refleja en sla_status
func TestUS26_AutoTimersDeduplicationAndSuspension_AC04(t *testing.T) {
	mux, repo, ticketsH := setupUS26TestMux(t)

	jhonTok, _ := loginTestUser(t, mux, "jhonathan", "Signa2026!")
	manuelUser, _ := repo.GetUserByIdentifier("manuel")
	jhonUser, _ := repo.GetUserByIdentifier("jhonathan")
	walterUser, _ := repo.GetUserByIdentifier("walter")

	// Crear OT P1 sobre equipo GE CT99 sin intervenciones
	createPayload, _ := json.Marshal(map[string]interface{}{
		"operation_uuid":      "us26-auto-timer-p1-001",
		"asset_id":            1,
		"title":               "Parada crítica PDU/JEDI en GE CT99",
		"priority":            "P1",
		"primary_assignee_id": jhonUser.ID,
		"backup_assignee_id":  walterUser.ID,
	})
	reqWO := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", bytes.NewReader(createPayload))
	reqWO.Header.Set("Authorization", "Bearer "+jhonTok)
	reqWO.Header.Set("Content-Type", "application/json")
	recWO := httptest.NewRecorder()
	mux.ServeHTTP(recWO, reqWO)
	if recWO.Code != http.StatusCreated {
		t.Fatalf("creación OT P1 esperaba 201, obtenido %d: %s", recWO.Code, recWO.Body.String())
	}
	var woResp struct {
		Data models.WorkOrder `json:"data"`
	}
	_ = json.Unmarshal(recWO.Body.Bytes(), &woResp)
	tid := strconv.FormatInt(woResp.Data.ID, 10)

	// Simular paso de 3 horas sin avance (supera P1: 15m respuesta y 120m escalamiento)
	futureNow := time.Now().UTC().Add(3 * time.Hour)

	res1, err := ticketsH.EvaluateTimersAt(futureNow, manuelUser, nil)
	if err != nil {
		t.Fatalf("EvaluateTimersAt run 1 error: %v", err)
	}
	if res1.AlertsCreated != 2 {
		t.Fatalf("run 1 esperaba 2 alertas (respuesta + sin avance), obtenido %d", res1.AlertsCreated)
	}
	if res1.EscalationsCreated != 1 {
		t.Fatalf("run 1 esperaba 1 auto-escalamiento a Daniel, obtenido %d", res1.EscalationsCreated)
	}
	if res1.NewEscalations[0].TriggerType != "auto_no_progress" || res1.NewEscalations[0].TargetUserRole != string(models.RoleNivel2) {
		t.Fatalf("auto-escalamiento inesperado: %+v", res1.NewEscalations[0])
	}

	// Corrida 2 y Corrida 3: CERO alertas duplicadas y CERO escalamientos duplicados
	res2, err := ticketsH.EvaluateTimersAt(futureNow.Add(10*time.Minute), manuelUser, nil)
	if err != nil {
		t.Fatalf("EvaluateTimersAt run 2 error: %v", err)
	}
	if res2.AlertsCreated != 0 || res2.EscalationsCreated != 0 || res2.AlertsSkippedDedup != 2 {
		t.Fatalf("run 2 debía omitir duplicados (created=0, esc=0, skipped=2), obtenido %+v", res2)
	}

	res3, _ := ticketsH.EvaluateTimersAt(futureNow.Add(20*time.Minute), manuelUser, nil)
	if res3.AlertsCreated != 0 || res3.EscalationsCreated != 0 {
		t.Fatalf("run 3 generó duplicados: %+v", res3)
	}

	// Suspender temporizador: sin motivo -> 400; con motivo -> 200
	escID := strconv.FormatInt(res1.NewEscalations[0].ID, 10)
	reqSuspBad := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tid+"/escalations/"+escID+"/suspend", strings.NewReader(`{"suspension_reason":"ok"}`))
	reqSuspBad.Header.Set("Authorization", "Bearer "+jhonTok)
	reqSuspBad.Header.Set("Content-Type", "application/json")
	recSuspBad := httptest.NewRecorder()
	mux.ServeHTTP(recSuspBad, reqSuspBad)
	if recSuspBad.Code != http.StatusBadRequest {
		t.Fatalf("suspensión sin motivo válido esperaba 400, obtenido %d", recSuspBad.Code)
	}

	reqSuspOK := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tid+"/escalations/"+escID+"/suspend", strings.NewReader(`{
		"suspension_reason": "En espera de repuesto importado autorizado por Dirección"
	}`))
	reqSuspOK.Header.Set("Authorization", "Bearer "+jhonTok)
	reqSuspOK.Header.Set("Content-Type", "application/json")
	recSuspOK := httptest.NewRecorder()
	mux.ServeHTTP(recSuspOK, reqSuspOK)
	if recSuspOK.Code != http.StatusOK {
		t.Fatalf("suspensión con motivo esperaba 200, obtenido %d: %s", recSuspOK.Code, recSuspOK.Body.String())
	}

	reqDetail := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/"+tid, nil)
	reqDetail.Header.Set("Authorization", "Bearer "+jhonTok)
	recDetail := httptest.NewRecorder()
	mux.ServeHTTP(recDetail, reqDetail)
	var detail struct {
		SLAStatus models.TicketSLAStatus `json:"sla_status"`
	}
	_ = json.Unmarshal(recDetail.Body.Bytes(), &detail)
	if !detail.SLAStatus.TimerSuspended || !strings.Contains(detail.SLAStatus.SuspensionReason, "repuesto") {
		t.Fatalf("sla_status debía reflejar suspensión con motivo, obtenido %+v", detail.SLAStatus)
	}
}

// TestUS26_ServitronicMinimumAccessSharedEvidenceOnly_AC07 valida AC07:
// - Escalamiento a SERVITRONIC (externo) compartiendo explícitamente 1 de 2 evidencias
// - SERVITRONIC accede a la OT asignada y descarga SOLO la evidencia compartida (200)
// - SERVITRONIC recibe 403 en la evidencia privada de la misma OT y 403 en otra OT no compartida
// - SERVITRONIC puede responder su escalamiento (200)
func TestUS26_ServitronicMinimumAccessSharedEvidenceOnly_AC07(t *testing.T) {
	mux, repo, _ := setupUS26TestMux(t)

	jhonTok, _ := loginTestUser(t, mux, "jhonathan", "Signa2026!")
	extTok, _ := loginTestUser(t, mux, "servitronic", "Externo2026!")
	jhonUser, _ := repo.GetUserByIdentifier("jhonathan")
	walterUser, _ := repo.GetUserByIdentifier("walter")

	createWO := func(uuid, title string) models.WorkOrder {
		body, _ := json.Marshal(map[string]interface{}{
			"operation_uuid":      uuid,
			"asset_id":            1,
			"title":               title,
			"priority":            "P2",
			"primary_assignee_id": jhonUser.ID,
			"backup_assignee_id":  walterUser.ID,
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+jhonTok)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("createWO esperaba 201, obtenido %d: %s", rec.Code, rec.Body.String())
		}
		var resp struct {
			Data models.WorkOrder `json:"data"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		return resp.Data
	}

	woShared := createWO("us26-ac07-shared", "Falla HVDC para escalamiento externo SERVITRONIC")
	woPrivate := createWO("us26-ac07-private", "OT interna confidencial no compartida")

	// Subir 2 evidencias a woShared (ninguna compartida inicialmente)
	pngBytes := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D}
	attPrivate := uploadTestAttachment(t, mux, jhonTok, woShared.ID, "interna_privada.png", pngBytes)
	attShared := uploadTestAttachment(t, mux, jhonTok, woShared.ID, "log_autorizado.log", []byte("SR 260118236 JEDI HVDC FAULT EN\n"))

	// Antes del escalamiento, SERVITRONIC recibe 403 en woShared y en ambos adjuntos
	reqPre := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/"+strconv.FormatInt(woShared.ID, 10), nil)
	reqPre.Header.Set("Authorization", "Bearer "+extTok)
	recPre := httptest.NewRecorder()
	mux.ServeHTTP(recPre, reqPre)
	if recPre.Code != http.StatusForbidden {
		t.Fatalf("SERVITRONIC antes de escalar debía recibir 403, obtenido %d", recPre.Code)
	}

	// Jhonathan escala woShared a SERVITRONIC compartiendo ÚNICAMENTE attShared
	escBody, _ := json.Marshal(map[string]interface{}{
		"level":                 "externo",
		"reason":                "Requiere validación externa de módulo HVDC con SERVITRONIC",
		"question":              "Favor revisar log de fallo HVDC y confirmar reemplazo de tarjeta",
		"shared_attachment_ids": []string{attShared.ID},
	})
	tidShared := strconv.FormatInt(woShared.ID, 10)
	reqEsc := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tidShared+"/escalations", bytes.NewReader(escBody))
	reqEsc.Header.Set("Authorization", "Bearer "+jhonTok)
	reqEsc.Header.Set("Content-Type", "application/json")
	recEsc := httptest.NewRecorder()
	mux.ServeHTTP(recEsc, reqEsc)
	if recEsc.Code != http.StatusCreated {
		t.Fatalf("escalamiento a SERVITRONIC esperaba 201, obtenido %d: %s", recEsc.Code, recEsc.Body.String())
	}
	var escResp struct {
		Data models.WorkOrderEscalation `json:"data"`
	}
	_ = json.Unmarshal(recEsc.Body.Bytes(), &escResp)

	// 1. SERVITRONIC lee woShared (200) y ve SOLO attShared
	reqGetShared := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/"+tidShared, nil)
	reqGetShared.Header.Set("Authorization", "Bearer "+extTok)
	recGetShared := httptest.NewRecorder()
	mux.ServeHTTP(recGetShared, reqGetShared)
	if recGetShared.Code != http.StatusOK {
		t.Fatalf("SERVITRONIC en OT compartida esperaba 200, obtenido %d: %s", recGetShared.Code, recGetShared.Body.String())
	}
	var detailExt struct {
		Attachments []models.Attachment `json:"attachments"`
	}
	_ = json.Unmarshal(recGetShared.Body.Bytes(), &detailExt)
	if len(detailExt.Attachments) != 1 || detailExt.Attachments[0].ID != attShared.ID {
		t.Fatalf("SERVITRONIC debía ver únicamente el adjunto compartido, obtuvo: %+v", detailExt.Attachments)
	}

	// 2. SERVITRONIC descarga attShared -> 200 OK
	reqDlOK := httptest.NewRequest(http.MethodGet, "/api/v1/attachments/"+attShared.ID+"/download", nil)
	reqDlOK.Header.Set("Authorization", "Bearer "+extTok)
	recDlOK := httptest.NewRecorder()
	mux.ServeHTTP(recDlOK, reqDlOK)
	if recDlOK.Code != http.StatusOK {
		t.Fatalf("descarga de evidencia compartida esperaba 200, obtenido %d", recDlOK.Code)
	}

	// 3. SERVITRONIC intenta descargar attPrivate (de la MISMA OT) -> 403 Forbidden (AC07)
	reqDlDeny := httptest.NewRequest(http.MethodGet, "/api/v1/attachments/"+attPrivate.ID+"/download", nil)
	reqDlDeny.Header.Set("Authorization", "Bearer "+extTok)
	recDlDeny := httptest.NewRecorder()
	mux.ServeHTTP(recDlDeny, reqDlDeny)
	if recDlDeny.Code != http.StatusForbidden {
		t.Fatalf("evidencia privada no compartida debía dar 403 a SERVITRONIC, obtenido %d", recDlDeny.Code)
	}

	// 4. SERVITRONIC intenta acceder a woPrivate -> 403 Forbidden (AC07)
	reqOther := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/"+strconv.FormatInt(woPrivate.ID, 10), nil)
	reqOther.Header.Set("Authorization", "Bearer "+extTok)
	recOther := httptest.NewRecorder()
	mux.ServeHTTP(recOther, reqOther)
	if recOther.Code != http.StatusForbidden {
		t.Fatalf("OT no compartida debía dar 403 a SERVITRONIC, obtenido %d", recOther.Code)
	}

	// 5. SERVITRONIC lista /tickets -> solo 1 OT (woShared)
	reqListExt := httptest.NewRequest(http.MethodGet, "/api/v1/tickets", nil)
	reqListExt.Header.Set("Authorization", "Bearer "+extTok)
	recListExt := httptest.NewRecorder()
	mux.ServeHTTP(recListExt, reqListExt)
	var listExt struct {
		Total int `json:"total"`
	}
	_ = json.Unmarshal(recListExt.Body.Bytes(), &listExt)
	if listExt.Total != 1 {
		t.Fatalf("SERVITRONIC debía ver exactamente 1 OT en listado, vio %d", listExt.Total)
	}

	// 6. SERVITRONIC responde su escalamiento -> 200 OK
	escID := strconv.FormatInt(escResp.Data.ID, 10)
	reqRespExt := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tidShared+"/escalations/"+escID+"/respond", strings.NewReader(`{
		"response_text": "Revisado el log 260118236: se recomienda medir banco de capacitores HVDC antes de cotizar tarjeta.",
		"recommended_next_action": "Medir capacitancia del bus DC con equipo desenergizado"
	}`))
	reqRespExt.Header.Set("Authorization", "Bearer "+extTok)
	reqRespExt.Header.Set("Content-Type", "application/json")
	recRespExt := httptest.NewRecorder()
	mux.ServeHTTP(recRespExt, reqRespExt)
	if recRespExt.Code != http.StatusOK {
		t.Fatalf("respuesta de SERVITRONIC esperaba 200, obtenido %d: %s", recRespExt.Code, recRespExt.Body.String())
	}
}

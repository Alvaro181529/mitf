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

	"mitfv2/models"
)

func TestUS23_EvidenceRequiredOrJustificationAttachmentLinkingAndAC01AC02(t *testing.T) {
	mux, repo := setupTicketsTestMux(t)

	// AC01: Jhonathan inicia sesión y crea una OT con foto desde teléfono
	jhonTok, _ := loginTestUser(t, mux, "jhonathan", "Signa2026!")
	jhonUser, _ := repo.GetUserByIdentifier("jhonathan")
	walterUser, _ := repo.GetUserByIdentifier("walter")
	extUser, _ := repo.GetUserByIdentifier("servitronic")

	createBody, _ := json.Marshal(map[string]interface{}{
		"operation_uuid":       "ac01-ot-uuid-001",
		"asset_id":             1,
		"title":                "Alarma de embrague en canal 2 mesa CT99",
		"description":          "Fallo intermitente durante posicionamiento de paciente",
		"fault_code":           "260134640",
		"priority":             "P1",
		"primary_assignee_id":  jhonUser.ID,
		"backup_assignee_id":   walterUser.ID,
		"external_assignee_id": extUser.ID,
		"next_action":          "Inspeccionar conector y medir 24 VDC",
	})
	reqWO := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", bytes.NewReader(createBody))
	reqWO.Header.Set("Authorization", "Bearer "+jhonTok)
	reqWO.Header.Set("Content-Type", "application/json")
	recWO := httptest.NewRecorder()
	mux.ServeHTTP(recWO, reqWO)
	if recWO.Code != http.StatusCreated {
		t.Fatalf("AC01 POST /api/v1/tickets esperaba 201, obtenido %d: %s", recWO.Code, recWO.Body.String())
	}
	var woResp struct {
		Data models.WorkOrder `json:"data"`
	}
	_ = json.Unmarshal(recWO.Body.Bytes(), &woResp)
	woID := woResp.Data.ID
	woIDStr := strconv.FormatInt(woID, 10)

	// Subir fotografía PNG válida asociada a la OT (AC01)
	tinyPNG := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
		0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4,
		0x89, 0x00, 0x00, 0x00, 0x0A, 0x49, 0x44, 0x41,
		0x54, 0x78, 0x9C, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0D, 0x0A, 0x2D, 0xB4, 0x00,
		0x00, 0x00, 0x00, 0x49, 0x45, 0x4E, 0x44, 0xAE,
		0x42, 0x60, 0x82,
	}
	photoBuf, photoCT := buildMultipartUpload(t, "conector_mesa.png", tinyPNG, map[string]string{
		"work_order_id":        woIDStr,
		"asset_id":             "1",
		"shared_with_external": "false",
	})
	reqPhoto := httptest.NewRequest(http.MethodPost, "/api/v1/attachments", photoBuf)
	reqPhoto.Header.Set("Authorization", "Bearer "+jhonTok)
	reqPhoto.Header.Set("Content-Type", photoCT)
	recPhoto := httptest.NewRecorder()
	mux.ServeHTTP(recPhoto, reqPhoto)
	if recPhoto.Code != http.StatusCreated {
		t.Fatalf("AC01 subida foto esperaba 201, obtenido %d: %s", recPhoto.Code, recPhoto.Body.String())
	}

	// 1. US-23 Regla de evidencia obligatoria: tipo "prueba" SIN evidencia ni justificación -> 400
	reqNoEv := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+woIDStr+"/interventions", strings.NewReader(`{
		"type": "prueba",
		"description": "Medición de continuidad sin foto ni motivo"
	}`))
	reqNoEv.Header.Set("Authorization", "Bearer "+jhonTok)
	reqNoEv.Header.Set("Content-Type", "application/json")
	recNoEv := httptest.NewRecorder()
	mux.ServeHTTP(recNoEv, reqNoEv)
	if recNoEv.Code != http.StatusBadRequest {
		t.Fatalf("US-23 prueba sin evidencia ni justificación esperaba 400, obtenido %d: %s", recNoEv.Code, recNoEv.Body.String())
	}

	// 2. US-23 Tipo "accion" con justificación demasiado corta (<5 chars) -> 400
	reqShortJust := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+woIDStr+"/interventions", strings.NewReader(`{
		"type": "accion",
		"description": "Reajuste de conector",
		"evidence_justification": "ok"
	}`))
	reqShortJust.Header.Set("Authorization", "Bearer "+jhonTok)
	reqShortJust.Header.Set("Content-Type", "application/json")
	recShortJust := httptest.NewRecorder()
	mux.ServeHTTP(recShortJust, reqShortJust)
	if recShortJust.Code != http.StatusBadRequest {
		t.Fatalf("US-23 justificación corta esperaba 400, obtenido %d", recShortJust.Code)
	}

	// 3. US-23 Tipo "accion" con justificación explícita válida -> 201
	reqValidJust := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+woIDStr+"/interventions", strings.NewReader(`{
		"type": "accion",
		"description": "Se limpió contacto y se verificó sujeción mecánica.",
		"result": "Conector firme sin juego",
		"evidence_justification": "Zona sin acceso para cámara dentro del chasis"
	}`))
	reqValidJust.Header.Set("Authorization", "Bearer "+jhonTok)
	reqValidJust.Header.Set("Content-Type", "application/json")
	recValidJust := httptest.NewRecorder()
	mux.ServeHTTP(recValidJust, reqValidJust)
	if recValidJust.Code != http.StatusCreated {
		t.Fatalf("US-23 accion con justificación válida esperaba 201, obtenido %d: %s", recValidJust.Code, recValidJust.Body.String())
	}

	// 4. US-23 Tipo "consulta" SIN foto ni justificación NO debe bloquearse -> 201
	reqConsult := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+woIDStr+"/interventions", strings.NewReader(`{
		"type": "consulta",
		"description": "¿Conviene sustituir arnés completo del canal 2 o solo terminal?"
	}`))
	reqConsult.Header.Set("Authorization", "Bearer "+jhonTok)
	reqConsult.Header.Set("Content-Type", "application/json")
	recConsult := httptest.NewRecorder()
	mux.ServeHTTP(recConsult, reqConsult)
	if recConsult.Code != http.StatusCreated {
		t.Fatalf("US-23 consulta sin evidencia NO debe bloquearse, obtenido %d: %s", recConsult.Code, recConsult.Body.String())
	}

	// 5. AC02: Jhonathan sube un archivo .log y publica avance tipo "prueba" vinculado a ese log + plazo + UUID idempotente
	logContent := []byte("SR 401\nErmes #: 260134640\nChannel 2 clutch current spike 1.8A\nEN 401\n")
	logBuf, logCT := buildMultipartUpload(t, "prueba_canal2.log", logContent, map[string]string{
		"work_order_id":        woIDStr,
		"asset_id":             "1",
		"shared_with_external": "false",
	})
	reqLog := httptest.NewRequest(http.MethodPost, "/api/v1/attachments", logBuf)
	reqLog.Header.Set("Authorization", "Bearer "+jhonTok)
	reqLog.Header.Set("Content-Type", logCT)
	recLog := httptest.NewRecorder()
	mux.ServeHTTP(recLog, reqLog)
	if recLog.Code != http.StatusCreated {
		t.Fatalf("AC02 subida log esperaba 201, obtenido %d: %s", recLog.Code, recLog.Body.String())
	}
	var logAttResp struct {
		Data models.Attachment `json:"data"`
	}
	_ = json.Unmarshal(recLog.Body.Bytes(), &logAttResp)
	logAttID := logAttResp.Data.ID

	nextDue := time.Now().UTC().Add(3 * time.Hour).Truncate(time.Second)
	ivPayload, _ := json.Marshal(map[string]interface{}{
		"operation_uuid": "ac02-iv-uuid-999",
		"type":           "prueba",
		"description":    "Prueba de carga en mesa con captura de log de corriente canal 2.",
		"result":         "Pico de 1.8A confirmado en desplazamiento longitudinal",
		"next_action":    "Walter ejecuta reemplazo de solenoide y verificación",
		"next_due_at":    nextDue.Format(time.RFC3339),
		"attachment_ids": []string{logAttID},
	})
	reqProof := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+woIDStr+"/interventions", bytes.NewReader(ivPayload))
	reqProof.Header.Set("Authorization", "Bearer "+jhonTok)
	reqProof.Header.Set("Content-Type", "application/json")
	recProof := httptest.NewRecorder()
	mux.ServeHTTP(recProof, reqProof)
	if recProof.Code != http.StatusCreated {
		t.Fatalf("AC02 prueba con log esperaba 201, obtenido %d: %s", recProof.Code, recProof.Body.String())
	}
	var proofResp struct {
		Data      models.Intervention `json:"data"`
		WorkOrder models.WorkOrder    `json:"work_order"`
	}
	_ = json.Unmarshal(recProof.Body.Bytes(), &proofResp)
	if len(proofResp.Data.Attachments) != 1 || proofResp.Data.Attachments[0].ID != logAttID {
		t.Fatalf("el log debe quedar vinculado dentro de intervention.attachments: %+v", proofResp.Data.Attachments)
	}
	if proofResp.WorkOrder.DueAt == nil || !proofResp.WorkOrder.DueAt.Equal(nextDue) {
		t.Errorf("work_order.due_at no se actualizó al plazo del avance: got=%v want=%v", proofResp.WorkOrder.DueAt, nextDue)
	}

	// 6. Reintento idempotente con el mismo operation_uuid -> 200 sin duplicar
	reqReplay := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+woIDStr+"/interventions", bytes.NewReader(ivPayload))
	reqReplay.Header.Set("Authorization", "Bearer "+jhonTok)
	reqReplay.Header.Set("Content-Type", "application/json")
	recReplay := httptest.NewRecorder()
	mux.ServeHTTP(recReplay, reqReplay)
	if recReplay.Code != http.StatusOK {
		t.Fatalf("reintento idempotente de avance esperaba 200, obtenido %d", recReplay.Code)
	}

	// 7. AC01 + AC02: Walter inicia sesión desde otra cuenta/sesión y recupera OT, foto, log vinculado, resultado y próxima acción
	walterTok, _ := loginTestUser(t, mux, "walter", "Signa2026!")
	reqDetail := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/"+woIDStr, nil)
	reqDetail.Header.Set("Authorization", "Bearer "+walterTok)
	recDetail := httptest.NewRecorder()
	mux.ServeHTTP(recDetail, reqDetail)
	if recDetail.Code != http.StatusOK {
		t.Fatalf("AC02 Walter GET ticket esperaba 200, obtenido %d", recDetail.Code)
	}
	var detailResp struct {
		Data          models.WorkOrder      `json:"data"`
		Interventions []models.Intervention `json:"interventions"`
		Attachments   []models.Attachment   `json:"attachments"`
	}
	_ = json.Unmarshal(recDetail.Body.Bytes(), &detailResp)
	if detailResp.Data.NextAction != "Walter ejecuta reemplazo de solenoide y verificación" {
		t.Errorf("AC02 Walter no recibió next_action actualizada: %q", detailResp.Data.NextAction)
	}
	if len(detailResp.Attachments) != 2 {
		t.Errorf("AC01/AC02 Walter esperaba 2 evidencias (foto + log), obtenido %d", len(detailResp.Attachments))
	}
	if len(detailResp.Interventions) != 3 {
		t.Errorf("esperadas exactamente 3 intervenciones (sin duplicado por replay), obtenido %d", len(detailResp.Interventions))
	}
	if len(detailResp.Interventions[0].Attachments) != 1 || detailResp.Interventions[0].Attachments[0].SHA256 == "" {
		t.Errorf("AC02 el último avance debe incluir el log vinculado con SHA-256")
	}

	// 8. Aislamiento RBAC: SERVITRONIC (externo) asignado a la OT NO ve evidencias internas no compartidas dentro de interventions
	extTok, _ := loginTestUser(t, mux, "servitronic", "Externo2026!")
	reqExt := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/"+woIDStr, nil)
	reqExt.Header.Set("Authorization", "Bearer "+extTok)
	recExt := httptest.NewRecorder()
	mux.ServeHTTP(recExt, reqExt)
	if recExt.Code != http.StatusOK {
		t.Fatalf("externo asignado esperaba 200, obtenido %d", recExt.Code)
	}
	var extDetail struct {
		Interventions []models.Intervention `json:"interventions"`
		Attachments   []models.Attachment   `json:"attachments"`
	}
	_ = json.Unmarshal(recExt.Body.Bytes(), &extDetail)
	if len(extDetail.Attachments) != 0 {
		t.Errorf("externo NO debe ver adjuntos internos no compartidos, obtenido %d", len(extDetail.Attachments))
	}
	for _, iv := range extDetail.Interventions {
		if len(iv.Attachments) != 0 {
			t.Errorf("externo NO debe ver adjuntos no compartidos dentro de interventions, obtenido %d", len(iv.Attachments))
		}
	}
}

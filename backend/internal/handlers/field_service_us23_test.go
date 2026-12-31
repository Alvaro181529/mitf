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

// TestManualTicketsAnyEquipmentAllActorsEndToEnd verifica que CUALQUIER actor interno pueda abrir
// un ticket manual de falla para CUALQUIER equipo biomédico (incluso no catalogado) y darle seguimiento
// colaborativo completo hasta el cierre, manteniendo bloqueado al rol externo (SERVITRONIC).
func TestManualTicketsAnyEquipmentAllActorsEndToEnd(t *testing.T) {
	mux, repo := setupTicketsTestMux(t)

	actors := []struct {
		user         string
		pass         string
		client       string
		site         string
		modality     string
		manufacturer string
		model        string
		serial       string
		title        string
		priority     string
	}{
		{"admin", "MitfMaster2026!", "Hospital Central", "Sala CT 3", "CT", "Philips", "Ingenuity Core 128", "PH-CT-901", "Fallo en refrigeración de tubo RX", "P1"},
		{"manuel", "Signa2026!", "Clínica del Sur", "Sala MRI B", "MRI", "Siemens Healthineers", "Magnetom Altea 1.5T", "SI-MR-402", "Alarma en compresor criogénico", "P1"},
		{"jhonathan", "Signa2026!", "Centro Diagnóstico Norte", "Sala RX 1", "XR", "GE Healthcare", "Optima XR240", "GE-XR-115", "Detector inalámbrico pierde enlace", "P2"},
		{"walter", "Signa2026!", "Clínica Los Ángeles", "Box Eco 4", "US", "Mindray", "Resona I9", "MR-US-774", "Transductor convexo con líneas muertas", "P3"},
		{"daniel", "Signa2026!", "Instituto Oncológico", "Sala Mamografía", "MAMMO", "Hologic", "Selenia Dimensions", "HO-MA-210", "Error en compresión motorizada", "P2"},
		{"alvaro", "Signa2026!", "Hospital Metropolitano", "Quirófano 2", "ARCO_C", "Ziehm Imaging", "Vision RFD 3D", "ZI-AC-519", "Monitor secundario sin señal DVI", "P4"},
	}

	jhonUser, _ := repo.GetUserByIdentifier("jhonathan")
	walterUser, _ := repo.GetUserByIdentifier("walter")
	var firstTicketID int64

	// 1. Cada actor interno crea un ticket manual para un equipo distinto SIN asset_id preexistente
	tokens := map[string]string{}
	for idx, a := range actors {
		tok, _ := loginTestUser(t, mux, a.user, a.pass)
		tokens[a.user] = tok
		payload, _ := json.Marshal(map[string]interface{}{
			"operation_uuid":      "multi-actor-uuid-" + strconv.Itoa(idx+1),
			"client_name":         a.client,
			"site":                a.site,
			"modality":            a.modality,
			"manufacturer":        a.manufacturer,
			"model":               a.model,
			"serial_number":       a.serial,
			"title":               a.title,
			"description":         "Reporte manual de falla abierto por " + a.user,
			"priority":            a.priority,
			"primary_assignee_id": jhonUser.ID,
			"backup_assignee_id":  walterUser.ID,
			"next_action":         "Diagnóstico inicial en sitio",
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", bytes.NewReader(payload))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("actor %s creando ticket manual esperaba 201, obtenido %d: %s", a.user, rec.Code, rec.Body.String())
		}
		var resp struct {
			Data models.WorkOrder `json:"data"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		if resp.Data.Manufacturer != a.manufacturer || resp.Data.Model != a.model || resp.Data.ClientName != a.client {
			t.Errorf("actor %s: datos del equipo no persistieron correctamente: %+v", a.user, resp.Data)
		}
		if idx == 2 { // Ticket creado por Jhonathan
			firstTicketID = resp.Data.ID
		}
	}

	// 2. SERVITRONIC (externo) NO puede abrir tickets internos -> 403
	extTok, _ := loginTestUser(t, mux, "servitronic", "Externo2026!")
	reqExtCreate := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", strings.NewReader(`{
		"operation_uuid":"ext-deny-001","site":"Sede X","model":"Equipo Y","title":"Intento externo","priority":"P3"
	}`))
	reqExtCreate.Header.Set("Authorization", "Bearer "+extTok)
	reqExtCreate.Header.Set("Content-Type", "application/json")
	recExtCreate := httptest.NewRecorder()
	mux.ServeHTTP(recExtCreate, reqExtCreate)
	if recExtCreate.Code != http.StatusForbidden {
		t.Fatalf("externo creando ticket esperaba 403, obtenido %d", recExtCreate.Code)
	}

	// 3. Seguimiento colaborativo multi-actor sobre el ticket de Jhonathan hasta el cierre
	tidStr := strconv.FormatInt(firstTicketID, 10)

	// Walter publica prueba con log
	logBuf, logCT := buildMultipartUpload(t, "detector_wifi.log", []byte("RX Detector link drop RSSI=-91dBm\n"), map[string]string{
		"work_order_id": tidStr,
	})
	reqUp := httptest.NewRequest(http.MethodPost, "/api/v1/attachments", logBuf)
	reqUp.Header.Set("Authorization", "Bearer "+tokens["walter"])
	reqUp.Header.Set("Content-Type", logCT)
	recUp := httptest.NewRecorder()
	mux.ServeHTTP(recUp, reqUp)
	if recUp.Code != http.StatusCreated {
		t.Fatalf("Walter subiendo log sin asset_id esperaba 201, obtenido %d: %s", recUp.Code, recUp.Body.String())
	}
	var upResp struct {
		Data models.Attachment `json:"data"`
	}
	_ = json.Unmarshal(recUp.Body.Bytes(), &upResp)

	ivWalter, _ := json.Marshal(map[string]interface{}{
		"operation_uuid": "multi-iv-walter-1",
		"type":           "prueba",
		"description":    "Medición de señal RF en sala RX 1.",
		"result":         "Caída de señal a -91 dBm por antena floja",
		"next_action":    "Daniel confirma procedimiento de re-enlace",
		"attachment_ids": []string{upResp.Data.ID},
	})
	reqIvW := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tidStr+"/interventions", bytes.NewReader(ivWalter))
	reqIvW.Header.Set("Authorization", "Bearer "+tokens["walter"])
	reqIvW.Header.Set("Content-Type", "application/json")
	recIvW := httptest.NewRecorder()
	mux.ServeHTTP(recIvW, reqIvW)
	if recIvW.Code != http.StatusCreated {
		t.Fatalf("Walter publicando prueba esperaba 201, obtenido %d: %s", recIvW.Code, recIvW.Body.String())
	}

	// Daniel (Nivel 2) emite recomendación técnica (consulta -> en_revision)
	reqIvD := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tidStr+"/interventions", strings.NewReader(`{
		"operation_uuid":"multi-iv-daniel-2",
		"type":"consulta",
		"description":"Recomiendo ajustar conector SMA del punto de acceso y recalibrar detector.",
		"next_action":"Manuel autoriza intervención y Jhonathan ejecuta"
	}`))
	reqIvD.Header.Set("Authorization", "Bearer "+tokens["daniel"])
	reqIvD.Header.Set("Content-Type", "application/json")
	recIvD := httptest.NewRecorder()
	mux.ServeHTTP(recIvD, reqIvD)
	if recIvD.Code != http.StatusCreated {
		t.Fatalf("Daniel emitiendo recomendación esperaba 201, obtenido %d", recIvD.Code)
	}

	// Manuel (Dirección) actualiza estado a en_ejecucion (versión actual = 3)
	reqPatchM := httptest.NewRequest(http.MethodPatch, "/api/v1/tickets/"+tidStr, strings.NewReader(`{
		"version": 3,
		"status": "en_ejecucion"
	}`))
	reqPatchM.Header.Set("Authorization", "Bearer "+tokens["manuel"])
	reqPatchM.Header.Set("Content-Type", "application/json")
	recPatchM := httptest.NewRecorder()
	mux.ServeHTTP(recPatchM, reqPatchM)
	if recPatchM.Code != http.StatusOK {
		t.Fatalf("Manuel pasando OT a en_ejecucion esperaba 200, obtenido %d: %s", recPatchM.Code, recPatchM.Body.String())
	}

	// Jhonathan ejecuta acción/verificación pasando a en_verificacion y luego cierra formalmente (AC06)
	reqIvJ := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tidStr+"/interventions", strings.NewReader(`{
		"operation_uuid":"multi-iv-jhon-3",
		"type":"verificacion",
		"description":"Se reajustó conector SMA y se completó prueba de aceptación con 10 disparos sin pérdida.",
		"result":"Enlace estable a -52 dBm verificado",
		"evidence_justification":"Validado con monitor de consola junto al tecnólogo",
		"new_status":"en_verificacion"
	}`))
	reqIvJ.Header.Set("Authorization", "Bearer "+tokens["jhonathan"])
	reqIvJ.Header.Set("Content-Type", "application/json")
	recIvJ := httptest.NewRecorder()
	mux.ServeHTTP(recIvJ, reqIvJ)
	if recIvJ.Code != http.StatusCreated {
		t.Fatalf("Jhonathan pasando a en_verificacion esperaba 201, obtenido %d: %s", recIvJ.Code, recIvJ.Body.String())
	}

	reqClose := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tidStr+"/transitions", strings.NewReader(`{
		"to_status":"cerrada",
		"version":5,
		"reason":"Verificación de aceptación documentada",
		"create_pending_draft":true
	}`))
	reqClose.Header.Set("Authorization", "Bearer "+tokens["jhonathan"])
	reqClose.Header.Set("Content-Type", "application/json")
	recClose := httptest.NewRecorder()
	mux.ServeHTTP(recClose, reqClose)
	if recClose.Code != http.StatusOK {
		t.Fatalf("cierre tras verificación esperaba 200, obtenido %d: %s", recClose.Code, recClose.Body.String())
	}

	// Verificar historial completo visible desde el Super Admin (6 tickets totales + 3 avances multi-actor + estado cerrada)
	reqAll := httptest.NewRequest(http.MethodGet, "/api/v1/tickets", nil)
	reqAll.Header.Set("Authorization", "Bearer "+tokens["admin"])
	recAll := httptest.NewRecorder()
	mux.ServeHTTP(recAll, reqAll)
	var allResp struct {
		Total int `json:"total"`
	}
	_ = json.Unmarshal(recAll.Body.Bytes(), &allResp)
	if allResp.Total != 6 {
		t.Fatalf("esperados 6 tickets manuales de los 6 actores internos, obtenido %d", allResp.Total)
	}

	reqDet := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/"+tidStr, nil)
	reqDet.Header.Set("Authorization", "Bearer "+tokens["admin"])
	recDet := httptest.NewRecorder()
	mux.ServeHTTP(recDet, reqDet)
	var detResp struct {
		Data          models.WorkOrder      `json:"data"`
		Interventions []models.Intervention `json:"interventions"`
		Attachments   []models.Attachment   `json:"attachments"`
	}
	_ = json.Unmarshal(recDet.Body.Bytes(), &detResp)
	if detResp.Data.Status != "cerrada" || len(detResp.Interventions) != 3 || len(detResp.Attachments) != 1 {
		t.Fatalf("estado final inesperado: status=%s ivs=%d atts=%d", detResp.Data.Status, len(detResp.Interventions), len(detResp.Attachments))
	}
}

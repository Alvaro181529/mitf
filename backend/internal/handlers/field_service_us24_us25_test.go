package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"mitfv2/models"
)

// TestUS24_TenStateMachineConcurrencyAndNoOrdinaryDelete valida US-24, AC06 y AC07:
// - Transiciones estrictas de los 10 estados en servidor
// - Rechazo de saltos inválidos (422)
// - Rechazo de cierre sin verificación documentada (AC06 -> 422)
// - Reapertura exige motivo obligatorio (400 sin motivo -> 200 con motivo)
// - Control de versión optimista (409 Conflict)
// - Sin borrado ordinario (DELETE -> 405 Method Not Allowed) + auditoría inmutable
func TestUS24_TenStateMachineConcurrencyAndNoOrdinaryDelete(t *testing.T) {
	mux, repo := setupTicketsTestMux(t)

	jhonTok, _ := loginTestUser(t, mux, "jhonathan", "Signa2026!")
	manuelTok, _ := loginTestUser(t, mux, "manuel", "Signa2026!")
	jhonUser, _ := repo.GetUserByIdentifier("jhonathan")
	walterUser, _ := repo.GetUserByIdentifier("walter")

	// 1. Crear OT sin titular -> estado inicial "recibida" (version 1)
	reqNew := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", strings.NewReader(`{
		"operation_uuid": "us24-state-machine-001",
		"asset_id": 1,
		"title": "Prueba completa máquina de 10 estados",
		"priority": "P1"
	}`))
	reqNew.Header.Set("Authorization", "Bearer "+jhonTok)
	reqNew.Header.Set("Content-Type", "application/json")
	recNew := httptest.NewRecorder()
	mux.ServeHTTP(recNew, reqNew)
	if recNew.Code != http.StatusCreated {
		t.Fatalf("creación OT esperaba 201, obtenido %d: %s", recNew.Code, recNew.Body.String())
	}
	var cResp struct {
		Data models.WorkOrder `json:"data"`
	}
	_ = json.Unmarshal(recNew.Body.Bytes(), &cResp)
	wo := cResp.Data
	tid := strconv.FormatInt(wo.ID, 10)
	if wo.Status != "recibida" || wo.Version != 1 {
		t.Fatalf("esperado recibida v1, obtenido %s v%d", wo.Status, wo.Version)
	}

	transition := func(tok, toStatus string, version int, reason string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]interface{}{
			"to_status": toStatus,
			"version":   version,
			"reason":    reason,
		})
		r := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tid+"/transitions", bytes.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+tok)
		r.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, r)
		return rec
	}

	// 2. Salto ilegal: recibida -> cerrada debe rechazarse con 422
	if rec := transition(jhonTok, "cerrada", 1, ""); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("salto ilegal recibida->cerrada esperaba 422, obtenido %d: %s", rec.Code, rec.Body.String())
	}

	// 3. Asignación inicial formal -> recibida pasa a asignada (v2)
	assignBody, _ := json.Marshal(map[string]interface{}{
		"action":           "assign",
		"to_primary_id":    jhonUser.ID,
		"backup_assignee_id": walterUser.ID,
		"version":          1,
	})
	reqAssign := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tid+"/assignments", bytes.NewReader(assignBody))
	reqAssign.Header.Set("Authorization", "Bearer "+manuelTok)
	reqAssign.Header.Set("Content-Type", "application/json")
	recAssign := httptest.NewRecorder()
	mux.ServeHTTP(recAssign, reqAssign)
	if recAssign.Code != http.StatusCreated {
		t.Fatalf("asignación inicial esperaba 201, obtenido %d: %s", recAssign.Code, recAssign.Body.String())
	}

	// 4. Recorrer secuencia completa: asignada (v2) -> en_diagnostico (v3) -> en_revision (v4) -> escalada (v5)
	//    -> pendiente_decision (v6) -> en_ejecucion (v7) -> en_verificacion (v8)
	steps := []struct {
		to  string
		ver int
	}{
		{"en_diagnostico", 2},
		{"en_revision", 3},
		{"escalada", 4},
		{"pendiente_decision", 5},
		{"en_ejecucion", 6},
		{"en_verificacion", 7},
	}
	for _, st := range steps {
		rec := transition(manuelTok, st.to, st.ver, "Avance controlado a "+st.to)
		if rec.Code != http.StatusOK {
			t.Fatalf("transición a %s (v%d) esperaba 200, obtenido %d: %s", st.to, st.ver, rec.Code, rec.Body.String())
		}
	}

	// 5. Conflicto de versión optimista (409 Conflict): enviar versión obsoleta (v7 en vez de v8)
	if rec := transition(manuelTok, "en_diagnostico", 7, "Prueba 409"); rec.Code != http.StatusConflict {
		t.Fatalf("versión obsoleta esperaba 409 Conflict, obtenido %d: %s", rec.Code, rec.Body.String())
	}

	// 6. AC06: Intento de cerrar desde en_verificacion SIN intervención de tipo "verificacion" -> 422 rechazado
	if rec := transition(manuelTok, "cerrada", 8, "Cierre prematuro"); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("AC06 cierre sin verificación esperaba 422, obtenido %d: %s", rec.Code, rec.Body.String())
	}

	// 7. Registrar intervención de verificación (pasa a v9) y ahora cerrar exitosamente con borrador pendiente AC06 -> cerrada (v10)
	reqVer := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tid+"/interventions", strings.NewReader(`{
		"operation_uuid": "us24-verif-001",
		"type": "verificacion",
		"description": "Calibración QA y escaneo fantoma sin alertas.",
		"result": "Verificación conforme 100%",
		"evidence_justification": "Fantoma QA validado en consola con testigo de clínica"
	}`))
	reqVer.Header.Set("Authorization", "Bearer "+jhonTok)
	reqVer.Header.Set("Content-Type", "application/json")
	recVer := httptest.NewRecorder()
	mux.ServeHTTP(recVer, reqVer)
	if recVer.Code != http.StatusCreated {
		t.Fatalf("intervención verificacion esperaba 201, obtenido %d: %s", recVer.Code, recVer.Body.String())
	}

	closeBody, _ := json.Marshal(map[string]interface{}{
		"to_status":            "cerrada",
		"version":              9,
		"reason":               "Verificación documentada y borrador pendiente asignado (AC06)",
		"create_pending_draft": true,
	})
	reqClose := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tid+"/transitions", bytes.NewReader(closeBody))
	reqClose.Header.Set("Authorization", "Bearer "+manuelTok)
	reqClose.Header.Set("Content-Type", "application/json")
	recClose := httptest.NewRecorder()
	mux.ServeHTTP(recClose, reqClose)
	if recClose.Code != http.StatusOK {
		t.Fatalf("cierre verificado esperaba 200, obtenido %d: %s", recClose.Code, recClose.Body.String())
	}

	// 8. Reapertura: sin motivo -> 400; con motivo válido -> 200 (v11)
	if rec := transition(manuelTok, "reabierta", 10, ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("reapertura sin motivo esperaba 400, obtenido %d", rec.Code)
	}
	if rec := transition(manuelTok, "reabierta", 10, "Recurrencia de alarma 260134640 en turno tarde"); rec.Code != http.StatusOK {
		t.Fatalf("reapertura con motivo esperaba 200, obtenido %d: %s", rec.Code, rec.Body.String())
	}

	// 9. AC07: DELETE sobre OT e intervenciones debe rechazarse con 405 Method Not Allowed
	reqDelWO := httptest.NewRequest(http.MethodDelete, "/api/v1/tickets/"+tid, nil)
	reqDelWO.Header.Set("Authorization", "Bearer "+manuelTok)
	recDelWO := httptest.NewRecorder()
	mux.ServeHTTP(recDelWO, reqDelWO)
	if recDelWO.Code != http.StatusMethodNotAllowed {
		t.Fatalf("DELETE /api/v1/tickets/{id} esperaba 405, obtenido %d", recDelWO.Code)
	}

	reqDelIv := httptest.NewRequest(http.MethodDelete, "/api/v1/tickets/"+tid+"/interventions", nil)
	reqDelIv.Header.Set("Authorization", "Bearer "+manuelTok)
	recDelIv := httptest.NewRecorder()
	mux.ServeHTTP(recDelIv, reqDelIv)
	if recDelIv.Code != http.StatusMethodNotAllowed {
		t.Fatalf("DELETE /interventions esperaba 405, obtenido %d", recDelIv.Code)
	}
}

// TestUS25_FormalHandoffWithExplicitAcceptanceAC02 valida US-25 y AC02 completo:
// - Jhonathan publica prueba con log en la OT
// - Solicita relevo formal a Walter con herramientas pendientes, condiciones del equipo y seguridad
// - El titular NO cambia antes de la aceptación explícita
// - Jhonathan NO puede auto-aceptar el relevo (403 Forbidden)
// - Cambio directo de titular vía PATCH sin ser Dirección queda bloqueado (409 Conflict)
// - Walter acepta explícitamente el relevo -> titular pasa a Walter, se conserva autoría histórica de Jhonathan
//   y Walter recupera evidencia, resultado, próxima acción y condiciones de entrega.
func TestUS25_FormalHandoffWithExplicitAcceptanceAC02(t *testing.T) {
	mux, repo := setupTicketsTestMux(t)

	jhonTok, _ := loginTestUser(t, mux, "jhonathan", "Signa2026!")
	walterTok, _ := loginTestUser(t, mux, "walter", "Signa2026!")
	jhonUser, _ := repo.GetUserByIdentifier("jhonathan")
	walterUser, _ := repo.GetUserByIdentifier("walter")

	// 1. Jhonathan crea OT con titular=Jhonathan y respaldo=Walter
	createBody, _ := json.Marshal(map[string]interface{}{
		"operation_uuid":      "us25-handoff-ac02-001",
		"asset_id":            1,
		"title":               "AC02: Falla colimador Filtro B con relevo formal",
		"priority":            "P1",
		"primary_assignee_id": jhonUser.ID,
		"backup_assignee_id":  walterUser.ID,
		"next_action":         "Ejecutar prueba de recorrido y adjuntar log",
	})
	reqWO := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", bytes.NewReader(createBody))
	reqWO.Header.Set("Authorization", "Bearer "+jhonTok)
	reqWO.Header.Set("Content-Type", "application/json")
	recWO := httptest.NewRecorder()
	mux.ServeHTTP(recWO, reqWO)
	if recWO.Code != http.StatusCreated {
		t.Fatalf("create OT esperaba 201, obtenido %d", recWO.Code)
	}
	var woResp struct {
		Data models.WorkOrder `json:"data"`
	}
	_ = json.Unmarshal(recWO.Body.Bytes(), &woResp)
	woID := woResp.Data.ID
	tid := strconv.FormatInt(woID, 10)

	// 2. Jhonathan sube log y publica prueba con resultado y próxima acción
	logBuf, logCT := buildMultipartUpload(t, "filtro_b_test.log", []byte("SR 34865\nMotor 7741 Encoder 7727 Target 7742\nEN\n"), map[string]string{
		"work_order_id": tid,
		"asset_id":      "1",
	})
	reqLog := httptest.NewRequest(http.MethodPost, "/api/v1/attachments", logBuf)
	reqLog.Header.Set("Authorization", "Bearer "+jhonTok)
	reqLog.Header.Set("Content-Type", logCT)
	recLog := httptest.NewRecorder()
	mux.ServeHTTP(recLog, reqLog)
	if recLog.Code != http.StatusCreated {
		t.Fatalf("upload log esperaba 201, obtenido %d", recLog.Code)
	}
	var logResp struct {
		Data models.Attachment `json:"data"`
	}
	_ = json.Unmarshal(recLog.Body.Bytes(), &logResp)
	logID := logResp.Data.ID

	ivBody, _ := json.Marshal(map[string]interface{}{
		"operation_uuid": "us25-iv-jhon-1",
		"type":           "prueba",
		"description":    "Prueba de motor/encoder de Filtro B realizada en sitio.",
		"result":         "Desfase de 14 pasos confirmado (7741 vs 7727)",
		"next_action":    "Walter ejecuta limpieza óptica y recalibración del colimador",
		"attachment_ids": []string{logID},
	})
	reqIv := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tid+"/interventions", bytes.NewReader(ivBody))
	reqIv.Header.Set("Authorization", "Bearer "+jhonTok)
	reqIv.Header.Set("Content-Type", "application/json")
	recIv := httptest.NewRecorder()
	mux.ServeHTTP(recIv, reqIv)
	if recIv.Code != http.StatusCreated {
		t.Fatalf("prueba de Jhonathan esperaba 201, obtenido %d: %s", recIv.Code, recIv.Body.String())
	}

	// 3. Intento de saltar el relevo cambiando titular por PATCH como campo -> 409 Conflict
	patchSkip, _ := json.Marshal(map[string]interface{}{
		"version":             2,
		"primary_assignee_id": walterUser.ID,
	})
	reqSkip := httptest.NewRequest(http.MethodPatch, "/api/v1/tickets/"+tid, bytes.NewReader(patchSkip))
	reqSkip.Header.Set("Authorization", "Bearer "+jhonTok)
	reqSkip.Header.Set("Content-Type", "application/json")
	recSkip := httptest.NewRecorder()
	mux.ServeHTTP(recSkip, reqSkip)
	if recSkip.Code != http.StatusConflict {
		t.Fatalf("cambio directo de titular por PATCH esperaba 409, obtenido %d: %s", recSkip.Code, recSkip.Body.String())
	}

	// 4. Jhonathan solicita relevo formal a Walter con condiciones, herramientas y seguridad
	handoffBody, _ := json.Marshal(map[string]interface{}{
		"action":               "handoff",
		"to_primary_id":        walterUser.ID,
		"backup_assignee_id":   jhonUser.ID,
		"handoff_notes":        "Diagnóstico de Filtro B completo; queda listo para intervención mecánica.",
		"pending_tools":        "Llave Torx T10, aire comprimido seco y kit de limpieza óptica",
		"equipment_conditions": "Tomógrafo en modo servicio, tapa lateral de gantry desmontada y asegurada",
		"safety_restrictions":  "Mantener bloqueo LOTO en breaker PDU antes de manipular colimador",
	})
	reqH := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tid+"/assignments", bytes.NewReader(handoffBody))
	reqH.Header.Set("Authorization", "Bearer "+jhonTok)
	reqH.Header.Set("Content-Type", "application/json")
	recH := httptest.NewRecorder()
	mux.ServeHTTP(recH, reqH)
	if recH.Code != http.StatusCreated {
		t.Fatalf("solicitud de relevo esperaba 201, obtenido %d: %s", recH.Code, recH.Body.String())
	}
	var hResp struct {
		Data      models.WorkOrderAssignment `json:"data"`
		WorkOrder models.WorkOrder           `json:"work_order"`
	}
	_ = json.Unmarshal(recH.Body.Bytes(), &hResp)
	if hResp.Data.Status != "pending" {
		t.Fatalf("relevo debe iniciar en pending, obtenido %s", hResp.Data.Status)
	}
	if hResp.WorkOrder.PrimaryAssigneeID == nil || *hResp.WorkOrder.PrimaryAssigneeID != jhonUser.ID {
		t.Fatalf("titular NO debe cambiar antes de aceptación explícita")
	}

	// 5. Jhonathan intenta auto-aceptar el relevo -> 403 Forbidden
	reqSelfAccept := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tid+"/assignments", strings.NewReader(`{"action":"accept"}`))
	reqSelfAccept.Header.Set("Authorization", "Bearer "+jhonTok)
	reqSelfAccept.Header.Set("Content-Type", "application/json")
	recSelfAccept := httptest.NewRecorder()
	mux.ServeHTTP(recSelfAccept, reqSelfAccept)
	if recSelfAccept.Code != http.StatusForbidden {
		t.Fatalf("auto-aceptación de relevo por solicitante esperaba 403, obtenido %d", recSelfAccept.Code)
	}

	// 6. AC02: Walter acepta explícitamente el relevo
	reqAccept := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+tid+"/assignments", strings.NewReader(`{
		"action": "accept",
		"version": 2,
		"response_notes": "Relevo aceptado; continúo con limpieza óptica y calibración de Filtro B."
	}`))
	reqAccept.Header.Set("Authorization", "Bearer "+walterTok)
	reqAccept.Header.Set("Content-Type", "application/json")
	recAccept := httptest.NewRecorder()
	mux.ServeHTTP(recAccept, reqAccept)
	if recAccept.Code != http.StatusOK {
		t.Fatalf("AC02 aceptación de relevo por Walter esperaba 200, obtenido %d: %s", recAccept.Code, recAccept.Body.String())
	}

	// 7. Verificar que Walter es el nuevo titular, Jhonathan es respaldo, y la autoría histórica de prueba y log es INTACTA
	reqDet := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/"+tid, nil)
	reqDet.Header.Set("Authorization", "Bearer "+walterTok)
	recDet := httptest.NewRecorder()
	mux.ServeHTTP(recDet, reqDet)
	var det struct {
		Data          models.WorkOrder             `json:"data"`
		Interventions []models.Intervention        `json:"interventions"`
		Attachments   []models.Attachment          `json:"attachments"`
		Assignments   []models.WorkOrderAssignment `json:"assignments"`
	}
	_ = json.Unmarshal(recDet.Body.Bytes(), &det)
	if det.Data.PrimaryAssigneeID == nil || *det.Data.PrimaryAssigneeID != walterUser.ID {
		t.Fatalf("nuevo titular esperado Walter (%d), obtenido %v", walterUser.ID, det.Data.PrimaryAssigneeID)
	}
	if det.Data.BackupAssigneeID == nil || *det.Data.BackupAssigneeID != jhonUser.ID {
		t.Fatalf("respaldo esperado Jhonathan (%d), obtenido %v", jhonUser.ID, det.Data.BackupAssigneeID)
	}
	if len(det.Interventions) != 1 || det.Interventions[0].AuthorID != jhonUser.ID {
		t.Fatalf("autoría histórica de Jhonathan en la prueba debe permanecer intacta")
	}
	if len(det.Interventions[0].Attachments) != 1 || det.Interventions[0].Attachments[0].UploadedBy != jhonUser.ID {
		t.Fatalf("evidencia log de Jhonathan debe permanecer intacta y accesible para Walter")
	}
	if len(det.Assignments) != 1 || det.Assignments[0].Status != "accepted" || det.Assignments[0].PendingTools == "" || det.Assignments[0].EquipmentConditions == "" {
		t.Fatalf("registro de relevo aceptado incompleto: %+v", det.Assignments)
	}
}

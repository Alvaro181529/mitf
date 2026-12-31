package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"mitfv2/internal/database"
	"mitfv2/models"
	"mitfv2/services"
)

func setupUS30TestMux(t *testing.T) (*http.ServeMux, *database.MemoryFieldServiceRepository) {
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
	mux.HandleFunc("/api/v1/guides", ticketsH.GuidesRouter)
	mux.HandleFunc("/api/v1/guides/", ticketsH.GuidesRouter)
	mux.HandleFunc("/api/v1/notifications", ticketsH.NotificationsRouter)
	mux.HandleFunc("/api/v1/audit-events", authH.RequirePermission(models.PermAuditRead, authH.AuditEventsHandler))
	return mux, repo
}

// TestUS30_VersionedGuidesWorkflowSearchImmutabilityAndRBAC_AC06 valida:
// - CRUD y flujo Borrador -> En revisión -> Validado -> Archivado
// - RBAC: externo 403 en lectura; campo 403 al validar; Walter/Daniel/Manuel validan
// - Búsqueda por fabricante, modelo, código y síntoma (excluyendo archivadas por defecto)
// - Inmutabilidad: PATCH sobre versión validada retorna 409; nueva revisión preserva la anterior
func TestUS30_VersionedGuidesWorkflowSearchImmutabilityAndRBAC_AC06(t *testing.T) {
	mux, _ := setupUS30TestMux(t)

	jhonTok, _ := loginTestUser(t, mux, "jhonathan", "Signa2026!")
	walterTok, _ := loginTestUser(t, mux, "walter", "Signa2026!")
	extTok, _ := loginTestUser(t, mux, "servitronic", "Externo2026!")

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

	// 1. Externo recibe 403 en biblioteca técnica
	if rec := doReq(http.MethodGet, "/api/v1/guides", extTok, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("externo listar guías esperaba 403, obtenido %d", rec.Code)
	}

	// 2. Verificar seed inicial (5 guías validadas) y búsqueda por código Ermes
	recSeed := doReq(http.MethodGet, "/api/v1/guides?code=260134640", jhonTok, nil)
	if recSeed.Code != http.StatusOK {
		t.Fatalf("GET guides por código esperaba 200, obtenido %d", recSeed.Code)
	}
	var seedResp struct {
		Total int                     `json:"total"`
		Data  []models.TechnicalGuide `json:"data"`
	}
	_ = json.Unmarshal(recSeed.Body.Bytes(), &seedResp)
	if seedResp.Total != 1 || seedResp.Data[0].ReferenceCode != "GUI-CT-CLUTCH-02" {
		t.Fatalf("búsqueda por código 260134640 inesperada: total=%d", seedResp.Total)
	}

	// 3. Jhonathan crea guía Philips Ingenuity en estado Borrador (rev. 1)
	recCreate := doReq(http.MethodPost, "/api/v1/guides", jhonTok, map[string]interface{}{
		"reference_code":       "GUI-PH-ING-09",
		"manufacturer":         "Philips",
		"model":                "Ingenuity 128",
		"modality":             "CT",
		"subsystem":            "Colimador / Servo A",
		"fault_codes":          []string{"PH-COL-09", "PH-ENC-12"},
		"symptom":              "Error de posicionamiento de colimador en arranque de escaneo",
		"scope":                "Diagnóstico y calibración de colimador Philips Ingenuity 128",
		"safety_prerequisites": "Bloqueo de emisión RX antes de abrir cubierta lateral",
		"tools_required":       "Multímetro, consola de servicio Philips",
		"manual_reference":     "Philips Ingenuity Service Manual Rev. 12 p. 214",
		"confirmed_solution":   "Limpiar encoder óptico y recalibrar referencia cero",
		"steps": []map[string]interface{}{
			{"title": "Verificar alimentación 24V", "instruction": "Medir 24V en driver de colimador", "expected_result": "24.0V +/- 0.5V"},
			{"title": "Limpiar sensor óptico", "instruction": "Retirar polvo en disco encoder", "expected_result": "Señal limpia"},
			{"title": "Ejecutar prueba de recorrido", "instruction": "Correr rutina de homing desde servicio", "expected_result": "Homing OK sin PH-COL-09"},
			{"title": "Validar con fantoma", "instruction": "Escaneo helicoidal de prueba", "expected_result": "Sin errores"},
		},
	})
	if recCreate.Code != http.StatusCreated {
		t.Fatalf("crear guía esperaba 201, obtenido %d: %s", recCreate.Code, recCreate.Body.String())
	}
	var createResp struct {
		Data models.TechnicalGuide `json:"data"`
	}
	_ = json.Unmarshal(recCreate.Body.Bytes(), &createResp)
	gid := strconv.FormatInt(createResp.Data.ID, 10)
	ver1ID := strconv.FormatInt(createResp.Data.CurrentVersion.ID, 10)
	if createResp.Data.LatestStatus != "borrador" || createResp.Data.LatestRevision != 1 {
		t.Fatalf("guía nueva debía estar en borrador rev.1, obtenido %s rev.%d", createResp.Data.LatestStatus, createResp.Data.LatestRevision)
	}

	// 4. Editar borrador (200) -> enviar a en_revision (200) -> Jhonathan NO puede validar (403) -> Walter SÍ valida (200)
	if rec := doReq(http.MethodPatch, "/api/v1/guides/"+gid+"/versions/"+ver1ID, jhonTok, map[string]interface{}{
		"confirmed_solution": "Limpiar encoder óptico, verificar 24V y recalibrar cero",
	}); rec.Code != http.StatusOK {
		t.Fatalf("editar borrador esperaba 200, obtenido %d: %s", rec.Code, rec.Body.String())
	}
	if rec := doReq(http.MethodPost, "/api/v1/guides/"+gid+"/versions/"+ver1ID+"/transition", jhonTok, map[string]interface{}{
		"to_status": "en_revision",
	}); rec.Code != http.StatusOK {
		t.Fatalf("enviar a revisión esperaba 200, obtenido %d: %s", rec.Code, rec.Body.String())
	}
	if rec := doReq(http.MethodPost, "/api/v1/guides/"+gid+"/versions/"+ver1ID+"/transition", jhonTok, map[string]interface{}{
		"to_status": "validado",
	}); rec.Code != http.StatusForbidden {
		t.Fatalf("campo validar guía debía retornar 403, obtenido %d", rec.Code)
	}
	recVal := doReq(http.MethodPost, "/api/v1/guides/"+gid+"/versions/"+ver1ID+"/transition", walterTok, map[string]interface{}{
		"to_status":    "validado",
		"review_notes": "Verificado contra manual oficial Philips y probado en campo.",
	})
	if recVal.Code != http.StatusOK {
		t.Fatalf("Walter validar guía esperaba 200, obtenido %d: %s", recVal.Code, recVal.Body.String())
	}

	// 5. AC06: Guía validada disponible por modelo/fabricante/síntoma
	recSearch := doReq(http.MethodGet, "/api/v1/guides?manufacturer=Philips&model=Ingenuity&symptom=colimador&status=validado", jhonTok, nil)
	var searchResp struct {
		Total int                     `json:"total"`
		Data  []models.TechnicalGuide `json:"data"`
	}
	_ = json.Unmarshal(recSearch.Body.Bytes(), &searchResp)
	if searchResp.Total != 1 || searchResp.Data[0].ReferenceCode != "GUI-PH-ING-09" {
		t.Fatalf("guía validada debía aparecer por modelo/síntoma, obtenido %d", searchResp.Total)
	}

	// 6. Inmutabilidad: editar rev. 1 validada -> 409 Conflict; crear rev. 2 conserva rev. 1 intacta
	if rec := doReq(http.MethodPatch, "/api/v1/guides/"+gid+"/versions/"+ver1ID, jhonTok, map[string]interface{}{
		"confirmed_solution": "Intento de alterar versión validada",
	}); rec.Code != http.StatusConflict {
		t.Fatalf("editar guía validada debía retornar 409 Conflict, obtenido %d: %s", rec.Code, rec.Body.String())
	}

	recRev2 := doReq(http.MethodPost, "/api/v1/guides/"+gid+"/versions", jhonTok, map[string]interface{}{
		"confirmed_solution": "Procedimiento actualizado rev. 2 con medición de temperatura de servo",
	})
	if recRev2.Code != http.StatusCreated {
		t.Fatalf("crear rev. 2 esperaba 201, obtenido %d: %s", recRev2.Code, recRev2.Body.String())
	}
	var rev2Resp struct {
		Version models.GuideVersion   `json:"version"`
		Guide   models.TechnicalGuide `json:"guide"`
	}
	_ = json.Unmarshal(recRev2.Body.Bytes(), &rev2Resp)
	if rev2Resp.Version.Revision != 2 || rev2Resp.Version.Status != "borrador" || len(rev2Resp.Guide.Versions) != 2 {
		t.Fatalf("rev. 2 inesperada: rev=%d status=%s totalVersions=%d", rev2Resp.Version.Revision, rev2Resp.Version.Status, len(rev2Resp.Guide.Versions))
	}

	// Archivar rev. 2 -> excluida de listado activo por defecto, visible con include_archived=true
	ver2ID := strconv.FormatInt(rev2Resp.Version.ID, 10)
	if rec := doReq(http.MethodPost, "/api/v1/guides/"+gid+"/versions/"+ver2ID+"/transition", walterTok, map[string]interface{}{
		"to_status":    "archivado",
		"review_notes": "Borrador descartado; se mantiene rev. 1.",
	}); rec.Code != http.StatusOK {
		t.Fatalf("archivar rev. 2 esperaba 200, obtenido %d: %s", rec.Code, rec.Body.String())
	}
	recHidden := doReq(http.MethodGet, "/api/v1/guides?code=GUI-PH-ING-09", jhonTok, nil)
	var hiddenResp struct {
		Total int `json:"total"`
	}
	_ = json.Unmarshal(recHidden.Body.Bytes(), &hiddenResp)
	if hiddenResp.Total != 0 {
		t.Fatalf("guía con última revisión archivada no debía sugerirse por defecto, obtenido %d", hiddenResp.Total)
	}
	recWithArch := doReq(http.MethodGet, "/api/v1/guides?code=GUI-PH-ING-09&include_archived=true", jhonTok, nil)
	var withArchResp struct {
		Total int `json:"total"`
	}
	_ = json.Unmarshal(recWithArch.Body.Bytes(), &withArchResp)
	if withArchResp.Total != 1 {
		t.Fatalf("guía archivada debía preservarse con include_archived=true, obtenido %d", withArchResp.Total)
	}
}

// TestUS30_ImmutableGuideLinkStepOutcomesAndStrictCloseAC06 valida:
// - Cierre con verificación pero SIN guía vinculada ni borrador pendiente -> 422 rechazado (AC06)
// - Vinculación inmutable de versión de guía a una OT + 4 resultados por paso (confirmado / no_conforme / inconcluso / no_aplicable)
// - Cierre exitoso con verificación + guía vinculada (OT 1) y con verificación + create_pending_draft=true (OT 2)
func TestUS30_ImmutableGuideLinkStepOutcomesAndStrictCloseAC06(t *testing.T) {
	mux, repo := setupUS30TestMux(t)

	jhonTok, _ := loginTestUser(t, mux, "jhonathan", "Signa2026!")
	manuelTok, _ := loginTestUser(t, mux, "manuel", "Signa2026!")
	jhonUser, _ := repo.GetUserByIdentifier("jhonathan")
	walterUser, _ := repo.GetUserByIdentifier("walter")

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

	// Obtener guía validada sembrada (GUI-CT-CLUTCH-02, rev. 1)
	recG := doReq(http.MethodGet, "/api/v1/guides?code=GUI-CT-CLUTCH-02", jhonTok, nil)
	var gList struct {
		Data []models.TechnicalGuide `json:"data"`
	}
	_ = json.Unmarshal(recG.Body.Bytes(), &gList)
	guideID := gList.Data[0].ID
	guideVer1ID := gList.Data[0].CurrentVersion.ID

	prepareVerifiedTicket := func(uuid string) (string, int) {
		recWO := doReq(http.MethodPost, "/api/v1/tickets", jhonTok, map[string]interface{}{
			"operation_uuid":      uuid,
			"asset_id":            1,
			"title":               "Cierre controlado AC06 " + uuid,
			"priority":            "P2",
			"primary_assignee_id": jhonUser.ID,
			"backup_assignee_id":  walterUser.ID,
		})
		var woResp struct {
			Data models.WorkOrder `json:"data"`
		}
		_ = json.Unmarshal(recWO.Body.Bytes(), &woResp)
		tid := strconv.FormatInt(woResp.Data.ID, 10)
		// asignada (v1) -> en_diagnostico (v2) -> en_ejecucion (v3) -> en_verificacion (v4)
		_ = doReq(http.MethodPost, "/api/v1/tickets/"+tid+"/transitions", jhonTok, map[string]interface{}{"to_status": "en_diagnostico", "version": 1})
		_ = doReq(http.MethodPost, "/api/v1/tickets/"+tid+"/transitions", jhonTok, map[string]interface{}{"to_status": "en_ejecucion", "version": 2})
		_ = doReq(http.MethodPost, "/api/v1/tickets/"+tid+"/transitions", jhonTok, map[string]interface{}{"to_status": "en_verificacion", "version": 3})
		// Registrar intervención de verificación (v5)
		recV := doReq(http.MethodPost, "/api/v1/tickets/"+tid+"/interventions", jhonTok, map[string]interface{}{
			"operation_uuid":         uuid + "-verif",
			"type":                   "verificacion",
			"description":            "Verificación física en sala completada sin fallos.",
			"result":                 "Conforme",
			"evidence_justification": "Verificación registrada con equipo biomédico en consola",
		})
		if recV.Code != http.StatusCreated {
			t.Fatalf("verificación esperaba 201, obtenido %d: %s", recV.Code, recV.Body.String())
		}
		return tid, 5
	}

	// 1. OT #1: intentar cerrar con verificación pero SIN guía vinculada ni borrador -> 422 RECHAZADO (AC06)
	tid1, ver1 := prepareVerifiedTicket("us30-ac06-wo1")
	recCloseFail := doReq(http.MethodPost, "/api/v1/tickets/"+tid1+"/transitions", manuelTok, map[string]interface{}{
		"to_status": "cerrada",
		"version":   ver1,
	})
	if recCloseFail.Code != http.StatusUnprocessableEntity {
		t.Fatalf("AC06 cierre sin guía/borrador debía ser rechazado con 422, obtenido %d: %s", recCloseFail.Code, recCloseFail.Body.String())
	}

	// 2. Vincular guía rev. 1 a OT #1 y registrar resultados de pasos (confirmado, no_conforme, no_aplicable)
	recLink := doReq(http.MethodPost, "/api/v1/tickets/"+tid1+"/guides", jhonTok, map[string]interface{}{
		"guide_version_id": guideVer1ID,
	})
	if recLink.Code != http.StatusCreated {
		t.Fatalf("vincular guía esperaba 201, obtenido %d: %s", recLink.Code, recLink.Body.String())
	}
	gvStr := strconv.FormatInt(guideVer1ID, 10)
	if rec := doReq(http.MethodPost, "/api/v1/tickets/"+tid1+"/guides/"+gvStr+"/steps/1", jhonTok, map[string]interface{}{
		"outcome": "confirmado",
		"notes":   "Resistencia de bobina 18.4 Ohms dentro de rango",
	}); rec.Code != http.StatusOK {
		t.Fatalf("paso 1 confirmado esperaba 200, obtenido %d: %s", rec.Code, rec.Body.String())
	}
	// no_conforme sin justificación -> 400; con justificación -> 200
	if rec := doReq(http.MethodPost, "/api/v1/tickets/"+tid1+"/guides/"+gvStr+"/steps/2", jhonTok, map[string]interface{}{
		"outcome": "no_conforme",
	}); rec.Code != http.StatusBadRequest {
		t.Fatalf("paso 2 no_conforme sin notas esperaba 400, obtenido %d", rec.Code)
	}
	if rec := doReq(http.MethodPost, "/api/v1/tickets/"+tid1+"/guides/"+gvStr+"/steps/2", jhonTok, map[string]interface{}{
		"outcome": "no_conforme",
		"notes":   "Pin 3 del conector mostraba holgura leve; reajustado",
	}); rec.Code != http.StatusOK {
		t.Fatalf("paso 2 no_conforme con notas esperaba 200, obtenido %d: %s", rec.Code, rec.Body.String())
	}
	if rec := doReq(http.MethodPost, "/api/v1/tickets/"+tid1+"/guides/"+gvStr+"/steps/3", jhonTok, map[string]interface{}{
		"outcome": "inconcluso",
		"notes":   "Requiere observación en turno vespertino",
	}); rec.Code != http.StatusOK {
		t.Fatalf("paso 3 inconcluso esperaba 200, obtenido %d", rec.Code)
	}

	// Crear rev. 2 de la guía y verificar que OT #1 conserva inmutablemente rev. 1!
	_ = doReq(http.MethodPost, "/api/v1/guides/"+strconv.FormatInt(guideID, 10)+"/versions", jhonTok, map[string]interface{}{
		"confirmed_solution": "Nueva rev. 2 posterior a la OT",
	})
	recDet := doReq(http.MethodGet, "/api/v1/tickets/"+tid1, jhonTok, nil)
	var det struct {
		HasGuideOrDraft bool                     `json:"has_guide_or_draft"`
		LinkedGuides    []models.TicketGuideLink `json:"linked_guides"`
	}
	_ = json.Unmarshal(recDet.Body.Bytes(), &det)
	if !det.HasGuideOrDraft || len(det.LinkedGuides) != 1 || det.LinkedGuides[0].Revision != 1 {
		t.Fatalf("OT #1 debía mantener vínculo inmutable a rev. 1, obtenido: %+v", det.LinkedGuides)
	}

	// Ahora cerrar OT #1 exitosamente -> 200 OK
	if rec := doReq(http.MethodPost, "/api/v1/tickets/"+tid1+"/transitions", manuelTok, map[string]interface{}{
		"to_status": "cerrada",
		"version":   ver1,
		"reason":    "Verificada y con procedimiento GUI-CT-CLUTCH-02 rev.1 ejecutado",
	}); rec.Code != http.StatusOK {
		t.Fatalf("cierre OT #1 con guía vinculada esperaba 200, obtenido %d: %s", rec.Code, rec.Body.String())
	}

	// 3. OT #2: cerrar con verificación + create_pending_draft=true -> crea borrador automático y cierra (200)
	tid2, ver2 := prepareVerifiedTicket("us30-ac06-wo2")
	recCloseDraft := doReq(http.MethodPost, "/api/v1/tickets/"+tid2+"/transitions", manuelTok, map[string]interface{}{
		"to_status":            "cerrada",
		"version":              ver2,
		"create_pending_draft": true,
		"reason":               "Solución nueva; se asigna borrador pendiente a campo",
	})
	if recCloseDraft.Code != http.StatusOK {
		t.Fatalf("cierre OT #2 con borrador pendiente esperaba 200, obtenido %d: %s", recCloseDraft.Code, recCloseDraft.Body.String())
	}
	recDet2 := doReq(http.MethodGet, "/api/v1/tickets/"+tid2, jhonTok, nil)
	var det2 struct {
		Data            models.WorkOrder         `json:"data"`
		HasGuideOrDraft bool                     `json:"has_guide_or_draft"`
		LinkedGuides    []models.TicketGuideLink `json:"linked_guides"`
	}
	_ = json.Unmarshal(recDet2.Body.Bytes(), &det2)
	if det2.Data.Status != "cerrada" || !det2.HasGuideOrDraft || len(det2.LinkedGuides) != 1 || det2.LinkedGuides[0].GuideStatus != "borrador" {
		t.Fatalf("OT #2 debía cerrar con borrador pendiente vinculado, obtenido status=%s guides=%+v", det2.Data.Status, det2.LinkedGuides)
	}
}

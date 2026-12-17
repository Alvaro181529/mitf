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

func setupTicketsTestMux(t *testing.T) (*http.ServeMux, *database.MemoryFieldServiceRepository) {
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
	mux.HandleFunc("/api/v1/interventions/recent", authH.RequireAuth(ticketsH.RecentInterventionsHandler))
	mux.HandleFunc("/api/v1/audit-events", authH.RequirePermission(models.PermAuditRead, authH.AuditEventsHandler))
	return mux, repo
}

func TestUS22_UnifiedWorkOrdersIdempotencyAssigneesAndTelemetryOrigins(t *testing.T) {
	mux, repo := setupTicketsTestMux(t)

	jhonTok, _ := loginTestUser(t, mux, "jhonathan", "Signa2026!")
	walterUser, _ := repo.GetUserByIdentifier("walter")
	jhonUser, _ := repo.GetUserByIdentifier("jhonathan")
	extTok, _ := loginTestUser(t, mux, "servitronic", "Externo2026!")
	extUser, _ := repo.GetUserByIdentifier("servitronic")

	// 1. Titular y respaldo iguales deben ser rechazados con 400
	sameAssigneePayload, _ := json.Marshal(map[string]interface{}{
		"operation_uuid":      "uuid-invalid-assignees-001",
		"asset_id":            1,
		"title":               "Falla embrague mesa CT",
		"priority":            "P2",
		"primary_assignee_id": jhonUser.ID,
		"backup_assignee_id":  jhonUser.ID,
	})
	reqSame := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", bytes.NewReader(sameAssigneePayload))
	reqSame.Header.Set("Authorization", "Bearer "+jhonTok)
	reqSame.Header.Set("Content-Type", "application/json")
	recSame := httptest.NewRecorder()
	mux.ServeHTTP(recSame, reqSame)
	if recSame.Code != http.StatusBadRequest {
		t.Fatalf("titular==respaldo esperaba 400, obtenido %d: %s", recSame.Code, recSame.Body.String())
	}

	// 2. Prioridad inválida debe ser rechazada con 400
	badPrioPayload := `{"operation_uuid":"uuid-bad-prio","asset_id":1,"title":"Prueba","priority":"P9"}`
	reqPrio := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", strings.NewReader(badPrioPayload))
	reqPrio.Header.Set("Authorization", "Bearer "+jhonTok)
	reqPrio.Header.Set("Content-Type", "application/json")
	recPrio := httptest.NewRecorder()
	mux.ServeHTTP(recPrio, reqPrio)
	if recPrio.Code != http.StatusBadRequest {
		t.Fatalf("prioridad P9 esperaba 400, obtenido %d", recPrio.Code)
	}

	// 3. Crear OT manual desde celular con UUID idempotente, titular (Jhonathan) y respaldo (Walter) distintos -> 201
	manualPayload, _ := json.Marshal(map[string]interface{}{
		"operation_uuid":      "op-mobile-uuid-12345",
		"asset_id":            1,
		"title":               "Ruido intermitente al desplazar mesa paciente",
		"description":         "Observado en visita en sitio durante prueba de carga",
		"fault_code":          "260134640",
		"priority":            "P1",
		"operational_status":  "DOWN",
		"primary_assignee_id": jhonUser.ID,
		"backup_assignee_id":  walterUser.ID,
		"next_action":         "Medir voltaje del embrague canal 2",
	})
	reqCreate := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", bytes.NewReader(manualPayload))
	reqCreate.Header.Set("Authorization", "Bearer "+jhonTok)
	reqCreate.Header.Set("Content-Type", "application/json")
	recCreate := httptest.NewRecorder()
	mux.ServeHTTP(recCreate, reqCreate)
	if recCreate.Code != http.StatusCreated {
		t.Fatalf("POST /api/v1/tickets manual esperaba 201, obtenido %d: %s", recCreate.Code, recCreate.Body.String())
	}
	var createResp struct {
		IdempotentReplay bool             `json:"idempotent_replay"`
		Data             models.WorkOrder `json:"data"`
	}
	if err := json.Unmarshal(recCreate.Body.Bytes(), &createResp); err != nil {
		t.Fatalf("error decodificando respuesta create: %v", err)
	}
	if createResp.IdempotentReplay {
		t.Errorf("primer envío no debe marcar idempotent_replay=true")
	}
	if createResp.Data.Origin != "manual" || createResp.Data.Status != "asignada" || createResp.Data.Priority != "P1" {
		t.Errorf("datos inesperados en OT manual: origin=%s status=%s prio=%s", createResp.Data.Origin, createResp.Data.Status, createResp.Data.Priority)
	}
	if createResp.Data.AssetCode != "CT-GE-CT99-01" || createResp.Data.Manufacturer != "GE Healthcare" {
		t.Errorf("autocompletado de activo falló: code=%q mfg=%q", createResp.Data.AssetCode, createResp.Data.Manufacturer)
	}
	if createResp.Data.DueAt == nil || createResp.Data.DueAt.Location() != time.UTC {
		t.Errorf("due_at debe calcularse automáticamente en UTC para P1")
	}

	// 4. Reintento con el MISMO operation_uuid -> 200 OK con idempotent_replay=true y MISMO ID (sin duplicar)
	reqRetry := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", bytes.NewReader(manualPayload))
	reqRetry.Header.Set("Authorization", "Bearer "+jhonTok)
	reqRetry.Header.Set("Content-Type", "application/json")
	recRetry := httptest.NewRecorder()
	mux.ServeHTTP(recRetry, reqRetry)
	if recRetry.Code != http.StatusOK {
		t.Fatalf("reintento idempotente esperaba 200, obtenido %d: %s", recRetry.Code, recRetry.Body.String())
	}
	var retryResp struct {
		IdempotentReplay bool             `json:"idempotent_replay"`
		Data             models.WorkOrder `json:"data"`
	}
	_ = json.Unmarshal(recRetry.Body.Bytes(), &retryResp)
	if !retryResp.IdempotentReplay || retryResp.Data.ID != createResp.Data.ID {
		t.Fatalf("idempotencia fallida: replay=%v id=%d vs original=%d", retryResp.IdempotentReplay, retryResp.Data.ID, createResp.Data.ID)
	}

	// 5. Crear OT automática desde alerta CT (botón "Abrir OT" en Diagnóstico CT) y otra desde MRI
	ctAutoPayload, _ := json.Marshal(map[string]interface{}{
		"operation_uuid":      "op-ct-auto-001",
		"asset_id":            1,
		"origin":              "telemetry_ct",
		"source_incident_id":  "INC-PDU-JEDI-01",
		"source_file":         "gesys_ct99.log",
		"source_sha256":       "2210c4653fe7be9f",
		"title":               "Cascada Eléctrica PDU / JEDI (5 códigos)",
		"fault_code":          "260100090,260118236,260100192",
		"priority":            "P1",
		"primary_assignee_id": jhonUser.ID,
		"backup_assignee_id":  walterUser.ID,
		"external_assignee_id": extUser.ID,
		"due_at":              time.Now().UTC().Add(-1 * time.Hour).Format(time.RFC3339), // Vencida para validar KPI overdue
	})
	reqCT := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", bytes.NewReader(ctAutoPayload))
	reqCT.Header.Set("Authorization", "Bearer "+jhonTok)
	reqCT.Header.Set("Content-Type", "application/json")
	recCT := httptest.NewRecorder()
	mux.ServeHTTP(recCT, reqCT)
	if recCT.Code != http.StatusCreated {
		t.Fatalf("POST OT automática CT esperaba 201, obtenido %d: %s", recCT.Code, recCT.Body.String())
	}

	mriAutoPayload, _ := json.Marshal(map[string]interface{}{
		"operation_uuid": "op-mri-auto-001",
		"asset_id":       2,
		"origin":         "telemetry_mri",
		"source_file":    "pcft.log",
		"title":          "Paro de ventilador gabinete PCFT MRI 1.5T",
		"fault_code":     "PCFT-FAN-0",
		"priority":       "P2",
		"site":           "Sede Central SIGNA",
	})
	reqMRI := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", bytes.NewReader(mriAutoPayload))
	reqMRI.Header.Set("Authorization", "Bearer "+jhonTok)
	reqMRI.Header.Set("Content-Type", "application/json")
	recMRI := httptest.NewRecorder()
	mux.ServeHTTP(recMRI, reqMRI)
	if recMRI.Code != http.StatusCreated {
		t.Fatalf("POST OT automática MRI esperaba 201, obtenido %d: %s", recMRI.Code, recMRI.Body.String())
	}

	// 6. Listado unificado: Jhonathan ve las 3 OT (manual + telemetry_ct + telemetry_mri) sin duplicados
	reqList := httptest.NewRequest(http.MethodGet, "/api/v1/tickets", nil)
	reqList.Header.Set("Authorization", "Bearer "+jhonTok)
	recList := httptest.NewRecorder()
	mux.ServeHTTP(recList, reqList)
	if recList.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/tickets esperaba 200, obtenido %d", recList.Code)
	}
	var listResp struct {
		Total int                `json:"total"`
		Data  []models.WorkOrder `json:"data"`
	}
	_ = json.Unmarshal(recList.Body.Bytes(), &listResp)
	if listResp.Total != 3 {
		t.Fatalf("listado unificado esperaba exactamente 3 OT, obtenido %d", listResp.Total)
	}

	// 7. Aislamiento RBAC: SERVITRONIC (externo) solo ve la 1 OT asignada a él, y recibe 403 en las demás
	reqExtList := httptest.NewRequest(http.MethodGet, "/api/v1/tickets", nil)
	reqExtList.Header.Set("Authorization", "Bearer "+extTok)
	recExtList := httptest.NewRecorder()
	mux.ServeHTTP(recExtList, reqExtList)
	var extListResp struct {
		Total int                `json:"total"`
		Data  []models.WorkOrder `json:"data"`
	}
	_ = json.Unmarshal(recExtList.Body.Bytes(), &extListResp)
	if extListResp.Total != 1 || extListResp.Data[0].SourceIncidentID != "INC-PDU-JEDI-01" {
		t.Fatalf("externo solo debe ver 1 OT asignada, obtenido total=%d", extListResp.Total)
	}

	reqExtForbidden := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/"+strconv.FormatInt(createResp.Data.ID, 10), nil)
	reqExtForbidden.Header.Set("Authorization", "Bearer "+extTok)
	recExtForbidden := httptest.NewRecorder()
	mux.ServeHTTP(recExtForbidden, reqExtForbidden)
	if recExtForbidden.Code != http.StatusForbidden {
		t.Fatalf("externo en OT no asignada esperaba 403, obtenido %d", recExtForbidden.Code)
	}
}

func TestUS21_FieldHomeSummaryQuickAdvancesAndOptimisticLocking(t *testing.T) {
	mux, repo := setupTicketsTestMux(t)

	jhonTok, _ := loginTestUser(t, mux, "jhonathan", "Signa2026!")
	walterTok, _ := loginTestUser(t, mux, "walter", "Signa2026!")
	jhonUser, _ := repo.GetUserByIdentifier("jhonathan")
	walterUser, _ := repo.GetUserByIdentifier("walter")

	// Crear 1 OT crítica P1 vencida asignada a Jhonathan + Walter
	payload, _ := json.Marshal(map[string]interface{}{
		"operation_uuid":      "op-us21-summary-1",
		"asset_id":            1,
		"title":               "Fallo Filtro B abortando escaneo",
		"priority":            "P1",
		"primary_assignee_id": jhonUser.ID,
		"backup_assignee_id":  walterUser.ID,
		"due_at":              time.Now().UTC().Add(-30 * time.Minute).Format(time.RFC3339),
	})
	reqC := httptest.NewRequest(http.MethodPost, "/api/v1/tickets", bytes.NewReader(payload))
	reqC.Header.Set("Authorization", "Bearer "+jhonTok)
	reqC.Header.Set("Content-Type", "application/json")
	recC := httptest.NewRecorder()
	mux.ServeHTTP(recC, reqC)
	if recC.Code != http.StatusCreated {
		t.Fatalf("creación OT esperaba 201, obtenido %d", recC.Code)
	}
	var cResp struct {
		Data models.WorkOrder `json:"data"`
	}
	_ = json.Unmarshal(recC.Body.Bytes(), &cResp)
	woID := cResp.Data.ID

	// 1. Registrar avance rápido (<2 min) tipo "consulta" -> actualiza next_action, pasa a "en_revision" e incrementa version
	ivPayload := `{
		"type": "consulta",
		"description": "Encoder del colimador desfasado 14 pasos en prueba en sitio.",
		"result": "Inconcluso: se requiere criterio técnico de Walter/Daniel",
		"next_action": "Confirmar recalibración o reemplazo de sensor",
		"evidence_justification": "Log adjunto en revisión posterior"
	}`
	reqIv := httptest.NewRequest(http.MethodPost, "/api/v1/tickets/"+strconv.FormatInt(woID, 10)+"/interventions", strings.NewReader(ivPayload))
	reqIv.Header.Set("Authorization", "Bearer "+jhonTok)
	reqIv.Header.Set("Content-Type", "application/json")
	recIv := httptest.NewRecorder()
	mux.ServeHTTP(recIv, reqIv)
	if recIv.Code != http.StatusCreated {
		t.Fatalf("POST intervention esperaba 201, obtenido %d: %s", recIv.Code, recIv.Body.String())
	}
	var ivResp struct {
		Data      models.Intervention `json:"data"`
		WorkOrder models.WorkOrder    `json:"work_order"`
	}
	_ = json.Unmarshal(recIv.Body.Bytes(), &ivResp)
	if ivResp.WorkOrder.Status != "en_revision" || ivResp.WorkOrder.Version != 2 {
		t.Errorf("esperado status=en_revision version=2, obtenido status=%s version=%d", ivResp.WorkOrder.Status, ivResp.WorkOrder.Version)
	}
	if ivResp.WorkOrder.NextAction != "Confirmar recalibración o reemplazo de sensor" {
		t.Errorf("next_action no se sincronizó en la OT: %q", ivResp.WorkOrder.NextAction)
	}

	// 2. Consultar KPIs de pantalla Inicio (GET /api/v1/tickets/summary) desde la cuenta de Walter
	reqSum := httptest.NewRequest(http.MethodGet, "/api/v1/tickets/summary", nil)
	reqSum.Header.Set("Authorization", "Bearer "+walterTok)
	recSum := httptest.NewRecorder()
	mux.ServeHTTP(recSum, reqSum)
	if recSum.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/tickets/summary esperaba 200, obtenido %d", recSum.Code)
	}
	var sumResp struct {
		Data models.WorkOrderSummary `json:"data"`
	}
	_ = json.Unmarshal(recSum.Body.Bytes(), &sumResp)
	if sumResp.Data.MyTickets != 1 || sumResp.Data.CriticalP1 != 1 || sumResp.Data.Overdue != 1 || sumResp.Data.PendingConsultations != 1 {
		t.Errorf("KPIs Inicio inesperados: %+v", sumResp.Data)
	}

	// 3. Optimistic locking: PATCH con versión obsoleta (1 en lugar de 2) debe devolver 409 Conflict
	reqPatch := httptest.NewRequest(http.MethodPatch, "/api/v1/tickets/"+strconv.FormatInt(woID, 10), strings.NewReader(`{"version":1,"priority":"P2"}`))
	reqPatch.Header.Set("Authorization", "Bearer "+walterTok)
	reqPatch.Header.Set("Content-Type", "application/json")
	recPatch := httptest.NewRecorder()
	mux.ServeHTTP(recPatch, reqPatch)
	if recPatch.Code != http.StatusConflict {
		t.Fatalf("PATCH con versión obsoleta esperaba 409 Conflict, obtenido %d: %s", recPatch.Code, recPatch.Body.String())
	}

	// 4. Feed de avances recientes (GET /api/v1/interventions/recent) visible para Walter
	reqRecent := httptest.NewRequest(http.MethodGet, "/api/v1/interventions/recent", nil)
	reqRecent.Header.Set("Authorization", "Bearer "+walterTok)
	recRecent := httptest.NewRecorder()
	mux.ServeHTTP(recRecent, reqRecent)
	if recRecent.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/interventions/recent esperaba 200, obtenido %d", recRecent.Code)
	}
	var recentResp struct {
		Total int                   `json:"total"`
		Data  []models.Intervention `json:"data"`
	}
	_ = json.Unmarshal(recRecent.Body.Bytes(), &recentResp)
	if recentResp.Total != 1 || recentResp.Data[0].WorkOrderID != woID {
		t.Fatalf("avances recientes inesperados: total=%d", recentResp.Total)
	}
}

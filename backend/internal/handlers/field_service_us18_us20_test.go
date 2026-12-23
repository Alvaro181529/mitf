package handlers

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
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

func setupFieldServiceTestMux(t *testing.T, maxAttachmentBytes int64) (*http.ServeMux, *database.MemoryFieldServiceRepository) {
	t.Helper()
	repo := database.NewMemoryFieldServiceRepository()
	storage, err := services.NewAttachmentStorage(t.TempDir(), maxAttachmentBytes)
	if err != nil {
		t.Fatalf("NewAttachmentStorage error: %v", err)
	}
	authH := NewAuthHandler(repo)
	assetsH := NewAssetsHandler(repo, authH)
	attH := NewAttachmentsHandler(repo, storage, authH)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/auth/login", authH.LoginHandler)
	mux.HandleFunc("/api/v1/auth/logout", authH.RequireAuth(authH.LogoutHandler))
	mux.HandleFunc("/api/v1/auth/logout-all", authH.RequireAuth(authH.LogoutAllHandler))
	mux.HandleFunc("/api/v1/auth/me", authH.RequireAuth(authH.MeHandler))
	mux.HandleFunc("/api/v1/auth/rbac-matrix", authH.RequirePermission(models.PermUsersManage, authH.RBACMatrixHandler))
	mux.HandleFunc("/api/v1/users", authH.UsersRouter)
	mux.HandleFunc("/api/v1/users/", authH.UsersRouter)
	mux.HandleFunc("/api/v1/audit-events", authH.RequirePermission(models.PermAuditRead, authH.AuditEventsHandler))
	mux.HandleFunc("/api/v1/assets", assetsH.AssetsRouter)
	mux.HandleFunc("/api/v1/assets/", assetsH.AssetsRouter)
	mux.HandleFunc("/api/v1/attachments", attH.AttachmentsRouter)
	mux.HandleFunc("/api/v1/attachments/", attH.AttachmentsRouter)
	return mux, repo
}

func loginTestUser(t *testing.T, mux http.Handler, identifier, password string) (string, map[string]interface{}) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{
		"identifier": identifier,
		"password":   password,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login(%s) esperado HTTP 200, obtenido %d: %s", identifier, rec.Code, rec.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("error decodificando login: %v", err)
	}
	tok, _ := resp["token"].(string)
	if tok == "" {
		t.Fatalf("login(%s) no devolvió token", identifier)
	}
	return tok, resp
}

func TestUS18_BcryptAuthRevocableSessionsAndSixRoleRBAC(t *testing.T) {
	mux, _ := setupFieldServiceTestMux(t, 50*1024*1024)

	// 1. Contraseña incorrecta debe retornar 401
	badBody := bytes.NewBufferString(`{"identifier":"manuel","password":"WrongPassword!"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", badBody)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("contraseña incorrecta esperaba 401, obtenido %d", rec.Code)
	}

	// 2. Sin token debe retornar 401
	reqMeNoAuth := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	recMeNoAuth := httptest.NewRecorder()
	mux.ServeHTTP(recMeNoAuth, reqMeNoAuth)
	if recMeNoAuth.Code != http.StatusUnauthorized {
		t.Fatalf("/auth/me sin token esperaba 401, obtenido %d", recMeNoAuth.Code)
	}

	// 3. Login real de la cuenta maestra (superadmin) + los 6 roles y verificación de matriz RBAC en servidor
	_, masterResp := loginTestUser(t, mux, "admin", "MitfMaster2026!")
	if masterUser, ok := masterResp["user"].(map[string]interface{}); !ok || masterUser["role"] != "superadmin" {
		t.Fatalf("la cuenta maestra admin debe tener rol superadmin, obtenido: %#v", masterResp["user"])
	}
	if !models.HasPermission(models.RoleSuperAdmin, models.PermTelemetryRead) || models.HasPermission(models.RoleExterno, models.PermTelemetryRead) {
		t.Errorf("telemetry:read debe estar activo para superadmin/internos y denegado para externo")
	}
	manuelTok, manuelResp := loginTestUser(t, mux, "manuel", "Signa2026!")
	if _, hasHash := manuelResp["user"].(map[string]interface{})["password_hash"]; hasHash {
		t.Fatalf("password_hash NUNCA debe exponerse en JSON")
	}

	// Verificar matriz RBAC estricta para los 6 roles
	if !models.HasPermission(models.RoleDireccion, models.PermDecisionsApproveFinancial) {
		t.Errorf("Dirección (Manuel) debe poder aprobar decisiones económicas")
	}
	if models.HasPermission(models.RoleNivel2, models.PermDecisionsApproveFinancial) {
		t.Errorf("Nivel 2 (Daniel) NO debe autorizar gastos por defecto")
	}
	if models.HasPermission(models.RoleDesarrollo, models.PermDecisionsApproveTechnical) ||
		models.HasPermission(models.RoleDesarrollo, models.PermDecisionsApproveFinancial) {
		t.Errorf("Desarrollo (Álvaro) NO debe poder aprobar decisiones clínicas/técnicas ni económicas")
	}
	if models.HasPermission(models.RoleExterno, models.PermAssetsRead) ||
		models.HasPermission(models.RoleExterno, models.PermAttachmentsReadAll) {
		t.Errorf("Externo (SERVITRONIC) NO debe tener acceso al inventario de activos ni a todos los adjuntos")
	}

	// 4. Verificación estricta de acceso a /rbac-matrix y /users (solo superadmin, direccion, desarrollo)
	for _, tc := range []struct {
		user       string
		pass       string
		expectRBAC int
	}{
		{"admin", "MitfMaster2026!", http.StatusOK},
		{"manuel", "Signa2026!", http.StatusOK},
		{"alvaro", "Signa2026!", http.StatusOK},
		{"jhonathan", "Signa2026!", http.StatusForbidden},
		{"walter", "Signa2026!", http.StatusForbidden},
		{"daniel", "Signa2026!", http.StatusForbidden},
		{"servitronic", "Externo2026!", http.StatusForbidden},
	} {
		tok, _ := loginTestUser(t, mux, tc.user, tc.pass)
		reqR := httptest.NewRequest(http.MethodGet, "/api/v1/auth/rbac-matrix", nil)
		reqR.Header.Set("Authorization", "Bearer "+tok)
		recR := httptest.NewRecorder()
		mux.ServeHTTP(recR, reqR)
		if recR.Code != tc.expectRBAC {
			t.Errorf("GET /api/v1/auth/rbac-matrix como %s esperaba %d, obtenido %d", tc.user, tc.expectRBAC, recR.Code)
		}
	}

	// 5. SERVITRONIC (externo) recibe 403 al consultar inventario global de activos
	extTok, _ := loginTestUser(t, mux, "servitronic", "Externo2026!")
	reqExtAssets := httptest.NewRequest(http.MethodGet, "/api/v1/assets", nil)
	reqExtAssets.Header.Set("Authorization", "Bearer "+extTok)
	recExtAssets := httptest.NewRecorder()
	mux.ServeHTTP(recExtAssets, reqExtAssets)
	if recExtAssets.Code != http.StatusForbidden {
		t.Fatalf("Externo en GET /api/v1/assets esperaba 403, obtenido %d", recExtAssets.Code)
	}

	// 5. Revocación inmediata de sesión con POST /api/v1/auth/logout
	reqLogout := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	reqLogout.Header.Set("Authorization", "Bearer "+manuelTok)
	recLogout := httptest.NewRecorder()
	mux.ServeHTTP(recLogout, reqLogout)
	if recLogout.Code != http.StatusOK {
		t.Fatalf("logout esperaba 200, obtenido %d", recLogout.Code)
	}

	// Token revocado debe ser rechazado inmediatamente con 401
	reqAfterRevoke := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	reqAfterRevoke.Header.Set("Authorization", "Bearer "+manuelTok)
	recAfterRevoke := httptest.NewRecorder()
	mux.ServeHTTP(recAfterRevoke, reqAfterRevoke)
	if recAfterRevoke.Code != http.StatusUnauthorized {
		t.Fatalf("token revocado esperaba 401, obtenido %d", recAfterRevoke.Code)
	}
}

func TestUS19_AssetsCatalogServerLinkUTCAndImmutableAudit(t *testing.T) {
	mux, _ := setupFieldServiceTestMux(t, 50*1024*1024)
	alvaroTok, _ := loginTestUser(t, mux, "alvaro", "Signa2026!")

	// 1. Crear activo Philips vinculado a server_config_id=1
	createPayload := `{
		"asset_code": "CT-PH-INGENUITY-02",
		"site": "Clínica Norte",
		"client_name": "SIGNA",
		"modality": "CT",
		"manufacturer": "Philips",
		"model": "Ingenuity Core 128",
		"serial_number": "PH-2026-998",
		"operational_status": "DEGRADED",
		"server_config_id": 1,
		"location_detail": "Sala CT 2"
	}`
	reqCreate := httptest.NewRequest(http.MethodPost, "/api/v1/assets", strings.NewReader(createPayload))
	reqCreate.Header.Set("Authorization", "Bearer "+alvaroTok)
	reqCreate.Header.Set("Content-Type", "application/json")
	recCreate := httptest.NewRecorder()
	mux.ServeHTTP(recCreate, reqCreate)
	if recCreate.Code != http.StatusCreated {
		t.Fatalf("POST /api/v1/assets esperaba 201, obtenido %d: %s", recCreate.Code, recCreate.Body.String())
	}

	var createResp struct {
		Data models.Asset `json:"data"`
	}
	if err := json.Unmarshal(recCreate.Body.Bytes(), &createResp); err != nil {
		t.Fatalf("error decodificando activo: %v", err)
	}
	if createResp.Data.ServerConfigID == nil || *createResp.Data.ServerConfigID != 1 {
		t.Errorf("server_config_id esperado=1, obtenido=%v", createResp.Data.ServerConfigID)
	}
	// Verificar que created_at está en UTC (RFC3339 Z)
	if createResp.Data.CreatedAt.Location() != time.UTC {
		t.Errorf("created_at debe almacenarse en UTC, obtenido=%v", createResp.Data.CreatedAt.Location())
	}

	// 2. Filtrar activos por fabricante
	reqList := httptest.NewRequest(http.MethodGet, "/api/v1/assets?manufacturer=Philips", nil)
	reqList.Header.Set("Authorization", "Bearer "+alvaroTok)
	recList := httptest.NewRecorder()
	mux.ServeHTTP(recList, reqList)
	if recList.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/assets esperaba 200, obtenido %d", recList.Code)
	}
	var listResp struct {
		Total int            `json:"total"`
		Data  []models.Asset `json:"data"`
	}
	_ = json.Unmarshal(recList.Body.Bytes(), &listResp)
	if listResp.Total != 1 || listResp.Data[0].AssetCode != "CT-PH-INGENUITY-02" {
		t.Fatalf("filtro manufacturer=Philips inesperado: %+v", listResp)
	}

	// 3. Verificar auditoría inmutable: GET permitido, DELETE prohibido (405)
	reqAudit := httptest.NewRequest(http.MethodGet, "/api/v1/audit-events?entity_type=asset", nil)
	reqAudit.Header.Set("Authorization", "Bearer "+alvaroTok)
	recAudit := httptest.NewRecorder()
	mux.ServeHTTP(recAudit, reqAudit)
	if recAudit.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/audit-events esperaba 200, obtenido %d", recAudit.Code)
	}
	var auditResp struct {
		Total int                 `json:"total"`
		Data  []models.AuditEvent `json:"data"`
	}
	_ = json.Unmarshal(recAudit.Body.Bytes(), &auditResp)
	if auditResp.Total == 0 {
		t.Errorf("esperaba al menos 1 evento de auditoría de creación de activo")
	}

	reqAuditDel := httptest.NewRequest(http.MethodDelete, "/api/v1/audit-events", nil)
	reqAuditDel.Header.Set("Authorization", "Bearer "+alvaroTok)
	recAuditDel := httptest.NewRecorder()
	mux.ServeHTTP(recAuditDel, reqAuditDel)
	if recAuditDel.Code != http.StatusMethodNotAllowed {
		t.Errorf("DELETE en audit-events debe rechazarse con 405, obtenido %d", recAuditDel.Code)
	}
}

func buildMultipartUpload(t *testing.T, filename string, content []byte, fields map[string]string) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	fw, err := mw.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("CreateFormFile error: %v", err)
	}
	if _, err := fw.Write(content); err != nil {
		t.Fatalf("write file error: %v", err)
	}
	_ = mw.Close()
	return &buf, mw.FormDataContentType()
}

func TestUS20_PrivateAttachmentsValidationSHA256SizeAndRBAC(t *testing.T) {
	// Límite pequeño (1024 bytes) para validar rechazo 413 de forma determinista
	mux, repo := setupFieldServiceTestMux(t, 1024)

	jhonathanTok, _ := loginTestUser(t, mux, "jhonathan", "Signa2026!")
	extTok, _ := loginTestUser(t, mux, "servitronic", "Externo2026!")
	extUser, _ := repo.GetUserByIdentifier("servitronic")

	// Crear una OT asignada a SERVITRONIC para validar acceso compartido vs no compartido
	extID := extUser.ID
	woAssigned, err := repo.CreateWorkOrder(&models.WorkOrder{
		AssetID:            1,
		Origin:             "manual",
		Title:              "Falla compleja JEDI escalada a SERVITRONIC",
		Priority:           "P1",
		Status:             "escalada",
		ExternalAssigneeID: &extID,
	})
	if err != nil {
		t.Fatalf("CreateWorkOrder error: %v", err)
	}

	// 1. Subida válida (archivo log texto plano) -> 201 + SHA-256 exacto + nombre seguro
	logBytes := []byte("SR 101\nHost: Table Gantry Processor\nErmes #: 260100090\nEN 101\n")
	expectedHash := sha256.Sum256(logBytes)
	expectedHex := hex.EncodeToString(expectedHash[:])

	buf, ct := buildMultipartUpload(t, "../../evil_path/gesys_extract.log", logBytes, map[string]string{
		"work_order_id":        strconv.FormatInt(woAssigned.ID, 10),
		"asset_id":             "1",
		"shared_with_external": "false",
	})
	reqUp := httptest.NewRequest(http.MethodPost, "/api/v1/attachments", buf)
	reqUp.Header.Set("Authorization", "Bearer "+jhonathanTok)
	reqUp.Header.Set("Content-Type", ct)
	recUp := httptest.NewRecorder()
	mux.ServeHTTP(recUp, reqUp)
	if recUp.Code != http.StatusCreated {
		t.Fatalf("POST /api/v1/attachments esperaba 201, obtenido %d: %s", recUp.Code, recUp.Body.String())
	}

	var upResp struct {
		Data models.Attachment `json:"data"`
	}
	_ = json.Unmarshal(recUp.Body.Bytes(), &upResp)
	att := upResp.Data
	if att.SHA256 != expectedHex {
		t.Errorf("SHA-256 esperado=%s, obtenido=%s", expectedHex, att.SHA256)
	}
	if strings.Contains(att.OriginalName, "..") || strings.Contains(att.SafeFilename, "..") {
		t.Errorf("nombre de archivo no saneado: orig=%q safe=%q", att.OriginalName, att.SafeFilename)
	}
	if att.SafeFilename == att.OriginalName {
		t.Errorf("safe_filename debe ser un nombre seguro generado por servidor, obtenido=%q", att.SafeFilename)
	}

	// 2. Acceso público directo SIN token -> 401
	reqNoAuth := httptest.NewRequest(http.MethodGet, "/api/v1/attachments/"+att.ID+"/download", nil)
	recNoAuth := httptest.NewRecorder()
	mux.ServeHTTP(recNoAuth, reqNoAuth)
	if recNoAuth.Code != http.StatusUnauthorized {
		t.Fatalf("descarga sin autenticación esperaba 401, obtenido %d", recNoAuth.Code)
	}

	// 3. Externo (SERVITRONIC) NO puede acceder a adjunto NO compartido (shared_with_external=false) -> 403
	reqExtDenied := httptest.NewRequest(http.MethodGet, "/api/v1/attachments/"+att.ID+"/download", nil)
	reqExtDenied.Header.Set("Authorization", "Bearer "+extTok)
	recExtDenied := httptest.NewRecorder()
	mux.ServeHTTP(recExtDenied, reqExtDenied)
	if recExtDenied.Code != http.StatusForbidden {
		t.Fatalf("externo sobre adjunto privado no compartido esperaba 403, obtenido %d", recExtDenied.Code)
	}

	// 4. Autorizar explícitamente compartir evidencia con externo -> ahora SERVITRONIC recibe 200 y bytes idénticos
	reqShare := httptest.NewRequest(http.MethodPatch, "/api/v1/attachments/"+att.ID+"/sharing", strings.NewReader(`{"shared_with_external":true}`))
	reqShare.Header.Set("Authorization", "Bearer "+jhonathanTok)
	reqShare.Header.Set("Content-Type", "application/json")
	recShare := httptest.NewRecorder()
	mux.ServeHTTP(recShare, reqShare)
	if recShare.Code != http.StatusOK {
		t.Fatalf("PATCH sharing esperaba 200, obtenido %d", recShare.Code)
	}

	reqExtOK := httptest.NewRequest(http.MethodGet, "/api/v1/attachments/"+att.ID+"/download", nil)
	reqExtOK.Header.Set("Authorization", "Bearer "+extTok)
	recExtOK := httptest.NewRecorder()
	mux.ServeHTTP(recExtOK, reqExtOK)
	if recExtOK.Code != http.StatusOK {
		t.Fatalf("externo sobre adjunto compartido esperaba 200, obtenido %d: %s", recExtOK.Code, recExtOK.Body.String())
	}
	downloaded, _ := io.ReadAll(recExtOK.Body)
	if !bytes.Equal(downloaded, logBytes) {
		t.Errorf("contenido descargado difiere del original")
	}
	if recExtOK.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("cabecera X-Content-Type-Options: nosniff faltante")
	}
	if !strings.Contains(recExtOK.Header().Get("Cache-Control"), "no-store") {
		t.Errorf("cabecera Cache-Control private, no-store faltante")
	}

	// 5. Rechazo de contenido peligroso HTML disfrazado como .png -> 415
	evilBuf, evilCT := buildMultipartUpload(t, "fake_photo.png", []byte("<html><script>alert(1)</script></html>"), nil)
	reqEvil := httptest.NewRequest(http.MethodPost, "/api/v1/attachments", evilBuf)
	reqEvil.Header.Set("Authorization", "Bearer "+jhonathanTok)
	reqEvil.Header.Set("Content-Type", evilCT)
	recEvil := httptest.NewRecorder()
	mux.ServeHTTP(recEvil, reqEvil)
	if recEvil.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("HTML disfrazado como PNG esperaba 415, obtenido %d: %s", recEvil.Code, recEvil.Body.String())
	}

	// 6. Rechazo de archivo que supera el tamaño máximo configurado (1024 B) -> 413
	bigBytes := bytes.Repeat([]byte("A"), 2048)
	bigBuf, bigCT := buildMultipartUpload(t, "oversize.log", bigBytes, nil)
	reqBig := httptest.NewRequest(http.MethodPost, "/api/v1/attachments", bigBuf)
	reqBig.Header.Set("Authorization", "Bearer "+jhonathanTok)
	reqBig.Header.Set("Content-Type", bigCT)
	recBig := httptest.NewRecorder()
	mux.ServeHTTP(recBig, reqBig)
	if recBig.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("archivo que supera límite esperaba 413, obtenido %d: %s", recBig.Code, recBig.Body.String())
	}
}

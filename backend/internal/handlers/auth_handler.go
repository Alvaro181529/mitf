package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"mitfv2/config"
	"mitfv2/internal/database"
	"mitfv2/models"
)

type authContextKey struct{}

const SessionCookieName = "mitf_session"

// AuthContext almacena el usuario autenticado y la sesión activa en el contexto HTTP.
type AuthContext struct {
	User      *models.User
	Session   *models.UserSession
	TokenHash string
}

// GetAuthContext recupera la identidad autenticada desde el contexto de la petición.
func GetAuthContext(r *http.Request) *AuthContext {
	v, _ := r.Context().Value(authContextKey{}).(*AuthContext)
	return v
}

// AuthHandler gestiona autenticación real (bcrypt), sesiones revocables, RBAC y auditoría (US-18 / US-19).
type AuthHandler struct {
	repo database.FieldServiceRepository
}

func NewAuthHandler(repo database.FieldServiceRepository) *AuthHandler {
	return &AuthHandler{repo: repo}
}

// extractSessionToken lee el token Bearer del header Authorization o la cookie HttpOnly.
func extractSessionToken(r *http.Request) string {
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		return strings.TrimSpace(authHeader[7:])
	}
	if cookie, err := r.Cookie(SessionCookieName); err == nil && strings.TrimSpace(cookie.Value) != "" {
		return strings.TrimSpace(cookie.Value)
	}
	return ""
}

func clientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// RequireAuth middleware: exige sesión válida y no revocada.
func (h *AuthHandler) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rawToken := extractSessionToken(r)
		if rawToken == "" {
			sendJSON(w, http.StatusUnauthorized, map[string]interface{}{
				"error": "Autenticación requerida: proporcione un token de sesión válido",
			})
			return
		}
		tokenHash := database.HashSessionToken(rawToken)
		sess, user, err := h.repo.GetActiveSessionByTokenHash(tokenHash)
		if err != nil {
			sendJSON(w, http.StatusUnauthorized, map[string]interface{}{
				"error": "Sesión inválida, expirada o revocada",
			})
			return
		}
		ctx := context.WithValue(r.Context(), authContextKey{}, &AuthContext{
			User:      user,
			Session:   sess,
			TokenHash: tokenHash,
		})
		next(w, r.WithContext(ctx))
	}
}

// RequirePermission middleware: valida en servidor que el rol autenticado posea el permiso.
func (h *AuthHandler) RequirePermission(perm models.Permission, next http.HandlerFunc) http.HandlerFunc {
	return h.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		ac := GetAuthContext(r)
		if ac == nil || ac.User == nil || !models.HasPermission(ac.User.Role, perm) {
			sendJSON(w, http.StatusForbidden, map[string]interface{}{
				"error":               "Acceso denegado: su rol no tiene autorización para esta operación",
				"required_permission": string(perm),
				"role":                string(ac.User.Role),
			})
			return
		}
		next(w, r)
	})
}

func (h *AuthHandler) recordAudit(r *http.Request, actor *models.User, entityType, entityID, action string, changes map[string]interface{}) {
	ev := &models.AuditEvent{
		EntityType: entityType,
		EntityID:   entityID,
		Action:     action,
		Changes:    changes,
		IPAddress:  clientIP(r),
	}
	if actor != nil {
		id := actor.ID
		ev.ActorUserID = &id
		ev.ActorUsername = actor.Username
		ev.ActorRole = string(actor.Role)
	}
	_ = h.repo.RecordAuditEvent(ev)
}

// POST /api/v1/auth/login
func (h *AuthHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Método no permitido; use POST"})
		return
	}

	var req struct {
		Identifier string `json:"identifier"`
		Username   string `json:"username"`
		Email      string `json:"email"`
		Password   string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Payload JSON inválido"})
		return
	}

	identifier := strings.TrimSpace(req.Identifier)
	if identifier == "" {
		identifier = strings.TrimSpace(req.Username)
	}
	if identifier == "" {
		identifier = strings.TrimSpace(req.Email)
	}
	if identifier == "" || req.Password == "" {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "Debe ingresar usuario/correo y contraseña",
		})
		return
	}

	user, err := h.repo.GetUserByIdentifier(identifier)
	if err != nil {
		h.recordAudit(r, nil, "auth_session", identifier, "login_failed", map[string]interface{}{
			"reason": "invalid_credentials",
		})
		sendJSON(w, http.StatusUnauthorized, map[string]interface{}{
			"error": "Credenciales inválidas",
		})
		return
	}

	if !user.IsActive {
		h.recordAudit(r, user, "auth_session", strconv.FormatInt(user.ID, 10), "login_blocked_inactive", map[string]interface{}{
			"username": user.Username,
		})
		sendJSON(w, http.StatusForbidden, map[string]interface{}{
			"error": "La cuenta de usuario se encuentra desactivada",
		})
		return
	}

	if !database.VerifyPassword(user.PasswordHash, req.Password) {
		h.recordAudit(r, user, "auth_session", strconv.FormatInt(user.ID, 10), "login_failed", map[string]interface{}{
			"reason": "wrong_password",
		})
		sendJSON(w, http.StatusUnauthorized, map[string]interface{}{
			"error": "Credenciales inválidas",
		})
		return
	}

	plainToken, tokenHash, err := database.GenerateOpaqueToken()
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "Error generando sesión segura"})
		return
	}

	ttlHours := config.AuthSessionTTLHours
	if ttlHours <= 0 {
		ttlHours = 24
	}
	now := time.Now().UTC()
	session := &models.UserSession{
		ID:        database.GenerateSecureID("sess"),
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: now.Add(time.Duration(ttlHours) * time.Hour),
		UserAgent: r.UserAgent(),
		IPAddress: clientIP(r),
		CreatedAt: now,
	}
	if err := h.repo.CreateSession(session); err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "Error persistiendo sesión"})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    plainToken,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  session.ExpiresAt,
	})

	h.recordAudit(r, user, "auth_session", session.ID, "login_success", map[string]interface{}{
		"role":       user.Role,
		"expires_at": session.ExpiresAt.Format(time.RFC3339),
	})

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"status":      "ok",
		"token":       plainToken,
		"session_id":  session.ID,
		"expires_at":  session.ExpiresAt.UTC().Format(time.RFC3339),
		"user":        user,
		"permissions": models.PermissionsForRole(user.Role),
	})
}

// POST /api/v1/auth/logout
func (h *AuthHandler) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Método no permitido; use POST"})
		return
	}
	ac := GetAuthContext(r)
	if ac != nil {
		_ = h.repo.RevokeSessionByTokenHash(ac.TokenHash)
		h.recordAudit(r, ac.User, "auth_session", ac.Session.ID, "logout", map[string]interface{}{
			"revoked": true,
		})
	}
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"status":  "ok",
		"message": "Sesión revocada correctamente",
	})
}

// POST /api/v1/auth/logout-all
func (h *AuthHandler) LogoutAllHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Método no permitido; use POST"})
		return
	}
	ac := GetAuthContext(r)
	revokedCount, err := h.repo.RevokeAllUserSessions(ac.User.ID)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "Error revocando sesiones"})
		return
	}
	h.recordAudit(r, ac.User, "auth_session", strconv.FormatInt(ac.User.ID, 10), "logout_all", map[string]interface{}{
		"revoked_sessions": revokedCount,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"status":           "ok",
		"revoked_sessions": revokedCount,
	})
}

// GET /api/v1/auth/me
func (h *AuthHandler) MeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Método no permitido; use GET"})
		return
	}
	ac := GetAuthContext(r)
	sessions, _ := h.repo.ListUserSessions(ac.User.ID)
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"status":      "ok",
		"user":        ac.User,
		"session":     ac.Session,
		"permissions": models.PermissionsForRole(ac.User.Role),
		"sessions":    sessions,
	})
}

// GET /api/v1/auth/rbac-matrix
func (h *AuthHandler) RBACMatrixHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Método no permitido; use GET"})
		return
	}
	ac := GetAuthContext(r)
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"status":       "ok",
		"current_role": ac.User.Role,
		"roles":        models.GetRBACMatrix(),
	})
}

// UsersRouter maneja GET/POST /api/v1/users y PATCH /api/v1/users/{id}
func (h *AuthHandler) UsersRouter(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/users")
	path = strings.Trim(path, "/")

	if path == "" {
		switch r.Method {
		case http.MethodGet:
			h.RequirePermission(models.PermUsersRead, h.listUsers)(w, r)
		case http.MethodPost:
			h.RequirePermission(models.PermUsersManage, h.createUser)(w, r)
		default:
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Método no permitido"})
		}
		return
	}

	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil || id <= 0 {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "ID de usuario inválido"})
		return
	}

	switch r.Method {
	case http.MethodPatch, http.MethodPut:
		h.RequirePermission(models.PermUsersManage, func(w http.ResponseWriter, r *http.Request) {
			h.updateUser(w, r, id)
		})(w, r)
	default:
		sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Método no permitido"})
	}
}

func (h *AuthHandler) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.repo.ListUsers()
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"status": "ok",
		"total":  len(users),
		"data":   users,
	})
}

func (h *AuthHandler) createUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username     string `json:"username"`
		Email        string `json:"email"`
		FullName     string `json:"full_name"`
		Role         string `json:"role"`
		Organization string `json:"organization"`
		Password     string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON inválido"})
		return
	}

	role := models.NormalizeRole(req.Role)
	if !models.IsValidRole(role) {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "Rol inválido; roles permitidos: direccion, campo, continuidad, nivel2, desarrollo, externo",
		})
		return
	}
	if strings.TrimSpace(req.Username) == "" || strings.TrimSpace(req.Email) == "" || strings.TrimSpace(req.FullName) == "" {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "username, email y full_name son obligatorios",
		})
		return
	}

	hash, err := database.HashPassword(req.Password)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
		return
	}
	org := strings.TrimSpace(req.Organization)
	if org == "" {
		org = "SIGNA"
	}

	created, err := h.repo.CreateUser(&models.User{
		Username:     req.Username,
		Email:        req.Email,
		FullName:     req.FullName,
		Role:         role,
		Organization: org,
		PasswordHash: hash,
		IsActive:     true,
	})
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, database.ErrDuplicate) {
			status = http.StatusConflict
		}
		sendJSON(w, status, map[string]interface{}{"error": err.Error()})
		return
	}

	ac := GetAuthContext(r)
	h.recordAudit(r, ac.User, "user", strconv.FormatInt(created.ID, 10), "user_created", map[string]interface{}{
		"username":     created.Username,
		"role":         created.Role,
		"organization": created.Organization,
	})

	sendJSON(w, http.StatusCreated, map[string]interface{}{
		"status": "ok",
		"data":   created,
	})
}

func (h *AuthHandler) updateUser(w http.ResponseWriter, r *http.Request, id int64) {
	var req struct {
		FullName     string `json:"full_name"`
		Role         string `json:"role"`
		Organization string `json:"organization"`
		IsActive     *bool  `json:"is_active"`
		Password     string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON inválido"})
		return
	}

	var role models.UserRole
	if strings.TrimSpace(req.Role) != "" {
		role = models.NormalizeRole(req.Role)
		if !models.IsValidRole(role) {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Rol inválido"})
			return
		}
	}

	var newHash string
	if req.Password != "" {
		var err error
		newHash, err = database.HashPassword(req.Password)
		if err != nil {
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
			return
		}
	}

	updated, err := h.repo.UpdateUser(id, req.FullName, role, req.Organization, req.IsActive, newHash)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, database.ErrNotFound) {
			status = http.StatusNotFound
		}
		sendJSON(w, status, map[string]interface{}{"error": err.Error()})
		return
	}

	// Si se desactiva la cuenta, revocar inmediatamente todas sus sesiones activas
	if req.IsActive != nil && !*req.IsActive {
		_, _ = h.repo.RevokeAllUserSessions(id)
	}

	ac := GetAuthContext(r)
	h.recordAudit(r, ac.User, "user", strconv.FormatInt(id, 10), "user_updated", map[string]interface{}{
		"role":             updated.Role,
		"is_active":        updated.IsActive,
		"password_changed": newHash != "",
	})

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"status": "ok",
		"data":   updated,
	})
}

// GET /api/v1/audit-events (solo lectura, sin eliminación)
func (h *AuthHandler) AuditEventsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{
			"error": "Los registros de auditoría son inmutables (solo lectura GET)",
		})
		return
	}
	limit := 50
	if lStr := r.URL.Query().Get("limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 && l <= 200 {
			limit = l
		}
	}
	events, err := h.repo.ListAuditEvents(database.AuditFilter{
		EntityType: r.URL.Query().Get("entity_type"),
		EntityID:   r.URL.Query().Get("entity_id"),
		Action:     r.URL.Query().Get("action"),
		Limit:      limit,
	})
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"status": "ok",
		"total":  len(events),
		"data":   events,
	})
}

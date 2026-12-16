package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"mitfv2/internal/database"
	"mitfv2/models"
)

// AssetsHandler gestiona el catálogo relacional de Activos médicos (US-19) protegido por RBAC (US-18).
type AssetsHandler struct {
	repo database.FieldServiceRepository
	auth *AuthHandler
}

func NewAssetsHandler(repo database.FieldServiceRepository, auth *AuthHandler) *AssetsHandler {
	return &AssetsHandler{repo: repo, auth: auth}
}

// AssetsRouter enruta /api/v1/assets y /api/v1/assets/{id}
func (h *AssetsHandler) AssetsRouter(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/assets")
	path = strings.TrimPrefix(path, "/api/assets")
	path = strings.Trim(path, "/")

	if path == "" {
		switch r.Method {
		case http.MethodGet:
			h.auth.RequirePermission(models.PermAssetsRead, h.listAssets)(w, r)
		case http.MethodPost:
			h.auth.RequirePermission(models.PermAssetsWrite, h.createAsset)(w, r)
		default:
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Método no permitido"})
		}
		return
	}

	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil || id <= 0 {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "ID de activo inválido"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.auth.RequirePermission(models.PermAssetsRead, func(w http.ResponseWriter, r *http.Request) {
			h.getAsset(w, r, id)
		})(w, r)
	case http.MethodPatch, http.MethodPut:
		h.auth.RequirePermission(models.PermAssetsWrite, func(w http.ResponseWriter, r *http.Request) {
			h.updateAsset(w, r, id)
		})(w, r)
	default:
		sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Método no permitido"})
	}
}

func (h *AssetsHandler) listAssets(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := database.AssetFilter{
		Modality:     q.Get("modality"),
		Manufacturer: q.Get("manufacturer"),
		Site:         q.Get("site"),
		Status:       q.Get("status"),
		Search:       q.Get("search"),
	}
	if sStr := strings.TrimSpace(q.Get("server_config_id")); sStr != "" {
		if sid, err := strconv.ParseInt(sStr, 10, 64); err == nil && sid > 0 {
			filter.ServerConfigID = &sid
		}
	}

	assets, err := h.repo.ListAssets(filter)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"status": "ok",
		"total":  len(assets),
		"data":   assets,
	})
}

func (h *AssetsHandler) getAsset(w http.ResponseWriter, r *http.Request, id int64) {
	asset, err := h.repo.GetAssetByID(id)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, database.ErrNotFound) {
			status = http.StatusNotFound
		}
		sendJSON(w, status, map[string]interface{}{"error": err.Error()})
		return
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"status": "ok",
		"data":   asset,
	})
}

func (h *AssetsHandler) createAsset(w http.ResponseWriter, r *http.Request) {
	var req models.Asset
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Payload JSON inválido"})
		return
	}

	if strings.TrimSpace(req.AssetCode) == "" || strings.TrimSpace(req.Site) == "" ||
		strings.TrimSpace(req.Manufacturer) == "" || strings.TrimSpace(req.Model) == "" {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "asset_code, site, manufacturer y model son obligatorios",
		})
		return
	}
	if strings.TrimSpace(req.Modality) == "" {
		req.Modality = "CT"
	}
	if strings.TrimSpace(req.ClientName) == "" {
		req.ClientName = "SIGNA"
	}

	ac := GetAuthContext(r)
	uid := ac.User.ID
	req.CreatedBy = &uid
	req.IsActive = true

	created, err := h.repo.CreateAsset(&req)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, database.ErrDuplicate) {
			status = http.StatusConflict
		}
		sendJSON(w, status, map[string]interface{}{"error": err.Error()})
		return
	}

	h.auth.recordAudit(r, ac.User, "asset", strconv.FormatInt(created.ID, 10), "asset_created", map[string]interface{}{
		"asset_code":       created.AssetCode,
		"modality":         created.Modality,
		"manufacturer":     created.Manufacturer,
		"model":            created.Model,
		"server_config_id": created.ServerConfigID,
	})

	sendJSON(w, http.StatusCreated, map[string]interface{}{
		"status": "ok",
		"data":   created,
	})
}

func (h *AssetsHandler) updateAsset(w http.ResponseWriter, r *http.Request, id int64) {
	var patch models.Asset
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Payload JSON inválido"})
		return
	}

	updated, err := h.repo.UpdateAsset(id, &patch)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, database.ErrNotFound) {
			status = http.StatusNotFound
		}
		sendJSON(w, status, map[string]interface{}{"error": err.Error()})
		return
	}

	ac := GetAuthContext(r)
	h.auth.recordAudit(r, ac.User, "asset", strconv.FormatInt(updated.ID, 10), "asset_updated", map[string]interface{}{
		"operational_status": updated.OperationalStatus,
		"server_config_id":   updated.ServerConfigID,
		"site":               updated.Site,
	})

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"status": "ok",
		"data":   updated,
	})
}

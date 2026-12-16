package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"mitfv2/internal/database"
	"mitfv2/models"
	"mitfv2/services"
)

// AttachmentsHandler gestiona carga y acceso privado a evidencias con validación MIME, límite de tamaño y RBAC (US-20).
type AttachmentsHandler struct {
	repo    database.FieldServiceRepository
	storage *services.AttachmentStorage
	auth    *AuthHandler
}

func NewAttachmentsHandler(repo database.FieldServiceRepository, storage *services.AttachmentStorage, auth *AuthHandler) *AttachmentsHandler {
	return &AttachmentsHandler{
		repo:    repo,
		storage: storage,
		auth:    auth,
	}
}

// AttachmentsRouter maneja:
// POST /api/v1/attachments (y /attachments)
// GET  /api/v1/attachments
// GET  /api/v1/attachments/{id}
// GET  /api/v1/attachments/{id}/download
// PATCH /api/v1/attachments/{id}/sharing
func (h *AttachmentsHandler) AttachmentsRouter(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	for _, prefix := range []string{"/api/v1/attachments", "/api/attachments", "/attachments"} {
		if strings.HasPrefix(path, prefix) {
			path = strings.TrimPrefix(path, prefix)
			break
		}
	}
	path = strings.Trim(path, "/")

	if path == "" {
		switch r.Method {
		case http.MethodPost:
			h.auth.RequirePermission(models.PermAttachmentsUpload, h.uploadAttachment)(w, r)
		case http.MethodGet:
			h.auth.RequireAuth(h.listAttachments)(w, r)
		default:
			sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Método no permitido"})
		}
		return
	}

	parts := strings.Split(path, "/")
	attID := parts[0]

	if len(parts) == 1 {
		if r.Method == http.MethodGet {
			h.auth.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("download") == "1" || r.URL.Query().Get("inline") == "1" {
					h.downloadAttachment(w, r, attID)
					return
				}
				h.getAttachmentMeta(w, r, attID)
			})(w, r)
			return
		}
		sendJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "Método no permitido"})
		return
	}

	if len(parts) == 2 && parts[1] == "download" && r.Method == http.MethodGet {
		h.auth.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
			h.downloadAttachment(w, r, attID)
		})(w, r)
		return
	}

	if len(parts) == 2 && parts[1] == "sharing" && (r.Method == http.MethodPatch || r.Method == http.MethodPut) {
		h.auth.RequirePermission(models.PermAttachmentsShareExternal, func(w http.ResponseWriter, r *http.Request) {
			h.updateExternalSharing(w, r, attID)
		})(w, r)
		return
	}

	sendJSON(w, http.StatusNotFound, map[string]interface{}{"error": "Ruta de evidencia no encontrada"})
}

func parseOptionalInt64(raw string) (*int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v <= 0 {
		return nil, fmt.Errorf("identificador inválido: %s", raw)
	}
	return &v, nil
}

// canAccessAttachment aplica las reglas de aislamiento estricto para usuarios externos (SERVITRONIC).
func (h *AttachmentsHandler) canAccessAttachment(user *models.User, att *models.Attachment) bool {
	if user == nil || att == nil {
		return false
	}
	if models.HasPermission(user.Role, models.PermAttachmentsReadAll) {
		return true
	}
	// Rol externo: solo puede ver evidencias compartidas de una OT asignada a su cuenta (o subidas por él mismo en su OT)
	if user.Role == models.RoleExterno {
		if att.WorkOrderID == nil {
			return false
		}
		assigned, err := h.repo.IsExternalUserAssignedToWorkOrder(*att.WorkOrderID, user.ID)
		if err != nil || !assigned {
			return false
		}
		return att.SharedWithExternal || att.UploadedBy == user.ID
	}
	return false
}

func (h *AttachmentsHandler) uploadAttachment(w http.ResponseWriter, r *http.Request) {
	ac := GetAuthContext(r)

	// Proteger lectura del cuerpo contra sobrecarga (MaxBytes + 2MB de overhead multipart)
	r.Body = http.MaxBytesReader(w, r.Body, h.storage.MaxBytes+2*1024*1024)

	mr, err := r.MultipartReader()
	if err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "Se requiere formulario multipart/form-data con campo 'file'",
		})
		return
	}

	var workOrderID, interventionID, assetID *int64
	sharedWithExternal := false
	var stored *services.StoredAttachmentResult

	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				sendJSON(w, http.StatusRequestEntityTooLarge, map[string]interface{}{
					"error": fmt.Sprintf("El archivo supera el límite máximo permitido (%d MB)", h.storage.MaxBytes/(1024*1024)),
				})
				return
			}
			sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "Error leyendo multipart: " + err.Error()})
			return
		}

		fieldName := part.FormName()
		if fieldName == "file" {
			stored, err = h.storage.Save(part.FileName(), part.Header.Get("Content-Type"), part)
			_ = part.Close()
			if err != nil {
				switch {
				case errors.Is(err, services.ErrAttachmentTooLarge):
					sendJSON(w, http.StatusRequestEntityTooLarge, map[string]interface{}{"error": err.Error()})
				case errors.Is(err, services.ErrAttachmentInvalidMIME):
					sendJSON(w, http.StatusUnsupportedMediaType, map[string]interface{}{"error": err.Error()})
				case errors.Is(err, services.ErrAttachmentEmpty):
					sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
				default:
					var maxErr *http.MaxBytesError
					if errors.As(err, &maxErr) {
						sendJSON(w, http.StatusRequestEntityTooLarge, map[string]interface{}{
							"error": fmt.Sprintf("El archivo supera el límite máximo permitido (%d MB)", h.storage.MaxBytes/(1024*1024)),
						})
					} else {
						sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
					}
				}
				return
			}
			continue
		}

		valBytes, _ := io.ReadAll(io.LimitReader(part, 1024))
		_ = part.Close()
		val := strings.TrimSpace(string(valBytes))

		switch fieldName {
		case "work_order_id":
			workOrderID, err = parseOptionalInt64(val)
			if err != nil {
				if stored != nil {
					h.storage.DeletePrivateFile(stored.StorageKey)
				}
				sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
				return
			}
		case "intervention_id":
			interventionID, err = parseOptionalInt64(val)
			if err != nil {
				if stored != nil {
					h.storage.DeletePrivateFile(stored.StorageKey)
				}
				sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
				return
			}
		case "asset_id":
			assetID, err = parseOptionalInt64(val)
			if err != nil {
				if stored != nil {
					h.storage.DeletePrivateFile(stored.StorageKey)
				}
				sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
				return
			}
		case "shared_with_external":
			if strings.EqualFold(val, "true") || val == "1" {
				sharedWithExternal = true
			}
		}
	}

	if stored == nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "No se recibió ningún archivo en el campo 'file'",
		})
		return
	}

	// Validar restricciones para usuario externo: solo puede subir a una OT asignada explícitamente
	if ac.User.Role == models.RoleExterno {
		if workOrderID == nil {
			h.storage.DeletePrivateFile(stored.StorageKey)
			sendJSON(w, http.StatusForbidden, map[string]interface{}{
				"error": "Los usuarios externos solo pueden adjuntar evidencias a una OT asignada",
			})
			return
		}
		assigned, err := h.repo.IsExternalUserAssignedToWorkOrder(*workOrderID, ac.User.ID)
		if err != nil || !assigned {
			h.storage.DeletePrivateFile(stored.StorageKey)
			sendJSON(w, http.StatusForbidden, map[string]interface{}{
				"error": "Acceso denegado: la OT indicada no está asignada a su cuenta externa",
			})
			return
		}
		sharedWithExternal = true
	} else if sharedWithExternal && !models.HasPermission(ac.User.Role, models.PermAttachmentsShareExternal) {
		sharedWithExternal = false
	}

	att := &models.Attachment{
		ID:                 stored.AttachmentID,
		WorkOrderID:        workOrderID,
		InterventionID:     interventionID,
		AssetID:            assetID,
		OriginalName:       stored.OriginalName,
		SafeFilename:       stored.SafeFilename,
		MimeType:           stored.MimeType,
		SizeBytes:          stored.SizeBytes,
		SHA256:             stored.SHA256,
		StorageKey:         stored.StorageKey,
		UploadedBy:         ac.User.ID,
		SharedWithExternal: sharedWithExternal,
		CreatedAt:          time.Now().UTC(),
	}

	saved, err := h.repo.CreateAttachment(att)
	if err != nil {
		h.storage.DeletePrivateFile(stored.StorageKey)
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	h.auth.recordAudit(r, ac.User, "attachment", saved.ID, "attachment_uploaded", map[string]interface{}{
		"original_name":        saved.OriginalName,
		"mime_type":            saved.MimeType,
		"size_bytes":           saved.SizeBytes,
		"sha256":               saved.SHA256,
		"work_order_id":        saved.WorkOrderID,
		"asset_id":             saved.AssetID,
		"shared_with_external": saved.SharedWithExternal,
	})

	sendJSON(w, http.StatusCreated, map[string]interface{}{
		"status":       "ok",
		"max_bytes":    h.storage.MaxBytes,
		"download_url": fmt.Sprintf("/api/v1/attachments/%s/download", saved.ID),
		"data":         saved,
	})
}

func (h *AttachmentsHandler) listAttachments(w http.ResponseWriter, r *http.Request) {
	ac := GetAuthContext(r)
	q := r.URL.Query()
	woID, err := parseOptionalInt64(q.Get("work_order_id"))
	if err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
		return
	}
	intID, err := parseOptionalInt64(q.Get("intervention_id"))
	if err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
		return
	}
	assetID, err := parseOptionalInt64(q.Get("asset_id"))
	if err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
		return
	}

	all, err := h.repo.ListAttachments(database.AttachmentFilter{
		WorkOrderID:    woID,
		InterventionID: intID,
		AssetID:        assetID,
	})
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": err.Error()})
		return
	}

	authorized := make([]models.Attachment, 0, len(all))
	for i := range all {
		if h.canAccessAttachment(ac.User, &all[i]) {
			authorized = append(authorized, all[i])
		}
	}

	sendJSON(w, http.StatusOK, map[string]interface{}{
		"status":    "ok",
		"max_bytes": h.storage.MaxBytes,
		"total":     len(authorized),
		"data":      authorized,
	})
}

func (h *AttachmentsHandler) getAttachmentMeta(w http.ResponseWriter, r *http.Request, id string) {
	ac := GetAuthContext(r)
	att, err := h.repo.GetAttachmentByID(id)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, database.ErrNotFound) {
			status = http.StatusNotFound
		}
		sendJSON(w, status, map[string]interface{}{"error": err.Error()})
		return
	}
	if !h.canAccessAttachment(ac.User, att) {
		sendJSON(w, http.StatusForbidden, map[string]interface{}{
			"error": "Acceso denegado: no está autorizado para consultar esta evidencia privada",
		})
		return
	}
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"status":       "ok",
		"download_url": fmt.Sprintf("/api/v1/attachments/%s/download", att.ID),
		"data":         att,
	})
}

func (h *AttachmentsHandler) downloadAttachment(w http.ResponseWriter, r *http.Request, id string) {
	ac := GetAuthContext(r)
	att, err := h.repo.GetAttachmentByID(id)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, database.ErrNotFound) {
			status = http.StatusNotFound
		}
		sendJSON(w, status, map[string]interface{}{"error": err.Error()})
		return
	}
	if !h.canAccessAttachment(ac.User, att) {
		h.auth.recordAudit(r, ac.User, "attachment", att.ID, "attachment_access_denied", map[string]interface{}{
			"role": ac.User.Role,
		})
		sendJSON(w, http.StatusForbidden, map[string]interface{}{
			"error": "Acceso denegado: no tiene permiso para descargar esta evidencia privada",
		})
		return
	}

	file, err := h.storage.OpenPrivateFile(att.StorageKey)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, services.ErrAttachmentNotFound) {
			status = http.StatusNotFound
		}
		sendJSON(w, status, map[string]interface{}{"error": err.Error()})
		return
	}
	defer file.Close()

	disposition := "attachment"
	if r.URL.Query().Get("inline") == "1" && strings.HasPrefix(att.MimeType, "image/") {
		disposition = "inline"
	}

	w.Header().Set("Content-Type", att.MimeType)
	w.Header().Set("Content-Length", strconv.FormatInt(att.SizeBytes, 10))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`%s; filename="%s"`, disposition, att.SafeFilename))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Attachment-SHA256", att.SHA256)

	h.auth.recordAudit(r, ac.User, "attachment", att.ID, "attachment_downloaded", map[string]interface{}{
		"disposition": disposition,
		"sha256":      att.SHA256,
	})

	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, file)
}

func (h *AttachmentsHandler) updateExternalSharing(w http.ResponseWriter, r *http.Request, id string) {
	var req struct {
		SharedWithExternal bool `json:"shared_with_external"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "JSON inválido"})
		return
	}
	updated, err := h.repo.SetAttachmentExternalSharing(id, req.SharedWithExternal)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, database.ErrNotFound) {
			status = http.StatusNotFound
		}
		sendJSON(w, status, map[string]interface{}{"error": err.Error()})
		return
	}
	ac := GetAuthContext(r)
	h.auth.recordAudit(r, ac.User, "attachment", updated.ID, "attachment_sharing_updated", map[string]interface{}{
		"shared_with_external": updated.SharedWithExternal,
	})
	sendJSON(w, http.StatusOK, map[string]interface{}{
		"status": "ok",
		"data":   updated,
	})
}

package services

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var (
	ErrAttachmentTooLarge    = errors.New("el archivo supera el tamaño máximo permitido")
	ErrAttachmentEmpty       = errors.New("el archivo está vacío")
	ErrAttachmentInvalidMIME = errors.New("tipo de archivo o contenido MIME no permitido")
	ErrAttachmentNotFound    = errors.New("archivo de evidencia no encontrado en almacenamiento privado")
)

// StoredAttachmentResult contiene los metadatos seguros tras guardar en almacenamiento privado.
type StoredAttachmentResult struct {
	AttachmentID string
	OriginalName string
	SafeFilename string
	MimeType     string
	SizeBytes    int64
	SHA256       string
	StorageKey   string
}

// AttachmentStorage gestiona el almacenamiento privado en disco con validación MIME, límite de tamaño y SHA-256 (US-20).
type AttachmentStorage struct {
	BaseDir  string
	MaxBytes int64
}

func NewAttachmentStorage(baseDir string, maxBytes int64) (*AttachmentStorage, error) {
	if strings.TrimSpace(baseDir) == "" {
		baseDir = "./storage/attachments"
	}
	if maxBytes <= 0 {
		maxBytes = 50 * 1024 * 1024 // 50 MB por defecto
	}
	absDir, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(absDir, 0o750); err != nil {
		return nil, fmt.Errorf("no se pudo crear directorio privado de evidencias: %w", err)
	}
	return &AttachmentStorage{
		BaseDir:  absDir,
		MaxBytes: maxBytes,
	}, nil
}

// Lista blanca de tipos MIME permitidos (prohibidos HTML, SVG, JS, ejecutables, etc.)
var allowedMimeTypes = map[string]string{
	"image/jpeg":       ".jpg",
	"image/png":        ".png",
	"image/webp":       ".webp",
	"image/gif":        ".gif",
	"application/pdf":  ".pdf",
	"text/plain":       ".txt",
	"text/csv":         ".csv",
	"application/json": ".json",
	"application/gzip": ".gz",
	"application/zip":  ".zip",
	"video/mp4":        ".mp4",
	"video/webm":       ".webm",
}

var allowedTextExtensions = map[string]string{
	".log":  "text/plain",
	".txt":  "text/plain",
	".out":  "text/plain",
	".cfg":  "text/plain",
	".clg":  "text/plain",
	".csv":  "text/csv",
	".json": "application/json",
}

var forbiddenExtensions = map[string]bool{
	".html": true, ".htm": true, ".svg": true, ".js": true, ".mjs": true,
	".exe": true, ".dll": true, ".so": true, ".sh": true, ".bat": true,
	".cmd": true, ".ps1": true, ".php": true, ".jsp": true, ".asp": true,
}

// Save valida contenido real (magic bytes), límite de tamaño, calcula SHA-256 y guarda en ruta privada.
func (s *AttachmentStorage) Save(originalName string, declaredMIME string, src io.Reader) (*StoredAttachmentResult, error) {
	cleanOrig := sanitizeOriginalName(originalName)
	ext := strings.ToLower(filepath.Ext(cleanOrig))
	if forbiddenExtensions[ext] {
		return nil, fmt.Errorf("%w: extensión '%s' bloqueada por política de seguridad", ErrAttachmentInvalidMIME, ext)
	}

	// Leer los primeros 512 bytes para detección real de MIME por firma binaria (magic bytes)
	headerBuf := make([]byte, 512)
	n, readErr := io.ReadFull(src, headerBuf)
	if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
		return nil, fmt.Errorf("error leyendo encabezado de archivo: %w", readErr)
	}
	if n == 0 {
		return nil, ErrAttachmentEmpty
	}
	headerSlice := headerBuf[:n]

	detectedMIME := normalizeMIME(http.DetectContentType(headerSlice))
	declNorm := normalizeMIME(declaredMIME)

	// Bloquear explícitamente contenido HTML/XML/SVG/Script aunque venga renombrado
	trimmedHead := strings.ToLower(strings.TrimSpace(string(headerSlice)))
	if strings.HasPrefix(trimmedHead, "<!doctype html") ||
		strings.HasPrefix(trimmedHead, "<html") ||
		strings.HasPrefix(trimmedHead, "<script") ||
		strings.HasPrefix(trimmedHead, "<svg") ||
		strings.Contains(trimmedHead, "<script") {
		return nil, fmt.Errorf("%w: contenido activo HTML/SVG/Script no permitido", ErrAttachmentInvalidMIME)
	}

	resolvedMIME, safeExt, err := resolveAllowedMIME(detectedMIME, declNorm, ext)
	if err != nil {
		return nil, err
	}

	attID := randomHexID("att", 16)
	safeFilename := attID + safeExt
	now := time.Now().UTC()
	relDir := filepath.Join(now.Format("2006"), now.Format("01"))
	storageKey := filepath.ToSlash(filepath.Join(relDir, safeFilename))

	fullDir := filepath.Join(s.BaseDir, relDir)
	if err := os.MkdirAll(fullDir, 0o750); err != nil {
		return nil, fmt.Errorf("error preparando subdirectorio privado: %w", err)
	}
	fullPath, err := s.resolveSafePath(storageKey)
	if err != nil {
		return nil, err
	}

	dstFile, err := os.OpenFile(fullPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o640)
	if err != nil {
		return nil, fmt.Errorf("error creando archivo privado: %w", err)
	}

	cleanup := true
	defer func() {
		_ = dstFile.Close()
		if cleanup {
			_ = os.Remove(fullPath)
		}
	}()

	hasher := sha256.New()
	multiDst := io.MultiWriter(dstFile, hasher)
	combinedSrc := io.MultiReader(bytes.NewReader(headerSlice), src)

	// Leer hasta MaxBytes + 1 para detectar excedente sin truncar silenciosamente
	limited := io.LimitReader(combinedSrc, s.MaxBytes+1)
	written, err := io.Copy(multiDst, limited)
	if err != nil {
		return nil, fmt.Errorf("error guardando archivo: %w", err)
	}
	if written == 0 {
		return nil, ErrAttachmentEmpty
	}
	if written > s.MaxBytes {
		return nil, fmt.Errorf("%w (máximo %d MB)", ErrAttachmentTooLarge, s.MaxBytes/(1024*1024))
	}

	if err := dstFile.Sync(); err != nil {
		return nil, fmt.Errorf("error sincronizando archivo en disco: %w", err)
	}

	cleanup = false
	return &StoredAttachmentResult{
		AttachmentID: attID,
		OriginalName: cleanOrig,
		SafeFilename: safeFilename,
		MimeType:     resolvedMIME,
		SizeBytes:    written,
		SHA256:       hex.EncodeToString(hasher.Sum(nil)),
		StorageKey:   storageKey,
	}, nil
}

// OpenPrivateFile abre un archivo privado verificando contención estricta dentro de BaseDir.
func (s *AttachmentStorage) OpenPrivateFile(storageKey string) (*os.File, error) {
	fullPath, err := s.resolveSafePath(storageKey)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrAttachmentNotFound
		}
		return nil, err
	}
	return f, nil
}

// DeletePrivateFile elimina un archivo privado (usado en rollback si falla inserción en BD).
func (s *AttachmentStorage) DeletePrivateFile(storageKey string) {
	if fullPath, err := s.resolveSafePath(storageKey); err == nil {
		_ = os.Remove(fullPath)
	}
}

func (s *AttachmentStorage) resolveSafePath(storageKey string) (string, error) {
	cleaned := filepath.Clean(filepath.FromSlash(storageKey))
	if strings.HasPrefix(cleaned, "..") || filepath.IsAbs(cleaned) {
		return "", fmt.Errorf("%w: clave de almacenamiento inválida", ErrAttachmentInvalidMIME)
	}
	full := filepath.Join(s.BaseDir, cleaned)
	absFull, err := filepath.Abs(full)
	if err != nil {
		return "", err
	}
	prefix := s.BaseDir + string(os.PathSeparator)
	if !strings.HasPrefix(absFull, prefix) {
		return "", fmt.Errorf("%w: acceso fuera del directorio privado denegado", ErrAttachmentInvalidMIME)
	}
	return absFull, nil
}

func resolveAllowedMIME(detectedMIME, declaredMIME, ext string) (string, string, error) {
	// 1. Si magic bytes coinciden directamente con lista blanca (salvo text/plain que puede ser csv/json/log)
	if detectedMIME == "text/plain" {
		if textMIME, ok := allowedTextExtensions[ext]; ok {
			if ext == ".log" || ext == ".out" || ext == ".cfg" || ext == ".clg" {
				return textMIME, ext, nil
			}
			return textMIME, allowedMimeTypes[textMIME], nil
		}
		if declaredMIME == "application/json" || declaredMIME == "text/csv" {
			return declaredMIME, allowedMimeTypes[declaredMIME], nil
		}
		return "text/plain", ".txt", nil
	}

	if safeExt, ok := allowedMimeTypes[detectedMIME]; ok {
		return detectedMIME, safeExt, nil
	}

	// 2. Fallback seguro solo para archivos de log/texto con bytes binarios leves o mp4/webm con ftyp
	if detectedMIME == "application/octet-stream" {
		if ext == ".log" || ext == ".clg" || ext == ".out" {
			return "text/plain", ext, nil
		}
		if ext == ".mp4" && (declaredMIME == "video/mp4" || declaredMIME == "") {
			return "video/mp4", ".mp4", nil
		}
		if ext == ".webm" && (declaredMIME == "video/webm" || declaredMIME == "") {
			return "video/webm", ".webm", nil
		}
	}

	return "", "", fmt.Errorf("%w: MIME detectado '%s' (extensión '%s')", ErrAttachmentInvalidMIME, detectedMIME, ext)
}

func normalizeMIME(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	mediaType, _, err := mime.ParseMediaType(raw)
	if err != nil {
		return strings.ToLower(strings.Split(raw, ";")[0])
	}
	return strings.ToLower(mediaType)
}

func sanitizeOriginalName(name string) string {
	base := filepath.Base(strings.ReplaceAll(strings.TrimSpace(name), "\\", "/"))
	base = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 || r == '/' || r == '\\' || r == ':' || r == '*' || r == '?' || r == '"' || r == '<' || r == '>' || r == '|' {
			return '_'
		}
		return r
	}, base)
	if base == "" || base == "." || base == ".." {
		return "evidencia.bin"
	}
	if len(base) > 180 {
		ext := filepath.Ext(base)
		base = base[:180-len(ext)] + ext
	}
	return base
}

func randomHexID(prefix string, numBytes int) string {
	b := make([]byte, numBytes)
	_, _ = rand.Read(b)
	return prefix + "_" + hex.EncodeToString(b)
}

package database

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"mitfv2/config"
	"mitfv2/models"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrNotFound         = errors.New("registro no encontrado")
	ErrDuplicate        = errors.New("registro duplicado")
	ErrInvalidInput     = errors.New("datos de entrada inválidos")
	ErrSessionInvalid   = errors.New("sesión inválida o revocada")
	ErrUnauthorizedRole = errors.New("rol no autorizado")
)

type AssetFilter struct {
	Modality       string
	Manufacturer   string
	Site           string
	Status         string
	Search         string
	ServerConfigID *int64
}

type AttachmentFilter struct {
	WorkOrderID    *int64
	InterventionID *int64
	AssetID        *int64
}

type AuditFilter struct {
	EntityType string
	EntityID   string
	Action     string
	Limit      int
}

// FieldServiceRepository abstrae la persistencia de US-18, US-19 y US-20 (PostgreSQL y memoria).
type FieldServiceRepository interface {
	// Usuarios (US-18)
	SeedDefaultData() error
	GetUserByIdentifier(identifier string) (*models.User, error)
	GetUserByID(id int64) (*models.User, error)
	ListUsers() ([]models.User, error)
	CreateUser(user *models.User) (*models.User, error)
	UpdateUser(id int64, fullName string, role models.UserRole, organization string, isActive *bool, newPasswordHash string) (*models.User, error)

	// Sesiones revocables (US-18)
	CreateSession(session *models.UserSession) error
	GetActiveSessionByTokenHash(tokenHash string) (*models.UserSession, *models.User, error)
	RevokeSessionByTokenHash(tokenHash string) error
	RevokeAllUserSessions(userID int64) (int, error)
	ListUserSessions(userID int64) ([]models.UserSession, error)

	// Catálogo de Activos (US-19)
	ListAssets(filter AssetFilter) ([]models.Asset, error)
	GetAssetByID(id int64) (*models.Asset, error)
	CreateAsset(asset *models.Asset) (*models.Asset, error)
	UpdateAsset(id int64, patch *models.Asset) (*models.Asset, error)

	// Órdenes de trabajo (soporte para validación de acceso externo en US-19/US-20)
	CreateWorkOrder(wo *models.WorkOrder) (*models.WorkOrder, error)
	GetWorkOrderByID(id int64) (*models.WorkOrder, error)
	IsExternalUserAssignedToWorkOrder(workOrderID int64, userID int64) (bool, error)

	// Evidencias privadas (US-20)
	CreateAttachment(att *models.Attachment) (*models.Attachment, error)
	GetAttachmentByID(id string) (*models.Attachment, error)
	ListAttachments(filter AttachmentFilter) ([]models.Attachment, error)
	SetAttachmentExternalSharing(id string, shared bool) (*models.Attachment, error)

	// Auditoría inmutable append-only (US-19)
	RecordAuditEvent(ev *models.AuditEvent) error
	ListAuditEvents(filter AuditFilter) ([]models.AuditEvent, error)
}

// HashPassword genera un hash bcrypt seguro (coste por defecto 10).
func HashPassword(plain string) (string, error) {
	if len(plain) < 8 {
		return "", fmt.Errorf("%w: la contraseña debe tener al menos 8 caracteres", ErrInvalidInput)
	}
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// VerifyPassword compara una contraseña plana con su hash bcrypt.
func VerifyPassword(hash, plain string) bool {
	if hash == "" || plain == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

// GenerateOpaqueToken genera un token criptográfico aleatorio (32 bytes hex) y su hash SHA-256.
func GenerateOpaqueToken() (plainToken string, tokenHash string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	plainToken = hex.EncodeToString(buf)
	sum := sha256.Sum256([]byte(plainToken))
	tokenHash = hex.EncodeToString(sum[:])
	return plainToken, tokenHash, nil
}

// HashSessionToken calcula el SHA-256 hexadecimal de un token de sesión.
func HashSessionToken(plainToken string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(plainToken)))
	return hex.EncodeToString(sum[:])
}

// GenerateSecureID genera un identificador hexadecimal aleatorio de 16 bytes (32 chars).
func GenerateSecureID(prefix string) string {
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	if prefix == "" {
		return hex.EncodeToString(buf)
	}
	return prefix + "_" + hex.EncodeToString(buf)
}

// DefaultSeedUsers retorna las 6 cuentas oficiales de prueba/arranque de SIGNA.
type SeedUserSpec struct {
	Username     string
	Email        string
	FullName     string
	Role         models.UserRole
	Organization string
	Password     string
}

func DefaultSeedUsers() []SeedUserSpec {
	masterUser := strings.TrimSpace(strings.ToLower(config.AuthMasterUser))
	if masterUser == "" {
		masterUser = "admin"
	}
	masterPass := config.AuthMasterPassword
	if masterPass == "" {
		masterPass = "MitfMaster2026!"
	}
	defaultPass := config.AuthDefaultPassword
	if defaultPass == "" {
		defaultPass = "Signa2026!"
	}
	externalPass := config.AuthExternalPassword
	if externalPass == "" {
		externalPass = "Externo2026!"
	}

	return []SeedUserSpec{
		{
			Username:     masterUser,
			Email:        masterUser + "@signa.local",
			FullName:     "Super Administrador Maestro MITF",
			Role:         models.RoleSuperAdmin,
			Organization: "SIGNA Master",
			Password:     masterPass,
		},
		{
			Username:     "manuel",
			Email:        "manuel@signa.local",
			FullName:     "Manuel (Dirección SIGNA)",
			Role:         models.RoleDireccion,
			Organization: "SIGNA",
			Password:     defaultPass,
		},
		{
			Username:     "jhonathan",
			Email:        "jhonathan@signa.local",
			FullName:     "Jhonathan (Ingeniería de Campo)",
			Role:         models.RoleCampo,
			Organization: "SIGNA",
			Password:     defaultPass,
		},
		{
			Username:     "walter",
			Email:        "walter@signa.local",
			FullName:     "Walter (Continuidad Técnica)",
			Role:         models.RoleContinuidad,
			Organization: "SIGNA",
			Password:     defaultPass,
		},
		{
			Username:     "daniel",
			Email:        "daniel@signa.local",
			FullName:     "Daniel (Soporte Nivel 2 GE/Philips)",
			Role:         models.RoleNivel2,
			Organization: "Nivel 2 Especializado",
			Password:     defaultPass,
		},
		{
			Username:     "alvaro",
			Email:        "alvaro@signa.local",
			FullName:     "Álvaro (Desarrollo MITF)",
			Role:         models.RoleDesarrollo,
			Organization: "SIGNA TI",
			Password:     defaultPass,
		},
		{
			Username:     "servitronic",
			Email:        "soporte@servitronic.local",
			FullName:     "SERVITRONIC (Soporte Externo)",
			Role:         models.RoleExterno,
			Organization: "SERVITRONIC",
			Password:     externalPass,
		},
	}
}

// DefaultSeedAssets retorna los activos médicos iniciales vinculados a los servidores CT99 y MRI.
func DefaultSeedAssets() []models.Asset {
	ctSrvID := int64(1)
	mriSrvID := int64(2)
	return []models.Asset{
		{
			AssetCode:         "CT-GE-CT99-01",
			Site:              "Sede Central SIGNA",
			ClientName:        "SIGNA Diagnóstico",
			Modality:          "CT",
			Manufacturer:      "GE Healthcare",
			Model:             "Revolution EVO / CT99",
			SerialNumber:      "GE-CT99-001",
			OperationalStatus: "OPERATIONAL",
			ServerConfigID:    &ctSrvID,
			LocationDetail:    "Sala Tomografía 1",
			Notes:             "Vinculado a telemetría SSH gesys_ct99.log",
			IsActive:          true,
		},
		{
			AssetCode:         "MR-GE-LX15T-01",
			Site:              "Sede Central SIGNA",
			ClientName:        "SIGNA Diagnóstico",
			Modality:          "MRI",
			Manufacturer:      "GE Healthcare",
			Model:             "Signa LX/Mx 1.5T",
			SerialNumber:      "GE-MRI15T-001",
			OperationalStatus: "OPERATIONAL",
			ServerConfigID:    &mriSrvID,
			LocationDetail:    "Sala Resonancia 1.5T",
			Notes:             "Vinculado a telemetría SSH /home/server/resonador",
			IsActive:          true,
		},
	}
}

// ============================================================================
// Implementación en Memoria (Fallback cuando PostgreSQL no está disponible y tests)
// ============================================================================

type MemoryFieldServiceRepository struct {
	mu           sync.RWMutex
	nextUserID   int64
	nextAssetID  int64
	nextWOID     int64
	nextAuditID  int64
	users        map[int64]*models.User
	sessions     map[string]*models.UserSession // key: tokenHash
	assets       map[int64]*models.Asset
	workOrders   map[int64]*models.WorkOrder
	attachments  map[string]*models.Attachment
	auditEvents  []models.AuditEvent
}

func NewMemoryFieldServiceRepository() *MemoryFieldServiceRepository {
	r := &MemoryFieldServiceRepository{
		nextUserID:  1,
		nextAssetID: 1,
		nextWOID:    1,
		nextAuditID: 1,
		users:       make(map[int64]*models.User),
		sessions:    make(map[string]*models.UserSession),
		assets:      make(map[int64]*models.Asset),
		workOrders:  make(map[int64]*models.WorkOrder),
		attachments: make(map[string]*models.Attachment),
		auditEvents: []models.AuditEvent{},
	}
	_ = r.SeedDefaultData()
	return r
}

func (r *MemoryFieldServiceRepository) SeedDefaultData() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC()
	if len(r.users) == 0 {
		for _, spec := range DefaultSeedUsers() {
			hash, err := HashPassword(spec.Password)
			if err != nil {
				return err
			}
			u := &models.User{
				ID:           r.nextUserID,
				Username:     strings.ToLower(spec.Username),
				Email:        strings.ToLower(spec.Email),
				FullName:     spec.FullName,
				Role:         spec.Role,
				RoleLabel:    models.RoleDisplayName(spec.Role),
				Organization: spec.Organization,
				PasswordHash: hash,
				IsActive:     true,
				CreatedAt:    now,
				UpdatedAt:    now,
			}
			r.users[u.ID] = u
			r.nextUserID++
		}
	}

	if len(r.assets) == 0 {
		adminID := int64(1)
		for _, a := range DefaultSeedAssets() {
			cp := a
			cp.ID = r.nextAssetID
			cp.CreatedBy = &adminID
			cp.CreatedAt = now
			cp.UpdatedAt = now
			r.assets[cp.ID] = &cp
			r.nextAssetID++
		}
	}
	return nil
}

func (r *MemoryFieldServiceRepository) GetUserByIdentifier(identifier string) (*models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	key := strings.ToLower(strings.TrimSpace(identifier))
	for _, u := range r.users {
		if strings.ToLower(u.Username) == key || strings.ToLower(u.Email) == key {
			cp := *u
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (r *MemoryFieldServiceRepository) GetUserByID(id int64) (*models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.users[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (r *MemoryFieldServiceRepository) ListUsers() ([]models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]models.User, 0, len(r.users))
	for _, u := range r.users {
		out = append(out, *u)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (r *MemoryFieldServiceRepository) CreateUser(user *models.User) (*models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	uname := strings.ToLower(strings.TrimSpace(user.Username))
	email := strings.ToLower(strings.TrimSpace(user.Email))
	for _, existing := range r.users {
		if existing.Username == uname || existing.Email == email {
			return nil, fmt.Errorf("%w: usuario o correo ya registrado", ErrDuplicate)
		}
	}

	now := time.Now().UTC()
	cp := *user
	cp.ID = r.nextUserID
	cp.Username = uname
	cp.Email = email
	cp.RoleLabel = models.RoleDisplayName(cp.Role)
	cp.CreatedAt = now
	cp.UpdatedAt = now
	r.users[cp.ID] = &cp
	r.nextUserID++
	ret := cp
	return &ret, nil
}

func (r *MemoryFieldServiceRepository) UpdateUser(id int64, fullName string, role models.UserRole, organization string, isActive *bool, newPasswordHash string) (*models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	u, ok := r.users[id]
	if !ok {
		return nil, ErrNotFound
	}
	if strings.TrimSpace(fullName) != "" {
		u.FullName = strings.TrimSpace(fullName)
	}
	if role != "" {
		u.Role = role
		u.RoleLabel = models.RoleDisplayName(role)
	}
	if strings.TrimSpace(organization) != "" {
		u.Organization = strings.TrimSpace(organization)
	}
	if isActive != nil {
		u.IsActive = *isActive
	}
	if newPasswordHash != "" {
		u.PasswordHash = newPasswordHash
	}
	u.UpdatedAt = time.Now().UTC()
	cp := *u
	return &cp, nil
}

func (r *MemoryFieldServiceRepository) CreateSession(session *models.UserSession) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *session
	cp.CreatedAt = cp.CreatedAt.UTC()
	cp.ExpiresAt = cp.ExpiresAt.UTC()
	r.sessions[cp.TokenHash] = &cp
	return nil
}

func (r *MemoryFieldServiceRepository) GetActiveSessionByTokenHash(tokenHash string) (*models.UserSession, *models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	s, ok := r.sessions[tokenHash]
	if !ok {
		return nil, nil, ErrSessionInvalid
	}
	if s.RevokedAt != nil || time.Now().UTC().After(s.ExpiresAt) {
		return nil, nil, ErrSessionInvalid
	}
	u, ok := r.users[s.UserID]
	if !ok || !u.IsActive {
		return nil, nil, ErrSessionInvalid
	}
	sc := *s
	uc := *u
	return &sc, &uc, nil
}

func (r *MemoryFieldServiceRepository) RevokeSessionByTokenHash(tokenHash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.sessions[tokenHash]
	if !ok {
		return nil
	}
	now := time.Now().UTC()
	s.RevokedAt = &now
	return nil
}

func (r *MemoryFieldServiceRepository) RevokeAllUserSessions(userID int64) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	count := 0
	for _, s := range r.sessions {
		if s.UserID == userID && s.RevokedAt == nil {
			s.RevokedAt = &now
			count++
		}
	}
	return count, nil
}

func (r *MemoryFieldServiceRepository) ListUserSessions(userID int64) ([]models.UserSession, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []models.UserSession{}
	for _, s := range r.sessions {
		if s.UserID == userID {
			out = append(out, *s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (r *MemoryFieldServiceRepository) ListAssets(filter AssetFilter) ([]models.Asset, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	q := strings.ToLower(strings.TrimSpace(filter.Search))
	mod := strings.ToUpper(strings.TrimSpace(filter.Modality))
	mfg := strings.ToLower(strings.TrimSpace(filter.Manufacturer))
	site := strings.ToLower(strings.TrimSpace(filter.Site))
	status := strings.ToUpper(strings.TrimSpace(filter.Status))

	out := []models.Asset{}
	for _, a := range r.assets {
		if mod != "" && strings.ToUpper(a.Modality) != mod {
			continue
		}
		if mfg != "" && !strings.Contains(strings.ToLower(a.Manufacturer), mfg) {
			continue
		}
		if site != "" && !strings.Contains(strings.ToLower(a.Site), site) {
			continue
		}
		if status != "" && strings.ToUpper(a.OperationalStatus) != status {
			continue
		}
		if filter.ServerConfigID != nil {
			if a.ServerConfigID == nil || *a.ServerConfigID != *filter.ServerConfigID {
				continue
			}
		}
		if q != "" {
			hay := strings.ToLower(a.AssetCode + " " + a.Site + " " + a.ClientName + " " + a.Manufacturer + " " + a.Model + " " + a.SerialNumber + " " + a.LocationDetail)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, *a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (r *MemoryFieldServiceRepository) GetAssetByID(id int64) (*models.Asset, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.assets[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *a
	return &cp, nil
}

func (r *MemoryFieldServiceRepository) CreateAsset(asset *models.Asset) (*models.Asset, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	code := strings.ToUpper(strings.TrimSpace(asset.AssetCode))
	for _, existing := range r.assets {
		if strings.ToUpper(existing.AssetCode) == code {
			return nil, fmt.Errorf("%w: el código de activo '%s' ya existe", ErrDuplicate, code)
		}
	}
	now := time.Now().UTC()
	cp := *asset
	cp.ID = r.nextAssetID
	cp.AssetCode = code
	if cp.OperationalStatus == "" {
		cp.OperationalStatus = "OPERATIONAL"
	}
	cp.CreatedAt = now
	cp.UpdatedAt = now
	r.assets[cp.ID] = &cp
	r.nextAssetID++
	ret := cp
	return &ret, nil
}

func (r *MemoryFieldServiceRepository) UpdateAsset(id int64, patch *models.Asset) (*models.Asset, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	existing, ok := r.assets[id]
	if !ok {
		return nil, ErrNotFound
	}
	if strings.TrimSpace(patch.Site) != "" {
		existing.Site = strings.TrimSpace(patch.Site)
	}
	if strings.TrimSpace(patch.ClientName) != "" {
		existing.ClientName = strings.TrimSpace(patch.ClientName)
	}
	if strings.TrimSpace(patch.Modality) != "" {
		existing.Modality = strings.ToUpper(strings.TrimSpace(patch.Modality))
	}
	if strings.TrimSpace(patch.Manufacturer) != "" {
		existing.Manufacturer = strings.TrimSpace(patch.Manufacturer)
	}
	if strings.TrimSpace(patch.Model) != "" {
		existing.Model = strings.TrimSpace(patch.Model)
	}
	if strings.TrimSpace(patch.SerialNumber) != "" {
		existing.SerialNumber = strings.TrimSpace(patch.SerialNumber)
	}
	if strings.TrimSpace(patch.OperationalStatus) != "" {
		existing.OperationalStatus = strings.ToUpper(strings.TrimSpace(patch.OperationalStatus))
	}
	if patch.ServerConfigID != nil {
		v := *patch.ServerConfigID
		if v <= 0 {
			existing.ServerConfigID = nil
		} else {
			existing.ServerConfigID = &v
		}
	}
	if patch.LocationDetail != "" {
		existing.LocationDetail = patch.LocationDetail
	}
	if patch.Notes != "" {
		existing.Notes = patch.Notes
	}
	existing.UpdatedAt = time.Now().UTC()
	cp := *existing
	return &cp, nil
}

func (r *MemoryFieldServiceRepository) CreateWorkOrder(wo *models.WorkOrder) (*models.WorkOrder, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	cp := *wo
	cp.ID = r.nextWOID
	if cp.Code == "" {
		cp.Code = fmt.Sprintf("OT-%d-%04d", now.Year(), cp.ID)
	}
	if cp.Version <= 0 {
		cp.Version = 1
	}
	cp.CreatedAt = now
	cp.UpdatedAt = now
	r.workOrders[cp.ID] = &cp
	r.nextWOID++
	ret := cp
	return &ret, nil
}

func (r *MemoryFieldServiceRepository) GetWorkOrderByID(id int64) (*models.WorkOrder, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	wo, ok := r.workOrders[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *wo
	return &cp, nil
}

func (r *MemoryFieldServiceRepository) IsExternalUserAssignedToWorkOrder(workOrderID int64, userID int64) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	wo, ok := r.workOrders[workOrderID]
	if !ok {
		return false, nil
	}
	return wo.ExternalAssigneeID != nil && *wo.ExternalAssigneeID == userID, nil
}

func (r *MemoryFieldServiceRepository) CreateAttachment(att *models.Attachment) (*models.Attachment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *att
	if cp.CreatedAt.IsZero() {
		cp.CreatedAt = time.Now().UTC()
	} else {
		cp.CreatedAt = cp.CreatedAt.UTC()
	}
	if u, ok := r.users[cp.UploadedBy]; ok {
		cp.UploadedByName = u.FullName
	}
	r.attachments[cp.ID] = &cp
	ret := cp
	return &ret, nil
}

func (r *MemoryFieldServiceRepository) GetAttachmentByID(id string) (*models.Attachment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.attachments[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *a
	return &cp, nil
}

func (r *MemoryFieldServiceRepository) ListAttachments(filter AttachmentFilter) ([]models.Attachment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []models.Attachment{}
	for _, a := range r.attachments {
		if filter.WorkOrderID != nil && (a.WorkOrderID == nil || *a.WorkOrderID != *filter.WorkOrderID) {
			continue
		}
		if filter.InterventionID != nil && (a.InterventionID == nil || *a.InterventionID != *filter.InterventionID) {
			continue
		}
		if filter.AssetID != nil && (a.AssetID == nil || *a.AssetID != *filter.AssetID) {
			continue
		}
		out = append(out, *a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (r *MemoryFieldServiceRepository) SetAttachmentExternalSharing(id string, shared bool) (*models.Attachment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.attachments[id]
	if !ok {
		return nil, ErrNotFound
	}
	a.SharedWithExternal = shared
	cp := *a
	return &cp, nil
}

func (r *MemoryFieldServiceRepository) RecordAuditEvent(ev *models.AuditEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *ev
	cp.ID = r.nextAuditID
	cp.CreatedAt = time.Now().UTC()
	r.auditEvents = append(r.auditEvents, cp)
	r.nextAuditID++
	return nil
}

func (r *MemoryFieldServiceRepository) ListAuditEvents(filter AuditFilter) ([]models.AuditEvent, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	out := make([]models.AuditEvent, 0, limit)
	for i := len(r.auditEvents) - 1; i >= 0; i-- {
		ev := r.auditEvents[i]
		if filter.EntityType != "" && !strings.EqualFold(ev.EntityType, filter.EntityType) {
			continue
		}
		if filter.EntityID != "" && ev.EntityID != filter.EntityID {
			continue
		}
		if filter.Action != "" && !strings.EqualFold(ev.Action, filter.Action) {
			continue
		}
		out = append(out, ev)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

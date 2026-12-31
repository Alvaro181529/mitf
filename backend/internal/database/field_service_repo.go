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
	ErrVersionConflict  = errors.New("conflicto de versión optimista")
)

type WorkOrderFilter struct {
	Origin              string
	Priority            string
	Status              string
	Modality            string
	AssetID             *int64
	MineUserID          *int64
	OnlyCritical        bool
	OnlyOverdue         bool
	OnlyPendingConsult  bool
	RestrictExternalUID *int64
	Search              string
}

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

type GuideFilter struct {
	Query           string
	Manufacturer    string
	Model           string
	Modality        string
	Code            string
	Symptom         string
	Status          string
	IncludeArchived bool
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

	// Órdenes de trabajo e intervenciones (US-19, US-20, US-21, US-22)
	CreateWorkOrder(wo *models.WorkOrder) (*models.WorkOrder, error)
	GetWorkOrderByID(id int64) (*models.WorkOrder, error)
	GetWorkOrderByIdempotencyKey(key string) (*models.WorkOrder, error)
	ListWorkOrders(filter WorkOrderFilter) ([]models.WorkOrder, error)
	UpdateWorkOrder(id int64, expectedVersion int, patch *models.WorkOrder) (*models.WorkOrder, error)
	IsExternalUserAssignedToWorkOrder(workOrderID int64, userID int64) (bool, error)

	// Intervenciones / avances rápidos (US-21, US-22, US-23, US-24)
	CreateIntervention(iv *models.Intervention, newTicketStatus string, attachmentIDs []string) (*models.Intervention, *models.WorkOrder, error)
	GetInterventionByIdempotencyKey(key string) (*models.Intervention, error)
	ListInterventionsByWorkOrder(workOrderID int64) ([]models.Intervention, error)
	ListRecentInterventions(restrictExternalUID *int64, limit int) ([]models.Intervention, error)
	HasVerificationIntervention(workOrderID int64) (bool, error)

	// Asignaciones y relevos formales (US-25 / AC02)
	CreateAssignment(a *models.WorkOrderAssignment) (*models.WorkOrderAssignment, error)
	GetAssignmentByID(id int64) (*models.WorkOrderAssignment, error)
	GetPendingHandoffByWorkOrder(workOrderID int64) (*models.WorkOrderAssignment, error)
	ListAssignmentsByWorkOrder(workOrderID int64) ([]models.WorkOrderAssignment, error)
	ResolveAssignment(id int64, status string, respondedBy int64, responseNotes string, applyToWorkOrder bool, expectedWOVersion int) (*models.WorkOrderAssignment, *models.WorkOrder, error)

	// Escalamiento técnico y temporizadores P1–P4 sin duplicados (US-26 / AC04 / AC07)
	FindFirstUserByRole(role models.UserRole) (*models.User, error)
	ListEscalationPolicies() ([]models.EscalationPolicy, error)
	UpsertEscalationPolicy(p models.EscalationPolicy) (*models.EscalationPolicy, error)
	CreateEscalation(e *models.WorkOrderEscalation, setExternalAssignee bool, shareAttachmentIDs []string, moveToEscalated bool) (*models.WorkOrderEscalation, *models.WorkOrder, error)
	GetEscalationByID(id int64) (*models.WorkOrderEscalation, error)
	ListEscalations(workOrderID *int64, targetUserID *int64, onlyLevel string) ([]models.WorkOrderEscalation, error)
	UpdateEscalationStatus(id int64, status string, actorID int64, responseText string, suspensionReason string) (*models.WorkOrderEscalation, error)
	CreateEscalationAlertIfNew(alert *models.EscalationAlert) (bool, *models.EscalationAlert, error)
	ListEscalationAlerts(workOrderID *int64, limit int) ([]models.EscalationAlert, error)

	// Mesa Técnica: Consultas y Opiniones (US-27 / AC03)
	CreateConsultation(c *models.Consultation, participantUserIDs []int64, moveToReview bool) (*models.Consultation, *models.WorkOrder, error)
	GetConsultationByID(id int64) (*models.Consultation, error)
	ListConsultations(workOrderID *int64, participantUserID *int64, status string) ([]models.Consultation, error)
	AcknowledgeConsultation(consultationID int64, userID int64) (*models.Consultation, error)
	RecordConsultationOpinion(op *models.ConsultationOpinion) (*models.ConsultationOpinion, *models.Consultation, error)
	ResolveConsultation(consultationID int64, resolvedBy int64, resolutionNotes string, moveToPendingDecision bool) (*models.Consultation, *models.WorkOrder, error)

	// Decisiones versionadas y autoridad delegada (US-28 / AC03)
	GetDelegationSettings() (models.DelegationSettings, error)
	UpdateDelegationSettings(settings models.DelegationSettings) (models.DelegationSettings, error)
	CreateDecision(d *models.Decision, moveToPendingDecision bool) (*models.Decision, *models.WorkOrder, error)
	GetDecisionByID(id int64) (*models.Decision, error)
	ListDecisions(workOrderID *int64, status string) ([]models.Decision, error)
	UpdateDecisionProposal(id int64, expectedVersion int, patch *models.Decision) (*models.Decision, int, error)
	RecordDecisionApproval(approval *models.DecisionApproval, newDecisionStatus string, delegationUsed bool, moveWOToExecution bool) (*models.DecisionApproval, *models.Decision, *models.WorkOrder, error)

	// Notificaciones internas (US-29 / AC03 / AC04)
	CreateNotification(n *models.InternalNotification) (*models.InternalNotification, error)
	ListUserNotifications(userID int64, unreadOnly bool, limit int) ([]models.InternalNotification, int, error)
	MarkNotificationRead(userID int64, notificationID int64) error
	MarkAllNotificationsRead(userID int64) (int, error)

	// Biblioteca de Procedimientos Versionados y Pasos por OT (US-30 / AC06)
	ListGuides(filter GuideFilter) ([]models.TechnicalGuide, error)
	GetGuideByID(id int64) (*models.TechnicalGuide, error)
	GetGuideVersionByID(versionID int64) (*models.GuideVersion, error)
	CreateGuideWithInitialVersion(g *models.TechnicalGuide, v *models.GuideVersion) (*models.TechnicalGuide, error)
	CreateGuideRevision(guideID int64, v *models.GuideVersion) (*models.GuideVersion, *models.TechnicalGuide, error)
	UpdateDraftGuideVersion(versionID int64, patch *models.GuideVersion) (*models.GuideVersion, error)
	TransitionGuideVersionStatus(versionID int64, toStatus string, reviewerID int64, reviewNotes string) (*models.GuideVersion, error)
	LinkGuideVersionToWorkOrder(workOrderID int64, guideVersionID int64, linkedBy int64) (*models.TicketGuideLink, error)
	ListTicketGuides(workOrderID int64) ([]models.TicketGuideLink, error)
	RecordTicketGuideStep(workOrderID int64, guideVersionID int64, stepNumber int, outcome string, notes string, evidenceAttID string, interventionID *int64, actorID int64) (*models.TicketGuideStepExecution, error)
	HasLinkedGuideOrDraft(workOrderID int64) (bool, error)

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
	mu            sync.RWMutex
	nextUserID       int64
	nextAssetID      int64
	nextWOID         int64
	nextIntID        int64
	nextAssignID     int64
	nextEscID        int64
	nextAlertID      int64
	nextConsultID    int64
	nextPartID       int64
	nextOpinionID    int64
	nextDecisionID   int64
	nextApprovalID   int64
	nextNotifID      int64
	nextAuditID      int64
	users            map[int64]*models.User
	sessions         map[string]*models.UserSession // key: tokenHash
	assets           map[int64]*models.Asset
	workOrders       map[int64]*models.WorkOrder
	interventions    map[int64][]*models.Intervention      // key: workOrderID
	assignments      map[int64]*models.WorkOrderAssignment // key: assignmentID
	policies         map[string]*models.EscalationPolicy   // key: P1..P4
	escalations      map[int64]*models.WorkOrderEscalation // key: escalationID
	escalationAlerts map[string]*models.EscalationAlert    // key: dedupKey
	consultations    map[int64]*models.Consultation        // key: consultationID
	delegation       models.DelegationSettings
	decisions        map[int64]*models.Decision             // key: decisionID
	notifications    map[int64]*models.InternalNotification // key: notificationID
	nextGuideID      int64
	nextGuideVerID   int64
	nextGuideLinkID  int64
	nextGuideStepID  int64
	guides           map[int64]*models.TechnicalGuide          // key: guideID
	guideVersions    map[int64]*models.GuideVersion            // key: versionID
	ticketGuideLinks map[int64][]*models.TicketGuideLink       // key: workOrderID
	ticketGuideSteps map[string]*models.TicketGuideStepExecution // key: "woID:verID:stepNum"
	attachments      map[string]*models.Attachment
	auditEvents      []models.AuditEvent
}

func NewMemoryFieldServiceRepository() *MemoryFieldServiceRepository {
	r := &MemoryFieldServiceRepository{
		nextUserID:       1,
		nextAssetID:      1,
		nextWOID:         1,
		nextIntID:        1,
		nextAssignID:     1,
		nextEscID:        1,
		nextAlertID:      1,
		nextConsultID:    1,
		nextPartID:       1,
		nextOpinionID:    1,
		nextDecisionID:   1,
		nextApprovalID:   1,
		nextNotifID:      1,
		nextGuideID:      1,
		nextGuideVerID:   1,
		nextGuideLinkID:  1,
		nextGuideStepID:  1,
		nextAuditID:      1,
		users:            make(map[int64]*models.User),
		sessions:         make(map[string]*models.UserSession),
		assets:           make(map[int64]*models.Asset),
		workOrders:       make(map[int64]*models.WorkOrder),
		interventions:    make(map[int64][]*models.Intervention),
		assignments:      make(map[int64]*models.WorkOrderAssignment),
		policies:         make(map[string]*models.EscalationPolicy),
		escalations:      make(map[int64]*models.WorkOrderEscalation),
		escalationAlerts: make(map[string]*models.EscalationAlert),
		consultations:    make(map[int64]*models.Consultation),
		delegation: models.DelegationSettings{
			Active:              false,
			TechnicalLimitNotes: "Intervenciones técnicas estándar dentro de inventario; sin compras ni compromisos comerciales.",
			EconomicLimitNotes:  "Compras, repuestos y compromisos comerciales requieren autorización expresa de Dirección.",
			UpdatedAt:           time.Now().UTC(),
		},
		decisions:        make(map[int64]*models.Decision),
		notifications:    make(map[int64]*models.InternalNotification),
		guides:           make(map[int64]*models.TechnicalGuide),
		guideVersions:    make(map[int64]*models.GuideVersion),
		ticketGuideLinks: make(map[int64][]*models.TicketGuideLink),
		ticketGuideSteps: make(map[string]*models.TicketGuideStepExecution),
		attachments:      make(map[string]*models.Attachment),
		auditEvents:      []models.AuditEvent{},
	}
	for _, p := range models.DefaultEscalationPolicies() {
		cp := p
		r.policies[p.Priority] = &cp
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

	if len(r.guides) == 0 {
		authorID := int64(1)
		reviewerID := int64(1)
		for _, u := range r.users {
			if u.Role == models.RoleCampo {
				authorID = u.ID
			}
			if u.Role == models.RoleNivel2 {
				reviewerID = u.ID
			}
		}
		for _, spec := range DefaultSeedTechnicalGuides() {
			g := spec.Guide
			g.ID = r.nextGuideID
			r.nextGuideID++
			g.CreatedBy = authorID
			g.CreatedAt = now
			g.UpdatedAt = now
			r.guides[g.ID] = &g

			v := spec.Version
			v.ID = r.nextGuideVerID
			r.nextGuideVerID++
			v.GuideID = g.ID
			v.ReferenceCode = g.ReferenceCode
			v.Revision = 1
			v.Status = "validado"
			v.AuthorID = authorID
			revID := reviewerID
			v.ReviewerID = &revID
			tVal := now
			v.ReviewedAt = &tVal
			v.ValidatedAt = &tVal
			v.CreatedAt = now
			v.UpdatedAt = now
			r.guideVersions[v.ID] = &v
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

func (r *MemoryFieldServiceRepository) enrichWorkOrderLocked(wo *models.WorkOrder) models.WorkOrder {
	cp := *wo
	if cp.AssetID > 0 {
		if a, ok := r.assets[cp.AssetID]; ok {
			cp.AssetCode = a.AssetCode
			if cp.Site == "" {
				cp.Site = a.Site
			}
			if cp.ClientName == "" {
				cp.ClientName = a.ClientName
			}
			if cp.Modality == "" {
				cp.Modality = a.Modality
			}
			if cp.Manufacturer == "" {
				cp.Manufacturer = a.Manufacturer
			}
			if cp.Model == "" {
				cp.Model = a.Model
			}
			if cp.SerialNumber == "" {
				cp.SerialNumber = a.SerialNumber
			}
		}
	}
	if cp.PrimaryAssigneeID != nil {
		if u, ok := r.users[*cp.PrimaryAssigneeID]; ok {
			cp.PrimaryAssigneeName = u.FullName
		}
	}
	if cp.BackupAssigneeID != nil {
		if u, ok := r.users[*cp.BackupAssigneeID]; ok {
			cp.BackupAssigneeName = u.FullName
		}
	}
	if cp.ExternalAssigneeID != nil {
		if u, ok := r.users[*cp.ExternalAssigneeID]; ok {
			cp.ExternalAssigneeName = u.FullName
		}
	}
	if cp.CreatedBy != nil {
		if u, ok := r.users[*cp.CreatedBy]; ok {
			cp.CreatedByName = u.FullName
		}
	}
	cp.InterventionsCount = len(r.interventions[cp.ID])
	attCount := 0
	for _, a := range r.attachments {
		if a.WorkOrderID != nil && *a.WorkOrderID == cp.ID {
			attCount++
		}
	}
	cp.AttachmentsCount = attCount
	cp.IsOverdue = cp.Status != "cerrada" && cp.DueAt != nil && cp.DueAt.Before(time.Now().UTC())
	return cp
}

func (r *MemoryFieldServiceRepository) CreateWorkOrder(wo *models.WorkOrder) (*models.WorkOrder, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if wo.IdempotencyKey != "" {
		for _, existing := range r.workOrders {
			if existing.IdempotencyKey == wo.IdempotencyKey {
				ret := r.enrichWorkOrderLocked(existing)
				return &ret, ErrDuplicate
			}
		}
	}
	now := time.Now().UTC()
	cp := *wo
	cp.ID = r.nextWOID
	if cp.Code == "" {
		cp.Code = fmt.Sprintf("OT-%d-%04d", now.Year(), cp.ID)
	}
	if cp.Version <= 0 {
		cp.Version = 1
	}
	if cp.Origin == "" {
		cp.Origin = "manual"
	}
	if cp.Priority == "" {
		cp.Priority = "P3"
	}
	if cp.OperationalStatus == "" {
		cp.OperationalStatus = "DEGRADED"
	}
	if cp.Status == "" {
		if cp.PrimaryAssigneeID != nil {
			cp.Status = "asignada"
		} else {
			cp.Status = "recibida"
		}
	}
	cp.CreatedAt = now
	cp.UpdatedAt = now
	r.workOrders[cp.ID] = &cp
	r.nextWOID++
	ret := r.enrichWorkOrderLocked(&cp)
	return &ret, nil
}

func (r *MemoryFieldServiceRepository) GetWorkOrderByID(id int64) (*models.WorkOrder, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	wo, ok := r.workOrders[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := r.enrichWorkOrderLocked(wo)
	return &cp, nil
}

func (r *MemoryFieldServiceRepository) GetWorkOrderByIdempotencyKey(key string) (*models.WorkOrder, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	k := strings.TrimSpace(key)
	if k == "" {
		return nil, ErrNotFound
	}
	for _, wo := range r.workOrders {
		if wo.IdempotencyKey == k {
			cp := r.enrichWorkOrderLocked(wo)
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (r *MemoryFieldServiceRepository) ListWorkOrders(filter WorkOrderFilter) ([]models.WorkOrder, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	now := time.Now().UTC()
	origin := strings.ToLower(strings.TrimSpace(filter.Origin))
	priority := strings.ToUpper(strings.TrimSpace(filter.Priority))
	status := strings.ToLower(strings.TrimSpace(filter.Status))
	mod := strings.ToUpper(strings.TrimSpace(filter.Modality))
	q := strings.ToLower(strings.TrimSpace(filter.Search))

	out := make([]models.WorkOrder, 0, len(r.workOrders))
	for _, wo := range r.workOrders {
		if filter.RestrictExternalUID != nil {
			uid := *filter.RestrictExternalUID
			assigned := (wo.ExternalAssigneeID != nil && *wo.ExternalAssigneeID == uid) ||
				(wo.PrimaryAssigneeID != nil && *wo.PrimaryAssigneeID == uid)
			if !assigned {
				continue
			}
		}
		cp := r.enrichWorkOrderLocked(wo)
		if origin != "" {
			if origin == "telemetry" {
				if !strings.HasPrefix(strings.ToLower(cp.Origin), "telemetry") {
					continue
				}
			} else if strings.ToLower(cp.Origin) != origin {
				continue
			}
		}
		if priority != "" && strings.ToUpper(cp.Priority) != priority {
			continue
		}
		if status != "" && strings.ToLower(cp.Status) != status {
			continue
		}
		if mod != "" && strings.ToUpper(cp.Modality) != mod {
			continue
		}
		if filter.AssetID != nil && cp.AssetID != *filter.AssetID {
			continue
		}
		if filter.MineUserID != nil {
			uid := *filter.MineUserID
			isMine := (cp.PrimaryAssigneeID != nil && *cp.PrimaryAssigneeID == uid) ||
				(cp.BackupAssigneeID != nil && *cp.BackupAssigneeID == uid) ||
				(cp.ExternalAssigneeID != nil && *cp.ExternalAssigneeID == uid)
			if !isMine {
				continue
			}
		}
		if filter.OnlyCritical && (strings.ToUpper(cp.Priority) != "P1" || cp.Status == "cerrada") {
			continue
		}
		if filter.OnlyOverdue && !(cp.Status != "cerrada" && cp.DueAt != nil && cp.DueAt.Before(now)) {
			continue
		}
		if filter.OnlyPendingConsult && cp.Status != "en_revision" && cp.Status != "pendiente_decision" {
			continue
		}
		if q != "" {
			hay := strings.ToLower(cp.Code + " " + cp.Title + " " + cp.Description + " " + cp.FaultCode + " " +
				cp.Site + " " + cp.ClientName + " " + cp.Manufacturer + " " + cp.Model + " " + cp.SerialNumber + " " +
				cp.AssetCode + " " + cp.PrimaryAssigneeName + " " + cp.BackupAssigneeName + " " + cp.SourceIncidentID)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, cp)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].ID > out[j].ID
	})
	return out, nil
}

func (r *MemoryFieldServiceRepository) UpdateWorkOrder(id int64, expectedVersion int, patch *models.WorkOrder) (*models.WorkOrder, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	existing, ok := r.workOrders[id]
	if !ok {
		return nil, ErrNotFound
	}
	if expectedVersion > 0 && existing.Version != expectedVersion {
		return nil, fmt.Errorf("%w: versión esperada %d, versión actual %d", ErrVersionConflict, expectedVersion, existing.Version)
	}
	if strings.TrimSpace(patch.Title) != "" {
		existing.Title = strings.TrimSpace(patch.Title)
	}
	if patch.Description != "" {
		existing.Description = patch.Description
	}
	if patch.FaultCode != "" {
		existing.FaultCode = patch.FaultCode
	}
	if strings.TrimSpace(patch.Priority) != "" {
		existing.Priority = strings.ToUpper(strings.TrimSpace(patch.Priority))
	}
	if strings.TrimSpace(patch.OperationalStatus) != "" {
		existing.OperationalStatus = strings.ToUpper(strings.TrimSpace(patch.OperationalStatus))
	}
	if strings.TrimSpace(patch.Status) != "" {
		existing.Status = strings.ToLower(strings.TrimSpace(patch.Status))
		if existing.Status == "cerrada" {
			now := time.Now().UTC()
			existing.ClosedAt = &now
		}
	}
	if patch.PrimaryAssigneeID != nil {
		if *patch.PrimaryAssigneeID <= 0 {
			existing.PrimaryAssigneeID = nil
		} else {
			v := *patch.PrimaryAssigneeID
			existing.PrimaryAssigneeID = &v
		}
	}
	if patch.BackupAssigneeID != nil {
		if *patch.BackupAssigneeID <= 0 {
			existing.BackupAssigneeID = nil
		} else {
			v := *patch.BackupAssigneeID
			existing.BackupAssigneeID = &v
		}
	}
	if patch.ExternalAssigneeID != nil {
		if *patch.ExternalAssigneeID <= 0 {
			existing.ExternalAssigneeID = nil
		} else {
			v := *patch.ExternalAssigneeID
			existing.ExternalAssigneeID = &v
		}
	}
	if patch.NextAction != "" {
		existing.NextAction = patch.NextAction
	}
	if patch.DueAt != nil {
		t := patch.DueAt.UTC()
		existing.DueAt = &t
	}
	existing.Version++
	existing.UpdatedAt = time.Now().UTC()
	cp := r.enrichWorkOrderLocked(existing)
	return &cp, nil
}

func (r *MemoryFieldServiceRepository) IsExternalUserAssignedToWorkOrder(workOrderID int64, userID int64) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	wo, ok := r.workOrders[workOrderID]
	if !ok {
		return false, nil
	}
	return (wo.ExternalAssigneeID != nil && *wo.ExternalAssigneeID == userID) ||
		(wo.PrimaryAssigneeID != nil && *wo.PrimaryAssigneeID == userID), nil
}

func (r *MemoryFieldServiceRepository) attachInterventionFilesLocked(iv models.Intervention) models.Intervention {
	atts := make([]models.Attachment, 0)
	for _, a := range r.attachments {
		if a.InterventionID != nil && *a.InterventionID == iv.ID {
			atts = append(atts, *a)
		}
	}
	sort.Slice(atts, func(i, j int) bool { return atts[i].CreatedAt.Before(atts[j].CreatedAt) })
	iv.Attachments = atts
	return iv
}

func (r *MemoryFieldServiceRepository) GetInterventionByIdempotencyKey(key string) (*models.Intervention, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	k := strings.TrimSpace(key)
	if k == "" {
		return nil, ErrNotFound
	}
	for _, list := range r.interventions {
		for _, iv := range list {
			if iv.IdempotencyKey == k {
				cp := r.attachInterventionFilesLocked(*iv)
				return &cp, nil
			}
		}
	}
	return nil, ErrNotFound
}

func (r *MemoryFieldServiceRepository) CreateIntervention(iv *models.Intervention, newTicketStatus string, attachmentIDs []string) (*models.Intervention, *models.WorkOrder, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	wo, ok := r.workOrders[iv.WorkOrderID]
	if !ok {
		return nil, nil, ErrNotFound
	}
	if key := strings.TrimSpace(iv.IdempotencyKey); key != "" {
		for _, list := range r.interventions {
			for _, existing := range list {
				if existing.IdempotencyKey == key {
					retIv := r.attachInterventionFilesLocked(*existing)
					retWO := r.enrichWorkOrderLocked(wo)
					return &retIv, &retWO, ErrDuplicate
				}
			}
		}
	}
	now := time.Now().UTC()
	cp := *iv
	cp.ID = r.nextIntID
	r.nextIntID++
	cp.WorkOrderCode = wo.Code
	cp.CreatedAt = now
	if u, ok := r.users[cp.AuthorID]; ok {
		cp.AuthorName = u.FullName
		cp.AuthorRole = string(u.Role)
	}
	r.interventions[wo.ID] = append(r.interventions[wo.ID], &cp)

	// Vincular evidencias ya subidas a esta intervención y a su OT
	ivID := cp.ID
	woID := wo.ID
	for _, attID := range attachmentIDs {
		if a, exists := r.attachments[attID]; exists {
			a.InterventionID = &ivID
			if a.WorkOrderID == nil {
				a.WorkOrderID = &woID
			}
		}
	}

	if strings.TrimSpace(cp.NextAction) != "" {
		wo.NextAction = strings.TrimSpace(cp.NextAction)
	}
	if cp.NextDueAt != nil {
		t := cp.NextDueAt.UTC()
		wo.DueAt = &t
	}
	if strings.TrimSpace(newTicketStatus) != "" {
		wo.Status = strings.ToLower(strings.TrimSpace(newTicketStatus))
	}
	wo.Version++
	wo.UpdatedAt = now

	retIv := r.attachInterventionFilesLocked(cp)
	retWO := r.enrichWorkOrderLocked(wo)
	return &retIv, &retWO, nil
}

func (r *MemoryFieldServiceRepository) ListInterventionsByWorkOrder(workOrderID int64) ([]models.Intervention, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := r.interventions[workOrderID]
	out := make([]models.Intervention, 0, len(list))
	for i := len(list) - 1; i >= 0; i-- {
		out = append(out, r.attachInterventionFilesLocked(*list[i]))
	}
	return out, nil
}

func (r *MemoryFieldServiceRepository) ListRecentInterventions(restrictExternalUID *int64, limit int) ([]models.Intervention, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if limit <= 0 || limit > 200 {
		limit = 30
	}
	out := make([]models.Intervention, 0)
	for woID, list := range r.interventions {
		if restrictExternalUID != nil {
			wo := r.workOrders[woID]
			uid := *restrictExternalUID
			if wo == nil || !((wo.ExternalAssigneeID != nil && *wo.ExternalAssigneeID == uid) || (wo.PrimaryAssigneeID != nil && *wo.PrimaryAssigneeID == uid)) {
				continue
			}
		}
		for _, iv := range list {
			out = append(out, r.attachInterventionFilesLocked(*iv))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].ID > out[j].ID
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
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

func (r *MemoryFieldServiceRepository) HasVerificationIntervention(workOrderID int64) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, iv := range r.interventions[workOrderID] {
		if strings.EqualFold(iv.Type, "verificacion") {
			return true, nil
		}
	}
	return false, nil
}

func (r *MemoryFieldServiceRepository) enrichAssignmentLocked(a *models.WorkOrderAssignment) models.WorkOrderAssignment {
	cp := *a
	if cp.FromPrimaryID != nil {
		if u, ok := r.users[*cp.FromPrimaryID]; ok {
			cp.FromPrimaryName = u.FullName
		}
	}
	if u, ok := r.users[cp.ToPrimaryID]; ok {
		cp.ToPrimaryName = u.FullName
	}
	if cp.BackupAssigneeID != nil {
		if u, ok := r.users[*cp.BackupAssigneeID]; ok {
			cp.BackupAssigneeName = u.FullName
		}
	}
	if u, ok := r.users[cp.RequestedBy]; ok {
		cp.RequestedByName = u.FullName
	}
	if cp.RespondedBy != nil {
		if u, ok := r.users[*cp.RespondedBy]; ok {
			cp.RespondedByName = u.FullName
		}
	}
	return cp
}

func (r *MemoryFieldServiceRepository) CreateAssignment(a *models.WorkOrderAssignment) (*models.WorkOrderAssignment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.workOrders[a.WorkOrderID]; !ok {
		return nil, ErrNotFound
	}
	now := time.Now().UTC()
	cp := *a
	cp.ID = r.nextAssignID
	r.nextAssignID++
	cp.CreatedAt = now
	if cp.Status == "" {
		cp.Status = "pending"
	}
	r.assignments[cp.ID] = &cp
	ret := r.enrichAssignmentLocked(&cp)
	return &ret, nil
}

func (r *MemoryFieldServiceRepository) GetAssignmentByID(id int64) (*models.WorkOrderAssignment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.assignments[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := r.enrichAssignmentLocked(a)
	return &cp, nil
}

func (r *MemoryFieldServiceRepository) GetPendingHandoffByWorkOrder(workOrderID int64) (*models.WorkOrderAssignment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var latest *models.WorkOrderAssignment
	for _, a := range r.assignments {
		if a.WorkOrderID == workOrderID && a.Status == "pending" {
			if latest == nil || a.ID > latest.ID {
				latest = a
			}
		}
	}
	if latest == nil {
		return nil, ErrNotFound
	}
	cp := r.enrichAssignmentLocked(latest)
	return &cp, nil
}

func (r *MemoryFieldServiceRepository) ListAssignmentsByWorkOrder(workOrderID int64) ([]models.WorkOrderAssignment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]models.WorkOrderAssignment, 0)
	for _, a := range r.assignments {
		if a.WorkOrderID == workOrderID {
			out = append(out, r.enrichAssignmentLocked(a))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out, nil
}

func (r *MemoryFieldServiceRepository) ResolveAssignment(id int64, status string, respondedBy int64, responseNotes string, applyToWorkOrder bool, expectedWOVersion int) (*models.WorkOrderAssignment, *models.WorkOrder, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.assignments[id]
	if !ok {
		return nil, nil, ErrNotFound
	}
	wo, ok := r.workOrders[a.WorkOrderID]
	if !ok {
		return nil, nil, ErrNotFound
	}
	if expectedWOVersion > 0 && wo.Version != expectedWOVersion {
		return nil, nil, fmt.Errorf("%w: versión esperada %d, versión actual %d", ErrVersionConflict, expectedWOVersion, wo.Version)
	}
	now := time.Now().UTC()
	a.Status = status
	a.ResponseNotes = strings.TrimSpace(responseNotes)
	uid := respondedBy
	a.RespondedBy = &uid
	a.RespondedAt = &now

	if applyToWorkOrder {
		newPrimary := a.ToPrimaryID
		wo.PrimaryAssigneeID = &newPrimary
		if a.BackupAssigneeID != nil && *a.BackupAssigneeID > 0 {
			b := *a.BackupAssigneeID
			wo.BackupAssigneeID = &b
		} else if wo.BackupAssigneeID != nil && *wo.BackupAssigneeID == newPrimary {
			// Evitar que el nuevo titular quede duplicado como respaldo
			if a.FromPrimaryID != nil && *a.FromPrimaryID != newPrimary {
				prev := *a.FromPrimaryID
				wo.BackupAssigneeID = &prev
			} else {
				wo.BackupAssigneeID = nil
			}
		}
		if wo.Status == "recibida" {
			wo.Status = "asignada"
		}
		wo.Version++
		wo.UpdatedAt = now
	}

	retA := r.enrichAssignmentLocked(a)
	retWO := r.enrichWorkOrderLocked(wo)
	return &retA, &retWO, nil
}

func (r *MemoryFieldServiceRepository) FindFirstUserByRole(role models.UserRole) (*models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var match *models.User
	for _, u := range r.users {
		if u.Role == role && u.IsActive {
			if match == nil || u.ID < match.ID {
				match = u
			}
		}
	}
	if match == nil {
		return nil, ErrNotFound
	}
	cp := *match
	return &cp, nil
}

func (r *MemoryFieldServiceRepository) ListEscalationPolicies() ([]models.EscalationPolicy, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	order := []string{"P1", "P2", "P3", "P4"}
	out := make([]models.EscalationPolicy, 0, 4)
	for _, pr := range order {
		if p, ok := r.policies[pr]; ok {
			out = append(out, *p)
		}
	}
	return out, nil
}

func (r *MemoryFieldServiceRepository) UpsertEscalationPolicy(p models.EscalationPolicy) (*models.EscalationPolicy, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	pr := strings.ToUpper(strings.TrimSpace(p.Priority))
	cp := p
	cp.Priority = pr
	cp.UpdatedAt = time.Now().UTC()
	r.policies[pr] = &cp
	ret := cp
	return &ret, nil
}

func (r *MemoryFieldServiceRepository) enrichEscalationLocked(e *models.WorkOrderEscalation) models.WorkOrderEscalation {
	cp := *e
	if wo, ok := r.workOrders[cp.WorkOrderID]; ok {
		cp.WorkOrderCode = wo.Code
		cp.WorkOrderTitle = wo.Title
		cp.WorkOrderPriority = wo.Priority
	}
	if u, ok := r.users[cp.TargetUserID]; ok {
		cp.TargetUserName = u.FullName
		cp.TargetUserRole = string(u.Role)
	}
	if u, ok := r.users[cp.RequestedBy]; ok {
		cp.RequestedByName = u.FullName
	}
	if cp.RespondedBy != nil {
		if u, ok := r.users[*cp.RespondedBy]; ok {
			cp.RespondedByName = u.FullName
		}
	}
	if len(e.SharedAttachmentIDs) > 0 {
		cp.SharedAttachmentIDs = append([]string(nil), e.SharedAttachmentIDs...)
	}
	return cp
}

func (r *MemoryFieldServiceRepository) CreateEscalation(e *models.WorkOrderEscalation, setExternalAssignee bool, shareAttachmentIDs []string, moveToEscalated bool) (*models.WorkOrderEscalation, *models.WorkOrder, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	wo, ok := r.workOrders[e.WorkOrderID]
	if !ok {
		return nil, nil, ErrNotFound
	}
	if key := strings.TrimSpace(e.AlertDedupKey); key != "" {
		for _, existing := range r.escalations {
			if existing.AlertDedupKey == key {
				retE := r.enrichEscalationLocked(existing)
				retW := r.enrichWorkOrderLocked(wo)
				return &retE, &retW, ErrDuplicate
			}
		}
	}
	now := time.Now().UTC()
	cp := *e
	cp.ID = r.nextEscID
	r.nextEscID++
	if cp.Status == "" {
		cp.Status = "open"
	}
	if cp.TriggerType == "" {
		cp.TriggerType = "manual"
	}
	cp.SharedAttachmentIDs = append([]string(nil), shareAttachmentIDs...)
	cp.CreatedAt = now
	cp.UpdatedAt = now
	r.escalations[cp.ID] = &cp

	if setExternalAssignee {
		uid := cp.TargetUserID
		wo.ExternalAssigneeID = &uid
		for _, attID := range shareAttachmentIDs {
			if a, exists := r.attachments[attID]; exists && a.WorkOrderID != nil && *a.WorkOrderID == wo.ID {
				a.SharedWithExternal = true
			}
		}
	}
	if moveToEscalated && wo.Status != "escalada" && models.CanTransitionWorkOrder(wo.Status, "escalada") {
		wo.Status = "escalada"
	}
	wo.Version++
	wo.UpdatedAt = now

	retE := r.enrichEscalationLocked(&cp)
	retW := r.enrichWorkOrderLocked(wo)
	return &retE, &retW, nil
}

func (r *MemoryFieldServiceRepository) GetEscalationByID(id int64) (*models.WorkOrderEscalation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.escalations[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := r.enrichEscalationLocked(e)
	return &cp, nil
}

func (r *MemoryFieldServiceRepository) ListEscalations(workOrderID *int64, targetUserID *int64, onlyLevel string) ([]models.WorkOrderEscalation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	lvl := strings.ToLower(strings.TrimSpace(onlyLevel))
	out := make([]models.WorkOrderEscalation, 0)
	for _, e := range r.escalations {
		if workOrderID != nil && e.WorkOrderID != *workOrderID {
			continue
		}
		if targetUserID != nil && e.TargetUserID != *targetUserID {
			continue
		}
		if lvl != "" && strings.ToLower(e.Level) != lvl {
			continue
		}
		out = append(out, r.enrichEscalationLocked(e))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out, nil
}

func (r *MemoryFieldServiceRepository) UpdateEscalationStatus(id int64, status string, actorID int64, responseText string, suspensionReason string) (*models.WorkOrderEscalation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.escalations[id]
	if !ok {
		return nil, ErrNotFound
	}
	now := time.Now().UTC()
	e.Status = strings.ToLower(strings.TrimSpace(status))
	if e.Status == "acknowledged" && e.AcknowledgedAt == nil {
		e.AcknowledgedAt = &now
	}
	if strings.TrimSpace(responseText) != "" {
		e.ResponseText = strings.TrimSpace(responseText)
		uid := actorID
		e.RespondedBy = &uid
		e.RespondedAt = &now
	}
	if strings.TrimSpace(suspensionReason) != "" {
		e.SuspensionReason = strings.TrimSpace(suspensionReason)
	}
	e.UpdatedAt = now
	cp := r.enrichEscalationLocked(e)
	return &cp, nil
}

func (r *MemoryFieldServiceRepository) CreateEscalationAlertIfNew(alert *models.EscalationAlert) (bool, *models.EscalationAlert, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := strings.TrimSpace(alert.DedupKey)
	if existing, ok := r.escalationAlerts[k]; ok {
		cp := *existing
		return false, &cp, nil
	}
	cp := *alert
	cp.ID = r.nextAlertID
	r.nextAlertID++
	cp.DedupKey = k
	cp.CreatedAt = time.Now().UTC()
	if wo, ok := r.workOrders[cp.WorkOrderID]; ok {
		cp.WorkOrderCode = wo.Code
	}
	r.escalationAlerts[k] = &cp
	ret := cp
	return true, &ret, nil
}

func (r *MemoryFieldServiceRepository) ListEscalationAlerts(workOrderID *int64, limit int) ([]models.EscalationAlert, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	out := make([]models.EscalationAlert, 0)
	for _, a := range r.escalationAlerts {
		if workOrderID != nil && a.WorkOrderID != *workOrderID {
			continue
		}
		out = append(out, *a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// ---------- US-27: Mesa Técnica (Consultas y Opiniones) en Memoria ----------

func (r *MemoryFieldServiceRepository) enrichConsultationLocked(c *models.Consultation) models.Consultation {
	cp := *c
	if wo, ok := r.workOrders[cp.WorkOrderID]; ok {
		cp.WorkOrderCode = wo.Code
		cp.WorkOrderTitle = wo.Title
	}
	if u, ok := r.users[cp.CreatedBy]; ok {
		cp.CreatedByName = u.FullName
		cp.CreatedByRole = string(u.Role)
	}
	if cp.ResolvedBy != nil {
		if u, ok := r.users[*cp.ResolvedBy]; ok {
			cp.ResolvedByName = u.FullName
		}
	}
	if len(c.Alternatives) > 0 {
		cp.Alternatives = append([]string(nil), c.Alternatives...)
	} else {
		cp.Alternatives = []string{}
	}
	if len(c.EvidenceAttachmentIDs) > 0 {
		cp.EvidenceAttachmentIDs = append([]string(nil), c.EvidenceAttachmentIDs...)
	} else {
		cp.EvidenceAttachmentIDs = []string{}
	}
	parts := make([]models.ConsultationParticipant, len(c.Participants))
	for i, p := range c.Participants {
		pp := p
		if u, ok := r.users[pp.UserID]; ok {
			pp.UserName = u.FullName
			pp.UserRole = string(u.Role)
		}
		parts[i] = pp
	}
	cp.Participants = parts

	ops := make([]models.ConsultationOpinion, len(c.Opinions))
	for i, o := range c.Opinions {
		oo := o
		if u, ok := r.users[oo.AuthorID]; ok {
			oo.AuthorName = u.FullName
			oo.AuthorRole = string(u.Role)
		}
		ops[i] = oo
	}
	cp.Opinions = ops
	cp.Summary = models.ComputeConsultationSummary(&cp, time.Now().UTC())
	return cp
}

func (r *MemoryFieldServiceRepository) CreateConsultation(c *models.Consultation, participantUserIDs []int64, moveToReview bool) (*models.Consultation, *models.WorkOrder, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	wo, ok := r.workOrders[c.WorkOrderID]
	if !ok {
		return nil, nil, ErrNotFound
	}
	now := time.Now().UTC()
	cp := *c
	cp.ID = r.nextConsultID
	r.nextConsultID++
	if cp.Status == "" {
		cp.Status = "open"
	}
	cp.Alternatives = append([]string(nil), c.Alternatives...)
	cp.EvidenceAttachmentIDs = append([]string(nil), c.EvidenceAttachmentIDs...)
	cp.CreatedAt = now
	cp.UpdatedAt = now
	cp.Opinions = []models.ConsultationOpinion{}

	seen := make(map[int64]bool)
	cp.Participants = make([]models.ConsultationParticipant, 0, len(participantUserIDs))
	for _, uid := range participantUserIDs {
		if uid <= 0 || seen[uid] {
			continue
		}
		seen[uid] = true
		cp.Participants = append(cp.Participants, models.ConsultationParticipant{
			ID:             r.nextPartID,
			ConsultationID: cp.ID,
			UserID:         uid,
			NotifiedAt:     now,
			LatestStance:   "pendiente",
		})
		r.nextPartID++
	}
	r.consultations[cp.ID] = &cp

	if moveToReview && wo.Status != "en_revision" && models.CanTransitionWorkOrder(wo.Status, "en_revision") {
		wo.Status = "en_revision"
		wo.Version++
		wo.UpdatedAt = now
	}

	retC := r.enrichConsultationLocked(&cp)
	retW := r.enrichWorkOrderLocked(wo)
	return &retC, &retW, nil
}

func (r *MemoryFieldServiceRepository) GetConsultationByID(id int64) (*models.Consultation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.consultations[id]
	if !ok {
		return nil, ErrNotFound
	}
	ret := r.enrichConsultationLocked(c)
	return &ret, nil
}

func (r *MemoryFieldServiceRepository) ListConsultations(workOrderID *int64, participantUserID *int64, status string) ([]models.Consultation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	st := strings.ToLower(strings.TrimSpace(status))
	out := make([]models.Consultation, 0)
	for _, c := range r.consultations {
		if workOrderID != nil && c.WorkOrderID != *workOrderID {
			continue
		}
		if st != "" && !strings.EqualFold(c.Status, st) {
			continue
		}
		if participantUserID != nil {
			matched := c.CreatedBy == *participantUserID
			for _, p := range c.Participants {
				if p.UserID == *participantUserID {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		out = append(out, r.enrichConsultationLocked(c))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out, nil
}

func (r *MemoryFieldServiceRepository) AcknowledgeConsultation(consultationID int64, userID int64) (*models.Consultation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.consultations[consultationID]
	if !ok {
		return nil, ErrNotFound
	}
	now := time.Now().UTC()
	found := false
	for i := range c.Participants {
		if c.Participants[i].UserID == userID {
			if c.Participants[i].AcknowledgedAt == nil {
				t := now
				c.Participants[i].AcknowledgedAt = &t
			}
			// IMPORTANTE (US-27 / AC03): confirmar lectura NO cambia LatestStance ni aprueba.
			found = true
			break
		}
	}
	if !found {
		t := now
		c.Participants = append(c.Participants, models.ConsultationParticipant{
			ID:             r.nextPartID,
			ConsultationID: c.ID,
			UserID:         userID,
			NotifiedAt:     now,
			AcknowledgedAt: &t,
			LatestStance:   "pendiente",
		})
		r.nextPartID++
	}
	c.UpdatedAt = now
	ret := r.enrichConsultationLocked(c)
	return &ret, nil
}

func (r *MemoryFieldServiceRepository) RecordConsultationOpinion(op *models.ConsultationOpinion) (*models.ConsultationOpinion, *models.Consultation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.consultations[op.ConsultationID]
	if !ok {
		return nil, nil, ErrNotFound
	}
	now := time.Now().UTC()
	cpOp := *op
	cpOp.ID = r.nextOpinionID
	r.nextOpinionID++
	cpOp.CreatedAt = now
	if u, exists := r.users[cpOp.AuthorID]; exists {
		cpOp.AuthorName = u.FullName
		cpOp.AuthorRole = string(u.Role)
	}
	c.Opinions = append(c.Opinions, cpOp)

	found := false
	for i := range c.Participants {
		if c.Participants[i].UserID == op.AuthorID {
			if c.Participants[i].AcknowledgedAt == nil {
				t := now
				c.Participants[i].AcknowledgedAt = &t
			}
			c.Participants[i].LatestStance = cpOp.Stance
			tResp := now
			c.Participants[i].LastRespondedAt = &tResp
			found = true
			break
		}
	}
	if !found {
		t := now
		tResp := now
		c.Participants = append(c.Participants, models.ConsultationParticipant{
			ID:              r.nextPartID,
			ConsultationID:  c.ID,
			UserID:          op.AuthorID,
			NotifiedAt:      now,
			AcknowledgedAt:  &t,
			LatestStance:    cpOp.Stance,
			LastRespondedAt: &tResp,
		})
		r.nextPartID++
	}
	c.UpdatedAt = now
	retC := r.enrichConsultationLocked(c)
	return &cpOp, &retC, nil
}

func (r *MemoryFieldServiceRepository) ResolveConsultation(consultationID int64, resolvedBy int64, resolutionNotes string, moveToPendingDecision bool) (*models.Consultation, *models.WorkOrder, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.consultations[consultationID]
	if !ok {
		return nil, nil, ErrNotFound
	}
	wo, ok := r.workOrders[c.WorkOrderID]
	if !ok {
		return nil, nil, ErrNotFound
	}
	now := time.Now().UTC()
	c.Status = "resolved"
	c.ResolutionNotes = strings.TrimSpace(resolutionNotes)
	uid := resolvedBy
	c.ResolvedBy = &uid
	c.ResolvedAt = &now
	c.UpdatedAt = now

	if moveToPendingDecision && wo.Status != "pendiente_decision" && models.CanTransitionWorkOrder(wo.Status, "pendiente_decision") {
		wo.Status = "pendiente_decision"
		wo.Version++
		wo.UpdatedAt = now
	}
	retC := r.enrichConsultationLocked(c)
	retW := r.enrichWorkOrderLocked(wo)
	return &retC, &retW, nil
}

// ---------- US-28: Decisiones Versionadas y Autoridad Delegada en Memoria ----------

func (r *MemoryFieldServiceRepository) enrichDelegationLocked() models.DelegationSettings {
	cp := r.delegation
	if cp.ActivatedBy != nil {
		if u, ok := r.users[*cp.ActivatedBy]; ok {
			cp.ActivatedByName = u.FullName
		}
	}
	return cp
}

func (r *MemoryFieldServiceRepository) GetDelegationSettings() (models.DelegationSettings, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.enrichDelegationLocked(), nil
}

func (r *MemoryFieldServiceRepository) UpdateDelegationSettings(settings models.DelegationSettings) (models.DelegationSettings, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := settings
	cp.UpdatedAt = time.Now().UTC()
	if strings.TrimSpace(cp.TechnicalLimitNotes) == "" {
		cp.TechnicalLimitNotes = r.delegation.TechnicalLimitNotes
	}
	if strings.TrimSpace(cp.EconomicLimitNotes) == "" {
		cp.EconomicLimitNotes = r.delegation.EconomicLimitNotes
	}
	r.delegation = cp
	return r.enrichDelegationLocked(), nil
}

func (r *MemoryFieldServiceRepository) enrichDecisionLocked(d *models.Decision) models.Decision {
	cp := *d
	if wo, ok := r.workOrders[cp.WorkOrderID]; ok {
		cp.WorkOrderCode = wo.Code
		cp.WorkOrderTitle = wo.Title
	}
	if u, ok := r.users[cp.CreatedBy]; ok {
		cp.CreatedByName = u.FullName
	}
	if cp.ExecutorUserID != nil {
		if u, ok := r.users[*cp.ExecutorUserID]; ok {
			cp.ExecutorUserName = u.FullName
		}
	}
	if cp.ResolvedBy != nil {
		if u, ok := r.users[*cp.ResolvedBy]; ok {
			cp.ResolvedByName = u.FullName
		}
	}
	apps := make([]models.DecisionApproval, len(d.Approvals))
	for i, a := range d.Approvals {
		aa := a
		if u, ok := r.users[aa.ApproverID]; ok {
			aa.ApproverName = u.FullName
			aa.ApproverRole = string(u.Role)
		}
		apps[i] = aa
	}
	cp.Approvals = apps
	cp.Summary = models.ComputeDecisionSummary(&cp, r.enrichDelegationLocked(), time.Now().UTC())
	return cp
}

func (r *MemoryFieldServiceRepository) CreateDecision(d *models.Decision, moveToPendingDecision bool) (*models.Decision, *models.WorkOrder, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	wo, ok := r.workOrders[d.WorkOrderID]
	if !ok {
		return nil, nil, ErrNotFound
	}
	now := time.Now().UTC()
	cp := *d
	cp.ID = r.nextDecisionID
	r.nextDecisionID++
	cp.Version = 1
	if cp.Scope == "" {
		cp.Scope = "tecnica"
	}
	cp.Status = "pending_approval"
	cp.Approvals = []models.DecisionApproval{}
	cp.CreatedAt = now
	cp.UpdatedAt = now
	r.decisions[cp.ID] = &cp

	if moveToPendingDecision && wo.Status != "pendiente_decision" && models.CanTransitionWorkOrder(wo.Status, "pendiente_decision") {
		wo.Status = "pendiente_decision"
		wo.Version++
		wo.UpdatedAt = now
	}
	retD := r.enrichDecisionLocked(&cp)
	retW := r.enrichWorkOrderLocked(wo)
	return &retD, &retW, nil
}

func (r *MemoryFieldServiceRepository) GetDecisionByID(id int64) (*models.Decision, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	d, ok := r.decisions[id]
	if !ok {
		return nil, ErrNotFound
	}
	ret := r.enrichDecisionLocked(d)
	return &ret, nil
}

func (r *MemoryFieldServiceRepository) ListDecisions(workOrderID *int64, status string) ([]models.Decision, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	st := strings.ToLower(strings.TrimSpace(status))
	out := make([]models.Decision, 0)
	for _, d := range r.decisions {
		if workOrderID != nil && d.WorkOrderID != *workOrderID {
			continue
		}
		if st != "" && !strings.EqualFold(d.Status, st) {
			continue
		}
		out = append(out, r.enrichDecisionLocked(d))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out, nil
}

func (r *MemoryFieldServiceRepository) UpdateDecisionProposal(id int64, expectedVersion int, patch *models.Decision) (*models.Decision, int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	d, ok := r.decisions[id]
	if !ok {
		return nil, 0, ErrNotFound
	}
	if expectedVersion > 0 && d.Version != expectedVersion {
		return nil, 0, fmt.Errorf("%w: versión esperada %d, versión actual %d", ErrVersionConflict, expectedVersion, d.Version)
	}
	now := time.Now().UTC()
	d.Version++
	if strings.TrimSpace(patch.Proposal) != "" {
		d.Proposal = strings.TrimSpace(patch.Proposal)
	}
	if strings.TrimSpace(patch.Scope) != "" {
		d.Scope = strings.ToLower(strings.TrimSpace(patch.Scope))
	}
	if patch.Conditions != "" {
		d.Conditions = strings.TrimSpace(patch.Conditions)
	}
	if patch.VerificationCriteria != "" {
		d.VerificationCriteria = strings.TrimSpace(patch.VerificationCriteria)
	}
	if patch.ExecutorUserID != nil {
		d.ExecutorUserID = patch.ExecutorUserID
	}
	if patch.ExecutionDueAt != nil {
		d.ExecutionDueAt = patch.ExecutionDueAt
	}
	d.RequiresFinancialAuth = patch.RequiresFinancialAuth || d.Scope == "economica" || d.Scope == "excepcion"
	d.Status = "pending_approval"
	d.DelegationUsed = false
	d.ResolvedBy = nil
	d.ResolvedAt = nil
	d.UpdatedAt = now

	// Regla crítica US-28 / AC03: editar una propuesta invalida TODAS las aprobaciones previas
	invalidated := 0
	reason := fmt.Sprintf("Propuesta editada a nueva versión v%d", d.Version)
	for i := range d.Approvals {
		if !d.Approvals[i].Invalidated {
			d.Approvals[i].Invalidated = true
			d.Approvals[i].InvalidatedReason = reason
			invalidated++
		}
	}
	ret := r.enrichDecisionLocked(d)
	return &ret, invalidated, nil
}

func (r *MemoryFieldServiceRepository) RecordDecisionApproval(approval *models.DecisionApproval, newDecisionStatus string, delegationUsed bool, moveWOToExecution bool) (*models.DecisionApproval, *models.Decision, *models.WorkOrder, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	d, ok := r.decisions[approval.DecisionID]
	if !ok {
		return nil, nil, nil, ErrNotFound
	}
	wo, ok := r.workOrders[d.WorkOrderID]
	if !ok {
		return nil, nil, nil, ErrNotFound
	}
	now := time.Now().UTC()
	cpA := *approval
	cpA.ID = r.nextApprovalID
	r.nextApprovalID++
	cpA.DecisionVersion = d.Version
	cpA.CreatedAt = now
	if u, exists := r.users[cpA.ApproverID]; exists {
		cpA.ApproverName = u.FullName
		cpA.ApproverRole = string(u.Role)
	}
	d.Approvals = append(d.Approvals, cpA)

	if strings.TrimSpace(newDecisionStatus) != "" {
		d.Status = strings.ToLower(strings.TrimSpace(newDecisionStatus))
		if d.Status == "approved" || d.Status == "rejected" {
			uid := cpA.ApproverID
			d.ResolvedBy = &uid
			d.ResolvedAt = &now
		}
	}
	if delegationUsed {
		d.DelegationUsed = true
	}
	d.UpdatedAt = now

	if moveWOToExecution && wo.Status != "en_ejecucion" && models.CanTransitionWorkOrder(wo.Status, "en_ejecucion") {
		wo.Status = "en_ejecucion"
		wo.Version++
		wo.UpdatedAt = now
	}
	retD := r.enrichDecisionLocked(d)
	retW := r.enrichWorkOrderLocked(wo)
	return &cpA, &retD, &retW, nil
}

// ---------- US-29: Notificaciones Internas en Memoria ----------

func (r *MemoryFieldServiceRepository) CreateNotification(n *models.InternalNotification) (*models.InternalNotification, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *n
	cp.ID = r.nextNotifID
	r.nextNotifID++
	if cp.Category == "" {
		cp.Category = "system"
	}
	if cp.Severity == "" {
		cp.Severity = "info"
	}
	cp.CreatedAt = time.Now().UTC()
	if cp.WorkOrderID != nil {
		if wo, ok := r.workOrders[*cp.WorkOrderID]; ok {
			cp.WorkOrderCode = wo.Code
		}
	}
	r.notifications[cp.ID] = &cp
	ret := cp
	return &ret, nil
}

func (r *MemoryFieldServiceRepository) ListUserNotifications(userID int64, unreadOnly bool, limit int) ([]models.InternalNotification, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	all := make([]models.InternalNotification, 0)
	unread := 0
	for _, n := range r.notifications {
		if n.UserID != userID {
			continue
		}
		if !n.IsRead {
			unread++
		}
		if unreadOnly && n.IsRead {
			continue
		}
		all = append(all, *n)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID > all[j].ID })
	if len(all) > limit {
		all = all[:limit]
	}
	return all, unread, nil
}

func (r *MemoryFieldServiceRepository) MarkNotificationRead(userID int64, notificationID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.notifications[notificationID]
	if !ok || n.UserID != userID {
		return ErrNotFound
	}
	if !n.IsRead {
		now := time.Now().UTC()
		n.IsRead = true
		n.ReadAt = &now
	}
	return nil
}

func (r *MemoryFieldServiceRepository) MarkAllNotificationsRead(userID int64) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	count := 0
	for _, n := range r.notifications {
		if n.UserID == userID && !n.IsRead {
			n.IsRead = true
			t := now
			n.ReadAt = &t
			count++
		}
	}
	return count, nil
}

// ============================================================================
// US-30: Seed y Persistencia en Memoria de Biblioteca de Guías Versionadas
// ============================================================================

type SeedTechnicalGuideSpec struct {
	Guide   models.TechnicalGuide
	Version models.GuideVersion
}

func DefaultSeedTechnicalGuides() []SeedTechnicalGuideSpec {
	return []SeedTechnicalGuideSpec{
		{
			Guide: models.TechnicalGuide{
				ReferenceCode: "GUI-CT-PDU-01",
				Manufacturer:  "GE Healthcare",
				Model:         "CT99 / Revolution EVO",
				Modality:      "CT",
				Subsystem:     "PDU / JEDI HVDC / Rotor",
				FaultCodes:    []string{"260100090", "260118236", "260118238", "260118276", "260100192"},
				Symptom:       "Cascada eléctrica PDU KSS con caída HVDC JEDI y detención de rotor",
			},
			Version: models.GuideVersion{
				Scope:               "Diagnóstico eléctrico y de interlocks KSS/JEDI en tomógrafos GE CT99.",
				SafetyPrerequisites: "Desenergizar PDU y verificar ausencia de tensión DC residual antes de abrir gabinete JEDI.",
				ToolsRequired:       "Multímetro CAT III, guantes dieléctricos, acceso a gesys_ct99.log.",
				ManualReference:     "GE 5866660-8EN Rev. 30 · Sec. PDU / JEDI",
				ConfirmedSolution:   "Confirmar origen KSS, restablecer cadena de interlocks y validar estabilidad HVDC en rotación.",
				Steps: []models.GuideStepDefinition{
					{StepNumber: 1, Title: "Verificar Safe State y entrada PDU", Instruction: "Comprobar alimentación trifásica y estado de interruptores en PDU.", ExpectedResult: "Tensiones dentro de tolerancia nominal sin disparo térmico."},
					{StepNumber: 2, Title: "Inspeccionar cadena KSS y LEDs JEDI", Instruction: "Revisar interlocks KSS y estado del bus HVDC en gabinete JEDI.", ExpectedResult: "Cadena KSS cerrada y LEDs de falla documentados."},
					{StepNumber: 3, Title: "Validar rotación y log post-restablecimiento", Instruction: "Ejecutar prueba de giro de rotor y comprobar ausencia de códigos 260100090–260100192.", ExpectedResult: "Rotación estable sin caída de HVDC."},
				},
			},
		},
		{
			Guide: models.TechnicalGuide{
				ReferenceCode: "GUI-CT-CLUTCH-02",
				Manufacturer:  "GE Healthcare",
				Model:         "CT99 / Revolution EVO",
				Modality:      "CT",
				Subsystem:     "Mesa Paciente / Embrague Canal 2",
				FaultCodes:    []string{"260134640", "260134642"},
				Symptom:       "Avisos recurrentes en canal 2 de embrague de mesa paciente",
			},
			Version: models.GuideVersion{
				Scope:               "Inspección eléctrica y mecánica del embrague canal 2 de mesa paciente.",
				SafetyPrerequisites: "Bloquear movimiento de camilla sin paciente antes de intervenir conectores.",
				ToolsRequired:       "Multímetro, pinza amperimétrica, limpiador de contactos.",
				ManualReference:     "GE 5866660-8EN Rev. 30 · Sec. Table / Clutch",
				ConfirmedSolution:   "Corregir falso contacto en arnés canal 2 o reemplazar solenoide si resistencia está fuera de rango.",
				Steps: []models.GuideStepDefinition{
					{StepNumber: 1, Title: "Medir bobina y consumo en canal 2", Instruction: "Medir resistencia de bobina del embrague y tensión de excitación en canal 2.", ExpectedResult: "Resistencia y voltaje dentro de especificación de fábrica."},
					{StepNumber: 2, Title: "Inspeccionar arnés y holgura mecánica", Instruction: "Verificar pines de conector, cableado flexible y juego mecánico del embrague.", ExpectedResult: "Conectores firmes sin falsos contactos ni roce excesivo."},
					{StepNumber: 3, Title: "Prueba de ciclos y registro en OT", Instruction: "Realizar desplazamientos longitudinales/verticales y adjuntar evidencia en la OT.", ExpectedResult: "Desplazamiento suave sin recurrencia de 260134640/260134642."},
				},
			},
		},
		{
			Guide: models.TechnicalGuide{
				ReferenceCode: "GUI-CT-FILTB-03",
				Manufacturer:  "GE Healthcare",
				Model:         "CT99 / Revolution EVO",
				Modality:      "CT",
				Subsystem:     "Colimador Filtro B / Aborto Escaneo",
				FaultCodes:    []string{"260133189", "260101023", "245043", "245213"},
				Symptom:       "Desfase motor/encoder en Filtro B correlacionado con cancelación de estudio",
			},
			Version: models.GuideVersion{
				Scope:               "Verificación física de recorrido motor vs encoder del colimador Filtro B.",
				SafetyPrerequisites: "Respetar protocolo de seguridad radiológica; no emitir rayos X con cubiertas abiertas.",
				ToolsRequired:       "Herramienta de diagnóstico colimador, fantoma QA, kit de limpieza óptica.",
				ManualReference:     "GE 5866660-8EN Rev. 30 · Sec. Collimator",
				ConfirmedSolution:   "Limpiar sensor/guías del Filtro B, recalibrar encoder y confirmar con fantoma QA.",
				Steps: []models.GuideStepDefinition{
					{StepNumber: 1, Title: "Prueba de recorrido motor vs encoder", Instruction: "Ejecutar diagnóstico de movimiento del colimador comparando lecturas motor y encoder.", ExpectedResult: "Desfase dentro de margen aceptable sin bloqueo."},
					{StepNumber: 2, Title: "Inspección física de sensor y obstrucciones", Instruction: "Revisar suciedad o fricción mecánica en sensor óptico y rieles de Filtro B.", ExpectedResult: "Recorrido libre y sensor limpio."},
					{StepNumber: 3, Title: "Verificación con fantoma QA", Instruction: "Ejecutar 3 escaneos de prueba con fantoma confirmando ausencia de aborto.", ExpectedResult: "Estudios completados sin 260133189 ni 245043."},
				},
			},
		},
		{
			Guide: models.TechnicalGuide{
				ReferenceCode: "GUI-CT-IMG-04",
				Manufacturer:  "GE Healthcare",
				Model:         "CT99 / Revolution EVO",
				Modality:      "CT",
				Subsystem:     "Reserva de Imágenes / DMS",
				FaultCodes:    []string{"210000441", "200502003", "200109012"},
				Symptom:       "Falla en asignación de espacio para reconstrucción de imágenes",
			},
			Version: models.GuideVersion{
				Scope:               "Verificación de espacio en partición de reconstrucción y servicio DMS.",
				SafetyPrerequisites: "No eliminar estudios clínicos sin respaldo PACS confirmado.",
				ToolsRequired:       "Consola de servicio CT, estado de almacenamiento DMS.",
				ManualReference:     "GE 5866660-8EN Rev. 30 · Sec. Image Storage",
				ConfirmedSolution:   "Liberar espacio previa confirmación PACS y reiniciar servicio DMS si hay bloqueo.",
				Steps: []models.GuideStepDefinition{
					{StepNumber: 1, Title: "Verificar capacidad y estado DMS", Instruction: "Comprobar espacio libre en discos de reconstrucción y cola DMS.", ExpectedResult: "Espacio libre > 20% y servicio DMS saludable."},
					{StepNumber: 2, Title: "Validar archivado PACS", Instruction: "Confirmar con personal clínico que los estudios antiguos estén archivados en PACS.", ExpectedResult: "Autorización documentada para depuración."},
					{StepNumber: 3, Title: "Confirmar reconstrucción sin fallo", Instruction: "Ejecutar prueba de reconstrucción y verificar ausencia de 210000441.", ExpectedResult: "Asignación de imágenes completada al 100%."},
				},
			},
		},
		{
			Guide: models.TechnicalGuide{
				ReferenceCode: "GUI-MRI-PCFT-05",
				Manufacturer:  "GE Healthcare",
				Model:         "Signa LX/Mx 1.5T",
				Modality:      "MRI",
				Subsystem:     "Gabinete Térmico PCFT & Ventilador",
				FaultCodes:    []string{"PCFT-FAN-0", "PCFT-OVERHEAT"},
				Symptom:       "Paro de ventilador de gabinete electrónico o temperatura >= 29°C",
			},
			Version: models.GuideVersion{
				Scope:               "Control térmico del gabinete PCFT y ventilación de sala técnica MRI 1.5T.",
				SafetyPrerequisites: "Respetar zona de campo magnético (solo herramientas no ferromagnéticas cerca de sala imán).",
				ToolsRequired:       "Termómetro IR, revisión de pcft.log, ventilador de repuesto.",
				ManualReference:     "GE Signa 1.5T Service Manual · Sec. PCFT Thermal",
				ConfirmedSolution:   "Restituir flujo de aire/ventilador PCFT y estabilizar temperatura < 26°C.",
				Steps: []models.GuideStepDefinition{
					{StepNumber: 1, Title: "Confirmar flujo y estado del ventilador", Instruction: "Inspeccionar ventiladores de gabinete PCFT y verificar RPM/flujo de aire.", ExpectedResult: "Ventiladores operando sin obstrucción ni paro."},
					{StepNumber: 2, Title: "Revisar temperatura de sala y filtros", Instruction: "Medir temperatura ambiente de sala técnica y limpiar filtros de entrada.", ExpectedResult: "Temperatura en sala técnica dentro de rango nominal."},
					{StepNumber: 3, Title: "Monitorear pcft.log estabilizado", Instruction: "Verificar telemetría térmica por 15 minutos confirmando tendencia estable.", ExpectedResult: "Temperatura PCFT < 28°C sin alertas."},
				},
			},
		},
	}
}

func (r *MemoryFieldServiceRepository) enrichGuideVersionLocked(v *models.GuideVersion) models.GuideVersion {
	cp := *v
	if g, ok := r.guides[cp.GuideID]; ok {
		cp.ReferenceCode = g.ReferenceCode
	}
	if u, ok := r.users[cp.AuthorID]; ok {
		cp.AuthorName = u.FullName
	}
	if cp.ReviewerID != nil {
		if u, ok := r.users[*cp.ReviewerID]; ok {
			cp.ReviewerName = u.FullName
		}
	}
	if len(v.Steps) > 0 {
		cp.Steps = append([]models.GuideStepDefinition(nil), v.Steps...)
	} else {
		cp.Steps = []models.GuideStepDefinition{}
	}
	return cp
}

func (r *MemoryFieldServiceRepository) enrichGuideLocked(g *models.TechnicalGuide, includeAllVersions bool) models.TechnicalGuide {
	cp := *g
	if u, ok := r.users[cp.CreatedBy]; ok {
		cp.CreatedByName = u.FullName
	}
	if len(g.FaultCodes) > 0 {
		cp.FaultCodes = append([]string(nil), g.FaultCodes...)
	} else {
		cp.FaultCodes = []string{}
	}
	vers := make([]models.GuideVersion, 0)
	for _, v := range r.guideVersions {
		if v.GuideID == g.ID {
			vers = append(vers, r.enrichGuideVersionLocked(v))
		}
	}
	sort.Slice(vers, func(i, j int) bool { return vers[i].Revision > vers[j].Revision })
	if len(vers) > 0 {
		// Priorizar última revisión; conservar metadatos
		latest := vers[0]
		cp.LatestRevision = latest.Revision
		cp.LatestStatus = latest.Status
		cp.CurrentVersion = &latest
	}
	if includeAllVersions {
		cp.Versions = vers
	}
	return cp
}

func (r *MemoryFieldServiceRepository) ListGuides(filter GuideFilter) ([]models.TechnicalGuide, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	q := strings.ToLower(strings.TrimSpace(filter.Query))
	mfg := strings.ToLower(strings.TrimSpace(filter.Manufacturer))
	mdl := strings.ToLower(strings.TrimSpace(filter.Model))
	mod := strings.ToLower(strings.TrimSpace(filter.Modality))
	code := strings.ToLower(strings.TrimSpace(filter.Code))
	sym := strings.ToLower(strings.TrimSpace(filter.Symptom))
	st := strings.ToLower(strings.TrimSpace(filter.Status))

	out := make([]models.TechnicalGuide, 0)
	for _, g := range r.guides {
		eg := r.enrichGuideLocked(g, true)
		if !filter.IncludeArchived && st == "" && strings.EqualFold(eg.LatestStatus, "archivado") {
			continue
		}
		if st != "" && !strings.EqualFold(eg.LatestStatus, st) {
			continue
		}
		if mfg != "" && !strings.Contains(strings.ToLower(eg.Manufacturer), mfg) {
			continue
		}
		if mdl != "" && !strings.Contains(strings.ToLower(eg.Model), mdl) {
			continue
		}
		if mod != "" && !strings.EqualFold(eg.Modality, mod) {
			continue
		}
		if sym != "" && !strings.Contains(strings.ToLower(eg.Symptom+" "+eg.Subsystem), sym) {
			continue
		}
		if code != "" {
			matchedCode := strings.Contains(strings.ToLower(eg.ReferenceCode), code)
			for _, fc := range eg.FaultCodes {
				if strings.Contains(strings.ToLower(fc), code) {
					matchedCode = true
					break
				}
			}
			if !matchedCode {
				continue
			}
		}
		if q != "" {
			manualRef := ""
			if eg.CurrentVersion != nil {
				manualRef = eg.CurrentVersion.ManualReference
			}
			hay := strings.ToLower(eg.ReferenceCode + " " + eg.Manufacturer + " " + eg.Model + " " + eg.Modality + " " + eg.Subsystem + " " + eg.Symptom + " " + strings.Join(eg.FaultCodes, " ") + " " + manualRef)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, eg)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (r *MemoryFieldServiceRepository) GetGuideByID(id int64) (*models.TechnicalGuide, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	g, ok := r.guides[id]
	if !ok {
		return nil, ErrNotFound
	}
	eg := r.enrichGuideLocked(g, true)
	return &eg, nil
}

func (r *MemoryFieldServiceRepository) GetGuideVersionByID(versionID int64) (*models.GuideVersion, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.guideVersions[versionID]
	if !ok {
		return nil, ErrNotFound
	}
	ev := r.enrichGuideVersionLocked(v)
	return &ev, nil
}

func (r *MemoryFieldServiceRepository) CreateGuideWithInitialVersion(g *models.TechnicalGuide, v *models.GuideVersion) (*models.TechnicalGuide, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ref := strings.ToUpper(strings.TrimSpace(g.ReferenceCode))
	for _, existing := range r.guides {
		if strings.EqualFold(existing.ReferenceCode, ref) {
			return nil, ErrDuplicate
		}
	}
	now := time.Now().UTC()
	cg := *g
	cg.ID = r.nextGuideID
	r.nextGuideID++
	if ref == "" {
		ref = fmt.Sprintf("GUI-%s-%03d", strings.ToUpper(strings.TrimSpace(cg.Modality)), cg.ID)
	}
	cg.ReferenceCode = ref
	cg.FaultCodes = append([]string(nil), g.FaultCodes...)
	cg.CreatedAt = now
	cg.UpdatedAt = now
	r.guides[cg.ID] = &cg

	cv := *v
	cv.ID = r.nextGuideVerID
	r.nextGuideVerID++
	cv.GuideID = cg.ID
	cv.ReferenceCode = cg.ReferenceCode
	cv.Revision = 1
	if cv.Status == "" {
		cv.Status = "borrador"
	}
	cv.Steps = append([]models.GuideStepDefinition(nil), v.Steps...)
	cv.CreatedAt = now
	cv.UpdatedAt = now
	r.guideVersions[cv.ID] = &cv

	eg := r.enrichGuideLocked(&cg, true)
	return &eg, nil
}

func (r *MemoryFieldServiceRepository) CreateGuideRevision(guideID int64, v *models.GuideVersion) (*models.GuideVersion, *models.TechnicalGuide, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	g, ok := r.guides[guideID]
	if !ok {
		return nil, nil, ErrNotFound
	}
	maxRev := 0
	for _, existing := range r.guideVersions {
		if existing.GuideID == guideID && existing.Revision > maxRev {
			maxRev = existing.Revision
		}
	}
	now := time.Now().UTC()
	cv := *v
	cv.ID = r.nextGuideVerID
	r.nextGuideVerID++
	cv.GuideID = guideID
	cv.ReferenceCode = g.ReferenceCode
	cv.Revision = maxRev + 1
	cv.Status = "borrador"
	cv.Steps = append([]models.GuideStepDefinition(nil), v.Steps...)
	cv.CreatedAt = now
	cv.UpdatedAt = now
	r.guideVersions[cv.ID] = &cv
	g.UpdatedAt = now

	ev := r.enrichGuideVersionLocked(&cv)
	eg := r.enrichGuideLocked(g, true)
	return &ev, &eg, nil
}

func (r *MemoryFieldServiceRepository) UpdateDraftGuideVersion(versionID int64, patch *models.GuideVersion) (*models.GuideVersion, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.guideVersions[versionID]
	if !ok {
		return nil, ErrNotFound
	}
	if v.Status != "borrador" {
		return nil, fmt.Errorf("%w: una versión en estado '%s' es inmutable; cree una nueva revisión", ErrVersionConflict, v.Status)
	}
	if patch.Scope != "" {
		v.Scope = patch.Scope
	}
	if patch.SafetyPrerequisites != "" {
		v.SafetyPrerequisites = patch.SafetyPrerequisites
	}
	if patch.ToolsRequired != "" {
		v.ToolsRequired = patch.ToolsRequired
	}
	if patch.ManualReference != "" {
		v.ManualReference = patch.ManualReference
	}
	if patch.ConfirmedSolution != "" {
		v.ConfirmedSolution = patch.ConfirmedSolution
	}
	if len(patch.Steps) > 0 {
		v.Steps = append([]models.GuideStepDefinition(nil), patch.Steps...)
	}
	v.UpdatedAt = time.Now().UTC()
	if g, exists := r.guides[v.GuideID]; exists {
		g.UpdatedAt = v.UpdatedAt
	}
	ev := r.enrichGuideVersionLocked(v)
	return &ev, nil
}

func (r *MemoryFieldServiceRepository) TransitionGuideVersionStatus(versionID int64, toStatus string, reviewerID int64, reviewNotes string) (*models.GuideVersion, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.guideVersions[versionID]
	if !ok {
		return nil, ErrNotFound
	}
	to := strings.ToLower(strings.TrimSpace(toStatus))
	if !models.CanTransitionGuideStatus(v.Status, to) {
		return nil, fmt.Errorf("%w: transición de guía no permitida (%s -> %s)", ErrInvalidInput, v.Status, to)
	}
	now := time.Now().UTC()
	v.Status = to
	if strings.TrimSpace(reviewNotes) != "" {
		v.ReviewNotes = strings.TrimSpace(reviewNotes)
	}
	if to == "validado" || to == "borrador" || to == "archivado" {
		if reviewerID > 0 {
			uid := reviewerID
			v.ReviewerID = &uid
			t := now
			v.ReviewedAt = &t
		}
	}
	if to == "validado" {
		t := now
		v.ValidatedAt = &t
	}
	if to == "archivado" {
		t := now
		v.ArchivedAt = &t
	}
	v.UpdatedAt = now
	if g, exists := r.guides[v.GuideID]; exists {
		g.UpdatedAt = now
	}
	ev := r.enrichGuideVersionLocked(v)
	return &ev, nil
}

func (r *MemoryFieldServiceRepository) buildTicketGuideLinkLocked(link *models.TicketGuideLink) models.TicketGuideLink {
	cp := *link
	if u, ok := r.users[cp.LinkedBy]; ok {
		cp.LinkedByName = u.FullName
	}
	v, okV := r.guideVersions[cp.GuideVersionID]
	if okV {
		cp.Revision = v.Revision
		cp.GuideStatus = v.Status
		cp.ManualReference = v.ManualReference
	}
	if g, okG := r.guides[cp.GuideID]; okG {
		cp.ReferenceCode = g.ReferenceCode
		cp.Manufacturer = g.Manufacturer
		cp.Model = g.Model
		cp.Subsystem = g.Subsystem
		cp.Symptom = g.Symptom
	}
	steps := make([]models.TicketGuideStepExecution, 0)
	if okV {
		for _, def := range v.Steps {
			key := fmt.Sprintf("%d:%d:%d", cp.WorkOrderID, cp.GuideVersionID, def.StepNumber)
			if exec, exists := r.ticketGuideSteps[key]; exists {
				exCp := *exec
				exCp.StepTitle = def.Title
				exCp.StepInstruction = def.Instruction
				exCp.ExpectedResult = def.ExpectedResult
				if exCp.RecordedBy != nil {
					if u, ok := r.users[*exCp.RecordedBy]; ok {
						exCp.RecordedByName = u.FullName
					}
				}
				steps = append(steps, exCp)
			} else {
				steps = append(steps, models.TicketGuideStepExecution{
					WorkOrderID:     cp.WorkOrderID,
					GuideVersionID:  cp.GuideVersionID,
					StepNumber:      def.StepNumber,
					StepTitle:       def.Title,
					StepInstruction: def.Instruction,
					ExpectedResult:  def.ExpectedResult,
					Outcome:         "pendiente",
				})
			}
		}
	}
	cp.Steps = steps
	return cp
}

func (r *MemoryFieldServiceRepository) LinkGuideVersionToWorkOrder(workOrderID int64, guideVersionID int64, linkedBy int64) (*models.TicketGuideLink, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.workOrders[workOrderID]; !ok {
		return nil, ErrNotFound
	}
	v, ok := r.guideVersions[guideVersionID]
	if !ok {
		return nil, ErrNotFound
	}
	for _, existing := range r.ticketGuideLinks[workOrderID] {
		if existing.GuideVersionID == guideVersionID {
			res := r.buildTicketGuideLinkLocked(existing)
			return &res, nil
		}
	}
	link := &models.TicketGuideLink{
		ID:             r.nextGuideLinkID,
		WorkOrderID:    workOrderID,
		GuideID:        v.GuideID,
		GuideVersionID: guideVersionID,
		LinkedBy:       linkedBy,
		LinkedAt:       time.Now().UTC(),
	}
	r.nextGuideLinkID++
	r.ticketGuideLinks[workOrderID] = append(r.ticketGuideLinks[workOrderID], link)
	res := r.buildTicketGuideLinkLocked(link)
	return &res, nil
}

func (r *MemoryFieldServiceRepository) ListTicketGuides(workOrderID int64) ([]models.TicketGuideLink, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	links := r.ticketGuideLinks[workOrderID]
	out := make([]models.TicketGuideLink, 0, len(links))
	for _, l := range links {
		out = append(out, r.buildTicketGuideLinkLocked(l))
	}
	return out, nil
}

func (r *MemoryFieldServiceRepository) RecordTicketGuideStep(workOrderID int64, guideVersionID int64, stepNumber int, outcome string, notes string, evidenceAttID string, interventionID *int64, actorID int64) (*models.TicketGuideStepExecution, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.guideVersions[guideVersionID]
	if !ok {
		return nil, ErrNotFound
	}
	var matchedDef *models.GuideStepDefinition
	for i := range v.Steps {
		if v.Steps[i].StepNumber == stepNumber {
			matchedDef = &v.Steps[i]
			break
		}
	}
	if matchedDef == nil {
		return nil, ErrNotFound
	}
	// Asegurar que la guía esté vinculada a la OT
	linked := false
	for _, l := range r.ticketGuideLinks[workOrderID] {
		if l.GuideVersionID == guideVersionID {
			linked = true
			break
		}
	}
	if !linked {
		return nil, ErrNotFound
	}
	now := time.Now().UTC()
	key := fmt.Sprintf("%d:%d:%d", workOrderID, guideVersionID, stepNumber)
	uid := actorID
	exec, exists := r.ticketGuideSteps[key]
	if !exists {
		exec = &models.TicketGuideStepExecution{
			ID:             r.nextGuideStepID,
			WorkOrderID:    workOrderID,
			GuideVersionID: guideVersionID,
			StepNumber:     stepNumber,
		}
		r.nextGuideStepID++
		r.ticketGuideSteps[key] = exec
	}
	exec.Outcome = outcome
	exec.Notes = strings.TrimSpace(notes)
	exec.EvidenceAttachmentID = strings.TrimSpace(evidenceAttID)
	exec.InterventionID = interventionID
	exec.RecordedBy = &uid
	exec.RecordedAt = &now

	cp := *exec
	cp.StepTitle = matchedDef.Title
	cp.StepInstruction = matchedDef.Instruction
	cp.ExpectedResult = matchedDef.ExpectedResult
	if u, ok := r.users[actorID]; ok {
		cp.RecordedByName = u.FullName
	}
	return &cp, nil
}

func (r *MemoryFieldServiceRepository) HasLinkedGuideOrDraft(workOrderID int64) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if len(r.ticketGuideLinks[workOrderID]) > 0 {
		return true, nil
	}
	for _, v := range r.guideVersions {
		if v.SourceWorkOrderID != nil && *v.SourceWorkOrderID == workOrderID {
			return true, nil
		}
	}
	return false, nil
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

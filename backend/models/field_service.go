package models

import (
	"sort"
	"strings"
	"time"
)

// ============================================================================
// US-18: Roles y Matriz RBAC de Autoridad (SIGNA / MITF Field Service)
// ============================================================================

type UserRole string

const (
	RoleSuperAdmin  UserRole = "superadmin"  // Cuenta Maestra / Super Administrador (acceso total sin restricciones)
	RoleDireccion   UserRole = "direccion"   // Manuel / Dirección
	RoleCampo       UserRole = "campo"       // Jhonathan / Campo
	RoleContinuidad UserRole = "continuidad" // Walter / Continuidad
	RoleNivel2      UserRole = "nivel2"      // Daniel / Nivel 2 (GE/Philips)
	RoleDesarrollo  UserRole = "desarrollo"  // Álvaro / Desarrollo (sin aprobación clínica/técnica)
	RoleExterno     UserRole = "externo"     // SERVITRONIC / Externo (acceso mínimo a casos asignados)
)

type Permission string

const (
	PermUsersRead                 Permission = "users:read"
	PermUsersManage               Permission = "users:manage"
	PermTelemetryRead             Permission = "telemetry:read"
	PermAssetsRead                Permission = "assets:read"
	PermAssetsWrite               Permission = "assets:write"
	PermWorkOrdersReadAll         Permission = "work_orders:read_all"
	PermWorkOrdersReadAssigned    Permission = "work_orders:read_assigned"
	PermWorkOrdersCreate          Permission = "work_orders:create"
	PermWorkOrdersIntervene       Permission = "work_orders:intervene"
	PermWorkOrdersAssign          Permission = "work_orders:assign"
	PermWorkOrdersEscalate        Permission = "work_orders:escalate"
	PermDecisionsPropose          Permission = "decisions:propose"
	PermDecisionsApproveTechnical Permission = "decisions:approve_technical"
	PermDecisionsApproveFinancial Permission = "decisions:approve_financial"
	PermDecisionsDelegate         Permission = "decisions:delegate"
	PermAttachmentsUpload         Permission = "attachments:upload"
	PermAttachmentsReadAll        Permission = "attachments:read_all"
	PermAttachmentsShareExternal  Permission = "attachments:share_external"
	PermGuidesRead                Permission = "guides:read"
	PermGuidesDraft               Permission = "guides:draft"
	PermGuidesValidate            Permission = "guides:validate"
	PermAuditRead                 Permission = "audit:read"
)

// RoleDescriptor describe la autoridad y límites de cada rol del sistema.
type RoleDescriptor struct {
	Role           UserRole     `json:"role"`
	DisplayName    string       `json:"display_name"`
	ReferenceOwner string       `json:"reference_owner"`
	Summary        string       `json:"summary"`
	Restrictions   []string     `json:"restrictions"`
	Permissions    []Permission `json:"permissions"`
}

var rolePermissionSets = map[UserRole]map[Permission]bool{
	RoleSuperAdmin: {
		PermUsersRead:                 true,
		PermUsersManage:               true,
		PermTelemetryRead:             true,
		PermAssetsRead:                true,
		PermAssetsWrite:               true,
		PermWorkOrdersReadAll:         true,
		PermWorkOrdersReadAssigned:    true,
		PermWorkOrdersCreate:          true,
		PermWorkOrdersIntervene:       true,
		PermWorkOrdersAssign:          true,
		PermWorkOrdersEscalate:        true,
		PermDecisionsPropose:          true,
		PermDecisionsApproveTechnical: true,
		PermDecisionsApproveFinancial: true,
		PermDecisionsDelegate:         true,
		PermAttachmentsUpload:         true,
		PermAttachmentsReadAll:        true,
		PermAttachmentsShareExternal:  true,
		PermGuidesRead:                true,
		PermGuidesDraft:               true,
		PermGuidesValidate:            true,
		PermAuditRead:                 true,
	},
	RoleDireccion: {
		PermUsersRead:                 true,
		PermUsersManage:               true,
		PermTelemetryRead:             true,
		PermAssetsRead:                true,
		PermAssetsWrite:               true,
		PermWorkOrdersReadAll:         true,
		PermWorkOrdersReadAssigned:    true,
		PermWorkOrdersCreate:          true,
		PermWorkOrdersIntervene:       true,
		PermWorkOrdersAssign:          true,
		PermWorkOrdersEscalate:        true,
		PermDecisionsPropose:          true,
		PermDecisionsApproveTechnical: true,
		PermDecisionsApproveFinancial: true,
		PermDecisionsDelegate:         true,
		PermAttachmentsUpload:         true,
		PermAttachmentsReadAll:        true,
		PermAttachmentsShareExternal:  true,
		PermGuidesRead:                true,
		PermGuidesDraft:               true,
		PermGuidesValidate:            true,
		PermAuditRead:                 true,
	},
	RoleCampo: {
		PermUsersRead:                 true,
		PermTelemetryRead:             true,
		PermAssetsRead:                true,
		PermAssetsWrite:               true,
		PermWorkOrdersReadAll:         true,
		PermWorkOrdersReadAssigned:    true,
		PermWorkOrdersCreate:          true,
		PermWorkOrdersIntervene:       true,
		PermWorkOrdersAssign:          true,
		PermWorkOrdersEscalate:        true,
		PermDecisionsPropose:          true,
		PermDecisionsApproveTechnical: true, // Solo efectiva con delegación activa y consenso dual
		PermAttachmentsUpload:         true,
		PermAttachmentsReadAll:        true,
		PermAttachmentsShareExternal:  true,
		PermGuidesRead:                true,
		PermGuidesDraft:               true,
	},
	RoleContinuidad: {
		PermUsersRead:                 true,
		PermTelemetryRead:             true,
		PermAssetsRead:                true,
		PermAssetsWrite:               true,
		PermWorkOrdersReadAll:         true,
		PermWorkOrdersReadAssigned:    true,
		PermWorkOrdersCreate:          true,
		PermWorkOrdersIntervene:       true,
		PermWorkOrdersAssign:          true,
		PermWorkOrdersEscalate:        true,
		PermDecisionsPropose:          true,
		PermDecisionsApproveTechnical: true, // Solo efectiva con delegación activa y consenso dual
		PermAttachmentsUpload:         true,
		PermAttachmentsReadAll:        true,
		PermAttachmentsShareExternal:  true,
		PermGuidesRead:                true,
		PermGuidesDraft:               true,
		PermGuidesValidate:            true,
		PermAuditRead:                 true,
	},
	RoleNivel2: {
		PermUsersRead:              true,
		PermTelemetryRead:          true,
		PermAssetsRead:             true,
		PermWorkOrdersReadAll:      true,
		PermWorkOrdersReadAssigned: true,
		PermWorkOrdersIntervene:    true,
		PermDecisionsPropose:       true, // Emite recomendaciones, NO autoriza gastos por defecto
		PermAttachmentsUpload:      true,
		PermAttachmentsReadAll:     true,
		PermGuidesRead:             true,
		PermGuidesValidate:         true,
	},
	RoleDesarrollo: {
		PermUsersRead:              true,
		PermUsersManage:            true,
		PermTelemetryRead:          true,
		PermAssetsRead:             true,
		PermAssetsWrite:            true,
		PermWorkOrdersReadAll:      true,
		PermWorkOrdersReadAssigned: true,
		PermAttachmentsUpload:      true,
		PermAttachmentsReadAll:     true,
		PermGuidesRead:             true,
		PermAuditRead:              true,
		// Prohibido explícitamente: decisions:approve_technical, decisions:approve_financial, decisions:delegate
	},
	RoleExterno: {
		// Acceso estrictamente mínimo: solo OT explícitamente asignadas y adjuntos compartidos
		PermWorkOrdersReadAssigned: true,
		PermWorkOrdersIntervene:    true,
		PermAttachmentsUpload:      true,
	},
}

// IsValidRole valida que el rol pertenezca a los 6 roles oficiales.
func IsValidRole(role UserRole) bool {
	_, ok := rolePermissionSets[role]
	return ok
}

// NormalizeRole normaliza el string de rol a minúsculas.
func NormalizeRole(raw string) UserRole {
	return UserRole(strings.ToLower(strings.TrimSpace(raw)))
}

// HasPermission evalúa del lado servidor si el rol posee el permiso indicado.
func HasPermission(role UserRole, perm Permission) bool {
	perms, ok := rolePermissionSets[role]
	if !ok {
		return false
	}
	return perms[perm]
}

// PermissionsForRole retorna los permisos ordenados de un rol.
func PermissionsForRole(role UserRole) []Permission {
	perms, ok := rolePermissionSets[role]
	if !ok {
		return []Permission{}
	}
	out := make([]Permission, 0, len(perms))
	for p, allowed := range perms {
		if allowed {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// RoleDisplayName retorna el nombre legible en español del rol.
func RoleDisplayName(role UserRole) string {
	switch role {
	case RoleSuperAdmin:
		return "Super Administrador"
	case RoleDireccion:
		return "Dirección"
	case RoleCampo:
		return "Ingeniería de Campo"
	case RoleContinuidad:
		return "Continuidad Técnica"
	case RoleNivel2:
		return "Soporte Nivel 2"
	case RoleDesarrollo:
		return "Desarrollo / TI"
	case RoleExterno:
		return "Soporte Externo"
	default:
		return string(role)
	}
}

// GetRBACMatrix retorna la matriz completa de los 6 roles para auditoría e interfaz.
func GetRBACMatrix() []RoleDescriptor {
	return []RoleDescriptor{
		{
			Role:           RoleSuperAdmin,
			DisplayName:    "Super Administrador",
			ReferenceOwner: "Cuenta Maestra MITF",
			Summary:        "Acceso total sin restricciones a todas las vistas, telemetría CT/MRI, servidores SSH, usuarios, activos, evidencias y auditoría.",
			Restrictions:   []string{"Sin restricciones operativas; todas las acciones quedan auditadas en UTC"},
			Permissions:    PermissionsForRole(RoleSuperAdmin),
		},
		{
			Role:           RoleDireccion,
			DisplayName:    "Dirección",
			ReferenceOwner: "Manuel",
			Summary:        "Visión global; decisiones técnicas y económicas; delegación, aprobación de excepciones y cierre de disputas.",
			Restrictions:   []string{"Toda acción crítica queda registrada en auditoría inmutable"},
			Permissions:    PermissionsForRole(RoleDireccion),
		},
		{
			Role:           RoleCampo,
			DisplayName:    "Ingeniería de Campo",
			ReferenceOwner: "Jhonathan",
			Summary:        "Crear OT, registrar visitas, pruebas y evidencias; proponer hipótesis, redactar guías y decidir conjuntamente bajo delegación.",
			Restrictions:   []string{"Sin autorización de gastos ni aprobación unilateral bajo delegación"},
			Permissions:    PermissionsForRole(RoleCampo),
		},
		{
			Role:           RoleContinuidad,
			DisplayName:    "Continuidad Técnica",
			ReferenceOwner: "Walter",
			Summary:        "Consultar historial, asumir relevos, revisar evidencias/guías y decidir conjuntamente cuando exista delegación activa.",
			Restrictions:   []string{"Sin autorización de gastos ni aprobación unilateral bajo delegación"},
			Permissions:    PermissionsForRole(RoleContinuidad),
		},
		{
			Role:           RoleNivel2,
			DisplayName:    "Soporte Nivel 2",
			ReferenceOwner: "Daniel",
			Summary:        "Revisar casos GE y Philips escalados, solicitar pruebas adicionales, emitir recomendaciones y validar guías técnicas.",
			Restrictions:   []string{"No autoriza gastos ni aprueba decisiones económicas por defecto"},
			Permissions:    PermissionsForRole(RoleNivel2),
		},
		{
			Role:           RoleDesarrollo,
			DisplayName:    "Desarrollo / TI",
			ReferenceOwner: "Álvaro",
			Summary:        "Administrar software, usuarios, permisos, activos, respaldos y despliegues de la plataforma MITF.",
			Restrictions:   []string{"No puede aprobar decisiones clínicas, técnicas de equipo ni económicas"},
			Permissions:    PermissionsForRole(RoleDesarrollo),
		},
		{
			Role:           RoleExterno,
			DisplayName:    "Soporte Externo",
			ReferenceOwner: "SERVITRONIC",
			Summary:        "Acceso estrictamente limitado a consultas/OT asignadas y evidencias explícitamente compartidas.",
			Restrictions:   []string{"Sin acceso al inventario global de activos, otras OT ni adjuntos internos"},
			Permissions:    PermissionsForRole(RoleExterno),
		},
	}
}

// ============================================================================
// US-18 / US-19 / US-20: Entidades del Modelo Relacional (Fechas en UTC)
// ============================================================================

type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	FullName     string    `json:"full_name"`
	Role         UserRole  `json:"role"`
	RoleLabel    string    `json:"role_label"`
	Organization string    `json:"organization"`
	PasswordHash string    `json:"-"` // Nunca exponer hash bcrypt en respuestas JSON
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type UserSession struct {
	ID        string     `json:"id"`
	UserID    int64      `json:"user_id"`
	TokenHash string     `json:"-"` // Nunca exponer hash del token
	ExpiresAt time.Time  `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	UserAgent string     `json:"user_agent,omitempty"`
	IPAddress string     `json:"ip_address,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

// Asset representa un equipo médico físico (CT, MRI, XR, ANGIO) vinculado opcionalmente a server_configs.
type Asset struct {
	ID                int64     `json:"id"`
	AssetCode         string    `json:"asset_code"`
	Site              string    `json:"site"`
	ClientName        string    `json:"client_name"`
	Modality          string    `json:"modality"` // CT, MRI, XR, ANGIO
	Manufacturer      string    `json:"manufacturer"`
	Model             string    `json:"model"`
	SerialNumber      string    `json:"serial_number"`
	OperationalStatus string    `json:"operational_status"` // OPERATIONAL, DEGRADED, DOWN, MAINTENANCE
	ServerConfigID    *int64    `json:"server_config_id,omitempty"`
	LocationDetail    string    `json:"location_detail,omitempty"`
	Notes             string    `json:"notes,omitempty"`
	IsActive          bool      `json:"is_active"`
	CreatedBy         *int64    `json:"created_by,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type WorkOrder struct {
	ID                 int64      `json:"id"`
	Code               string     `json:"code"`
	AssetID            int64      `json:"asset_id"`
	Origin             string     `json:"origin"` // manual, telemetry
	SourceLogRef       string     `json:"source_log_ref,omitempty"`
	Title              string     `json:"title"`
	Description        string     `json:"description"`
	FaultCode          string     `json:"fault_code,omitempty"`
	Priority           string     `json:"priority"` // P1, P2, P3, P4
	OperationalStatus  string     `json:"operational_status"`
	Status             string     `json:"status"` // recibida, asignada, en_diagnostico, ...
	PrimaryAssigneeID  *int64     `json:"primary_assignee_id,omitempty"`
	BackupAssigneeID   *int64     `json:"backup_assignee_id,omitempty"`
	ExternalAssigneeID *int64     `json:"external_assignee_id,omitempty"`
	NextAction         string     `json:"next_action,omitempty"`
	DueAt              *time.Time `json:"due_at,omitempty"`
	Version            int        `json:"version"`
	IdempotencyKey     string     `json:"idempotency_key,omitempty"`
	CreatedBy          *int64     `json:"created_by,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	ClosedAt           *time.Time `json:"closed_at,omitempty"`
}

type Intervention struct {
	ID                    int64      `json:"id"`
	WorkOrderID           int64      `json:"work_order_id"`
	AuthorID              int64      `json:"author_id"`
	Type                  string     `json:"type"` // prueba, observacion, accion, consulta, conclusion, verificacion
	Description           string     `json:"description"`
	Result                string     `json:"result,omitempty"`
	NextAction            string     `json:"next_action,omitempty"`
	NextDueAt             *time.Time `json:"next_due_at,omitempty"`
	EvidenceJustification string     `json:"evidence_justification,omitempty"`
	CreatedAt             time.Time  `json:"created_at"`
}

// Attachment representa evidencia privada con integridad SHA-256 y control de acceso RBAC (US-20).
type Attachment struct {
	ID                 string    `json:"id"`
	WorkOrderID        *int64    `json:"work_order_id,omitempty"`
	InterventionID     *int64    `json:"intervention_id,omitempty"`
	AssetID            *int64    `json:"asset_id,omitempty"`
	OriginalName       string    `json:"original_name"`
	SafeFilename       string    `json:"safe_filename"`
	MimeType           string    `json:"mime_type"`
	SizeBytes          int64     `json:"size_bytes"`
	SHA256             string    `json:"sha256"`
	StorageKey         string    `json:"-"` // Nunca exponer ruta interna en disco
	UploadedBy         int64     `json:"uploaded_by"`
	UploadedByName     string    `json:"uploaded_by_name,omitempty"`
	SharedWithExternal bool      `json:"shared_with_external"`
	CreatedAt          time.Time `json:"created_at"`
}

// AuditEvent es un registro append-only e inmutable en UTC (US-19).
type AuditEvent struct {
	ID            int64                  `json:"id"`
	ActorUserID   *int64                 `json:"actor_user_id,omitempty"`
	ActorUsername string                 `json:"actor_username,omitempty"`
	ActorRole     string                 `json:"actor_role,omitempty"`
	EntityType    string                 `json:"entity_type"`
	EntityID      string                 `json:"entity_id"`
	Action        string                 `json:"action"`
	Changes       map[string]interface{} `json:"changes,omitempty"`
	IPAddress     string                 `json:"ip_address,omitempty"`
	CreatedAt     time.Time              `json:"created_at"`
}

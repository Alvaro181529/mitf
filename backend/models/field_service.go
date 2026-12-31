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
		PermWorkOrdersCreate:       true,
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
		PermWorkOrdersCreate:       true,
		PermWorkOrdersIntervene:    true,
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
	ID                   int64      `json:"id"`
	Code                 string     `json:"code"`
	AssetID              int64      `json:"asset_id,omitempty"`
	AssetCode            string     `json:"asset_code,omitempty"`
	Site                 string     `json:"site"`
	ClientName           string     `json:"client_name,omitempty"`
	Modality             string     `json:"modality,omitempty"` // CT, MRI, XR, ANGIO
	Manufacturer         string     `json:"manufacturer,omitempty"`
	Model                string     `json:"model,omitempty"`
	SerialNumber         string     `json:"serial_number,omitempty"`
	Origin               string     `json:"origin"` // manual, telemetry_ct, telemetry_mri
	SourceIncidentID     string     `json:"source_incident_id,omitempty"`
	SourceFile           string     `json:"source_file,omitempty"`
	SourceSHA256         string     `json:"source_sha256,omitempty"`
	SourceLogRef         string     `json:"source_log_ref,omitempty"`
	Title                string     `json:"title"`
	Description          string     `json:"description"`
	FaultCode            string     `json:"fault_code,omitempty"`
	Priority             string     `json:"priority"` // P1, P2, P3, P4
	OperationalStatus    string     `json:"operational_status"`
	Status               string     `json:"status"` // recibida, asignada, en_diagnostico, en_revision, escalada, pendiente_decision, en_ejecucion, en_verificacion, cerrada, reabierta
	PrimaryAssigneeID    *int64     `json:"primary_assignee_id,omitempty"`
	PrimaryAssigneeName  string     `json:"primary_assignee_name,omitempty"`
	BackupAssigneeID     *int64     `json:"backup_assignee_id,omitempty"`
	BackupAssigneeName   string     `json:"backup_assignee_name,omitempty"`
	ExternalAssigneeID   *int64     `json:"external_assignee_id,omitempty"`
	ExternalAssigneeName string     `json:"external_assignee_name,omitempty"`
	NextAction           string     `json:"next_action,omitempty"`
	DueAt                *time.Time `json:"due_at,omitempty"`
	Version              int        `json:"version"`
	IdempotencyKey       string     `json:"idempotency_key,omitempty"`
	CreatedBy            *int64     `json:"created_by,omitempty"`
	CreatedByName        string     `json:"created_by_name,omitempty"`
	InterventionsCount   int        `json:"interventions_count"`
	AttachmentsCount     int        `json:"attachments_count"`
	IsOverdue            bool       `json:"is_overdue"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
	ClosedAt             *time.Time `json:"closed_at,omitempty"`
}

type Intervention struct {
	ID                    int64        `json:"id"`
	WorkOrderID           int64        `json:"work_order_id"`
	WorkOrderCode         string       `json:"work_order_code,omitempty"`
	AuthorID              int64        `json:"author_id"`
	AuthorName            string       `json:"author_name,omitempty"`
	AuthorRole            string       `json:"author_role,omitempty"`
	Type                  string       `json:"type"` // prueba, observacion, accion, consulta, conclusion, verificacion
	Description           string       `json:"description"`
	Result                string       `json:"result,omitempty"`
	NextAction            string       `json:"next_action,omitempty"`
	NextDueAt             *time.Time   `json:"next_due_at,omitempty"`
	EvidenceJustification string       `json:"evidence_justification,omitempty"`
	IdempotencyKey        string       `json:"idempotency_key,omitempty"`
	Attachments           []Attachment `json:"attachments,omitempty"`
	CreatedAt             time.Time    `json:"created_at"`
}

// WorkOrderSummary agrega indicadores operativos para la pantalla Inicio móvil (US-21).
type WorkOrderSummary struct {
	MyTickets            int            `json:"my_tickets"`
	CriticalP1           int            `json:"critical_p1"`
	Overdue              int            `json:"overdue"`
	PendingConsultations int            `json:"pending_consultations"`
	TotalOpen            int            `json:"total_open"`
	TotalAll             int            `json:"total_all"`
	ByOrigin             map[string]int `json:"by_origin"`
	ByStatus             map[string]int `json:"by_status"`
	ByPriority           map[string]int `json:"by_priority"`
}

// Helpers de validación de dominio para US-21 / US-22

func IsValidPriority(p string) bool {
	switch strings.ToUpper(strings.TrimSpace(p)) {
	case "P1", "P2", "P3", "P4":
		return true
	default:
		return false
	}
}

// DefaultDueAtForPriority aplica las metas de escalamiento propuestas por Dirección SIGNA:
// P1: 2h, P2: 4h, P3: 24h, P4: 48h (en UTC).
func DefaultDueAtForPriority(p string, now time.Time) time.Time {
	base := now.UTC()
	switch strings.ToUpper(strings.TrimSpace(p)) {
	case "P1":
		return base.Add(2 * time.Hour)
	case "P2":
		return base.Add(4 * time.Hour)
	case "P3":
		return base.Add(24 * time.Hour)
	default:
		return base.Add(48 * time.Hour)
	}
}

func NormalizeWorkOrderOrigin(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "telemetry_ct", "ct", "auto_ct":
		return "telemetry_ct"
	case "telemetry_mri", "mri", "auto_mri":
		return "telemetry_mri"
	case "telemetry":
		return "telemetry_ct"
	default:
		return "manual"
	}
}

func IsValidWorkOrderStatus(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "recibida", "asignada", "en_diagnostico", "en_revision", "escalada",
		"pendiente_decision", "en_ejecucion", "en_verificacion", "cerrada", "reabierta":
		return true
	default:
		return false
	}
}

// WorkOrderStatusLabel retorna la etiqueta en español de cada uno de los 10 estados SIGNA (US-24).
func WorkOrderStatusLabel(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "recibida":
		return "Recibida"
	case "asignada":
		return "Asignada"
	case "en_diagnostico":
		return "En diagnóstico"
	case "en_revision":
		return "En revisión"
	case "escalada":
		return "Escalada"
	case "pendiente_decision":
		return "Pendiente de decisión"
	case "en_ejecucion":
		return "En ejecución"
	case "en_verificacion":
		return "En verificación"
	case "cerrada":
		return "Cerrada"
	case "reabierta":
		return "Reabierta"
	default:
		return s
	}
}

// WorkOrderStateTransitions define la máquina estricta de 10 estados validada en servidor (US-24).
var WorkOrderStateTransitions = map[string][]string{
	"recibida":           {"asignada"},
	"asignada":           {"en_diagnostico", "en_revision", "escalada"},
	"en_diagnostico":     {"en_revision", "escalada", "pendiente_decision", "en_ejecucion"},
	"en_revision":        {"en_diagnostico", "escalada", "pendiente_decision", "en_ejecucion"},
	"escalada":           {"en_diagnostico", "en_revision", "pendiente_decision"},
	"pendiente_decision": {"en_ejecucion", "en_diagnostico", "escalada"},
	"en_ejecucion":       {"en_verificacion", "en_diagnostico", "escalada"},
	"en_verificacion":    {"cerrada", "en_diagnostico"},
	"cerrada":            {"reabierta"},
	"reabierta":          {"asignada", "en_diagnostico", "escalada"},
}

// AllowedTransitionsFrom devuelve las transiciones válidas desde el estado actual.
func AllowedTransitionsFrom(currentStatus string) []string {
	list := WorkOrderStateTransitions[strings.ToLower(strings.TrimSpace(currentStatus))]
	out := make([]string, len(list))
	copy(out, list)
	return out
}

// CanTransitionWorkOrder verifica en servidor si la transición from -> to está permitida.
func CanTransitionWorkOrder(fromStatus, toStatus string) bool {
	from := strings.ToLower(strings.TrimSpace(fromStatus))
	to := strings.ToLower(strings.TrimSpace(toStatus))
	if from == "" || to == "" || from == to {
		return false
	}
	for _, allowed := range WorkOrderStateTransitions[from] {
		if allowed == to {
			return true
		}
	}
	return false
}

// WorkOrderAssignment registra asignaciones y relevos formales entre ingenieros (US-25 / AC02).
// Conserva autoría histórica, herramientas pendientes, condiciones del equipo y aceptación explícita.
type WorkOrderAssignment struct {
	ID                  int64      `json:"id"`
	WorkOrderID         int64      `json:"work_order_id"`
	ActionType          string     `json:"action_type"` // assign, handoff
	FromPrimaryID       *int64     `json:"from_primary_id,omitempty"`
	FromPrimaryName     string     `json:"from_primary_name,omitempty"`
	ToPrimaryID         int64      `json:"to_primary_id"`
	ToPrimaryName       string     `json:"to_primary_name,omitempty"`
	BackupAssigneeID    *int64     `json:"backup_assignee_id,omitempty"`
	BackupAssigneeName  string     `json:"backup_assignee_name,omitempty"`
	RequestedBy         int64      `json:"requested_by"`
	RequestedByName     string     `json:"requested_by_name,omitempty"`
	Status              string     `json:"status"` // pending, accepted, rejected, cancelled, applied
	HandoffNotes        string     `json:"handoff_notes,omitempty"`
	PendingTools        string     `json:"pending_tools,omitempty"`
	EquipmentConditions string     `json:"equipment_conditions,omitempty"`
	SafetyRestrictions  string     `json:"safety_restrictions,omitempty"`
	ResponseNotes       string     `json:"response_notes,omitempty"`
	RespondedBy         *int64     `json:"responded_by,omitempty"`
	RespondedByName     string     `json:"responded_by_name,omitempty"`
	RespondedAt         *time.Time `json:"responded_at,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
}

// ============================================================================
// US-26: Escalamiento Técnico (Daniel / SERVITRONIC) y Temporizadores P1–P4
// ============================================================================

// EscalationPolicy define las metas configurables de respuesta y escalamiento sin avance por prioridad.
type EscalationPolicy struct {
	Priority               string    `json:"priority"` // P1, P2, P3, P4
	ResponseMinutes        int       `json:"response_minutes"`
	EscalationMinutes      int       `json:"escalation_minutes"`
	AutoEscalateGEPhilips  bool      `json:"auto_escalate_ge_philips"`
	UpdatedAt              time.Time `json:"updated_at"`
}

// DefaultEscalationPolicies retorna las metas propuestas por Dirección SIGNA:
// P1: 15m/2h, P2: 30m/4h, P3: 2h/24h, P4: 24h/48h.
func DefaultEscalationPolicies() []EscalationPolicy {
	now := time.Now().UTC()
	return []EscalationPolicy{
		{Priority: "P1", ResponseMinutes: 15, EscalationMinutes: 120, AutoEscalateGEPhilips: true, UpdatedAt: now},
		{Priority: "P2", ResponseMinutes: 30, EscalationMinutes: 240, AutoEscalateGEPhilips: true, UpdatedAt: now},
		{Priority: "P3", ResponseMinutes: 120, EscalationMinutes: 1440, AutoEscalateGEPhilips: true, UpdatedAt: now},
		{Priority: "P4", ResponseMinutes: 1440, EscalationMinutes: 2880, AutoEscalateGEPhilips: false, UpdatedAt: now},
	}
}

// WorkOrderEscalation registra un escalamiento manual o automático hacia Nivel 2 (Daniel) o Externo (SERVITRONIC).
type WorkOrderEscalation struct {
	ID                   int64      `json:"id"`
	WorkOrderID          int64      `json:"work_order_id"`
	WorkOrderCode        string     `json:"work_order_code,omitempty"`
	WorkOrderTitle       string     `json:"work_order_title,omitempty"`
	WorkOrderPriority    string     `json:"work_order_priority,omitempty"`
	Level                string     `json:"level"`        // nivel2, externo
	TriggerType          string     `json:"trigger_type"` // manual, auto_no_progress, auto_response_sla
	TargetUserID         int64      `json:"target_user_id"`
	TargetUserName       string     `json:"target_user_name,omitempty"`
	TargetUserRole       string     `json:"target_user_role,omitempty"`
	RequestedBy          int64      `json:"requested_by"`
	RequestedByName      string     `json:"requested_by_name,omitempty"`
	Reason               string     `json:"reason"`
	PreviousTestsSummary string     `json:"previous_tests_summary,omitempty"`
	Question             string     `json:"question,omitempty"`
	SharedAttachmentIDs  []string   `json:"shared_attachment_ids,omitempty"`
	Status               string     `json:"status"` // open, acknowledged, responded, suspended, closed
	ResponseText         string     `json:"response_text,omitempty"`
	RespondedBy          *int64     `json:"responded_by,omitempty"`
	RespondedByName      string     `json:"responded_by_name,omitempty"`
	RespondedAt          *time.Time `json:"responded_at,omitempty"`
	AcknowledgedAt       *time.Time `json:"acknowledged_at,omitempty"`
	SuspensionReason     string     `json:"suspension_reason,omitempty"`
	AlertDedupKey        string     `json:"alert_dedup_key,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

// EscalationAlert registra alertas emitidas por el motor de temporizadores con clave única anti-duplicados.
type EscalationAlert struct {
	ID            int64     `json:"id"`
	WorkOrderID   int64     `json:"work_order_id"`
	WorkOrderCode string    `json:"work_order_code,omitempty"`
	AlertType     string    `json:"alert_type"` // response_sla_breached, no_progress_escalation
	DedupKey      string    `json:"dedup_key"`
	TargetUserID  *int64    `json:"target_user_id,omitempty"`
	Message       string    `json:"message"`
	CreatedAt     time.Time `json:"created_at"`
}

// TicketSLAStatus resume el estado actual del temporizador P1–P4 sobre una OT.
type TicketSLAStatus struct {
	Priority                 string `json:"priority"`
	ResponseTargetMinutes    int    `json:"response_target_minutes"`
	EscalationTargetMinutes  int    `json:"escalation_target_minutes"`
	MinutesSinceCreated      int    `json:"minutes_since_created"`
	MinutesSinceLastActivity int    `json:"minutes_since_last_activity"`
	ResponseBreached         bool   `json:"response_breached"`
	EscalationBreached       bool   `json:"escalation_breached"`
	TimerSuspended           bool   `json:"timer_suspended"`
	SuspensionReason         string `json:"suspension_reason,omitempty"`
}

// ============================================================================
// US-27: Mesa Técnica (Consultas y Opiniones — AC03, silencio ≠ aprobación)
// ============================================================================

// NormalizeOpinionStance valida las 4 posturas individuales de la Mesa Técnica SIGNA.
func NormalizeOpinionStance(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "conforme", "discrepancia", "alternativa", "pendiente":
		return strings.ToLower(strings.TrimSpace(raw)), true
	default:
		return "", false
	}
}

// ConsultationParticipant registra notificación, confirmación de lectura (separada de opinión/aprobación)
// y última postura registrada del participante.
type ConsultationParticipant struct {
	ID              int64      `json:"id"`
	ConsultationID  int64      `json:"consultation_id"`
	UserID          int64      `json:"user_id"`
	UserName        string     `json:"user_name,omitempty"`
	UserRole        string     `json:"user_role,omitempty"`
	NotifiedAt      time.Time  `json:"notified_at"`
	AcknowledgedAt  *time.Time `json:"acknowledged_at,omitempty"`
	LatestStance    string     `json:"latest_stance"` // pendiente, conforme, discrepancia, alternativa
	LastRespondedAt *time.Time `json:"last_responded_at,omitempty"`
}

// ConsultationOpinion conserva de forma inmutable cada opinión individual con fecha y autor.
type ConsultationOpinion struct {
	ID                  int64     `json:"id"`
	ConsultationID      int64     `json:"consultation_id"`
	AuthorID            int64     `json:"author_id"`
	AuthorName          string    `json:"author_name,omitempty"`
	AuthorRole          string    `json:"author_role,omitempty"`
	Stance              string    `json:"stance"` // conforme, discrepancia, alternativa, pendiente
	Rationale           string    `json:"rationale,omitempty"`
	AlternativeProposal string    `json:"alternative_proposal,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
}

// ConsultationSummary computa el estado agregado recordando explícitamente que lectura/silencio ≠ aprobación.
type ConsultationSummary struct {
	TotalParticipants    int  `json:"total_participants"`
	AcknowledgedCount    int  `json:"acknowledged_count"`
	ConformeCount        int  `json:"conforme_count"`
	DiscrepanciaCount    int  `json:"discrepancia_count"`
	AlternativaCount     int  `json:"alternativa_count"`
	PendingCount         int  `json:"pending_count"`
	IsExpired            bool `json:"is_expired"`
	HasDiscrepancy       bool `json:"has_discrepancy"`
	AllResponded         bool `json:"all_responded"`
	SilenceIsNotApproval bool `json:"silence_is_not_approval"`
	ReadIsNotApproval    bool `json:"read_is_not_approval"`
}

// Consultation representa una consulta abierta en la Mesa Técnica vinculada a una OT.
type Consultation struct {
	ID                    int64                     `json:"id"`
	WorkOrderID           int64                     `json:"work_order_id"`
	WorkOrderCode         string                    `json:"work_order_code,omitempty"`
	WorkOrderTitle        string                    `json:"work_order_title,omitempty"`
	CreatedBy             int64                     `json:"created_by"`
	CreatedByName         string                    `json:"created_by_name,omitempty"`
	CreatedByRole         string                    `json:"created_by_role,omitempty"`
	Question              string                    `json:"question"`
	Proposal              string                    `json:"proposal,omitempty"`
	Alternatives          []string                  `json:"alternatives,omitempty"`
	Rationale             string                    `json:"rationale,omitempty"`
	Risks                 string                    `json:"risks,omitempty"`
	EvidenceAttachmentIDs []string                  `json:"evidence_attachment_ids,omitempty"`
	DueAt                 *time.Time                `json:"due_at,omitempty"`
	Status                string                    `json:"status"` // open, resolved, closed
	ResolutionNotes       string                    `json:"resolution_notes,omitempty"`
	ResolvedBy            *int64                    `json:"resolved_by,omitempty"`
	ResolvedByName        string                    `json:"resolved_by_name,omitempty"`
	ResolvedAt            *time.Time                `json:"resolved_at,omitempty"`
	Participants          []ConsultationParticipant `json:"participants"`
	Opinions              []ConsultationOpinion     `json:"opinions"`
	Summary               ConsultationSummary       `json:"summary"`
	CreatedAt             time.Time                 `json:"created_at"`
	UpdatedAt             time.Time                 `json:"updated_at"`
}

// ComputeConsultationSummary garantiza que el silencio o confirmación de lectura nunca cuenten como aprobación.
func ComputeConsultationSummary(c *Consultation, now time.Time) ConsultationSummary {
	s := ConsultationSummary{
		TotalParticipants:    len(c.Participants),
		SilenceIsNotApproval: true,
		ReadIsNotApproval:    true,
	}
	if c.DueAt != nil && now.After(*c.DueAt) && c.Status == "open" {
		s.IsExpired = true
	}
	for _, p := range c.Participants {
		if p.AcknowledgedAt != nil {
			s.AcknowledgedCount++
		}
		switch strings.ToLower(strings.TrimSpace(p.LatestStance)) {
		case "conforme":
			s.ConformeCount++
		case "discrepancia":
			s.DiscrepanciaCount++
			s.HasDiscrepancy = true
		case "alternativa":
			s.AlternativaCount++
			s.HasDiscrepancy = true
		default:
			s.PendingCount++
		}
	}
	s.AllResponded = s.TotalParticipants > 0 && s.PendingCount == 0
	return s
}

// ============================================================================
// US-28: Decisiones Versionadas y Autoridad Delegada (AC03)
// ============================================================================

// NormalizeDecisionScope valida el alcance de la decisión (tecnica | economica | excepcion).
func NormalizeDecisionScope(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "tecnica":
		return "tecnica", true
	case "economica", "excepcion":
		return strings.ToLower(strings.TrimSpace(raw)), true
	default:
		return "", false
	}
}

// DelegationSettings controla si la autoridad delegada dual (Jhonathan + Walter) está activa.
type DelegationSettings struct {
	Active              bool       `json:"active"`
	ActivatedBy         *int64     `json:"activated_by,omitempty"`
	ActivatedByName     string     `json:"activated_by_name,omitempty"`
	Reason              string     `json:"reason,omitempty"`
	ValidUntil          *time.Time `json:"valid_until,omitempty"`
	TechnicalLimitNotes string     `json:"technical_limit_notes,omitempty"`
	EconomicLimitNotes  string     `json:"economic_limit_notes,omitempty"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// IsDelegationEffectivelyActive verifica bandera activa y vigencia temporal (si aplica).
func (d DelegationSettings) IsEffectivelyActive(now time.Time) bool {
	if !d.Active {
		return false
	}
	if d.ValidUntil != nil && now.After(*d.ValidUntil) {
		return false
	}
	return true
}

// DecisionApproval registra cada aprobación o rechazo explícito sobre una versión específica de decisión.
// Si se edita la propuesta, las aprobaciones de versiones previas quedan marcadas invalidated=true.
type DecisionApproval struct {
	ID                int64     `json:"id"`
	DecisionID        int64     `json:"decision_id"`
	DecisionVersion   int       `json:"decision_version"`
	ApproverID        int64     `json:"approver_id"`
	ApproverName      string    `json:"approver_name,omitempty"`
	ApproverRole      string    `json:"approver_role,omitempty"`
	Resolution        string    `json:"resolution"` // approved, rejected
	Comment           string    `json:"comment,omitempty"`
	Delegated         bool      `json:"delegated"`
	Invalidated       bool      `json:"invalidated"`
	InvalidatedReason string    `json:"invalidated_reason,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
}

// DecisionSummary sintetiza el estado de quórum y autoridad de la decisión vigente.
type DecisionSummary struct {
	CurrentVersion        int      `json:"current_version"`
	ValidApprovalCount    int      `json:"valid_approval_count"`
	RequiredApprovals     int      `json:"required_approvals"`
	InvalidatedCount      int      `json:"invalidated_count"`
	DelegationActive      bool     `json:"delegation_active"`
	RequiresDirectionOnly bool     `json:"requires_direction_only"`
	CanExecute            bool     `json:"can_execute"`
	EscalatedToDirection  bool     `json:"escalated_to_direction"`
	ApprovedRoles         []string `json:"approved_roles"`
}

// Decision representa una decisión técnica/económica versionada vinculada a una OT.
type Decision struct {
	ID                    int64              `json:"id"`
	WorkOrderID           int64              `json:"work_order_id"`
	WorkOrderCode         string             `json:"work_order_code,omitempty"`
	WorkOrderTitle        string             `json:"work_order_title,omitempty"`
	ConsultationID        *int64             `json:"consultation_id,omitempty"`
	Version               int                `json:"version"`
	Proposal              string             `json:"proposal"`
	Scope                 string             `json:"scope"` // tecnica, economica, excepcion
	Conditions            string             `json:"conditions,omitempty"`
	VerificationCriteria  string             `json:"verification_criteria,omitempty"`
	ExecutorUserID        *int64             `json:"executor_user_id,omitempty"`
	ExecutorUserName      string             `json:"executor_user_name,omitempty"`
	ExecutionDueAt        *time.Time         `json:"execution_due_at,omitempty"`
	RequiresFinancialAuth bool               `json:"requires_financial_auth"`
	DelegationUsed        bool               `json:"delegation_used"`
	Status                string             `json:"status"` // pending_approval, approved, rejected, escalated_disagreement
	CreatedBy             int64              `json:"created_by"`
	CreatedByName         string             `json:"created_by_name,omitempty"`
	ResolvedBy            *int64             `json:"resolved_by,omitempty"`
	ResolvedByName        string             `json:"resolved_by_name,omitempty"`
	ResolvedAt            *time.Time         `json:"resolved_at,omitempty"`
	Approvals             []DecisionApproval `json:"approvals"`
	Summary               DecisionSummary    `json:"summary"`
	CreatedAt             time.Time          `json:"created_at"`
	UpdatedAt             time.Time          `json:"updated_at"`
}

// ComputeDecisionSummary evalúa aprobaciones válidas de la versión actual, invalidadas y quórum requerido.
func ComputeDecisionSummary(d *Decision, delegation DelegationSettings, now time.Time) DecisionSummary {
	delegActive := delegation.IsEffectivelyActive(now)
	requiresDirOnly := d.Scope == "economica" || d.Scope == "excepcion" || d.RequiresFinancialAuth || !delegActive
	reqCount := 1
	if !requiresDirOnly {
		reqCount = 2 // AC03: con delegación activa se exigen 2 aprobaciones explícitas (Campo + Continuidad)
	}
	s := DecisionSummary{
		CurrentVersion:        d.Version,
		RequiredApprovals:     reqCount,
		DelegationActive:      delegActive,
		RequiresDirectionOnly: requiresDirOnly,
		CanExecute:            d.Status == "approved",
		EscalatedToDirection:  d.Status == "escalated_disagreement",
		ApprovedRoles:         []string{},
	}
	seenRoles := map[string]bool{}
	for _, a := range d.Approvals {
		if a.Invalidated || a.DecisionVersion != d.Version {
			s.InvalidatedCount++
			continue
		}
		if a.Resolution == "approved" {
			s.ValidApprovalCount++
			if a.ApproverRole != "" && !seenRoles[a.ApproverRole] {
				seenRoles[a.ApproverRole] = true
				s.ApprovedRoles = append(s.ApprovedRoles, a.ApproverRole)
			}
		}
	}
	return s
}

// ============================================================================
// US-29: Notificaciones Internas y Panel Gerencial de Dirección (AC03, AC04)
// ============================================================================

type InternalNotification struct {
	ID            int64      `json:"id"`
	UserID        int64      `json:"user_id"`
	Category      string     `json:"category"` // decision, escalation, consultation, sla, handoff, system
	Severity      string     `json:"severity"` // info, warning, critical
	Title         string     `json:"title"`
	Message       string     `json:"message"`
	EntityType    string     `json:"entity_type,omitempty"`
	EntityID      string     `json:"entity_id,omitempty"`
	WorkOrderID   *int64     `json:"work_order_id,omitempty"`
	WorkOrderCode string     `json:"work_order_code,omitempty"`
	LinkPath      string     `json:"link_path,omitempty"`
	IsRead        bool       `json:"is_read"`
	ReadAt        *time.Time `json:"read_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

type ManagementKPIs struct {
	ActiveTickets           int     `json:"active_tickets"`
	TotalTickets            int     `json:"total_tickets"`
	CriticalP1Tickets       int     `json:"critical_p1_tickets"`
	OverdueTickets          int     `json:"overdue_tickets"`
	NoFollowupTickets       int     `json:"no_followup_tickets"`
	PendingDecisionsCount   int     `json:"pending_decisions_count"`
	EscalatedDisagreements  int     `json:"escalated_disagreements"`
	OpenEscalationsCount    int     `json:"open_escalations_count"`
	OpenConsultationsCount  int     `json:"open_consultations_count"`
	SLABreachedCount        int     `json:"sla_breached_count"`
	AvgFirstResponseMinutes float64 `json:"avg_first_response_minutes"`
	AvgResolutionHours      float64 `json:"avg_resolution_hours"`
}

type ManagementAttentionTicket struct {
	WorkOrder        WorkOrder       `json:"work_order"`
	SLAStatus        TicketSLAStatus `json:"sla_status"`
	HasNoFollowup    bool            `json:"has_no_followup"`
	AttentionReasons []string        `json:"attention_reasons"`
}

type ManagementDashboard struct {
	GeneratedAt      time.Time                   `json:"generated_at"`
	Delegation       DelegationSettings          `json:"delegation"`
	KPIs             ManagementKPIs              `json:"kpis"`
	ByStatus         map[string]int              `json:"by_status"`
	ByPriority       map[string]int              `json:"by_priority"`
	ByOrigin         map[string]int              `json:"by_origin"`
	PendingDecisions []Decision                  `json:"pending_decisions"`
	OpenEscalations  []WorkOrderEscalation       `json:"open_escalations"`
	AttentionTickets []ManagementAttentionTicket `json:"attention_tickets"`
}

// ============================================================================
// US-30: Biblioteca de Procedimientos Versionados y Vinculación a OT (AC06)
// ============================================================================

// NormalizeGuideStatus valida los 4 estados del ciclo de vida de una guía técnica.
func NormalizeGuideStatus(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "borrador", "en_revision", "validado", "archivado":
		return strings.ToLower(strings.TrimSpace(raw)), true
	default:
		return "", false
	}
}

// CanTransitionGuideStatus valida transiciones permitidas:
// borrador -> en_revision | archivado
// en_revision -> validado | borrador | archivado
// validado -> archivado (no editar directamente: crear nueva revisión)
func CanTransitionGuideStatus(fromStatus, toStatus string) bool {
	from := strings.ToLower(strings.TrimSpace(fromStatus))
	to := strings.ToLower(strings.TrimSpace(toStatus))
	switch from {
	case "borrador":
		return to == "en_revision" || to == "archivado"
	case "en_revision":
		return to == "validado" || to == "borrador" || to == "archivado"
	case "validado":
		return to == "archivado"
	default:
		return false
	}
}

// NormalizeGuideStepOutcome valida los resultados por paso aplicado a una OT.
func NormalizeGuideStepOutcome(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "pendiente", "confirmado", "no_conforme", "inconcluso", "no_aplicable":
		return strings.ToLower(strings.TrimSpace(raw)), true
	default:
		return "", false
	}
}

type GuideStepDefinition struct {
	StepNumber     int    `json:"step_number"`
	Title          string `json:"title"`
	Instruction    string `json:"instruction"`
	ExpectedResult string `json:"expected_result,omitempty"`
}

type GuideVersion struct {
	ID                  int64                 `json:"id"`
	GuideID             int64                 `json:"guide_id"`
	ReferenceCode       string                `json:"reference_code,omitempty"`
	Revision            int                   `json:"revision"`
	Status              string                `json:"status"` // borrador, en_revision, validado, archivado
	Scope               string                `json:"scope,omitempty"`
	SafetyPrerequisites string                `json:"safety_prerequisites,omitempty"`
	ToolsRequired       string                `json:"tools_required,omitempty"`
	Steps               []GuideStepDefinition `json:"steps"`
	ManualReference     string                `json:"manual_reference,omitempty"`
	ConfirmedSolution   string                `json:"confirmed_solution,omitempty"`
	SourceWorkOrderID   *int64                `json:"source_work_order_id,omitempty"`
	AuthorID            int64                 `json:"author_id"`
	AuthorName          string                `json:"author_name,omitempty"`
	ReviewerID          *int64                `json:"reviewer_id,omitempty"`
	ReviewerName        string                `json:"reviewer_name,omitempty"`
	ReviewNotes         string                `json:"review_notes,omitempty"`
	ReviewedAt          *time.Time            `json:"reviewed_at,omitempty"`
	ValidatedAt         *time.Time            `json:"validated_at,omitempty"`
	ArchivedAt          *time.Time            `json:"archived_at,omitempty"`
	CreatedAt           time.Time             `json:"created_at"`
	UpdatedAt           time.Time             `json:"updated_at"`
}

type TechnicalGuide struct {
	ID             int64          `json:"id"`
	ReferenceCode  string         `json:"reference_code"`
	Manufacturer   string         `json:"manufacturer"`
	Model          string         `json:"model"`
	Modality       string         `json:"modality"`
	Subsystem      string         `json:"subsystem"`
	FaultCodes     []string       `json:"fault_codes"`
	Symptom        string         `json:"symptom"`
	LatestRevision int            `json:"latest_revision"`
	LatestStatus   string         `json:"latest_status"`
	CurrentVersion *GuideVersion  `json:"current_version,omitempty"`
	Versions       []GuideVersion `json:"versions,omitempty"`
	CreatedBy      int64          `json:"created_by"`
	CreatedByName  string         `json:"created_by_name,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

type TicketGuideStepExecution struct {
	ID                   int64      `json:"id"`
	WorkOrderID          int64      `json:"work_order_id"`
	GuideVersionID       int64      `json:"guide_version_id"`
	StepNumber           int        `json:"step_number"`
	StepTitle            string     `json:"step_title"`
	StepInstruction      string     `json:"step_instruction"`
	ExpectedResult       string     `json:"expected_result,omitempty"`
	Outcome              string     `json:"outcome"` // pendiente, confirmado, no_conforme, inconcluso, no_aplicable
	Notes                string     `json:"notes,omitempty"`
	EvidenceAttachmentID string     `json:"evidence_attachment_id,omitempty"`
	InterventionID       *int64     `json:"intervention_id,omitempty"`
	RecordedBy           *int64     `json:"recorded_by,omitempty"`
	RecordedByName       string     `json:"recorded_by_name,omitempty"`
	RecordedAt           *time.Time `json:"recorded_at,omitempty"`
}

type TicketGuideLink struct {
	ID             int64                      `json:"id"`
	WorkOrderID    int64                      `json:"work_order_id"`
	GuideID        int64                      `json:"guide_id"`
	GuideVersionID int64                      `json:"guide_version_id"`
	ReferenceCode  string                     `json:"reference_code"`
	Revision       int                        `json:"revision"`
	GuideStatus    string                     `json:"guide_status"`
	Manufacturer   string                     `json:"manufacturer"`
	Model          string                     `json:"model"`
	Subsystem      string                     `json:"subsystem"`
	Symptom        string                     `json:"symptom"`
	ManualReference string                    `json:"manual_reference,omitempty"`
	LinkedBy       int64                      `json:"linked_by"`
	LinkedByName   string                     `json:"linked_by_name,omitempty"`
	LinkedAt       time.Time                  `json:"linked_at"`
	Steps          []TicketGuideStepExecution `json:"steps"`
}

func NormalizeInterventionType(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "prueba", "observacion", "accion", "consulta", "conclusion", "verificacion":
		return strings.ToLower(strings.TrimSpace(raw)), true
	default:
		return "", false
	}
}

// InterventionRequiresEvidence implementa la regla SIGNA (US-23):
// pruebas, acciones y verificaciones requieren al menos una evidencia adjunta o justificación explícita;
// consultas, observaciones y conclusiones no se bloquean por falta de archivo.
func InterventionRequiresEvidence(ivType string) bool {
	switch strings.ToLower(strings.TrimSpace(ivType)) {
	case "prueba", "accion", "verificacion":
		return true
	default:
		return false
	}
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

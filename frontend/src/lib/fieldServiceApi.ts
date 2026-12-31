// Cliente API para Autenticación RBAC (US-18), Catálogo de Activos y Auditoría (US-19) y Evidencias Privadas (US-20)

const BASE_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080"

export type UserRole =
  | "superadmin"
  | "direccion"
  | "campo"
  | "continuidad"
  | "nivel2"
  | "desarrollo"
  | "externo"

export interface AuthUser {
  id: number
  username: string
  email: string
  full_name: string
  role: UserRole
  role_label: string
  organization: string
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface UserSessionInfo {
  id: string
  user_id: number
  expires_at: string
  revoked_at?: string | null
  user_agent?: string
  ip_address?: string
  created_at: string
}

export interface RoleDescriptor {
  role: UserRole
  display_name: string
  reference_owner: string
  summary: string
  restrictions: string[]
  permissions: string[]
}

export interface AssetRecord {
  id: number
  asset_code: string
  site: string
  client_name: string
  modality: "CT" | "MRI" | "XR" | "ANGIO" | string
  manufacturer: string
  model: string
  serial_number: string
  operational_status: "OPERATIONAL" | "DEGRADED" | "DOWN" | "MAINTENANCE" | string
  server_config_id?: number | null
  location_detail?: string
  notes?: string
  is_active: boolean
  created_by?: number | null
  created_at: string
  updated_at: string
}

export interface AttachmentRecord {
  id: string
  work_order_id?: number | null
  intervention_id?: number | null
  asset_id?: number | null
  original_name: string
  safe_filename: string
  mime_type: string
  size_bytes: number
  sha256: string
  uploaded_by: number
  uploaded_by_name?: string
  shared_with_external: boolean
  created_at: string
}

export interface AuditEventRecord {
  id: number
  actor_user_id?: number | null
  actor_username?: string
  actor_role?: string
  entity_type: string
  entity_id: string
  action: string
  changes?: Record<string, unknown>
  ip_address?: string
  created_at: string
}

function authHeaders(token: string | null): HeadersInit {
  const headers: Record<string, string> = {}
  if (token) {
    headers["Authorization"] = `Bearer ${token}`
  }
  return headers
}

async function parseJsonOrThrow<T>(res: Response): Promise<T> {
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    const err = new Error(data.error || data.message || `HTTP ${res.status}`) as Error & {
      status?: number
    }
    err.status = res.status
    throw err
  }
  return data as T
}

// ---------- US-18: Auth & RBAC ----------

export async function loginUser(
  identifier: string,
  password: string
): Promise<{
  token: string
  session_id: string
  expires_at: string
  user: AuthUser
  permissions: string[]
}> {
  const res = await fetch(`${BASE_URL}/api/v1/auth/login`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ identifier, password }),
  })
  return parseJsonOrThrow(res)
}

export async function logoutUser(token: string): Promise<void> {
  await fetch(`${BASE_URL}/api/v1/auth/logout`, {
    method: "POST",
    headers: authHeaders(token),
  }).catch(() => {})
}

export async function logoutAllSessions(token: string): Promise<{ revoked_sessions: number }> {
  const res = await fetch(`${BASE_URL}/api/v1/auth/logout-all`, {
    method: "POST",
    headers: authHeaders(token),
  })
  return parseJsonOrThrow(res)
}

export async function fetchCurrentAuth(token: string): Promise<{
  user: AuthUser
  session: UserSessionInfo
  permissions: string[]
  sessions: UserSessionInfo[]
}> {
  const res = await fetch(`${BASE_URL}/api/v1/auth/me`, {
    cache: "no-store",
    headers: authHeaders(token),
  })
  return parseJsonOrThrow(res)
}

export async function fetchRBACMatrix(token: string): Promise<{
  current_role: UserRole
  roles: RoleDescriptor[]
}> {
  const res = await fetch(`${BASE_URL}/api/v1/auth/rbac-matrix`, {
    cache: "no-store",
    headers: authHeaders(token),
  })
  return parseJsonOrThrow(res)
}

export async function fetchUsers(token: string): Promise<{ total: number; data: AuthUser[] }> {
  const res = await fetch(`${BASE_URL}/api/v1/users`, {
    cache: "no-store",
    headers: authHeaders(token),
  })
  return parseJsonOrThrow(res)
}

export async function createUser(
  token: string,
  payload: {
    username: string
    email: string
    full_name: string
    role: UserRole
    organization: string
    password: string
  }
): Promise<{ data: AuthUser }> {
  const res = await fetch(`${BASE_URL}/api/v1/users`, {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function updateUser(
  token: string,
  id: number,
  payload: {
    full_name?: string
    role?: UserRole
    organization?: string
    is_active?: boolean
    password?: string
  }
): Promise<{ data: AuthUser }> {
  const res = await fetch(`${BASE_URL}/api/v1/users/${id}`, {
    method: "PATCH",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function fetchAuditEvents(
  token: string,
  params?: { entity_type?: string; action?: string; limit?: number }
): Promise<{ total: number; data: AuditEventRecord[] }> {
  const url = new URL(`${BASE_URL}/api/v1/audit-events`)
  if (params?.entity_type) url.searchParams.set("entity_type", params.entity_type)
  if (params?.action) url.searchParams.set("action", params.action)
  if (params?.limit) url.searchParams.set("limit", String(params.limit))
  const res = await fetch(url.toString(), {
    cache: "no-store",
    headers: authHeaders(token),
  })
  return parseJsonOrThrow(res)
}

// ---------- US-19: Catálogo de Activos ----------

export async function fetchAssets(
  token: string,
  params?: {
    modality?: string
    manufacturer?: string
    site?: string
    status?: string
    search?: string
  }
): Promise<{ total: number; data: AssetRecord[] }> {
  const url = new URL(`${BASE_URL}/api/v1/assets`)
  if (params?.modality) url.searchParams.set("modality", params.modality)
  if (params?.manufacturer) url.searchParams.set("manufacturer", params.manufacturer)
  if (params?.site) url.searchParams.set("site", params.site)
  if (params?.status) url.searchParams.set("status", params.status)
  if (params?.search) url.searchParams.set("search", params.search)
  const res = await fetch(url.toString(), {
    cache: "no-store",
    headers: authHeaders(token),
  })
  return parseJsonOrThrow(res)
}

export async function createAsset(
  token: string,
  payload: Partial<AssetRecord>
): Promise<{ data: AssetRecord }> {
  const res = await fetch(`${BASE_URL}/api/v1/assets`, {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function updateAsset(
  token: string,
  id: number,
  payload: Partial<AssetRecord>
): Promise<{ data: AssetRecord }> {
  const res = await fetch(`${BASE_URL}/api/v1/assets/${id}`, {
    method: "PATCH",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

// ---------- US-20: Almacenamiento Privado de Evidencias ----------

export async function fetchAttachments(
  token: string,
  params?: { asset_id?: number; work_order_id?: number; intervention_id?: number }
): Promise<{ total: number; max_bytes: number; data: AttachmentRecord[] }> {
  const url = new URL(`${BASE_URL}/api/v1/attachments`)
  if (params?.asset_id) url.searchParams.set("asset_id", String(params.asset_id))
  if (params?.work_order_id) url.searchParams.set("work_order_id", String(params.work_order_id))
  if (params?.intervention_id) url.searchParams.set("intervention_id", String(params.intervention_id))
  const res = await fetch(url.toString(), {
    cache: "no-store",
    headers: authHeaders(token),
  })
  return parseJsonOrThrow(res)
}

export function uploadAttachment(
  token: string,
  file: File,
  opts: {
    asset_id?: number
    work_order_id?: number
    shared_with_external?: boolean
    onProgress?: (pct: number) => void
  }
): Promise<{ data: AttachmentRecord; max_bytes: number }> {
  return new Promise((resolve, reject) => {
    const fd = new FormData()
    if (opts.asset_id) fd.append("asset_id", String(opts.asset_id))
    if (opts.work_order_id) fd.append("work_order_id", String(opts.work_order_id))
    if (opts.shared_with_external) fd.append("shared_with_external", "true")
    fd.append("file", file)

    const xhr = new XMLHttpRequest()
    xhr.open("POST", `${BASE_URL}/api/v1/attachments`)
    xhr.setRequestHeader("Authorization", `Bearer ${token}`)

    xhr.upload.onprogress = (ev) => {
      if (ev.lengthComputable && opts.onProgress) {
        opts.onProgress(Math.round((ev.loaded / ev.total) * 100))
      }
    }

    xhr.onload = () => {
      try {
        const parsed = JSON.parse(xhr.responseText || "{}")
        if (xhr.status >= 200 && xhr.status < 300) {
          resolve(parsed)
        } else {
          reject(new Error(parsed.error || `HTTP ${xhr.status}: Error subiendo evidencia`))
        }
      } catch {
        reject(new Error(`HTTP ${xhr.status}: Respuesta inválida al subir evidencia`))
      }
    }

    xhr.onerror = () => reject(new Error("Error de red al subir la evidencia"))
    xhr.send(fd)
  })
}

export async function downloadAttachmentBlob(
  token: string,
  attachmentId: string,
  inline = false
): Promise<{ blob: Blob; contentType: string }> {
  const qs = inline ? "?inline=1" : ""
  const res = await fetch(`${BASE_URL}/api/v1/attachments/${attachmentId}/download${qs}`, {
    headers: authHeaders(token),
    cache: "no-store",
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    throw new Error(err.error || `HTTP ${res.status}: Acceso denegado o archivo no disponible`)
  }
  const blob = await res.blob()
  return { blob, contentType: res.headers.get("Content-Type") || blob.type }
}

export async function updateAttachmentSharing(
  token: string,
  attachmentId: string,
  sharedWithExternal: boolean
): Promise<{ data: AttachmentRecord }> {
  const res = await fetch(`${BASE_URL}/api/v1/attachments/${attachmentId}/sharing`, {
    method: "PATCH",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify({ shared_with_external: sharedWithExternal }),
  })
  return parseJsonOrThrow(res)
}

// ---------- US-21 / US-22: Gestión Unificada de OT y Avances Rápidos ----------

export type WorkOrderPriority = "P1" | "P2" | "P3" | "P4"
export type WorkOrderOrigin = "manual" | "telemetry_ct" | "telemetry_mri"
export type InterventionType = "prueba" | "observacion" | "accion" | "consulta" | "conclusion" | "verificacion"

export interface WorkOrderRecord {
  id: number
  code: string
  asset_id?: number
  asset_code?: string
  site: string
  client_name?: string
  modality?: string
  manufacturer?: string
  model?: string
  serial_number?: string
  origin: WorkOrderOrigin | string
  source_incident_id?: string
  source_file?: string
  source_sha256?: string
  source_log_ref?: string
  title: string
  description: string
  fault_code?: string
  priority: WorkOrderPriority | string
  operational_status: string
  status: string
  primary_assignee_id?: number | null
  primary_assignee_name?: string
  backup_assignee_id?: number | null
  backup_assignee_name?: string
  external_assignee_id?: number | null
  external_assignee_name?: string
  next_action?: string
  due_at?: string | null
  version: number
  idempotency_key?: string
  created_by?: number | null
  created_by_name?: string
  interventions_count: number
  attachments_count: number
  is_overdue: boolean
  created_at: string
  updated_at: string
  closed_at?: string | null
}

export interface InterventionRecord {
  id: number
  work_order_id: number
  work_order_code?: string
  author_id: number
  author_name?: string
  author_role?: string
  type: InterventionType | string
  description: string
  result?: string
  next_action?: string
  next_due_at?: string | null
  evidence_justification?: string
  idempotency_key?: string
  attachments?: AttachmentRecord[]
  created_at: string
}

export interface WorkOrderSummaryRecord {
  my_tickets: number
  critical_p1: number
  overdue: number
  pending_consultations: number
  total_open: number
  total_all: number
  by_origin: Record<string, number>
  by_status: Record<string, number>
  by_priority: Record<string, number>
}

export interface WorkOrderAssignmentRecord {
  id: number
  work_order_id: number
  action_type: "assign" | "handoff" | string
  from_primary_id?: number | null
  from_primary_name?: string
  to_primary_id: number
  to_primary_name?: string
  backup_assignee_id?: number | null
  backup_assignee_name?: string
  requested_by: number
  requested_by_name?: string
  status: "pending" | "accepted" | "rejected" | "cancelled" | "applied" | string
  handoff_notes?: string
  pending_tools?: string
  equipment_conditions?: string
  safety_restrictions?: string
  response_notes?: string
  responded_by?: number | null
  responded_by_name?: string
  responded_at?: string | null
  created_at: string
}

export interface CreateTicketPayload {
  operation_uuid: string
  asset_id?: number
  site?: string
  client_name?: string
  modality?: string
  manufacturer?: string
  model?: string
  serial_number?: string
  origin?: WorkOrderOrigin
  source_incident_id?: string
  source_file?: string
  source_sha256?: string
  source_log_ref?: string
  title: string
  description?: string
  fault_code?: string
  priority: WorkOrderPriority
  operational_status?: string
  primary_assignee_id?: number | null
  backup_assignee_id?: number | null
  external_assignee_id?: number | null
  next_action?: string
  due_at?: string
}

export function generateOperationUUID(): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID()
  }
  const rnd = () => Math.floor((1 + Math.random()) * 0x10000).toString(16).slice(1)
  return `op-${rnd()}${rnd()}-${rnd()}-${rnd()}-${rnd()}-${rnd()}${rnd()}${rnd()}`
}

export function buildOpenTicketHref(params: {
  origin: "telemetry_ct" | "telemetry_mri"
  modality: "CT" | "MRI"
  title: string
  description?: string
  fault_code?: string
  priority?: WorkOrderPriority
  source_incident_id?: string
  source_file?: string
  source_sha256?: string
  source_log_ref?: string
  manufacturer?: string
  model?: string
  site?: string
}): string {
  const sp = new URLSearchParams()
  sp.set("origin", params.origin)
  sp.set("modality", params.modality)
  sp.set("title", params.title)
  if (params.description) sp.set("description", params.description)
  if (params.fault_code) sp.set("fault_code", params.fault_code)
  if (params.priority) sp.set("priority", params.priority)
  if (params.source_incident_id) sp.set("source_incident_id", params.source_incident_id)
  if (params.source_file) sp.set("source_file", params.source_file)
  if (params.source_sha256) sp.set("source_sha256", params.source_sha256)
  if (params.source_log_ref) sp.set("source_log_ref", params.source_log_ref)
  if (params.manufacturer) sp.set("manufacturer", params.manufacturer)
  if (params.model) sp.set("model", params.model)
  if (params.site) sp.set("site", params.site)
  return `/field/new?${sp.toString()}`
}

export async function fetchTickets(
  token: string,
  params?: {
    origin?: string
    priority?: string
    status?: string
    modality?: string
    asset_id?: number
    mine?: boolean
    critical?: boolean
    overdue?: boolean
    pending_consultation?: boolean
    search?: string
  }
): Promise<{ total: number; data: WorkOrderRecord[] }> {
  const url = new URL(`${BASE_URL}/api/v1/tickets`)
  if (params?.origin) url.searchParams.set("origin", params.origin)
  if (params?.priority) url.searchParams.set("priority", params.priority)
  if (params?.status) url.searchParams.set("status", params.status)
  if (params?.modality) url.searchParams.set("modality", params.modality)
  if (params?.asset_id) url.searchParams.set("asset_id", String(params.asset_id))
  if (params?.mine) url.searchParams.set("mine", "true")
  if (params?.critical) url.searchParams.set("critical", "true")
  if (params?.overdue) url.searchParams.set("overdue", "true")
  if (params?.pending_consultation) url.searchParams.set("pending_consultation", "true")
  if (params?.search) url.searchParams.set("search", params.search)
  const res = await fetch(url.toString(), {
    cache: "no-store",
    headers: authHeaders(token),
  })
  return parseJsonOrThrow(res)
}

export async function fetchTicketsSummary(
  token: string
): Promise<{ data: WorkOrderSummaryRecord }> {
  const res = await fetch(`${BASE_URL}/api/v1/tickets/summary`, {
    cache: "no-store",
    headers: authHeaders(token),
  })
  return parseJsonOrThrow(res)
}

export async function fetchTicketDetail(
  token: string,
  id: number
): Promise<{
  data: WorkOrderRecord
  interventions: InterventionRecord[]
  attachments: AttachmentRecord[]
  allowed_transitions?: string[]
  has_verification?: boolean
  has_guide_or_draft?: boolean
  linked_guides?: TicketGuideLinkRecord[]
  assignments?: WorkOrderAssignmentRecord[]
  pending_handoff?: WorkOrderAssignmentRecord | null
  escalations?: WorkOrderEscalationRecord[]
  sla_status?: TicketSLAStatus
  consultations?: ConsultationRecord[]
  decisions?: DecisionRecord[]
  delegation?: DelegationSettingsRecord | null
}> {
  const res = await fetch(`${BASE_URL}/api/v1/tickets/${id}`, {
    cache: "no-store",
    headers: authHeaders(token),
  })
  return parseJsonOrThrow(res)
}

export async function transitionTicket(
  token: string,
  id: number,
  payload: {
    to_status: string
    version: number
    reason?: string
    guide_version_id?: number
    create_pending_draft?: boolean
    pending_draft_assignee_id?: number
  }
): Promise<{
  message: string
  data: WorkOrderRecord
  allowed_transitions: string[]
}> {
  const res = await fetch(`${BASE_URL}/api/v1/tickets/${id}/transitions`, {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function submitAssignmentAction(
  token: string,
  ticketId: number,
  payload: {
    action: "assign" | "handoff" | "accept" | "reject" | "cancel"
    assignment_id?: number
    version?: number
    to_primary_id?: number
    backup_assignee_id?: number | null
    handoff_notes?: string
    pending_tools?: string
    equipment_conditions?: string
    safety_restrictions?: string
    response_notes?: string
  }
): Promise<{
  message: string
  data: WorkOrderAssignmentRecord
  work_order: WorkOrderRecord
}> {
  const res = await fetch(`${BASE_URL}/api/v1/tickets/${ticketId}/assignments`, {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function createTicket(
  token: string,
  payload: CreateTicketPayload
): Promise<{
  message: string
  idempotent_replay: boolean
  data: WorkOrderRecord
}> {
  const res = await fetch(`${BASE_URL}/api/v1/tickets`, {
    method: "POST",
    headers: {
      ...authHeaders(token),
      "Content-Type": "application/json",
      "X-Idempotency-Key": payload.operation_uuid,
    },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function updateTicket(
  token: string,
  id: number,
  payload: {
    version: number
    title?: string
    description?: string
    priority?: WorkOrderPriority
    operational_status?: string
    status?: string
    primary_assignee_id?: number | null
    backup_assignee_id?: number | null
    next_action?: string
    due_at?: string
  }
): Promise<{ data: WorkOrderRecord }> {
  const res = await fetch(`${BASE_URL}/api/v1/tickets/${id}`, {
    method: "PATCH",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function createIntervention(
  token: string,
  ticketId: number,
  payload: {
    operation_uuid?: string
    type: InterventionType
    description: string
    result?: string
    next_action?: string
    next_due_at?: string
    evidence_justification?: string
    attachment_ids?: string[]
    new_status?: string
  }
): Promise<{
  idempotent_replay?: boolean
  data: InterventionRecord
  work_order: WorkOrderRecord
}> {
  const headers: Record<string, string> = {
    ...(authHeaders(token) as Record<string, string>),
    "Content-Type": "application/json",
  }
  if (payload.operation_uuid) {
    headers["X-Idempotency-Key"] = payload.operation_uuid
  }
  const res = await fetch(`${BASE_URL}/api/v1/tickets/${ticketId}/interventions`, {
    method: "POST",
    headers,
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function fetchRecentInterventions(
  token: string,
  limit = 30
): Promise<{ total: number; data: InterventionRecord[] }> {
  const res = await fetch(`${BASE_URL}/api/v1/interventions/recent?limit=${limit}`, {
    cache: "no-store",
    headers: authHeaders(token),
  })
  return parseJsonOrThrow(res)
}

// ---------- US-26: Escalamiento Técnico (Daniel / SERVITRONIC) y Temporizadores P1–P4 ----------

export interface EscalationPolicyRecord {
  priority: WorkOrderPriority | string
  response_minutes: number
  escalation_minutes: number
  auto_escalate_ge_philips: boolean
  updated_at: string
}

export interface WorkOrderEscalationRecord {
  id: number
  work_order_id: number
  work_order_code?: string
  work_order_title?: string
  work_order_priority?: string
  level: "nivel2" | "externo" | string
  trigger_type: "manual" | "auto_no_progress" | "auto_response_sla" | string
  target_user_id: number
  target_user_name?: string
  target_user_role?: string
  requested_by: number
  requested_by_name?: string
  reason: string
  previous_tests_summary?: string
  question?: string
  shared_attachment_ids?: string[]
  status: "open" | "acknowledged" | "responded" | "suspended" | "closed" | string
  response_text?: string
  responded_by?: number | null
  responded_by_name?: string
  responded_at?: string | null
  acknowledged_at?: string | null
  suspension_reason?: string
  alert_dedup_key?: string
  created_at: string
  updated_at: string
}

export interface TicketSLAStatus {
  priority: string
  response_target_minutes: number
  escalation_target_minutes: number
  minutes_since_created: number
  minutes_since_last_activity: number
  response_breached: boolean
  escalation_breached: boolean
  timer_suspended: boolean
  suspension_reason?: string
}

export interface EscalationAlertRecord {
  id: number
  work_order_id: number
  work_order_code?: string
  alert_type: string
  dedup_key: string
  target_user_id?: number | null
  message: string
  created_at: string
}

export interface EvaluateTimersResultRecord {
  evaluated_at: string
  open_tickets_checked: number
  alerts_created: number
  alerts_skipped_dedup: number
  escalations_created: number
  new_alerts: EscalationAlertRecord[]
  new_escalations: WorkOrderEscalationRecord[]
}

export async function createEscalation(
  token: string,
  ticketId: number,
  payload: {
    level: "nivel2" | "externo"
    target_user_id?: number
    reason: string
    previous_tests_summary?: string
    question?: string
    shared_attachment_ids?: string[]
  }
): Promise<{
  message: string
  data: WorkOrderEscalationRecord
  work_order: WorkOrderRecord
}> {
  const res = await fetch(`${BASE_URL}/api/v1/tickets/${ticketId}/escalations`, {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function acknowledgeEscalation(
  token: string,
  ticketId: number,
  escalationId: number
): Promise<{ message: string; data: WorkOrderEscalationRecord }> {
  const res = await fetch(
    `${BASE_URL}/api/v1/tickets/${ticketId}/escalations/${escalationId}/acknowledge`,
    {
      method: "POST",
      headers: { ...authHeaders(token), "Content-Type": "application/json" },
      body: JSON.stringify({}),
    }
  )
  return parseJsonOrThrow(res)
}

export async function respondEscalation(
  token: string,
  ticketId: number,
  escalationId: number,
  payload: {
    response_text: string
    recommended_next_action?: string
  }
): Promise<{
  message: string
  data: WorkOrderEscalationRecord
  intervention?: InterventionRecord
  work_order?: WorkOrderRecord
}> {
  const res = await fetch(
    `${BASE_URL}/api/v1/tickets/${ticketId}/escalations/${escalationId}/respond`,
    {
      method: "POST",
      headers: { ...authHeaders(token), "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    }
  )
  return parseJsonOrThrow(res)
}

export async function suspendEscalation(
  token: string,
  ticketId: number,
  escalationId: number,
  suspensionReason: string
): Promise<{ message: string; data: WorkOrderEscalationRecord }> {
  const res = await fetch(
    `${BASE_URL}/api/v1/tickets/${ticketId}/escalations/${escalationId}/suspend`,
    {
      method: "POST",
      headers: { ...authHeaders(token), "Content-Type": "application/json" },
      body: JSON.stringify({ suspension_reason: suspensionReason }),
    }
  )
  return parseJsonOrThrow(res)
}

export async function fetchEscalationPolicies(
  token: string
): Promise<{ data: EscalationPolicyRecord[] }> {
  const res = await fetch(`${BASE_URL}/api/v1/escalations/policies`, {
    cache: "no-store",
    headers: authHeaders(token),
  })
  return parseJsonOrThrow(res)
}

export async function updateEscalationPolicy(
  token: string,
  payload: {
    priority: string
    response_minutes: number
    escalation_minutes: number
    auto_escalate_ge_philips: boolean
  }
): Promise<{ message: string; data: EscalationPolicyRecord }> {
  const res = await fetch(`${BASE_URL}/api/v1/escalations/policies`, {
    method: "PATCH",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function evaluateEscalationTimers(
  token: string
): Promise<{ message: string; data: EvaluateTimersResultRecord }> {
  const res = await fetch(`${BASE_URL}/api/v1/escalations/evaluate`, {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify({}),
  })
  return parseJsonOrThrow(res)
}

export async function fetchEscalations(
  token: string,
  params?: { mine?: boolean; level?: string; status?: string }
): Promise<{ total: number; data: WorkOrderEscalationRecord[] }> {
  const url = new URL(`${BASE_URL}/api/v1/escalations`)
  if (params?.mine) url.searchParams.set("mine", "true")
  if (params?.level) url.searchParams.set("level", params.level)
  if (params?.status) url.searchParams.set("status", params.status)
  const res = await fetch(url.toString(), {
    cache: "no-store",
    headers: authHeaders(token),
  })
  return parseJsonOrThrow(res)
}

// ---------- US-27: Mesa Técnica (Consultas y Opiniones — AC03) ----------

export type OpinionStance = "conforme" | "discrepancia" | "alternativa" | "pendiente"

export interface ConsultationParticipantRecord {
  id: number
  consultation_id: number
  user_id: number
  user_name?: string
  user_role?: string
  notified_at: string
  acknowledged_at?: string | null
  latest_stance: OpinionStance | string
  last_responded_at?: string | null
}

export interface ConsultationOpinionRecord {
  id: number
  consultation_id: number
  author_id: number
  author_name?: string
  author_role?: string
  stance: OpinionStance | string
  rationale?: string
  alternative_proposal?: string
  created_at: string
}

export interface ConsultationSummaryRecord {
  total_participants: number
  acknowledged_count: number
  conforme_count: number
  discrepancia_count: number
  alternativa_count: number
  pending_count: number
  is_expired: boolean
  has_discrepancy: boolean
  all_responded: boolean
  silence_is_not_approval: boolean
  read_is_not_approval: boolean
}

export interface ConsultationRecord {
  id: number
  work_order_id: number
  work_order_code?: string
  work_order_title?: string
  created_by: number
  created_by_name?: string
  created_by_role?: string
  question: string
  proposal?: string
  alternatives?: string[]
  rationale?: string
  risks?: string
  evidence_attachment_ids?: string[]
  due_at?: string | null
  status: "open" | "resolved" | "closed" | string
  resolution_notes?: string
  resolved_by?: number | null
  resolved_by_name?: string
  resolved_at?: string | null
  participants: ConsultationParticipantRecord[]
  opinions: ConsultationOpinionRecord[]
  summary: ConsultationSummaryRecord
  created_at: string
  updated_at: string
}

export async function createConsultation(
  token: string,
  ticketId: number,
  payload: {
    question: string
    proposal?: string
    alternatives?: string[]
    rationale?: string
    risks?: string
    evidence_attachment_ids?: string[]
    participant_user_ids?: number[]
    due_at?: string
  }
): Promise<{
  message: string
  data: ConsultationRecord
  work_order: WorkOrderRecord
}> {
  const res = await fetch(`${BASE_URL}/api/v1/tickets/${ticketId}/consultations`, {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function acknowledgeConsultation(
  token: string,
  consultationId: number
): Promise<{
  message: string
  read_is_not_approval: boolean
  data: ConsultationRecord
}> {
  const res = await fetch(`${BASE_URL}/api/v1/consultations/${consultationId}/acknowledge`, {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify({}),
  })
  return parseJsonOrThrow(res)
}

export async function submitConsultationOpinion(
  token: string,
  consultationId: number,
  payload: {
    stance: OpinionStance
    rationale?: string
    alternative_proposal?: string
  }
): Promise<{
  message: string
  opinion: ConsultationOpinionRecord
  consultation: ConsultationRecord
}> {
  const res = await fetch(`${BASE_URL}/api/v1/consultations/${consultationId}/opinions`, {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function resolveConsultation(
  token: string,
  consultationId: number,
  payload: {
    resolution_notes: string
    move_to_pending_decision?: boolean
  }
): Promise<{
  message: string
  data: ConsultationRecord
  work_order: WorkOrderRecord
}> {
  const res = await fetch(`${BASE_URL}/api/v1/consultations/${consultationId}/resolve`, {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function fetchConsultations(
  token: string,
  params?: { work_order_id?: number; mine?: boolean; status?: string }
): Promise<{ total: number; data: ConsultationRecord[] }> {
  const url = new URL(`${BASE_URL}/api/v1/consultations`)
  if (params?.work_order_id) url.searchParams.set("work_order_id", String(params.work_order_id))
  if (params?.mine) url.searchParams.set("mine", "true")
  if (params?.status) url.searchParams.set("status", params.status)
  const res = await fetch(url.toString(), {
    cache: "no-store",
    headers: authHeaders(token),
  })
  return parseJsonOrThrow(res)
}

// ---------- US-28: Decisiones Versionadas y Autoridad Delegada (AC03) ----------

export type DecisionScope = "tecnica" | "economica" | "excepcion"

export interface DelegationSettingsRecord {
  active: boolean
  activated_by?: number | null
  activated_by_name?: string
  reason?: string
  valid_until?: string | null
  technical_limit_notes?: string
  economic_limit_notes?: string
  updated_at: string
}

export interface DecisionApprovalRecord {
  id: number
  decision_id: number
  decision_version: number
  approver_id: number
  approver_name?: string
  approver_role?: string
  resolution: "approved" | "rejected" | string
  comment?: string
  delegated: boolean
  invalidated: boolean
  invalidated_reason?: string
  created_at: string
}

export interface DecisionSummaryRecord {
  current_version: number
  valid_approval_count: number
  required_approvals: number
  invalidated_count: number
  delegation_active: boolean
  requires_direction_only: boolean
  can_execute: boolean
  escalated_to_direction: boolean
  approved_roles: string[]
}

export interface DecisionRecord {
  id: number
  work_order_id: number
  work_order_code?: string
  work_order_title?: string
  consultation_id?: number | null
  version: number
  proposal: string
  scope: DecisionScope | string
  conditions?: string
  verification_criteria?: string
  executor_user_id?: number | null
  executor_user_name?: string
  execution_due_at?: string | null
  requires_financial_auth: boolean
  delegation_used: boolean
  status: "pending_approval" | "approved" | "rejected" | "escalated_disagreement" | string
  created_by: number
  created_by_name?: string
  resolved_by?: number | null
  resolved_by_name?: string
  resolved_at?: string | null
  approvals: DecisionApprovalRecord[]
  summary: DecisionSummaryRecord
  created_at: string
  updated_at: string
}

export async function createDecision(
  token: string,
  ticketId: number,
  payload: {
    consultation_id?: number
    proposal: string
    scope: DecisionScope
    conditions?: string
    verification_criteria?: string
    executor_user_id?: number | null
    execution_due_at?: string
    requires_financial_auth?: boolean
  }
): Promise<{ message: string; data: DecisionRecord; work_order: WorkOrderRecord }> {
  const res = await fetch(`${BASE_URL}/api/v1/tickets/${ticketId}/decisions`, {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function editDecisionProposal(
  token: string,
  decisionId: number,
  payload: {
    expected_version: number
    proposal: string
    scope?: DecisionScope
    conditions?: string
    verification_criteria?: string
    executor_user_id?: number | null
    execution_due_at?: string
    requires_financial_auth?: boolean
  }
): Promise<{
  message: string
  invalidated_approvals: number
  data: DecisionRecord
}> {
  const res = await fetch(`${BASE_URL}/api/v1/decisions/${decisionId}`, {
    method: "PATCH",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function submitDecisionApproval(
  token: string,
  decisionId: number,
  payload: {
    version: number
    resolution: "approved" | "rejected"
    comment?: string
  }
): Promise<{
  message: string
  dual_consensus_reached?: boolean
  approval: DecisionApprovalRecord
  decision: DecisionRecord
  work_order: WorkOrderRecord
}> {
  const res = await fetch(`${BASE_URL}/api/v1/decisions/${decisionId}/approvals`, {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function fetchDelegationSettings(
  token: string
): Promise<{ data: DelegationSettingsRecord }> {
  const res = await fetch(`${BASE_URL}/api/v1/decisions/delegation`, {
    cache: "no-store",
    headers: authHeaders(token),
  })
  return parseJsonOrThrow(res)
}

export async function updateDelegationSettings(
  token: string,
  payload: {
    active: boolean
    reason?: string
    valid_until?: string
    technical_limit_notes?: string
    economic_limit_notes?: string
  }
): Promise<{ message: string; data: DelegationSettingsRecord }> {
  const res = await fetch(`${BASE_URL}/api/v1/decisions/delegation`, {
    method: "PATCH",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

// ---------- US-29: Notificaciones Internas y Panel Gerencial de Dirección ----------

export interface InternalNotificationRecord {
  id: number
  user_id: number
  category: string
  severity: "info" | "warning" | "critical" | string
  title: string
  message: string
  entity_type?: string
  entity_id?: string
  work_order_id?: number | null
  work_order_code?: string
  link_path?: string
  is_read: boolean
  read_at?: string | null
  created_at: string
}

export interface ManagementKPIsRecord {
  active_tickets: number
  total_tickets: number
  critical_p1_tickets: number
  overdue_tickets: number
  no_followup_tickets: number
  pending_decisions_count: number
  escalated_disagreements: number
  open_escalations_count: number
  open_consultations_count: number
  sla_breached_count: number
  avg_first_response_minutes: number
  avg_resolution_hours: number
}

export interface ManagementAttentionTicketRecord {
  work_order: WorkOrderRecord
  sla_status: TicketSLAStatus
  has_no_followup: boolean
  attention_reasons: string[]
}

export interface ManagementDashboardRecord {
  generated_at: string
  delegation: DelegationSettingsRecord
  kpis: ManagementKPIsRecord
  by_status: Record<string, number>
  by_priority: Record<string, number>
  by_origin: Record<string, number>
  pending_decisions: DecisionRecord[]
  open_escalations: WorkOrderEscalationRecord[]
  attention_tickets: ManagementAttentionTicketRecord[]
}

export async function fetchNotifications(
  token: string,
  params?: { unread_only?: boolean; limit?: number }
): Promise<{ unread_count: number; total: number; data: InternalNotificationRecord[] }> {
  const url = new URL(`${BASE_URL}/api/v1/notifications`)
  if (params?.unread_only) url.searchParams.set("unread_only", "true")
  if (params?.limit) url.searchParams.set("limit", String(params.limit))
  const res = await fetch(url.toString(), {
    cache: "no-store",
    headers: authHeaders(token),
  })
  return parseJsonOrThrow(res)
}

export async function markNotificationRead(
  token: string,
  notificationId: number
): Promise<{ message: string }> {
  const res = await fetch(`${BASE_URL}/api/v1/notifications/${notificationId}/read`, {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify({}),
  })
  return parseJsonOrThrow(res)
}

export async function markAllNotificationsRead(
  token: string
): Promise<{ message: string; marked_count: number }> {
  const res = await fetch(`${BASE_URL}/api/v1/notifications/read-all`, {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify({}),
  })
  return parseJsonOrThrow(res)
}

export async function fetchManagementDashboard(
  token: string
): Promise<{ data: ManagementDashboardRecord }> {
  const res = await fetch(`${BASE_URL}/api/v1/management/dashboard`, {
    cache: "no-store",
    headers: authHeaders(token),
  })
  return parseJsonOrThrow(res)
}

// ---------- US-30: Biblioteca de Procedimientos Versionados y Pasos por OT (AC06) ----------

export type GuideStatus = "borrador" | "en_revision" | "validado" | "archivado"
export type GuideStepOutcome =
  | "pendiente"
  | "confirmado"
  | "no_conforme"
  | "inconcluso"
  | "no_aplicable"

export interface GuideStepDefinitionRecord {
  step_number: number
  title: string
  instruction: string
  expected_result?: string
}

export interface GuideVersionRecord {
  id: number
  guide_id: number
  reference_code?: string
  revision: number
  status: GuideStatus | string
  scope?: string
  safety_prerequisites?: string
  tools_required?: string
  steps: GuideStepDefinitionRecord[]
  manual_reference?: string
  confirmed_solution?: string
  source_work_order_id?: number | null
  author_id: number
  author_name?: string
  reviewer_id?: number | null
  reviewer_name?: string
  review_notes?: string
  reviewed_at?: string | null
  validated_at?: string | null
  archived_at?: string | null
  created_at: string
  updated_at: string
}

export interface TechnicalGuideRecord {
  id: number
  reference_code: string
  manufacturer: string
  model: string
  modality: string
  subsystem: string
  fault_codes: string[]
  symptom: string
  latest_revision: number
  latest_status: GuideStatus | string
  current_version?: GuideVersionRecord | null
  versions?: GuideVersionRecord[]
  created_by: number
  created_by_name?: string
  created_at: string
  updated_at: string
}

export interface TicketGuideStepExecutionRecord {
  id?: number
  work_order_id: number
  guide_version_id: number
  step_number: number
  step_title: string
  step_instruction: string
  expected_result?: string
  outcome: GuideStepOutcome | string
  notes?: string
  evidence_attachment_id?: string
  intervention_id?: number | null
  recorded_by?: number | null
  recorded_by_name?: string
  recorded_at?: string | null
}

export interface TicketGuideLinkRecord {
  id: number
  work_order_id: number
  guide_id: number
  guide_version_id: number
  reference_code: string
  revision: number
  guide_status: GuideStatus | string
  manufacturer: string
  model: string
  subsystem: string
  symptom: string
  manual_reference?: string
  linked_by: number
  linked_by_name?: string
  linked_at: string
  steps: TicketGuideStepExecutionRecord[]
}

export async function fetchGuides(
  token: string,
  params?: {
    q?: string
    manufacturer?: string
    model?: string
    modality?: string
    code?: string
    symptom?: string
    status?: string
    include_archived?: boolean
  }
): Promise<{ total: number; data: TechnicalGuideRecord[] }> {
  const url = new URL(`${BASE_URL}/api/v1/guides`)
  if (params?.q) url.searchParams.set("q", params.q)
  if (params?.manufacturer) url.searchParams.set("manufacturer", params.manufacturer)
  if (params?.model) url.searchParams.set("model", params.model)
  if (params?.modality) url.searchParams.set("modality", params.modality)
  if (params?.code) url.searchParams.set("code", params.code)
  if (params?.symptom) url.searchParams.set("symptom", params.symptom)
  if (params?.status) url.searchParams.set("status", params.status)
  if (params?.include_archived) url.searchParams.set("include_archived", "true")
  const res = await fetch(url.toString(), {
    cache: "no-store",
    headers: authHeaders(token),
  })
  return parseJsonOrThrow(res)
}

export async function createGuide(
  token: string,
  payload: {
    reference_code?: string
    manufacturer: string
    model: string
    modality?: string
    subsystem: string
    fault_codes?: string[]
    symptom: string
    scope?: string
    safety_prerequisites?: string
    tools_required?: string
    steps: { title: string; instruction: string; expected_result?: string }[]
    manual_reference?: string
    confirmed_solution?: string
    source_work_order_id?: number
  }
): Promise<{ message: string; data: TechnicalGuideRecord }> {
  const res = await fetch(`${BASE_URL}/api/v1/guides`, {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function createGuideRevision(
  token: string,
  guideId: number,
  payload: {
    scope?: string
    safety_prerequisites?: string
    tools_required?: string
    steps?: { title: string; instruction: string; expected_result?: string }[]
    manual_reference?: string
    confirmed_solution?: string
  }
): Promise<{ message: string; version: GuideVersionRecord; guide: TechnicalGuideRecord }> {
  const res = await fetch(`${BASE_URL}/api/v1/guides/${guideId}/versions`, {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function updateDraftGuideVersion(
  token: string,
  guideId: number,
  versionId: number,
  payload: {
    scope?: string
    safety_prerequisites?: string
    tools_required?: string
    steps?: { title: string; instruction: string; expected_result?: string }[]
    manual_reference?: string
    confirmed_solution?: string
  }
): Promise<{ message: string; data: GuideVersionRecord }> {
  const res = await fetch(`${BASE_URL}/api/v1/guides/${guideId}/versions/${versionId}`, {
    method: "PATCH",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function transitionGuideVersion(
  token: string,
  guideId: number,
  versionId: number,
  payload: { to_status: GuideStatus; review_notes?: string }
): Promise<{ message: string; data: GuideVersionRecord }> {
  const res = await fetch(`${BASE_URL}/api/v1/guides/${guideId}/versions/${versionId}/transition`, {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  })
  return parseJsonOrThrow(res)
}

export async function linkGuideToTicket(
  token: string,
  ticketId: number,
  guideVersionId: number
): Promise<{ message: string; data: TicketGuideLinkRecord }> {
  const res = await fetch(`${BASE_URL}/api/v1/tickets/${ticketId}/guides`, {
    method: "POST",
    headers: { ...authHeaders(token), "Content-Type": "application/json" },
    body: JSON.stringify({ guide_version_id: guideVersionId }),
  })
  return parseJsonOrThrow(res)
}

export async function recordTicketGuideStep(
  token: string,
  ticketId: number,
  guideVersionId: number,
  stepNumber: number,
  payload: {
    outcome: Exclude<GuideStepOutcome, "pendiente">
    notes?: string
    evidence_attachment_id?: string
    intervention_id?: number
  }
): Promise<{ message: string; data: TicketGuideStepExecutionRecord }> {
  const res = await fetch(
    `${BASE_URL}/api/v1/tickets/${ticketId}/guides/${guideVersionId}/steps/${stepNumber}`,
    {
      method: "POST",
      headers: { ...authHeaders(token), "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    }
  )
  return parseJsonOrThrow(res)
}

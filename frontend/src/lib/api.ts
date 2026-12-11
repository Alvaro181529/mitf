import {
  HardwareSummaryData,
  InteractiveMapResponse,
  PaginatedLogsResponse,
  TicketATREC,
  ServerConfig,
  SSHTestResponse,
  TubeWarmupResponse,
  JediCanLogsResponse,
  LogFileSyncStatus,
  HardwareTelemetrySnapshot,
  MRISummaryResponse,
  PCFTSummary,
  PCFTRecord,
  MRIPrescanValues,
  MRIScanEvent,
  MRISessionSummary,
  MRICoilsSummary,
  MRICoilEvent,
  PSDSyserrSummary,
  PSDSyserrRecord,
  MRINoiseSummary,
  MRINoiseRecord,
  MRIRemoteAccessRecord,
  MRIImageSeriesRecord,
  AutoTableSummary,
  AutoTableRecord,
  LogFileInfo,
  MRIHardwareMagnetSummary,
  MRIPrescanTelemetryResponse,
  MRICrashSummaryResponse,
  MRICrashFileInspection,
  CTDiagnosticReport,
  CTManualReferencesResponse,
} from "@/types"

const BASE_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080"

function buildUrl(path: string, params?: Record<string, string | number | boolean | undefined>): string {
  const url = new URL(`${BASE_URL}${path}`)
  if (params) {
    Object.entries(params).forEach(([key, val]) => {
      if (val !== undefined && val !== null && val !== "") {
        url.searchParams.append(key, String(val))
      }
    })
  }
  return url.toString()
}

// 1. Hardware & Métricas
export async function fetchHardwareSummary(serverId?: number): Promise<{ data: HardwareSummaryData }> {
  const res = await fetch(buildUrl("/api/v1/hardware/summary", { server_id: serverId }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando hardware summary`)
  return res.json()
}

export async function fetchInteractiveMap(serverId?: number): Promise<InteractiveMapResponse> {
  const res = await fetch(buildUrl("/api/v1/hardware/interactive-map", { server_id: serverId }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando esquema interactivo`)
  return res.json()
}

// 1.1 Rutinas de Calentamiento de Tubo RX (Warm-up Routines)
export async function fetchTubeWarmup(
  serverId?: number,
  limit: number = 50
): Promise<TubeWarmupResponse> {
  const res = await fetch(buildUrl("/api/v1/hardware/tube-warmup", { server_id: serverId, limit }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando rutinas de calentamiento de tubo`)
  return res.json()
}

// 2. Telemetría Buses & Detectores
export async function fetchJediCanLogs(
  serverId?: number,
  lines: number = 100
): Promise<JediCanLogsResponse> {
  const res = await fetch(buildUrl("/api/v1/logs/jedi-can", { server_id: serverId, lines }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando jedi_can.log`)
  return res.json()
}

export async function fetchDasErrorsLogs(
  serverId?: number,
  lines: number = 100
): Promise<{ content: string }> {
  const res = await fetch(buildUrl("/api/v1/logs/das-errors", { server_id: serverId, lines }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando das_errors.log`)
  return res.json()
}

// 3. Bitácora ATREC
export async function fetchATRECTickets(status?: string): Promise<{ data: TicketATREC[] }> {
  const res = await fetch(buildUrl("/api/v1/atrec/tickets", { status }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando bitácora ATREC`)
  return res.json()
}

export async function createATRECTicket(data: {
  tsm_subsystem_id: number
  severity?: string
  source_error_code?: string
  description: string
  assigned_technician: string
}): Promise<{ data: TicketATREC }> {
  const res = await fetch(buildUrl("/api/v1/atrec/tickets"), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    throw new Error(err.message || `HTTP ${res.status}: Error creando ticket ATREC`)
  }
  return res.json()
}

export async function updateATRECCalibration(
  ticketId: string,
  qaData: {
    z_alignment_passed: boolean
    phantom_iq_passed: boolean
    detector_flatfield_calibrated: boolean
    qa_sign_off_by: string
    resolution_type?: string
  }
): Promise<{ data: TicketATREC; calibration_fully_passed: boolean }> {
  const res = await fetch(buildUrl(`/api/v1/atrec/tickets/${ticketId}/calibration`), {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(qaData),
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    throw new Error(err.message || `HTTP ${res.status}: Error actualizando calibración`)
  }
  return res.json()
}

export async function closeATRECTicket(ticketId: string): Promise<{ data: TicketATREC }> {
  const res = await fetch(buildUrl(`/api/v1/atrec/tickets/${ticketId}/close`), {
    method: "PATCH",
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    const errorObj = new Error(err.message || `HTTP ${res.status}: Error al cerrar ticket`)
    // @ts-expect-error adding custom properties
    errorObj.status = res.status
    // @ts-expect-error custom property
    errorObj.missing_checks = err.missing_checks
    throw errorObj
  }
  return res.json()
}

// 4. Logs Viewer
export async function fetchLogs(
  params: {
    server_id?: number
    file?: string
    category?: string
    alarm_category?: string
    exam?: string
    ermes_code?: string
    severity?: string
    host?: string
    search?: string
    device?: string
    page?: number
    limit?: number
    refresh?: boolean
  },
  options?: { signal?: AbortSignal }
): Promise<PaginatedLogsResponse> {
  const res = await fetch(buildUrl("/api/logs", params), {
    cache: "no-store",
    signal: options?.signal,
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando logs`)
  return res.json()
}

export async function fetchLogFiles(serverId?: number): Promise<{
  files: LogFileInfo[]
  remote_path?: string
  total?: number
}> {
  const res = await fetch(buildUrl("/api/logs/files", { server_id: serverId }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error listando archivos de log`)
  return res.json()
}

// 5. Configuración de Servidores & SSH
export async function fetchServerConfigs(): Promise<{ data: ServerConfig[] }> {
  const res = await fetch(buildUrl("/api/v1/configs"), { cache: "no-store" })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando servidores`)
  return res.json()
}

export async function fetchActiveServerConfig(): Promise<{ data: ServerConfig }> {
  const res = await fetch(buildUrl("/api/v1/configs/active"), { cache: "no-store" })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando servidor activo`)
  return res.json()
}

export async function createServerConfig(data: Partial<ServerConfig>): Promise<{ data: ServerConfig }> {
  const res = await fetch(buildUrl("/api/v1/configs"), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    throw new Error(err.message || `HTTP ${res.status}: Error registrando servidor`)
  }
  return res.json()
}

export async function activateServerConfig(id: number): Promise<{ message: string }> {
  const res = await fetch(buildUrl(`/api/v1/configs/${id}/activate`), {
    method: "POST",
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    throw new Error(err.message || `HTTP ${res.status}: Error activando servidor`)
  }
  return res.json()
}

export async function testSSH(serverId?: number, mode?: string): Promise<SSHTestResponse> {
  const res = await fetch(buildUrl("/api/ssh/test", { server_id: serverId, mode }), {
    cache: "no-store",
  })
  return res.json()
}

// 7. Snapshots & Sincronización en Base de Datos
export async function fetchLogSyncStatus(serverId?: number): Promise<{
  status: string
  total: number
  server_id: number
  data: LogFileSyncStatus[]
  message?: string
}> {
  const res = await fetch(buildUrl("/api/v1/logs/sync-status", { server_id: serverId }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando estado de sincronización`)
  return res.json()
}

export async function fetchHardwareSnapshots(serverId?: number, limit = 100): Promise<{
  status: string
  total: number
  server_id: number
  data: HardwareTelemetrySnapshot[]
  message?: string
}> {
  const res = await fetch(buildUrl("/api/v1/hardware/snapshots", { server_id: serverId, limit }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando snapshots de hardware`)
  return res.json()
}


// 8. Resonador Magnético (MRI) GE LX/Mx 1.5T
export async function fetchMRISummary(serverId?: number): Promise<{ success: boolean; data: MRISummaryResponse }> {
  const res = await fetch(buildUrl("/api/v1/mri/summary", { server_id: serverId }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando resumen del Resonador`)
  return res.json()
}

export async function fetchMRIThermal(serverId?: number, lines = 100): Promise<{
  success: boolean
  data: { summary: PCFTSummary; records: PCFTRecord[] }
}> {
  const res = await fetch(buildUrl("/api/v1/mri/thermal", { server_id: serverId, lines }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando telemetría térmica`)
  return res.json()
}

export async function fetchMRIPrescan(serverId?: number): Promise<{
  success: boolean
  data: MRIPrescanTelemetryResponse
}> {
  const res = await fetch(buildUrl("/api/v1/mri/prescan", { server_id: serverId }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando prescans de resonador`)
  return res.json()
}

export async function fetchMRISessions(serverId?: number, lines = 2000): Promise<{
  success: boolean
  data: { summary: MRISessionSummary; events: MRIScanEvent[] }
}> {
  const res = await fetch(buildUrl("/api/v1/mri/sessions", { server_id: serverId, lines }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando sesiones de consola`)
  return res.json()
}

export async function fetchMRICoils(serverId?: number): Promise<{
  success: boolean
  data: { summary: MRICoilsSummary; events: MRICoilEvent[] }
}> {
  const res = await fetch(buildUrl("/api/v1/mri/coils", { server_id: serverId }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando bobinas de resonador`)
  return res.json()
}

export async function fetchMRIEPICErrors(serverId?: number): Promise<{
  success: boolean
  data: { summary: PSDSyserrSummary; records: PSDSyserrRecord[] }
}> {
  const res = await fetch(buildUrl("/api/v1/mri/epic-errors", { server_id: serverId }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando errores EPIC`)
  return res.json()
}

export async function fetchMRINoiseMonitor(serverId?: number): Promise<{
  success: boolean
  data: { summary: MRINoiseSummary; records: MRINoiseRecord[] }
}> {
  const res = await fetch(buildUrl("/api/v1/mri/noise-monitor", { server_id: serverId }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando monitor de ruido RF`)
  return res.json()
}

export async function fetchMRIRemoteService(serverId?: number): Promise<{
  success: boolean
  data: MRIRemoteAccessRecord[]
}> {
  const res = await fetch(buildUrl("/api/v1/mri/remote-service", { server_id: serverId }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando auditoría remota`)
  return res.json()
}

export async function fetchMRIStorageIMS(serverId?: number): Promise<{
  success: boolean
  data: MRIImageSeriesRecord[]
}> {
  const res = await fetch(buildUrl("/api/v1/mri/storage-ims", { server_id: serverId }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando almacenamiento IMS`)
  return res.json()
}

export async function fetchMRIVxWorksCrashes(serverId?: number): Promise<{
  success: boolean
  data: { total_dumps: number; files: string[] }
}> {
  const res = await fetch(buildUrl("/api/v1/mri/vxworks-crashes", { server_id: serverId }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error listando excepciones VxWorks`)
  return res.json()
}


export async function fetchMRIAutoTable(serverId?: number, lines = 200): Promise<{
  success: boolean
  data: { summary: AutoTableSummary; records: AutoTableRecord[] }
}> {
  const res = await fetch(buildUrl("/api/v1/mri/autotable", { server_id: serverId, lines }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando telemetría de mesa AutoTable`)
  return res.json()
}

export async function fetchMRIHardwareMagnet(serverId?: number): Promise<{
  success: boolean
  data: MRIHardwareMagnetSummary
}> {
  const res = await fetch(buildUrl("/api/v1/mri/hardware-magnet", { server_id: serverId }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando hardware, imán y criogenia MRI`)
  return res.json()
}

export async function fetchMRICrashes(serverId?: number): Promise<{
  success: boolean
  data: MRICrashSummaryResponse
}> {
  const res = await fetch(buildUrl("/api/v1/mri/crashes", { server_id: serverId }), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando excepciones y crashes MRI`)
  return res.json()
}

export async function inspectMRICrashFile(
  file: string,
  options?: { q?: string; section?: string; serverId?: number }
): Promise<{
  success: boolean
  data: MRICrashFileInspection
}> {
  const res = await fetch(
    buildUrl("/api/v1/mri/crashes/inspect", {
      file,
      q: options?.q,
      section: options?.section,
      server_id: options?.serverId,
    }),
    { cache: "no-store" }
  )
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error inspeccionando archivo de crash ${file}`)
  return res.json()
}

// 1.2 Diagnóstico Forense y Correlación de Incidentes CT99 (US-04 .. US-10)
export async function fetchCTDiagnosticsSummary(params?: {
  server_id?: number
  file?: string
  top_codes?: number
  pdu_window?: number
  collimator_window?: number
  alloc_window?: number
  stop_window?: number
  clutch_study_window?: number
}): Promise<CTDiagnosticReport> {
  const res = await fetch(buildUrl("/api/v1/ct/diagnostics/summary", params), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando diagnóstico correlacionado CT99`)
  return res.json()
}

export async function fetchCTManualReferences(): Promise<CTManualReferencesResponse> {
  const res = await fetch(buildUrl("/api/v1/ct/diagnostics/references"), {
    cache: "no-store",
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}: Error consultando referencias técnicas GE (US-10)`)
  return res.json()
}

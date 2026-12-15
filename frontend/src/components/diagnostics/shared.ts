import { ATRECInitialData, FileTraceMeta } from "@/types"
import { TraceableEvent } from "@/components/TraceabilityExplorerModal"
import { HOST_FRIENDLY_NAMES } from "@/components/LogsViewer"

export const CONFIRMATION_LABELS: Record<string, string> = {
  pending_field_measurement: "Pendiente de medición en campo",
  pending_technical_confirmation: "Pendiente de confirmación técnica en el equipo",
  pending_capacity_or_dms_check: "Capacidad de almacenamiento o DMS pendiente de verificación",
  pending_kss_origin_check: "Origen de apertura del contactor KSS pendiente de verificación",
}

export const CASE_DISPLAY_LABELS: Record<string, string> = {
  MESA_EMBRAGUE: "Caso 1 · Mesa / Embrague",
  FILTRO_B_ABORTO: "Caso 2 · Filtro B / Colimador",
  RESERVA_IMAGENES: "Caso 3 · Reserva de Imágenes",
  PDU_JEDI: "Caso 4 · Cascada PDU / JEDI",
}

export function formatBytes(bytes?: number): string {
  if (bytes === undefined || bytes === null) return "N/D"
  const mb = bytes / (1024 * 1024)
  return `${bytes.toLocaleString()} B (${mb.toFixed(1)} MB)`
}

function inferSubsystemId(host: string, process?: string): number {
  const key = host === "lx-mr" && process ? process : host
  if (!key) return 1
  const match = HOST_FRIENDLY_NAMES[key]
  if (match) return match.subsystemId
  const lower = key.toLowerCase()
  if (lower.includes("tube") || lower.includes("hvg") || lower.includes("jedi")) return 1
  if (lower.includes("rot") || lower.includes("gantry")) return 2
  if (lower.includes("table") || lower.includes("couch") || lower.includes("tgp")) return 3
  if (lower.includes("das") || lower.includes("det") || lower.includes("dms") || lower.includes("cdb")) return 4
  if (lower.includes("gscb") || lower.includes("scanmgr") || lower.includes("stop")) return 5
  return 1
}

export function buildATRECFromTraceableEvent(
  ev: TraceableEvent,
  fileMeta: FileTraceMeta | null,
  fallbackFile: string
): ATRECInitialData {
  const cat = (ev.alarm_category || "").toUpperCase()
  const sevCode = ev.severity_code ?? 0

  let severity: "WARNING" | "MAJOR" | "CRITICAL" = "WARNING"
  if (cat === "CRITICAL" || sevCode >= 3 || ev.severity?.includes("Fatal") || ev.severity?.includes("Hard")) {
    severity = "CRITICAL"
  } else if (cat === "MAJOR" || cat === "MINOR" || sevCode === 2 || ev.severity?.includes("Soft")) {
    severity = "MAJOR"
  }

  const filename = ev.source_filename || fileMeta?.filename || fallbackFile
  const sha = (ev.file_sha256 || fileMeta?.file_sha256 || "").slice(0, 12)
  const lines = [
    `[Diagnóstico CT99 · ${ev.sr_id || "Evento"} · ${filename}]`,
    `Subsistema/Proceso: ${ev.host || "N/D"}${ev.process ? ` / ${ev.process}` : ""}`,
    `Categoría MITF: ${ev.alarm_category_label || ev.alarm_category || "N/D"} | GE Original: ${
      [ev.exception_class, ev.original_severity || ev.severity].filter(Boolean).join(" / ") || "N/D"
    }`,
    ev.exam_series_scan ? `Estudio: ${ev.exam_series_scan}` : "",
    ev.line_start ? `Trazabilidad: L${ev.line_start}-${ev.line_end ?? ev.line_start}${sha ? ` (SHA-256: ${sha})` : ""}` : "",
    `Mensaje: ${ev.message || "Sin descripción adicional"}`,
  ]
    .filter(Boolean)
    .join("\n")

  return {
    subsystem_id: inferSubsystemId(ev.host, ev.process),
    severity,
    error_code: ev.ermes_code || "",
    description: lines,
    source_log_id: ev.sr_id || undefined,
  }
}

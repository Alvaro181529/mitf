// Utilidades de fechas UTC -> Hora Local del navegador (US-19)

export function formatLocalDateTime(utcIso?: string | null): string {
  if (!utcIso) return "—"
  const d = new Date(utcIso)
  if (Number.isNaN(d.getTime())) return utcIso
  return new Intl.DateTimeFormat("es-BO", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    hour12: false,
  }).format(d)
}

export function formatUTCReference(utcIso?: string | null): string {
  if (!utcIso) return ""
  const d = new Date(utcIso)
  if (Number.isNaN(d.getTime())) return utcIso
  return `UTC: ${d.toISOString()}`
}

export function formatFileSize(bytes?: number): string {
  if (bytes === undefined || bytes === null) return "0 B"
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
}

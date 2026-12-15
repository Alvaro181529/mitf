import { CTDiagnosticReport, LogFileInfo } from "@/types"

interface CacheEntry<T> {
  data: T
  expiresAt: number
}

const REPORT_TTL_MS = 45_000
const FILES_TTL_MS = 60_000

const reportCache = new Map<string, CacheEntry<CTDiagnosticReport>>()
const filesCache = new Map<string, CacheEntry<LogFileInfo[]>>()
const lastSelectedFileMap = new Map<string, string>()

export function getDiagnosticsCacheKey(serverId: number | undefined, file: string): string {
  return `${serverId ?? "default"}:${file || "gesys_ct99.log"}`
}

export function getLastSelectedCTFile(serverId: number | undefined): string | null {
  return lastSelectedFileMap.get(String(serverId ?? "default")) || null
}

export function setLastSelectedCTFile(serverId: number | undefined, file: string): void {
  if (!file) return
  lastSelectedFileMap.set(String(serverId ?? "default"), file)
}

export function getCachedDiagnosticsReport(
  serverId: number | undefined,
  file: string
): CTDiagnosticReport | null {
  const key = getDiagnosticsCacheKey(serverId, file)
  const hit = reportCache.get(key)
  if (!hit) return null
  if (Date.now() > hit.expiresAt) {
    reportCache.delete(key)
    return null
  }
  return hit.data
}

export function setCachedDiagnosticsReport(
  serverId: number | undefined,
  file: string,
  report: CTDiagnosticReport
): void {
  const key = getDiagnosticsCacheKey(serverId, file)
  reportCache.set(key, {
    data: report,
    expiresAt: Date.now() + REPORT_TTL_MS,
  })
}

export function invalidateDiagnosticsReport(serverId: number | undefined, file: string): void {
  reportCache.delete(getDiagnosticsCacheKey(serverId, file))
}

export function getCachedCTFiles(serverId: number | undefined): LogFileInfo[] | null {
  const key = String(serverId ?? "default")
  const hit = filesCache.get(key)
  if (!hit) return null
  if (Date.now() > hit.expiresAt) {
    filesCache.delete(key)
    return null
  }
  return hit.data
}

export function setCachedCTFiles(serverId: number | undefined, files: LogFileInfo[]): void {
  const key = String(serverId ?? "default")
  filesCache.set(key, {
    data: files,
    expiresAt: Date.now() + FILES_TTL_MS,
  })
}

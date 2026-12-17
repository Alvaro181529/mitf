"use client"

import React, { useState, useEffect, useCallback, useMemo } from "react"
import Link from "next/link"
import { useRouter, useSearchParams } from "next/navigation"
import { CTDiagnosticReport, IncidentEventRef, LogFileInfo } from "@/types"
import { fetchCTDiagnosticsSummary, fetchLogFiles } from "@/lib/api"
import { buildOpenTicketHref, WorkOrderPriority } from "@/lib/fieldServiceApi"
import {
  getCachedDiagnosticsReport,
  setCachedDiagnosticsReport,
  invalidateDiagnosticsReport,
  getCachedCTFiles,
  setCachedCTFiles,
  getLastSelectedCTFile,
  setLastSelectedCTFile,
} from "@/lib/diagnosticsCache"
import { useApp } from "@/context/AppContext"
import { Card } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { AlarmCategoryBadge } from "@/components/ui/AlarmCategoryBadge"
import { PaginationBar } from "@/components/ui/PaginationBar"
import {
  TraceabilityExplorerModal,
  TraceableEvent,
} from "@/components/TraceabilityExplorerModal"
import {
  AlarmCategoryKPIPanel,
  AlarmCategoryFilterValue,
} from "@/components/AlarmCategoryKPIPanel"
import { CasesView } from "@/components/diagnostics/CasesView"
import { FalsePositivesView } from "@/components/diagnostics/FalsePositivesView"
import { RawCountsView } from "@/components/diagnostics/RawCountsView"
import { ReferencesView } from "@/components/diagnostics/ReferencesView"
import {
  CONFIRMATION_LABELS,
  CASE_DISPLAY_LABELS,
  formatBytes,
  buildATRECFromTraceableEvent,
} from "@/components/diagnostics/shared"
import {
  Stethoscope,
  RefreshCw,
  Fingerprint,
  Clock,
  Copy,
  Check,
  Database,
  Search,
  Eye,
  BookOpen,
  ShieldCheck,
  SlidersHorizontal,
  FolderOpen,
  ExternalLink,
  ClipboardCheck,
  Filter,
  LayoutDashboard,
  Layers,
  Table2,
  ArrowRight,
  X,
  PlusCircle,
} from "lucide-react"

function mapAlarmToPriority(cat: string): WorkOrderPriority {
  switch (cat) {
    case "critical":
      return "P1"
    case "major":
      return "P2"
    case "minor":
      return "P3"
    default:
      return "P4"
  }
}

export type CTDiagnosticsView =
  | "overview"
  | "cases"
  | "false-positives"
  | "raw-counts"
  | "references"

interface CTDiagnosticsSummaryProps {
  serverId?: number
  view?: CTDiagnosticsView
}

const VIEW_METADATA: Record<
  CTDiagnosticsView,
  {
    badge: string
    title: string
    subtitle: string
    icon: React.ComponentType<{ className?: string }>
  }
> = {
  overview: {
    badge: "HOJA DE RESUMEN EJECUTIVO",
    title: "Resumen Ejecutivo y Diagnóstico Forense GE CT99",
    subtitle:
      "Auditoría íntegra del archivo de registros con integridad SHA-256, clasificación en cuatro categorías de alarma e incidentes técnicos correlacionados.",
    icon: Stethoscope,
  },
  cases: {
    badge: "ANÁLISIS DE CASOS CORRELACIONADOS",
    title: "Casos Clínicos y Técnicos de Referencia (1–4)",
    subtitle:
      "Evaluación estructurada de cascada eléctrica PDU/JEDI, recurrencia de mesa/embrague, colimador Filtro B y reserva de imágenes con trazabilidad original.",
    icon: Layers,
  },
  "false-positives": {
    badge: "CONTROL DE FALSOS POSITIVOS · CASO 5",
    title: "Control de Falsos Positivos y Continuidad Clínica",
    subtitle:
      "Distinción entre detenciones manuales ejecutadas por el operador y fallos reales del equipo, conservando el registro de estudios finalizados con éxito.",
    icon: ShieldCheck,
  },
  "raw-counts": {
    badge: "CONTEO BRUTO EXACTO",
    title: "Distribución Completa por Código Ermes",
    subtitle:
      "Inventario total de eventos sin deduplicación para auditoría estadística, búsqueda rápida y salto directo al visor de registros.",
    icon: Table2,
  },
  references: {
    badge: "BASE DE CONOCIMIENTO GE",
    title: "Referencias Técnicas GE y Parámetros de Análisis",
    subtitle:
      "Catálogo oficial del manual de servicio GE 5866660-8EN Rev. 30, ventanas temporales activas de correlación y reglas metodológicas.",
    icon: BookOpen,
  },
}

export function CTDiagnosticsSummary({
  serverId,
  view = "overview",
}: CTDiagnosticsSummaryProps) {
  const router = useRouter()
  const searchParams = useSearchParams()
  const { selectedServerId, autoFillAndNavigateToATREC } = useApp()
  const effectiveServerId = serverId ?? selectedServerId ?? undefined

  const initialFile =
    searchParams.get("file") ||
    getLastSelectedCTFile(effectiveServerId) ||
    "gesys_ct99.log"

  const [selectedFile, setSelectedFile] = useState<string>(initialFile)

  const initialCachedReport = useMemo(
    () => getCachedDiagnosticsReport(effectiveServerId, initialFile),
    // Lectura única de caché en el montaje inicial para evitar parpadeo entre sub-vistas
    // eslint-disable-next-line react-hooks/exhaustive-deps
    []
  )

  const [report, setReport] = useState<CTDiagnosticReport | null>(initialCachedReport)
  const [loadedKey, setLoadedKey] = useState<string>(
    initialCachedReport ? `${effectiveServerId ?? "default"}:${initialFile}:0` : ""
  )
  const [recalcNonce, setRecalcNonce] = useState(0)
  const [error, setError] = useState<string | null>(null)
  const [copiedHash, setCopiedHash] = useState(false)
  const [showFullHash, setShowFullHash] = useState(false)
  const [availableFiles, setAvailableFiles] = useState<LogFileInfo[]>(
    () => getCachedCTFiles(effectiveServerId) || []
  )

  // Filtros de la vista Resumen Ejecutivo
  const [activeCategoryFilter, setActiveCategoryFilter] = useState<AlarmCategoryFilterValue>("")
  const [incidentSearch, setIncidentSearch] = useState("")
  const [incidentPage, setIncidentPage] = useState(1)
  const [incidentPageSize, setIncidentPageSize] = useState(10)

  // Explorador de Trazabilidad Forense (modal compartido con integración ATREC)
  const [inspectTitle, setInspectTitle] = useState<string>("")
  const [inspectEvents, setInspectEvents] = useState<IncidentEventRef[] | null>(null)

  const targetKey = `${effectiveServerId ?? "default"}:${selectedFile || "gesys_ct99.log"}:${recalcNonce}`
  const isFetching = loadedKey !== targetKey
  const loading = !report && isFetching
  const isRefreshing = Boolean(report) && isFetching

  useEffect(() => {
    setLastSelectedCTFile(effectiveServerId, selectedFile)
  }, [effectiveServerId, selectedFile])

  useEffect(() => {
    let active = true
    const cachedFiles = getCachedCTFiles(effectiveServerId)
    if (cachedFiles && cachedFiles.length > 0) {
      return
    }
    fetchLogFiles(effectiveServerId)
      .then((res) => {
        if (!active || !res?.files) return
        const ctFiles = res.files.filter(
          (f) => f.name.startsWith("gesys_ct") || f.name.endsWith(".clg") || f.name.includes("ct99")
        )
        ctFiles.sort((a, b) => {
          if (a.name === "gesys_ct99.log") return -1
          if (b.name === "gesys_ct99.log") return 1
          return b.mod_time.localeCompare(a.mod_time)
        })
        setCachedCTFiles(effectiveServerId, ctFiles)
        setAvailableFiles(ctFiles)
      })
      .catch(() => {})
    return () => {
      active = false
    }
  }, [effectiveServerId])

  useEffect(() => {
    let active = true
    const fileToLoad = selectedFile || "gesys_ct99.log"
    const run = async () => {
      try {
        if (recalcNonce === 0) {
          const cached = getCachedDiagnosticsReport(effectiveServerId, fileToLoad)
          if (cached) {
            if (!active) return
            setReport(cached)
            setError(null)
            setLoadedKey(targetKey)
            return
          }
        }
        const data = await fetchCTDiagnosticsSummary({
          server_id: effectiveServerId,
          file: fileToLoad,
          top_codes: 0,
        })
        if (!active) return
        setCachedDiagnosticsReport(effectiveServerId, fileToLoad, data)
        setError(null)
        setReport(data)
        setLoadedKey(targetKey)
      } catch (err: unknown) {
        if (!active) return
        setError(err instanceof Error ? err.message : "Error cargando el diagnóstico CT99")
        setLoadedKey(targetKey)
      }
    }
    void run()
    return () => {
      active = false
    }
  }, [effectiveServerId, selectedFile, recalcNonce, targetKey])

  const handleRecalculate = () => {
    invalidateDiagnosticsReport(effectiveServerId, selectedFile || "gesys_ct99.log")
    setRecalcNonce((n) => n + 1)
  }

  const buildSubRouteHref = useCallback(
    (path: string) => {
      if (selectedFile && selectedFile !== "gesys_ct99.log") {
        return `${path}?file=${encodeURIComponent(selectedFile)}`
      }
      return path
    },
    [selectedFile]
  )

  const openLogsWithParams = (opts: {
    alarm_category?: string
    ermes_code?: string
    search?: string
    exam?: string
  }) => {
    const sp = new URLSearchParams()
    if (selectedFile) sp.set("file", selectedFile)
    if (opts.alarm_category) sp.set("alarm_category", opts.alarm_category)
    if (opts.ermes_code) sp.set("ermes_code", opts.ermes_code)
    if (opts.search) sp.set("search", opts.search)
    if (opts.exam) sp.set("exam", opts.exam)
    const qs = sp.toString()
    router.push(qs ? `/logs?${qs}` : "/logs")
  }

  const handleCopyHash = () => {
    if (!report?.file_meta?.file_sha256) return
    navigator.clipboard.writeText(report.file_meta.file_sha256)
    setCopiedHash(true)
    setTimeout(() => setCopiedHash(false), 2000)
  }

  const openInspector = (title: string, events: IncidentEventRef[]) => {
    setInspectTitle(title)
    setInspectEvents(events)
  }

  const handleAutoFillATREC = (ev: TraceableEvent) => {
    const payload = buildATRECFromTraceableEvent(
      ev,
      report?.file_meta || null,
      selectedFile || "gesys_ct99.log"
    )
    setInspectEvents(null)
    autoFillAndNavigateToATREC(payload)
  }

  const matchesCategoryFilter = useCallback(
    (cat: string) => {
      if (!activeCategoryFilter) return true
      const norm = (cat || "").toUpperCase()
      if (activeCategoryFilter === "ALARMS") {
        return norm === "CRITICAL" || norm === "MAJOR" || norm === "MINOR" || norm === "WARNING"
      }
      return norm === activeCategoryFilter
    },
    [activeCategoryFilter]
  )

  const filteredGroupedIncidents = useMemo(() => {
    const list = report?.grouped_incidents || []
    const q = incidentSearch.trim().toLowerCase()
    return list.filter((inc) => {
      if (!matchesCategoryFilter(inc.alarm_category)) return false
      if (!q) return true
      return (
        inc.title.toLowerCase().includes(q) ||
        inc.id.toLowerCase().includes(q) ||
        inc.case_code.toLowerCase().includes(q) ||
        inc.impact.toLowerCase().includes(q) ||
        (inc.exam_series_scan || "").toLowerCase().includes(q) ||
        (inc.manual_ref_id || "").toLowerCase().includes(q)
      )
    })
  }, [report, matchesCategoryFilter, incidentSearch])

  const pagedGroupedIncidents = useMemo(() => {
    const totalPages = Math.max(1, Math.ceil(filteredGroupedIncidents.length / incidentPageSize))
    const safePage = Math.min(incidentPage, totalPages)
    const start = (safePage - 1) * incidentPageSize
    return filteredGroupedIncidents.slice(start, start + incidentPageSize)
  }, [filteredGroupedIncidents, incidentPage, incidentPageSize])

  if (loading) {
    return (
      <div className="flex flex-col items-center justify-center p-16 text-slate-400 gap-3">
        <RefreshCw className="h-7 w-7 animate-spin text-cyan-400" />
        <p className="text-sm font-mono text-center max-w-md">
          Procesando registros del tomógrafo GE CT99, correlacionando episodios clínicos y preparando el reporte de auditoría...
        </p>
      </div>
    )
  }

  if (error || !report) {
    return (
      <Card className="border-rose-900 bg-rose-950/20 p-6 space-y-3 text-center">
        <p className="text-rose-300 text-sm">
          {error || "No se pudo generar el reporte de diagnóstico del tomógrafo."}
        </p>
        <Button variant="outline" size="sm" onClick={handleRecalculate} className="gap-1.5">
          <RefreshCw className="w-4 h-4" /> Reintentar análisis
        </Button>
      </Card>
    )
  }

  const { file_meta, alarm_summary, raw_counts_summary, cases, thresholds, knowledge_base } = report
  const detectedCoreCasesCount = [
    cases.pdu_jedi.detected,
    cases.mesa_embrague.detected,
    cases.filtro_b_aborto.detected,
    cases.reserva_imagenes.detected,
  ].filter(Boolean).length

  const viewMeta = VIEW_METADATA[view]
  const ViewIcon = viewMeta.icon

  const moduleTabs: Array<{
    id: CTDiagnosticsView
    href: string
    label: string
    icon: React.ComponentType<{ className?: string }>
    badge?: string
  }> = [
    {
      id: "overview",
      href: buildSubRouteHref("/diagnostics"),
      label: "Resumen Ejecutivo",
      icon: LayoutDashboard,
      badge: `${report.grouped_incidents.length} inc.`,
    },
    {
      id: "cases",
      href: buildSubRouteHref("/diagnostics/cases"),
      label: "Casos Clínicos (1–4)",
      icon: Layers,
      badge: `${detectedCoreCasesCount}/4`,
    },
    {
      id: "false-positives",
      href: buildSubRouteHref("/diagnostics/false-positives"),
      label: "Falsos Positivos",
      icon: ShieldCheck,
      badge: cases.control_falsos_positivos
        ? `${cases.control_falsos_positivos.operator_stop_episodes_count} paros`
        : undefined,
    },
    {
      id: "raw-counts",
      href: buildSubRouteHref("/diagnostics/raw-counts"),
      label: "Conteo Bruto Ermes",
      icon: Table2,
      badge: `${raw_counts_summary.distinct_codes} cód.`,
    },
    {
      id: "references",
      href: buildSubRouteHref("/diagnostics/references"),
      label: "Referencias GE",
      icon: BookOpen,
      badge: knowledge_base ? `${knowledge_base.manual_references.length} refs` : undefined,
    },
  ]

  return (
    <div className="space-y-6">
      {/* Encabezado de Auditoría y Navegación Modular */}
      <div className="p-5 rounded-xl border border-cyan-900/60 bg-gradient-to-br from-cyan-950/35 via-slate-900 to-slate-950 space-y-4 shadow-lg shadow-slate-950/50">
        <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
          <div className="space-y-1.5 min-w-0">
            <div className="flex flex-wrap items-center gap-2">
              <span className="px-2.5 py-0.5 rounded-md bg-cyan-950/90 text-cyan-300 border border-cyan-700/60 font-mono text-[10px] font-bold tracking-wide">
                {viewMeta.badge}
              </span>
              <span className="px-2 py-0.5 rounded-md bg-blue-950/80 text-blue-300 border border-blue-800/60 font-mono text-[10px]">
                MITF v{report.mitf_version} · Reglas v{knowledge_base?.ruleset_version || report.mitf_version}
              </span>
              <span className="px-2 py-0.5 rounded-md bg-slate-900 text-slate-300 border border-slate-700 font-mono text-[10px]">
                {knowledge_base?.primary_manual || "GE 5866660-8EN, Rev. 30"}
              </span>
            </div>
            <h2 className="text-xl font-bold text-slate-100 flex items-center gap-2.5">
              <ViewIcon className="w-5 h-5 text-cyan-400 shrink-0" />
              <span>{viewMeta.title}</span>
            </h2>
            <p className="text-xs sm:text-sm text-slate-400 leading-relaxed max-w-3xl">
              {viewMeta.subtitle}
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-2 shrink-0">
            <div className="flex items-center gap-2 bg-slate-950/90 border border-slate-800 rounded-lg px-2.5 py-1">
              <FolderOpen className="w-4 h-4 text-cyan-400" />
              <select
                value={selectedFile}
                onChange={(e) => setSelectedFile(e.target.value)}
                aria-label="Seleccionar archivo de registros CT"
                className="bg-transparent text-xs font-mono text-slate-200 focus:outline-none py-1 pr-2"
              >
                <option value="gesys_ct99.log" className="bg-slate-900">
                  gesys_ct99.log (Principal)
                </option>
                {availableFiles
                  .filter((f) => f.name !== "gesys_ct99.log")
                  .map((f) => (
                    <option key={f.full_path} value={f.name} className="bg-slate-900">
                      {f.name} ({f.size})
                    </option>
                  ))}
              </select>
            </div>

            <Button
              variant="outline"
              size="sm"
              onClick={handleRecalculate}
              disabled={isRefreshing}
              className="gap-1.5"
            >
              <RefreshCw className={`w-4 h-4 ${isRefreshing ? "animate-spin" : ""}`} />
              Recalcular
            </Button>

            <Button
              variant="outline"
              size="sm"
              onClick={() => openLogsWithParams({ alarm_category: activeCategoryFilter || undefined })}
              className="gap-1.5 border-cyan-800/70 text-cyan-300 hover:bg-cyan-950/40"
            >
              <ExternalLink className="w-3.5 h-3.5" />
              Visor de Registros
            </Button>
          </div>
        </div>

        {/* Ficha de Auditoría: Completa en Resumen Ejecutivo, Compacta en Sub-vistas */}
        {view === "overview" ? (
          <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-3 pt-3 border-t border-slate-800/80 font-mono text-xs">
            <div className="p-3 rounded-lg bg-slate-950/80 border border-slate-800 space-y-1">
              <span className="text-[10px] uppercase text-slate-500 flex items-center gap-1.5">
                <Fingerprint className="w-3.5 h-3.5 text-cyan-400" /> Archivo e Integridad SHA-256
              </span>
              <div className="text-cyan-300 font-bold truncate" title={file_meta.filename}>
                {file_meta.filename}
              </div>
              <div className="flex items-center gap-1.5 flex-wrap">
                <button
                  type="button"
                  onClick={handleCopyHash}
                  title="Copiar huella SHA-256 completa"
                  className="inline-flex items-center gap-1 px-1.5 py-0.5 rounded bg-slate-900 border border-slate-700 hover:border-cyan-500/60 text-[10px] text-slate-300"
                >
                  <span>{showFullHash ? file_meta.file_sha256 : `${file_meta.file_sha256.slice(0, 18)}…`}</span>
                  {copiedHash ? (
                    <Check className="w-3 h-3 text-emerald-400" />
                  ) : (
                    <Copy className="w-3 h-3 text-slate-500" />
                  )}
                </button>
                <button
                  type="button"
                  onClick={() => setShowFullHash((v) => !v)}
                  className="text-[10px] text-cyan-400 hover:text-cyan-300 underline"
                >
                  {showFullHash ? "contraer" : "ver completo"}
                </button>
              </div>
              <div className="text-[10px] text-slate-500">
                {file_meta.total_lines.toLocaleString()} líneas · {formatBytes(file_meta.total_bytes)}
              </div>
            </div>

            <div className="p-3 rounded-lg bg-slate-950/80 border border-slate-800 space-y-1">
              <span className="text-[10px] uppercase text-slate-500 flex items-center gap-1.5">
                <Clock className="w-3.5 h-3.5 text-amber-400" /> Cobertura Temporal
              </span>
              <div className="text-slate-100 font-semibold text-[11px]">
                {file_meta.first_timestamp}
              </div>
              <div className="text-slate-300 text-[11px]">→ {file_meta.last_timestamp}</div>
              <div className="inline-flex items-center gap-1 px-1.5 py-0.5 rounded bg-amber-950/70 text-amber-300 border border-amber-600/40 text-[10px]">
                Hora local del equipo · Zona horaria sin confirmar
              </div>
            </div>

            <div className="p-3 rounded-lg bg-slate-950/80 border border-slate-800 space-y-1">
              <span className="text-[10px] uppercase text-slate-500 flex items-center gap-1.5">
                <Database className="w-3.5 h-3.5 text-cyan-400" /> Volumen Bruto vs. Incidentes
              </span>
              <div className="flex items-baseline gap-2">
                <span className="text-lg font-bold text-slate-100">
                  {raw_counts_summary.total_raw_records.toLocaleString()}
                </span>
                <span className="text-[11px] text-cyan-400">registros brutos</span>
              </div>
              <div className="text-[11px] text-slate-300">
                <strong className="text-slate-100">{raw_counts_summary.distinct_codes}</strong> códigos únicos ·{" "}
                <strong className="text-purple-300">{raw_counts_summary.grouped_incidents_count}</strong> incidentes agrupados
              </div>
              <div className="text-[10px] text-emerald-400">
                Sin deduplicación: se conserva el 100% de eventos
              </div>
            </div>

            <div className="p-3 rounded-lg bg-slate-950/80 border border-slate-800 space-y-1">
              <span className="text-[10px] uppercase text-slate-500 flex items-center gap-1.5">
                <SlidersHorizontal className="w-3.5 h-3.5 text-blue-400" /> Ventanas de Correlación Activas
              </span>
              <div className="flex flex-wrap gap-1 text-[10px] text-slate-300 pt-0.5">
                <span className="px-1.5 py-0.5 rounded bg-slate-900 border border-slate-800">
                  PDU ±{thresholds.pdu_jedi_window_seconds}s
                </span>
                <span className="px-1.5 py-0.5 rounded bg-slate-900 border border-slate-800">
                  Filtro B ±{thresholds.collimator_window_seconds}s
                </span>
                <span className="px-1.5 py-0.5 rounded bg-slate-900 border border-slate-800">
                  Reserva ±{thresholds.image_reservation_window_seconds}s
                </span>
                <span className="px-1.5 py-0.5 rounded bg-slate-900 border border-slate-800">
                  Paro op. ±{thresholds.operator_stop_window_seconds}s
                </span>
                <span className="px-1.5 py-0.5 rounded bg-slate-900 border border-slate-800">
                  Embrague ≥{thresholds.clutch_recurrence_min_count}
                </span>
                <span className="px-1.5 py-0.5 rounded bg-slate-900 border border-slate-800">
                  Estudio -{thresholds.clutch_study_window_seconds}s
                </span>
              </div>
            </div>
          </div>
        ) : (
          <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 pt-3 border-t border-slate-800/80 text-[11px] font-mono text-slate-300">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5">
              <span className="inline-flex items-center gap-1.5 text-cyan-300 font-semibold">
                <Fingerprint className="w-3.5 h-3.5 text-cyan-400" />
                {file_meta.filename}
              </span>
              <button
                type="button"
                onClick={handleCopyHash}
                title={`Copiar SHA-256: ${file_meta.file_sha256}`}
                className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-slate-950 border border-slate-800 hover:border-cyan-500/50 text-slate-300"
              >
                <span className="text-slate-500">SHA-256:</span>
                <span>{file_meta.file_sha256.slice(0, 14)}…</span>
                {copiedHash ? (
                  <Check className="w-3 h-3 text-emerald-400" />
                ) : (
                  <Copy className="w-3 h-3 text-slate-500" />
                )}
              </button>
              <span className="inline-flex items-center gap-1.5 text-slate-400">
                <Clock className="w-3.5 h-3.5 text-amber-400" />
                {file_meta.first_timestamp} → {file_meta.last_timestamp}
                <span className="px-1.5 py-0.5 rounded bg-amber-950/60 text-amber-300 border border-amber-700/40 text-[10px]">
                  TZ sin confirmar
                </span>
              </span>
            </div>
            <div className="flex items-center gap-2 text-slate-400">
              <span>
                <strong className="text-slate-100">
                  {raw_counts_summary.total_raw_records.toLocaleString()}
                </strong>{" "}
                registros
              </span>
              <span>·</span>
              <span>
                <strong className="text-slate-100">{raw_counts_summary.distinct_codes}</strong> códigos únicos
              </span>
            </div>
          </div>
        )}

        {/* Navegación Modular por Sub-vistas */}
        <nav
          aria-label="Módulos de diagnóstico CT99"
          className="flex flex-wrap items-center gap-1.5 pt-2.5 border-t border-slate-800/70"
        >
          {moduleTabs.map((tab) => {
            const TabIcon = tab.icon
            const isCurrent = tab.id === view
            return (
              <Link
                key={tab.id}
                href={tab.href}
                className={`inline-flex items-center gap-2 px-3 py-1.5 rounded-lg text-xs font-medium transition-all border ${
                  isCurrent
                    ? "bg-cyan-600/20 text-cyan-200 border-cyan-500/60 shadow-sm font-semibold"
                    : "bg-slate-900/80 text-slate-400 border-slate-800 hover:text-slate-200 hover:border-slate-700 hover:bg-slate-900"
                }`}
              >
                <TabIcon className={`w-3.5 h-3.5 ${isCurrent ? "text-cyan-400" : "text-slate-500"}`} />
                <span>{tab.label}</span>
                {tab.badge && (
                  <span
                    className={`px-1.5 py-0.2 rounded text-[10px] font-mono ${
                      isCurrent
                        ? "bg-cyan-950/90 text-cyan-300 border border-cyan-700/60"
                        : "bg-slate-950 text-slate-400 border border-slate-800"
                    }`}
                  >
                    {tab.badge}
                  </span>
                )}
              </Link>
            )
          })}
        </nav>
      </div>

      {/* VISTA 1: RESUMEN EJECUTIVO (/diagnostics) */}
      {view === "overview" && (
        <>
          <AlarmCategoryKPIPanel
            alarmSummary={alarm_summary}
            activeCategory={activeCategoryFilter}
            onSelectCategory={(cat) => {
              setActiveCategoryFilter(cat)
              setIncidentPage(1)
            }}
            onOpenInLogs={(cat) => openLogsWithParams({ alarm_category: cat || undefined })}
          />

          <Card className="border-slate-800 bg-slate-900/85 overflow-hidden">
            <div className="p-4 border-b border-slate-800 flex flex-col lg:flex-row lg:items-center justify-between gap-3">
              <div>
                <h3 className="text-sm font-bold text-slate-100 flex items-center gap-2">
                  <ClipboardCheck className="w-4 h-4 text-purple-400" />
                  Resumen Ejecutivo de Incidentes Agrupados
                </h3>
                <p className="text-xs text-slate-400 mt-0.5">
                  Mostrando <strong className="text-slate-200">{filteredGroupedIncidents.length}</strong> de{" "}
                  <strong className="text-slate-200">{report.grouped_incidents.length}</strong> incidentes correlacionados
                  {activeCategoryFilter
                    ? ` (categoría ${activeCategoryFilter})`
                    : " ordenados por prioridad técnica"} · Separado del conteo bruto total para evitar falsos positivos.
                </p>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <div className="relative w-full sm:w-64">
                  <Search className="w-3.5 h-3.5 text-slate-500 absolute left-2.5 top-2.5" />
                  <Input
                    type="text"
                    placeholder="Buscar incidente, estudio o ref. GE..."
                    value={incidentSearch}
                    onChange={(e) => {
                      setIncidentSearch(e.target.value)
                      setIncidentPage(1)
                    }}
                    className="pl-8 pr-7 bg-slate-950/70 h-8 text-xs"
                  />
                  {incidentSearch && (
                    <button
                      type="button"
                      onClick={() => {
                        setIncidentSearch("")
                        setIncidentPage(1)
                      }}
                      title="Limpiar búsqueda"
                      className="absolute right-2 top-2 text-slate-500 hover:text-slate-200"
                    >
                      <X className="w-3.5 h-3.5" />
                    </button>
                  )}
                </div>
                {(activeCategoryFilter || incidentSearch) && (
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => {
                      setActiveCategoryFilter("")
                      setIncidentSearch("")
                      setIncidentPage(1)
                    }}
                    className="h-8 px-2.5 text-xs gap-1 font-mono"
                  >
                    <Filter className="w-3.5 h-3.5 text-cyan-400" /> Limpiar
                  </Button>
                )}
                <Link
                  href={buildSubRouteHref("/diagnostics/cases")}
                  className="inline-flex items-center gap-1.5 h-8 px-2.5 rounded-md border border-cyan-800/70 bg-cyan-950/40 hover:bg-cyan-950/70 text-cyan-300 text-xs font-medium transition-colors"
                >
                  Analizar casos <ArrowRight className="w-3.5 h-3.5" />
                </Link>
              </div>
            </div>

            {filteredGroupedIncidents.length > 0 ? (
              <>
                <div className="overflow-x-auto">
                  <table className="w-full text-left text-xs text-slate-300">
                    <thead className="bg-slate-950 text-[11px] uppercase text-slate-400 border-b border-slate-800">
                      <tr>
                        <th className="px-4 py-2.5">Incidente y Alcance</th>
                        <th className="px-4 py-2.5">Categoría</th>
                        <th className="px-4 py-2.5 text-right">Episodios / Eventos</th>
                        <th className="px-4 py-2.5">Ventana Temporal</th>
                        <th className="px-4 py-2.5">Verificación y Ref. GE</th>
                        <th className="px-4 py-2.5 text-right">Trazabilidad</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-800/70">
                      {pagedGroupedIncidents.map((inc) => (
                        <tr key={inc.id} className="hover:bg-slate-800/40 align-top transition-colors">
                          <td className="px-4 py-3 max-w-md">
                            <div className="flex flex-wrap items-center gap-1.5 font-mono text-[10px]">
                              <span className="px-1.5 py-0.5 rounded bg-slate-950 text-cyan-300 border border-slate-700 font-bold">
                                {CASE_DISPLAY_LABELS[inc.case_code] || inc.id}
                              </span>
                              {inc.exam_series_scan && (
                                <span className="px-1.5 py-0.5 rounded bg-cyan-950 text-cyan-300 border border-cyan-700/40">
                                  Estudio {inc.exam_series_scan}
                                </span>
                              )}
                            </div>
                            <div className="font-semibold text-slate-100 mt-1">{inc.title}</div>
                            <p className="text-[11px] text-slate-400 mt-0.5 leading-snug">{inc.impact}</p>
                          </td>
                          <td className="px-4 py-3 whitespace-nowrap">
                            <AlarmCategoryBadge
                              category={inc.alarm_category}
                              label={inc.alarm_category_label}
                            />
                          </td>
                          <td className="px-4 py-3 text-right font-mono whitespace-nowrap">
                            <div className="font-bold text-slate-100">{inc.episode_count} ep.</div>
                            <div className="text-[11px] text-cyan-300">
                              {inc.related_events_count.toLocaleString()} ev. ({inc.percentage_of_total.toFixed(2)}%)
                            </div>
                          </td>
                          <td className="px-4 py-3 font-mono text-[11px] text-slate-400 whitespace-nowrap">
                            <div>{inc.time_window_start || "—"}</div>
                            {inc.time_window_end && inc.time_window_end !== inc.time_window_start && (
                              <div className="text-slate-500">→ {inc.time_window_end}</div>
                            )}
                          </td>
                          <td className="px-4 py-3 space-y-1">
                            <span className="inline-block px-2 py-0.5 rounded bg-amber-950/70 text-amber-300 border border-amber-600/40 font-mono text-[10px]">
                              {CONFIRMATION_LABELS[inc.confirmation_status] || inc.confirmation_status}
                            </span>
                            <div className="font-mono text-[10px] text-blue-300">
                              {inc.manual_ref_id || "GE 5866660-8EN"}
                            </div>
                          </td>
                          <td className="px-4 py-3 text-right whitespace-nowrap">
                            <div className="inline-flex items-center gap-1">
                              {inc.related_events && inc.related_events.length > 0 && (
                                <Button
                                  variant="ghost"
                                  size="sm"
                                  onClick={() => openInspector(`${inc.id} — ${inc.title}`, inc.related_events || [])}
                                  className="h-7 px-2 text-[11px] text-cyan-400 hover:text-cyan-300 gap-1"
                                >
                                  <Eye className="w-3.5 h-3.5" /> Evidencia
                                </Button>
                              )}
                              <Button
                                variant="ghost"
                                size="sm"
                                onClick={() => openLogsWithParams({ alarm_category: inc.alarm_category })}
                                className="h-7 px-2 text-[11px] text-slate-300 hover:text-cyan-300 gap-1"
                                title="Ver registros de esta categoría en el Visor de Registros"
                              >
                                <ExternalLink className="w-3.5 h-3.5" />
                              </Button>
                              <Link
                                href={buildOpenTicketHref({
                                  origin: "telemetry_ct",
                                  modality: "CT",
                                  title: inc.title,
                                  description: `${inc.impact}${inc.exam_series_scan ? ` | Estudio: ${inc.exam_series_scan}` : ""} | Episodios: ${inc.episode_count} (${inc.related_events_count} eventos)`,
                                  fault_code: inc.case_code,
                                  priority: mapAlarmToPriority(inc.alarm_category),
                                  source_incident_id: inc.id,
                                  source_file: file_meta.filename,
                                  source_sha256: file_meta.file_sha256,
                                  manufacturer: "GE Healthcare",
                                  model: "CT99 / Revolution EVO",
                                })}
                                className="inline-flex items-center gap-1 h-7 px-2 rounded-md bg-cyan-600/90 hover:bg-cyan-500 text-white text-[11px] font-semibold transition-colors"
                                title="Abrir Orden de Trabajo unificada prellenada con este incidente CT"
                              >
                                <PlusCircle className="w-3.5 h-3.5" /> Abrir OT
                              </Link>
                            </div>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
                <PaginationBar
                  totalItems={filteredGroupedIncidents.length}
                  currentPage={incidentPage}
                  pageSize={incidentPageSize}
                  pageSizeOptions={[10, 25, 50]}
                  itemLabel="incidentes"
                  onPageChange={setIncidentPage}
                  onPageSizeChange={(sz) => {
                    setIncidentPageSize(sz)
                    setIncidentPage(1)
                  }}
                />
              </>
            ) : (
              <div className="p-6 text-center text-xs text-slate-400 font-mono">
                No existen incidentes agrupados con los filtros actuales. Puedes limpiar el filtro o explorar el conteo bruto de códigos.
              </div>
            )}
          </Card>
        </>
      )}

      {/* VISTA 2: CASOS CLÍNICOS Y TÉCNICOS */}
      {view === "cases" && <CasesView cases={cases} onInspect={openInspector} />}

      {/* VISTA 3: CONTROL DE FALSOS POSITIVOS */}
      {view === "false-positives" && cases.control_falsos_positivos && (
        <FalsePositivesView
          falsePos={cases.control_falsos_positivos}
          thresholds={thresholds}
          onInspect={openInspector}
        />
      )}

      {/* VISTA 4: CONTEO BRUTO EXACTO */}
      {view === "raw-counts" && (
        <RawCountsView
          rawCountsSummary={raw_counts_summary}
          onOpenCodeInLogs={(code) => openLogsWithParams({ ermes_code: code })}
        />
      )}

      {/* VISTA 5: BASE DE REFERENCIAS TÉCNICAS GE */}
      {view === "references" && knowledge_base && (
        <ReferencesView
          knowledgeBase={knowledge_base}
          onOpenCodeInLogs={(code) => openLogsWithParams({ ermes_code: code })}
        />
      )}

      {/* Explorador de Trazabilidad Forense conectado con /logs y Bitácora ATREC */}
      <TraceabilityExplorerModal
        open={!!inspectEvents && inspectEvents.length > 0}
        onClose={() => setInspectEvents(null)}
        title={inspectTitle || "Explorador de Trazabilidad de Eventos"}
        events={inspectEvents || []}
        fileMeta={file_meta}
        fallbackFilename={selectedFile}
        onFilterByCode={(code) => openLogsWithParams({ ermes_code: code })}
        onFilterByExam={(exam) => openLogsWithParams({ exam })}
        onAutoFillATREC={handleAutoFillATREC}
      />
    </div>
  )
}

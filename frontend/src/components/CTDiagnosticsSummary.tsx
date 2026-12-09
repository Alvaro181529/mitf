"use client"

import React, { useState, useEffect, useCallback, useMemo } from "react"
import { useRouter } from "next/navigation"
import {
  CTDiagnosticReport,
  IncidentEventRef,
  AlarmCategory,
  LogFileInfo,
} from "@/types"
import { fetchCTDiagnosticsSummary, fetchLogFiles } from "@/lib/api"
import { useApp } from "@/context/AppContext"
import { Card } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Dialog } from "@/components/ui/dialog"
import {
  AlarmCategoryKPIPanel,
  AlarmCategoryFilterValue,
} from "@/components/AlarmCategoryKPIPanel"
import {
  Stethoscope,
  RefreshCw,
  Fingerprint,
  Clock,
  Copy,
  Check,
  AlertOctagon,
  ShieldAlert,
  AlertTriangle,
  AlertCircle,
  Info,
  Database,
  Zap,
  Sliders,
  BedDouble,
  HardDrive,
  Search,
  Eye,
  Code2,
  BookOpen,
  CheckCircle2,
  Hand,
  ShieldCheck,
  SlidersHorizontal,
  FileCheck2,
  Scale,
  FolderOpen,
  ExternalLink,
  ClipboardCheck,
  Filter,
} from "lucide-react"

interface CTDiagnosticsSummaryProps {
  serverId?: number
}

const CONFIRMATION_LABELS: Record<string, string> = {
  pending_field_measurement: "Pendiente de medición en campo",
  pending_technical_confirmation: "Pendiente de confirmación técnica en el equipo",
  pending_capacity_or_dms_check: "Causa de capacidad o DMS pendiente de verificación",
  pending_kss_origin_check: "Origen de apertura KSS pendiente de verificación",
}

function AlarmBadge({ category, label }: { category: AlarmCategory; label?: string }) {
  const cat = (category || "").toUpperCase()
  switch (cat) {
    case "CRITICAL":
      return (
        <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-rose-950/90 text-rose-200 border border-rose-500/60 font-mono text-[10px] font-bold">
          <AlertOctagon className="w-3 h-3 text-rose-400" /> {label || "Crítica"}
        </span>
      )
    case "MAJOR":
      return (
        <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-orange-950/90 text-orange-200 border border-orange-500/60 font-mono text-[10px] font-bold">
          <ShieldAlert className="w-3 h-3 text-orange-400" /> {label || "Mayor"}
        </span>
      )
    case "MINOR":
      return (
        <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-amber-950/90 text-amber-200 border border-amber-500/50 font-mono text-[10px] font-semibold">
          <AlertTriangle className="w-3 h-3 text-amber-400" /> {label || "Menor"}
        </span>
      )
    case "WARNING":
      return (
        <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-sky-950/85 text-sky-200 border border-sky-400/55 font-mono text-[10px] font-semibold">
          <AlertCircle className="w-3 h-3 text-yellow-300" /> {label || "Advertencia"}
        </span>
      )
    default:
      return (
        <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-slate-800/90 text-slate-300 border border-slate-600/60 font-mono text-[10px]">
          <Info className="w-3 h-3 text-slate-400" /> {label || "Info"}
        </span>
      )
  }
}

export function CTDiagnosticsSummary({ serverId }: CTDiagnosticsSummaryProps) {
  const router = useRouter()
  const { selectedServerId } = useApp()
  const effectiveServerId = serverId ?? selectedServerId ?? undefined

  const [report, setReport] = useState<CTDiagnosticReport | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [copiedHash, setCopiedHash] = useState(false)
  const [showFullHash, setShowFullHash] = useState(false)
  const [availableFiles, setAvailableFiles] = useState<LogFileInfo[]>([])
  const [selectedFile, setSelectedFile] = useState<string>("gesys_ct99.log")

  // US-11: Filtro interactivo por categoría de alarma
  const [activeCategoryFilter, setActiveCategoryFilter] = useState<AlarmCategoryFilterValue>("")

  const [codeSearch, setCodeSearch] = useState("")
  const [showAllImgEpisodes, setShowAllImgEpisodes] = useState(false)
  const [showAllStops, setShowAllStops] = useState(false)
  const [showAllStudies, setShowAllStudies] = useState(false)
  const [studySearch, setStudySearch] = useState("")

  // Modal Inspector de Evidencia / Eventos Vinculados
  const [inspectTitle, setInspectTitle] = useState<string>("")
  const [inspectEvents, setInspectEvents] = useState<IncidentEventRef[] | null>(null)
  const [expandedRawIdx, setExpandedRawIdx] = useState<number | null>(null)

  useEffect(() => {
    let active = true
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
        setAvailableFiles(ctFiles)
      })
      .catch(() => {})
    return () => {
      active = false
    }
  }, [effectiveServerId])

  const loadReport = useCallback(async () => {
    try {
      setLoading(true)
      setError(null)
      const data = await fetchCTDiagnosticsSummary({
        server_id: effectiveServerId,
        file: selectedFile || "gesys_ct99.log",
        top_codes: 0, // traer tabla completa de códigos distintos para US-04
      })
      setReport(data)
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Error cargando diagnóstico CT99")
    } finally {
      setLoading(false)
    }
  }, [effectiveServerId, selectedFile])

  useEffect(() => {
    let active = true
    const run = async () => {
      try {
        const data = await fetchCTDiagnosticsSummary({
          server_id: effectiveServerId,
          file: selectedFile || "gesys_ct99.log",
          top_codes: 0,
        })
        if (!active) return
        setError(null)
        setReport(data)
      } catch (err: unknown) {
        if (!active) return
        setError(err instanceof Error ? err.message : "Error cargando diagnóstico CT99")
      } finally {
        if (active) setLoading(false)
      }
    }
    void run()
    return () => {
      active = false
    }
  }, [effectiveServerId, selectedFile])

  const openLogsWithParams = (opts: { alarm_category?: string; search?: string; exam?: string }) => {
    const sp = new URLSearchParams()
    if (selectedFile) sp.set("file", selectedFile)
    if (opts.alarm_category) sp.set("alarm_category", opts.alarm_category)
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
    setExpandedRawIdx(null)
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
    return list.filter((inc) => matchesCategoryFilter(inc.alarm_category))
  }, [report, matchesCategoryFilter])

  const filteredRawCodes = useMemo(() => {
    const list = report?.raw_counts_summary?.code_counts || []
    const q = codeSearch.trim().toLowerCase()
    return list.filter((c) => {
      if (!matchesCategoryFilter(c.alarm_category)) return false
      if (!q) return true
      return (
        c.ermes_code.toLowerCase().includes(q) ||
        c.primary_host.toLowerCase().includes(q) ||
        (c.sample_message || "").toLowerCase().includes(q) ||
        c.alarm_category.toLowerCase().includes(q) ||
        c.alarm_category_label.toLowerCase().includes(q)
      )
    })
  }, [report, codeSearch, matchesCategoryFilter])

  const filteredCompletedStudies = useMemo(() => {
    const list = report?.cases?.control_falsos_positivos?.completed_studies || []
    const q = studySearch.trim().toLowerCase()
    if (!q) return list
    return list.filter(
      (st) =>
        st.exam_number.toLowerCase().includes(q) ||
        (st.protocol || "").toLowerCase().includes(q) ||
        (st.scan_mode || "").toLowerCase().includes(q) ||
        (st.timestamp || "").toLowerCase().includes(q)
    )
  }, [report, studySearch])

  if (loading) {
    return (
      <div className="flex flex-col items-center justify-center p-16 text-slate-400 gap-3">
        <RefreshCw className="h-7 w-7 animate-spin text-cyan-400" />
        <p className="text-sm font-mono">
          Ejecutando conteo bruto (US-04), correlacionando 5 casos CT99 (US-05..US-09) y cargando referencias GE (US-10)...
        </p>
      </div>
    )
  }

  if (error || !report) {
    return (
      <Card className="border-rose-900 bg-rose-950/20 p-6 space-y-3 text-center">
        <p className="text-rose-300 text-sm">{error || "No se pudo generar el reporte diagnóstico"}</p>
        <Button variant="outline" size="sm" onClick={loadReport} className="gap-1.5">
          <RefreshCw className="w-4 h-4" /> Reintentar
        </Button>
      </Card>
    )
  }

  const { file_meta, alarm_summary, raw_counts_summary, cases, thresholds, knowledge_base } = report
  const clutch = cases.mesa_embrague
  const filterB = cases.filtro_b_aborto
  const imgAlloc = cases.reserva_imagenes
  const pduJedi = cases.pdu_jedi
  const falsePos = cases.control_falsos_positivos

  const formatBytes = (bytes?: number) => {
    if (bytes === undefined || bytes === null) return "N/A"
    const mb = bytes / (1024 * 1024)
    return `${bytes.toLocaleString()} B (${mb.toFixed(1)} MB)`
  }

  return (
    <div className="space-y-6">
      {/* ================================================================ */}
      {/* US-12 • ENCABEZADO DE AUDITORÍA — HOJA RESUMEN EJECUTIVA        */}
      {/* ================================================================ */}
      <div className="p-5 rounded-xl border border-cyan-900/60 bg-gradient-to-br from-cyan-950/35 via-slate-900 to-slate-950 space-y-4 shadow-lg shadow-slate-950/50">
        <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
          <div className="space-y-1.5">
            <div className="flex flex-wrap items-center gap-2">
              <span className="px-2 py-0.5 rounded bg-cyan-950 text-cyan-300 border border-cyan-700/60 font-mono text-[10px] font-bold">
                US-12 • HOJA RESUMEN EJECUTIVA
              </span>
              <span className="px-2 py-0.5 rounded bg-blue-950/80 text-blue-300 border border-blue-800/60 font-mono text-[10px]">
                MITF v{report.mitf_version} · Ruleset v{knowledge_base?.ruleset_version || report.mitf_version}
              </span>
              <span className="px-2 py-0.5 rounded bg-slate-900 text-slate-300 border border-slate-700 font-mono text-[10px]">
                {knowledge_base?.primary_manual || "GE 5866660-8EN, Rev. 30"}
              </span>
            </div>
            <h2 className="text-xl font-bold text-slate-100 flex items-center gap-2">
              <Stethoscope className="w-5 h-5 text-cyan-400" />
              Vista Resumen Ejecutiva &amp; Diagnóstico Forense GE CT99
            </h2>
            <p className="text-xs sm:text-sm text-slate-400">
              Hoja auditable en pantalla: trazabilidad SHA-256, indicadores interactivos por categoría (US-11), separación estricta entre conteo bruto e incidentes agrupados, control de falsos positivos (US-09) y referencias GE (US-10).
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-2 shrink-0">
            {/* Selector de archivo fuente CT */}
            <div className="flex items-center gap-2 bg-slate-950/90 border border-slate-800 rounded-lg px-2.5 py-1">
              <FolderOpen className="w-4 h-4 text-cyan-400" />
              <select
                value={selectedFile}
                onChange={(e) => setSelectedFile(e.target.value)}
                aria-label="Seleccionar archivo CT fuente"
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

            <Button variant="outline" size="sm" onClick={loadReport} disabled={loading} className="gap-1.5">
              <RefreshCw className={`w-4 h-4 ${loading ? "animate-spin" : ""}`} />
              Recalcular
            </Button>

            <Button
              variant="outline"
              size="sm"
              onClick={() => openLogsWithParams({ alarm_category: activeCategoryFilter || undefined })}
              className="gap-1.5 border-cyan-800/70 text-cyan-300 hover:bg-cyan-950/40"
            >
              <ExternalLink className="w-3.5 h-3.5" />
              Visor /logs
            </Button>
          </div>
        </div>

        {/* Ficha de Auditoría Forense (Grilla verificable) */}
        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-3 pt-3 border-t border-slate-800/80 font-mono text-xs">
          <div className="p-3 rounded-lg bg-slate-950/80 border border-slate-800 space-y-1">
            <span className="text-[10px] uppercase text-slate-500 flex items-center gap-1.5">
              <Fingerprint className="w-3.5 h-3.5 text-cyan-400" /> Archivo &amp; Integridad SHA-256
            </span>
            <div className="text-cyan-300 font-bold truncate" title={file_meta.filename}>
              {file_meta.filename}
            </div>
            <div className="flex items-center gap-1.5 flex-wrap">
              <button
                type="button"
                onClick={handleCopyHash}
                title="Copiar SHA-256 completo"
                className="inline-flex items-center gap-1 px-1.5 py-0.5 rounded bg-slate-900 border border-slate-700 hover:border-cyan-500/60 text-[10px] text-slate-300"
              >
                <span>{showFullHash ? file_meta.file_sha256 : `${file_meta.file_sha256.slice(0, 18)}…`}</span>
                {copiedHash ? <Check className="w-3 h-3 text-emerald-400" /> : <Copy className="w-3 h-3 text-slate-500" />}
              </button>
              <button
                type="button"
                onClick={() => setShowFullHash((v) => !v)}
                className="text-[10px] text-cyan-400 hover:text-cyan-300 underline"
              >
                {showFullHash ? "ocultar" : "ver 64 hex"}
              </button>
            </div>
            <div className="text-[10px] text-slate-500">
              {file_meta.total_lines.toLocaleString()} líneas · {formatBytes(file_meta.total_bytes)}
            </div>
          </div>

          <div className="p-3 rounded-lg bg-slate-950/80 border border-slate-800 space-y-1">
            <span className="text-[10px] uppercase text-slate-500 flex items-center gap-1.5">
              <Clock className="w-3.5 h-3.5 text-amber-400" /> Cobertura Temporal del Archivo
            </span>
            <div className="text-slate-100 font-semibold text-[11px]">
              {file_meta.first_timestamp}
            </div>
            <div className="text-slate-300 text-[11px]">
              → {file_meta.last_timestamp}
            </div>
            <div className="inline-flex items-center gap-1 px-1.5 py-0.5 rounded bg-amber-950/70 text-amber-300 border border-amber-600/40 text-[10px]">
              Horario del equipo — TZ sin confirmar
            </div>
          </div>

          <div className="p-3 rounded-lg bg-slate-950/80 border border-slate-800 space-y-1">
            <span className="text-[10px] uppercase text-slate-500 flex items-center gap-1.5">
              <Database className="w-3.5 h-3.5 text-cyan-400" /> Volumen Bruto vs. Incidentes (US-04)
            </span>
            <div className="flex items-baseline gap-2">
              <span className="text-lg font-bold text-slate-100">
                {raw_counts_summary.total_raw_records.toLocaleString()}
              </span>
              <span className="text-[11px] text-cyan-400">registros brutos</span>
            </div>
            <div className="text-[11px] text-slate-300">
              <strong className="text-slate-100">{raw_counts_summary.distinct_codes}</strong> códigos distintos ·{" "}
              <strong className="text-purple-300">{raw_counts_summary.grouped_incidents_count}</strong> incidentes agrupados
            </div>
            <div className="text-[10px] text-emerald-400">
              Deduplicación: desactivada (100% bruto conservado)
            </div>
          </div>

          <div className="p-3 rounded-lg bg-slate-950/80 border border-slate-800 space-y-1">
            <span className="text-[10px] uppercase text-slate-500 flex items-center gap-1.5">
              <SlidersHorizontal className="w-3.5 h-3.5 text-blue-400" /> Umbrales Versionados (US-10)
            </span>
            <div className="flex flex-wrap gap-1 text-[10px] text-slate-300 pt-0.5">
              <span className="px-1.5 py-0.5 rounded bg-slate-900 border border-slate-800">PDU ±{thresholds.pdu_jedi_window_seconds}s</span>
              <span className="px-1.5 py-0.5 rounded bg-slate-900 border border-slate-800">Filtro B ±{thresholds.collimator_window_seconds}s</span>
              <span className="px-1.5 py-0.5 rounded bg-slate-900 border border-slate-800">Reserva ±{thresholds.image_reservation_window_seconds}s</span>
              <span className="px-1.5 py-0.5 rounded bg-slate-900 border border-slate-800">STOP ±{thresholds.operator_stop_window_seconds}s</span>
              <span className="px-1.5 py-0.5 rounded bg-slate-900 border border-slate-800">Embrague ≥{thresholds.clutch_recurrence_min_count}</span>
              <span className="px-1.5 py-0.5 rounded bg-slate-900 border border-slate-800">Estudio -{thresholds.clutch_study_window_seconds}s</span>
            </div>
          </div>
        </div>

        {/* Navegación rápida de secciones de la Hoja Ejecutiva */}
        <div className="flex flex-wrap items-center gap-2 pt-2 border-t border-slate-800/60 text-[11px] font-mono">
          <span className="text-slate-500 mr-1">Secciones:</span>
          {[
            { href: "#panel-indicadores-us11", label: "1. Indicadores (US-11)" },
            { href: "#resumen-incidentes-us12", label: "2. Incidentes Agrupados (US-12)" },
            { href: "#casos-clinicos", label: "3. Casos 1–4 (US-05..08)" },
            { href: "#falsos-positivos-us09", label: "4. Falsos Positivos (US-09)" },
            { href: "#conteo-bruto-us04", label: "5. Conteo Bruto (US-04)" },
            { href: "#referencias-ge-us10", label: "6. Referencias GE (US-10)" },
          ].map((sec) => (
            <a
              key={sec.href}
              href={sec.href}
              className="px-2.5 py-1 rounded-lg bg-slate-900/90 hover:bg-cyan-950/60 text-slate-300 hover:text-cyan-200 border border-slate-800 hover:border-cyan-700/50 transition-colors"
            >
              {sec.label}
            </a>
          ))}
        </div>
      </div>

      {/* ================================================================ */}
      {/* US-11 • PANEL DE INDICADORES Y GRÁFICO INTERACTIVO              */}
      {/* ================================================================ */}
      <AlarmCategoryKPIPanel
        alarmSummary={alarm_summary}
        activeCategory={activeCategoryFilter}
        onSelectCategory={setActiveCategoryFilter}
        onOpenInLogs={(cat) => openLogsWithParams({ alarm_category: cat || undefined })}
      />

      {/* ================================================================ */}
      {/* US-12 • MATRIZ EJECUTIVA DE INCIDENTES AGRUPADOS                */}
      {/* ================================================================ */}
      <Card id="resumen-incidentes-us12" className="border-slate-800 bg-slate-900/85 overflow-hidden">
        <div className="p-4 border-b border-slate-800 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
          <div>
            <h3 className="text-sm font-bold text-slate-100 flex items-center gap-2">
              <ClipboardCheck className="w-4 h-4 text-purple-400" />
              US-12 · Resumen Ejecutivo de Incidentes Agrupados (Separado del Conteo Bruto)
            </h3>
            <p className="text-xs text-slate-400 mt-0.5">
              Mostrando <strong className="text-slate-200">{filteredGroupedIncidents.length}</strong> de{" "}
              <strong className="text-slate-200">{report.grouped_incidents.length}</strong> incidentes correlacionados
              {activeCategoryFilter ? ` (filtrado por categoría ${activeCategoryFilter})` : " ordenados por prioridad clínica"} · Los paros manuales OPERATOR_STOP se reportan aparte en US-09.
            </p>
          </div>
          {activeCategoryFilter && (
            <Button
              variant="outline"
              size="sm"
              onClick={() => setActiveCategoryFilter("")}
              className="h-7 px-2.5 text-xs gap-1 font-mono self-start sm:self-auto"
            >
              <Filter className="w-3.5 h-3.5 text-cyan-400" /> Ver todos los incidentes
            </Button>
          )}
        </div>

        {filteredGroupedIncidents.length > 0 ? (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs text-slate-300">
              <thead className="bg-slate-950 text-[11px] uppercase text-slate-400 border-b border-slate-800">
                <tr>
                  <th className="px-4 py-2.5">Incidente / Caso</th>
                  <th className="px-4 py-2.5">Categoría</th>
                  <th className="px-4 py-2.5 text-right">Episodios / Eventos</th>
                  <th className="px-4 py-2.5">Ventana Temporal</th>
                  <th className="px-4 py-2.5">Estado &amp; Ref. GE</th>
                  <th className="px-4 py-2.5 text-right">Auditoría</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800/70">
                {filteredGroupedIncidents.map((inc) => (
                  <tr key={inc.id} className="hover:bg-slate-800/40 align-top">
                    <td className="px-4 py-3 max-w-md">
                      <div className="flex flex-wrap items-center gap-1.5 font-mono text-[10px]">
                        <span className="px-1.5 py-0.5 rounded bg-slate-950 text-cyan-300 border border-slate-700 font-bold">
                          {inc.us_ref}
                        </span>
                        <span className="text-slate-400">{inc.id}</span>
                        {inc.exam_series_scan && (
                          <span className="px-1.5 py-0.5 rounded bg-cyan-950 text-cyan-300 border border-cyan-700/40">
                            Scan {inc.exam_series_scan}
                          </span>
                        )}
                      </div>
                      <div className="font-semibold text-slate-100 mt-1">{inc.title}</div>
                      <p className="text-[11px] text-slate-400 mt-0.5 leading-snug">{inc.impact}</p>
                    </td>
                    <td className="px-4 py-3 whitespace-nowrap">
                      <AlarmBadge category={inc.alarm_category} label={inc.alarm_category_label} />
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
                            <Eye className="w-3.5 h-3.5" /> SR..EN
                          </Button>
                        )}
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => openLogsWithParams({ alarm_category: inc.alarm_category })}
                          className="h-7 px-2 text-[11px] text-slate-300 hover:text-cyan-300 gap-1"
                          title="Abrir eventos de esta categoría en el Visor de Logs"
                        >
                          <ExternalLink className="w-3.5 h-3.5" />
                        </Button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <div className="p-6 text-center text-xs text-slate-400 font-mono">
            No existen incidentes agrupados bajo la categoría seleccionada ({activeCategoryFilter}). Haz clic en &ldquo;Ver todos los incidentes&rdquo; o consulta la tabla de conteo bruto (US-04) más abajo.
          </div>
        )}
      </Card>

      {/* Nota Metodológica US-04 */}
      <div className="px-4 py-2.5 rounded-lg bg-slate-900/70 border border-cyan-900/60 text-xs text-slate-300 flex items-start gap-2.5">
        <Info className="w-4 h-4 text-cyan-400 shrink-0 mt-0.5" />
        <span>
          <strong className="text-cyan-300">Nota Metodológica (US-04):</strong>{" "}
          {raw_counts_summary.methodological_note}
        </span>
      </div>

      {/* ================================================================ */}
      {/* CASOS CORRELACIONADOS (US-05, US-06, US-07, US-08)              */}
      {/* ================================================================ */}
      <div id="casos-clinicos" className="grid grid-cols-1 xl:grid-cols-2 gap-5">
        {/* CASO 4 (US-08): PDU / JEDI */}
        <Card className={`p-5 bg-slate-900/80 border-rose-900/60 space-y-4 transition-opacity ${!matchesCategoryFilter("CRITICAL") ? "opacity-45" : ""}`}>
          <div className="flex items-start justify-between gap-3">
            <div>
              <div className="flex items-center gap-2">
                <span className="px-2 py-0.5 rounded bg-rose-950 text-rose-300 border border-rose-700/60 font-mono text-[10px] font-bold">
                  US-08 • CASO 4
                </span>
                <AlarmBadge category="CRITICAL" label="Crítica" />
              </div>
              <h3 className="text-base font-bold text-slate-100 mt-2 flex items-center gap-2">
                <Zap className="w-4 h-4 text-rose-400" />
                Cascada PDU / JEDI / Rotor
              </h3>
            </div>
            <span
              className={`px-2.5 py-1 rounded-lg font-mono text-xs font-bold border ${
                pduJedi.detected
                  ? "bg-rose-950/70 text-rose-200 border-rose-500/60"
                  : "bg-emerald-950/50 text-emerald-300 border-emerald-700/50"
              }`}
            >
              {pduJedi.detected
                ? `${pduJedi.total_episodes} episodio(s) • ${pduJedi.total_cascade_events} eventos`
                : "Sin episodios"}
            </span>
          </div>

          {pduJedi.detected ? (
            <div className="space-y-3">
              {pduJedi.episodes.map((ep) => {
                const steps = [
                  { code: "260100090", name: "KSS Abierto", ok: ep.has_kss_open },
                  { code: "260118236", name: "Bus DC", ok: ep.has_dc_bus_error },
                  { code: "260118238", name: "Gate Supply", ok: ep.has_gate_supply_error },
                  { code: "260118276", name: "HEMIT", ok: ep.has_hemit_error },
                  { code: "260100192", name: "Parada Rotor", ok: ep.has_rotor_stop },
                ]
                return (
                  <div key={ep.episode_id} className="p-3.5 rounded-lg bg-slate-950/80 border border-slate-800 space-y-3">
                    <div className="flex flex-wrap items-center justify-between gap-2 text-xs font-mono">
                      <span className="text-rose-300 font-bold">{ep.episode_id}</span>
                      <span className="text-slate-300">
                        {ep.timestamp_start} → {ep.timestamp_end} ({ep.duration_seconds}s)
                      </span>
                      <span className="px-2 py-0.5 rounded bg-rose-950 text-rose-200 border border-rose-700/50 text-[10px]">
                        {ep.codes_present.length}/5 códigos {ep.complete_cascade ? "(Cascada Completa)" : "(Parcial)"}
                      </span>
                    </div>

                    {/* Línea visual de los 5 eslabones */}
                    <div className="grid grid-cols-2 sm:grid-cols-5 gap-1.5">
                      {steps.map((st) => (
                        <div
                          key={st.code}
                          className={`p-2 rounded border text-center font-mono ${
                            st.ok
                              ? "bg-rose-950/50 border-rose-500/50 text-rose-200"
                              : "bg-slate-900/60 border-slate-800 text-slate-500"
                          }`}
                        >
                          <div className="text-[10px] font-bold">{st.code}</div>
                          <div className="text-[10px] truncate">{st.name}</div>
                        </div>
                      ))}
                    </div>

                    <p className="text-xs text-slate-300 leading-relaxed">{ep.hypothesis}</p>

                    <div className="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-slate-800/80 text-[11px]">
                      <span className="px-2 py-0.5 rounded bg-amber-950/70 text-amber-300 border border-amber-600/40 font-mono">
                        {CONFIRMATION_LABELS[ep.confirmation_status] || ep.confirmation_status}
                      </span>
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => openInspector(`${ep.episode_id} — Cascada PDU / JEDI`, ep.events)}
                        className="h-7 text-xs text-cyan-400 hover:text-cyan-300 gap-1"
                      >
                        <Eye className="w-3.5 h-3.5" /> Ver {ep.events.length} eventos originales
                      </Button>
                    </div>
                  </div>
                )
              })}
            </div>
          ) : (
            <div className="p-4 rounded-lg bg-slate-950/50 border border-slate-800 text-xs text-slate-400 flex items-center gap-2">
              <CheckCircle2 className="w-4 h-4 text-emerald-400" />
              No se detectaron episodios de apertura KSS / cascada JEDI en este archivo.
            </div>
          )}

          <div className="text-[11px] font-mono text-slate-500 flex items-center gap-1.5">
            <BookOpen className="w-3.5 h-3.5 shrink-0" />
            {pduJedi.episodes[0]?.manual_reference || "GE 5866660-8EN, Rev. 30 — PDU KSS / JEDI HVDC / Rotor HEMIT"}
          </div>
        </Card>

        {/* CASO 1 (US-05): MESA / EMBRAGUE */}
        <Card className={`p-5 bg-slate-900/80 border-sky-900/60 space-y-4 transition-opacity ${!matchesCategoryFilter("WARNING") ? "opacity-45" : ""}`}>
          <div className="flex items-start justify-between gap-3">
            <div>
              <div className="flex items-center gap-2">
                <span className="px-2 py-0.5 rounded bg-yellow-950 text-yellow-300 border border-yellow-700/60 font-mono text-[10px] font-bold">
                  US-05 • CASO 1
                </span>
                <AlarmBadge category="WARNING" label="Warning" />
              </div>
              <h3 className="text-base font-bold text-slate-100 mt-2 flex items-center gap-2">
                <BedDouble className="w-4 h-4 text-yellow-400" />
                Recurrencia Mesa / Embrague (Cradle Clutch)
              </h3>
            </div>
            <span
              className={`px-2.5 py-1 rounded-lg font-mono text-xs font-bold border ${
                clutch.detected
                  ? "bg-yellow-950/70 text-yellow-200 border-yellow-500/60"
                  : "bg-emerald-950/50 text-emerald-300 border-emerald-700/50"
              }`}
            >
              {clutch.detected ? `${clutch.percentage_of_total.toFixed(1)}% del log` : "No detectado"}
            </span>
          </div>

          <div className="grid grid-cols-3 gap-2.5 font-mono">
            <div className="p-3 rounded-lg bg-slate-950/80 border border-slate-800">
              <div className="text-[10px] text-slate-500">260134640 (Forward)</div>
              <div className="text-lg font-bold text-yellow-300 mt-0.5">
                {clutch.code_260134640_count.toLocaleString()}
              </div>
            </div>
            <div className="p-3 rounded-lg bg-slate-950/80 border border-slate-800">
              <div className="text-[10px] text-slate-500">260134642 (Reverse)</div>
              <div className="text-lg font-bold text-yellow-300 mt-0.5">
                {clutch.code_260134642_count.toLocaleString()}
              </div>
            </div>
            <div className="p-3 rounded-lg bg-slate-950/80 border border-yellow-800/40">
              <div className="text-[10px] text-slate-400">Total / Canal</div>
              <div className="text-lg font-bold text-slate-100 mt-0.5">
                {clutch.total_clutch_warnings.toLocaleString()}
                <span className="text-xs text-amber-300 ml-1.5">
                  Ch {clutch.channels_detected.join(",") || "—"}
                </span>
              </div>
            </div>
          </div>

          <p className="text-xs text-slate-300 leading-relaxed">{clutch.hypothesis}</p>

          <div className="p-2.5 rounded bg-yellow-950/25 border border-yellow-800/40 text-[11px] text-yellow-200/90">
            <strong>Criterio técnico:</strong> {clutch.methodological_note}
          </div>

          <div className="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-slate-800/80 text-[11px]">
            <span className="px-2 py-0.5 rounded bg-amber-950/70 text-amber-300 border border-amber-600/40 font-mono">
              {CONFIRMATION_LABELS[clutch.confirmation_status] || clutch.confirmation_status}
            </span>
            {clutch.sample_events.length > 0 && (
              <Button
                variant="ghost"
                size="sm"
                onClick={() => openInspector("Caso 1 — Muestra de Eventos Mesa / Embrague", clutch.sample_events)}
                className="h-7 text-xs text-cyan-400 hover:text-cyan-300 gap-1"
              >
                <Eye className="w-3.5 h-3.5" /> Ver eventos muestra ({clutch.sample_events.length})
              </Button>
            )}
          </div>

          <div className="text-[11px] font-mono text-slate-500 flex items-center gap-1.5">
            <BookOpen className="w-3.5 h-3.5 shrink-0" />
            {clutch.manual_reference}
          </div>
        </Card>

        {/* CASO 2 (US-06): FILTRO B / ABORTO */}
        <Card className={`p-5 bg-slate-900/80 border-orange-900/50 space-y-4 transition-opacity ${!matchesCategoryFilter("MAJOR") ? "opacity-45" : ""}`}>
          <div className="flex items-start justify-between gap-3">
            <div>
              <div className="flex items-center gap-2">
                <span className="px-2 py-0.5 rounded bg-orange-950 text-orange-300 border border-orange-700/60 font-mono text-[10px] font-bold">
                  US-06 • CASO 2
                </span>
                <AlarmBadge category="MAJOR" label="Mayor" />
              </div>
              <h3 className="text-base font-bold text-slate-100 mt-2 flex items-center gap-2">
                <Sliders className="w-4 h-4 text-orange-400" />
                Filtro B / Colimador &amp; Aborto de Escaneo
              </h3>
            </div>
            <span
              className={`px-2.5 py-1 rounded-lg font-mono text-xs font-bold border ${
                filterB.detected
                  ? "bg-orange-950/70 text-orange-200 border-orange-500/60"
                  : "bg-slate-800/80 text-slate-300 border-slate-700"
              }`}
            >
              {filterB.detected ? `${filterB.total_episodes} episodio(s)` : "0 episodios en este log"}
            </span>
          </div>

          {filterB.detected ? (
            <div className="space-y-3">
              {filterB.episodes.map((ep) => (
                <div key={ep.episode_id} className="p-3.5 rounded-lg bg-slate-950/80 border border-slate-800 space-y-2.5">
                  <div className="flex flex-wrap items-center justify-between gap-2 text-xs font-mono">
                    <span className="text-orange-300 font-bold">{ep.episode_id}</span>
                    {ep.exam_series_scan && (
                      <span className="px-2 py-0.5 rounded bg-cyan-950 text-cyan-300 border border-cyan-600/40">
                        Scan {ep.exam_series_scan}
                      </span>
                    )}
                    <span className="text-slate-400">{ep.timestamp_start}</span>
                  </div>

                  <div className="grid grid-cols-3 gap-2 font-mono text-xs">
                    <div className="p-2 rounded bg-slate-900 border border-slate-800">
                      <span className="text-[10px] text-slate-500 block">Motor</span>
                      <span className="text-orange-300 font-bold">{ep.motor_position ?? "—"}</span>
                    </div>
                    <div className="p-2 rounded bg-slate-900 border border-slate-800">
                      <span className="text-[10px] text-slate-500 block">Encoder</span>
                      <span className="text-orange-300 font-bold">{ep.encoder_position ?? "—"}</span>
                    </div>
                    <div className="p-2 rounded bg-slate-900 border border-slate-800">
                      <span className="text-[10px] text-slate-500 block">Objetivo (Delta)</span>
                      <span className="text-cyan-300 font-bold">
                        {ep.target_position ?? "—"}
                        {ep.encoder_target_delta !== undefined ? ` (${ep.encoder_target_delta})` : ""}
                      </span>
                    </div>
                  </div>

                  {ep.same_second_tie && (
                    <div className="p-2 rounded bg-amber-950/40 border border-amber-600/40 text-[11px] text-amber-200">
                      <strong>Advertencia de orden temporal:</strong> {ep.ordering_warning}
                    </div>
                  )}

                  <p className="text-xs text-slate-300">{ep.hypothesis}</p>

                  <div className="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-slate-800/80 text-[11px]">
                    <span className="font-mono text-slate-400">Códigos: {ep.codes_present.join(" → ")}</span>
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => openInspector(`${ep.episode_id} — Filtro B / Aborto`, ep.events)}
                      className="h-7 text-xs text-cyan-400 hover:text-cyan-300 gap-1"
                    >
                      <Eye className="w-3.5 h-3.5" /> Ver {ep.events.length} eventos
                    </Button>
                  </div>
                </div>
              ))}
            </div>
          ) : (
            <div className="p-4 rounded-lg bg-slate-950/60 border border-slate-800 space-y-1.5 text-xs text-slate-400">
              <div className="flex items-center gap-2 text-slate-300 font-medium">
                <CheckCircle2 className="w-4 h-4 text-emerald-400" />
                Correlador activo sin eventos de fallo de Filtro B en el archivo actual
              </div>
              <p className="text-[11px] text-slate-500 font-mono">
                Monitorea cadena 260133189 → 260101023 (CCB) → 245043 / 245213 vinculados por Exam/Series/Scan y desfase Motor/Encoder vs Objetivo.
              </p>
            </div>
          )}

          <div className="text-[11px] font-mono text-slate-500 flex items-center gap-1.5">
            <BookOpen className="w-3.5 h-3.5 shrink-0" />
            GE 5866660-8EN, Rev. 30 — Collimator Functional Diagnostic Tests (Filter B / Home Signal)
          </div>
        </Card>

        {/* CASO 3 (US-07): RESERVA DE IMÁGENES */}
        <Card className={`p-5 bg-slate-900/80 border-orange-900/50 space-y-4 transition-opacity ${!matchesCategoryFilter("MAJOR") ? "opacity-45" : ""}`}>
          <div className="flex items-start justify-between gap-3">
            <div>
              <div className="flex items-center gap-2">
                <span className="px-2 py-0.5 rounded bg-orange-950 text-orange-300 border border-orange-700/60 font-mono text-[10px] font-bold">
                  US-07 • CASO 3
                </span>
                <AlarmBadge category="MAJOR" label="Mayor" />
              </div>
              <h3 className="text-base font-bold text-slate-100 mt-2 flex items-center gap-2">
                <HardDrive className="w-4 h-4 text-orange-400" />
                Fallo de Reserva de Imágenes (DMS / scanRx)
              </h3>
            </div>
            <span
              className={`px-2.5 py-1 rounded-lg font-mono text-xs font-bold border ${
                imgAlloc.detected
                  ? "bg-orange-950/70 text-orange-200 border-orange-500/60"
                  : "bg-emerald-950/50 text-emerald-300 border-emerald-700/50"
              }`}
            >
              {imgAlloc.detected
                ? `${imgAlloc.total_episodes} episodios • ${imgAlloc.total_failed_events} eventos`
                : "Sin fallos"}
            </span>
          </div>

          {imgAlloc.detected ? (
            <div className="space-y-3">
              <div className="grid grid-cols-2 gap-2.5 font-mono text-xs">
                <div className="p-3 rounded-lg bg-slate-950/80 border border-slate-800">
                  <span className="text-[10px] text-slate-500 block">Máx. Bytes Solicitados</span>
                  <span className="text-sm font-bold text-rose-300">
                    {formatBytes(imgAlloc.max_requested_bytes)}
                  </span>
                </div>
                <div className="p-3 rounded-lg bg-slate-950/80 border border-slate-800">
                  <span className="text-[10px] text-slate-500 block">Máx. Imágenes Solicitadas</span>
                  <span className="text-sm font-bold text-orange-300">
                    {imgAlloc.max_requested_images.toLocaleString()} imgs (0 asignadas)
                  </span>
                </div>
              </div>

              <div className="space-y-2 max-h-60 overflow-y-auto pr-1">
                {(showAllImgEpisodes ? imgAlloc.episodes : imgAlloc.episodes.slice(0, 4)).map((ep) => (
                  <div
                    key={ep.episode_id}
                    className="p-2.5 rounded-lg bg-slate-950/70 border border-slate-800 flex flex-wrap items-center justify-between gap-2 text-xs font-mono"
                  >
                    <div>
                      <span className="text-orange-300 font-bold mr-2">{ep.episode_id}</span>
                      <span className="text-slate-300">{ep.timestamp_start}</span>
                      <div className="text-[10px] text-slate-400 mt-0.5">
                        {ep.codes_present.join(" → ")} • {formatBytes(ep.requested_bytes)} •{" "}
                        {ep.requested_images ?? "?"} imgs ({ep.allocated_images ?? 0} asig.)
                      </div>
                    </div>
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => openInspector(`${ep.episode_id} — Reserva de Imágenes`, ep.events)}
                      className="h-7 px-2 text-[11px] text-cyan-400 hover:text-cyan-300"
                    >
                      <Eye className="w-3.5 h-3.5 mr-1" /> {ep.events.length} ev
                    </Button>
                  </div>
                ))}
              </div>

              {imgAlloc.episodes.length > 4 && (
                <button
                  type="button"
                  onClick={() => setShowAllImgEpisodes((v) => !v)}
                  className="text-xs font-mono text-cyan-400 hover:text-cyan-300 underline"
                >
                  {showAllImgEpisodes
                    ? "Mostrar menos episodios"
                    : `Ver todos los ${imgAlloc.episodes.length} episodios correlacionados`}
                </button>
              )}

              <div className="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-slate-800/80 text-[11px]">
                <span className="px-2 py-0.5 rounded bg-amber-950/70 text-amber-300 border border-amber-600/40 font-mono">
                  {CONFIRMATION_LABELS[imgAlloc.episodes[0].confirmation_status]}
                </span>
              </div>
            </div>
          ) : (
            <div className="p-4 rounded-lg bg-slate-950/50 border border-slate-800 text-xs text-slate-400 flex items-center gap-2">
              <CheckCircle2 className="w-4 h-4 text-emerald-400" />
              No se registraron fallos de reserva de imágenes (210000441 / 200502003 / 200109012).
            </div>
          )}

          <div className="text-[11px] font-mono text-slate-500 flex items-center gap-1.5">
            <BookOpen className="w-3.5 h-3.5 shrink-0" />
            GE 5866660-8EN, Rev. 30 — Image Management / DMS Storage &amp; Scan Request Allocation
          </div>
        </Card>
      </div>

      {/* ================================================================ */}
      {/* US-09 • CASO 5: CONTROL DE FALSOS POSITIVOS                     */}
      {/* ================================================================ */}
      {falsePos && (
        <Card id="falsos-positivos-us09" className="p-5 bg-slate-900/85 border-emerald-900/60 space-y-5">
          <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-3">
            <div>
              <div className="flex flex-wrap items-center gap-2">
                <span className="px-2 py-0.5 rounded bg-emerald-950 text-emerald-300 border border-emerald-700/60 font-mono text-[10px] font-bold">
                  US-09 • CASO 5
                </span>
                <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-teal-950/80 text-teal-200 border border-teal-600/50 font-mono text-[10px] font-semibold">
                  <ShieldCheck className="w-3 h-3 text-teal-400" /> Control de Falsos Positivos
                </span>
                {falsePos.both_facts_preserved && (
                  <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-emerald-950/90 text-emerald-200 border border-emerald-500/60 font-mono text-[10px] font-bold">
                    <Scale className="w-3 h-3 text-emerald-400" /> Ambos hechos conservados
                  </span>
                )}
              </div>
              <h3 className="text-base font-bold text-slate-100 mt-2 flex items-center gap-2">
                <ShieldCheck className="w-4 h-4 text-emerald-400" />
                Separación de STOP del Operador &amp; Continuidad Clínica ante Avisos de Embrague
              </h3>
              <p className="text-xs text-slate-300 mt-1 leading-relaxed">{falsePos.summary}</p>
            </div>
            <span className="px-2.5 py-1 rounded-lg bg-slate-950 border border-slate-800 font-mono text-[11px] text-emerald-300 self-start shrink-0">
              {falsePos.manual_ref_id || "REF-GE-FALSE-POS"}
            </span>
          </div>

          <div className="grid grid-cols-1 xl:grid-cols-2 gap-5">
            {/* Panel 5A: Paros manuales del operador (OPERATOR_STOP) */}
            <div className="p-4 rounded-xl bg-slate-950/75 border border-slate-800 space-y-3">
              <div className="flex items-center justify-between gap-2">
                <h4 className="text-sm font-bold text-slate-100 flex items-center gap-2">
                  <Hand className="w-4 h-4 text-amber-400" />
                  Paros Manuales del Operador (OPERATOR_STOP)
                </h4>
                <span className="px-2 py-0.5 rounded bg-amber-950/70 text-amber-200 border border-amber-600/40 font-mono text-[10px]">
                  NO fallo de hardware
                </span>
              </div>

              <div className="grid grid-cols-3 gap-2 font-mono text-xs">
                <div className="p-2.5 rounded-lg bg-slate-900 border border-slate-800">
                  <span className="text-[10px] text-slate-500 block">Episodios STOP</span>
                  <span className="text-base font-bold text-amber-300">
                    {falsePos.operator_stop_episodes_count}
                  </span>
                </div>
                <div className="p-2.5 rounded-lg bg-slate-900 border border-slate-800">
                  <span className="text-[10px] text-slate-500 block">Pares 260114056+245279</span>
                  <span className="text-base font-bold text-cyan-300">
                    {falsePos.correlated_operator_stops_count}
                  </span>
                </div>
                <div className="p-2.5 rounded-lg bg-slate-900 border border-slate-800">
                  <span className="text-[10px] text-slate-500 block">Pulsador / Aborto</span>
                  <span className="text-sm font-bold text-slate-200">
                    {falsePos.code_260114056_count} / {falsePos.code_245279_count}
                  </span>
                </div>
              </div>

              {falsePos.operator_stops.length > 0 ? (
                <>
                  <div className="space-y-2 max-h-64 overflow-y-auto pr-1">
                    {(showAllStops ? falsePos.operator_stops : falsePos.operator_stops.slice(0, 6)).map((ep) => (
                      <div
                        key={ep.episode_id}
                        className="p-2.5 rounded-lg bg-slate-900/90 border border-slate-800 flex flex-wrap items-center justify-between gap-2 text-xs font-mono"
                      >
                        <div className="space-y-0.5">
                          <div className="flex flex-wrap items-center gap-2">
                            <span className="text-amber-300 font-bold">{ep.episode_id}</span>
                            <span className="text-slate-300">{ep.timestamp_start}</span>
                            {ep.exam_series_scan && (
                              <span className="px-1.5 py-0.5 rounded bg-cyan-950 text-cyan-300 border border-cyan-700/40 text-[10px]">
                                Scan {ep.exam_series_scan}
                              </span>
                            )}
                          </div>
                          <div className="text-[10px] text-slate-400">
                            {ep.codes_present.join(" + ")} •{" "}
                            <span className={ep.correlated_pair ? "text-emerald-300" : "text-slate-400"}>
                              {ep.correlated_pair ? "Par GSCB + Aborto correlacionado" : "Evento individual"}
                            </span>
                          </div>
                        </div>
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => openInspector(`${ep.episode_id} — STOP Manual del Operador`, ep.events)}
                          className="h-7 px-2 text-[11px] text-cyan-400 hover:text-cyan-300"
                        >
                          <Eye className="w-3.5 h-3.5 mr-1" /> {ep.events.length} ev
                        </Button>
                      </div>
                    ))}
                  </div>
                  {falsePos.operator_stops.length > 6 && (
                    <button
                      type="button"
                      onClick={() => setShowAllStops((v) => !v)}
                      className="text-xs font-mono text-cyan-400 hover:text-cyan-300 underline"
                    >
                      {showAllStops
                        ? "Mostrar menos episodios STOP"
                        : `Ver los ${falsePos.operator_stops.length} episodios OPERATOR_STOP`}
                    </button>
                  )}
                </>
              ) : (
                <div className="p-3 rounded-lg bg-slate-900/60 border border-slate-800 text-xs text-slate-400">
                  Sin episodios de STOP manual del operador (260114056 / 245279) en este log.
                </div>
              )}
            </div>

            {/* Panel 5B: Estudios completados exitosamente pese a avisos de embrague */}
            <div className="p-4 rounded-xl bg-slate-950/75 border border-slate-800 space-y-3">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <h4 className="text-sm font-bold text-slate-100 flex items-center gap-2">
                  <FileCheck2 className="w-4 h-4 text-emerald-400" />
                  Estudios Completados con Éxito (200109110)
                </h4>
                <span className="font-mono text-[10px] text-slate-400">
                  Ventana embrague: -{thresholds.clutch_study_window_seconds}s
                </span>
              </div>

              <div className="grid grid-cols-3 gap-2 font-mono text-xs">
                <div className="p-2.5 rounded-lg bg-slate-900 border border-slate-800">
                  <span className="text-[10px] text-slate-500 block">Estudios OK</span>
                  <span className="text-base font-bold text-emerald-300">
                    {falsePos.completed_studies_count.toLocaleString()}
                  </span>
                </div>
                <div className="p-2.5 rounded-lg bg-slate-900 border border-slate-800">
                  <span className="text-[10px] text-slate-500 block">Imágenes Totales</span>
                  <span className="text-base font-bold text-cyan-300">
                    {falsePos.completed_images_total.toLocaleString()}
                  </span>
                </div>
                <div className="p-2.5 rounded-lg bg-slate-900 border border-slate-800">
                  <span className="text-[10px] text-slate-500 block">Con Embrague Previo</span>
                  <span className="text-base font-bold text-yellow-300">
                    {falsePos.completed_studies_with_nearby_clutch_count.toLocaleString()}
                  </span>
                </div>
              </div>

              {falsePos.completed_studies.length > 0 ? (
                <>
                  <div className="relative">
                    <Search className="w-3.5 h-3.5 text-slate-500 absolute left-2.5 top-2.5" />
                    <Input
                      type="text"
                      placeholder="Buscar por examen (ej. 34965), protocolo o fecha..."
                      value={studySearch}
                      onChange={(e) => setStudySearch(e.target.value)}
                      className="pl-8 bg-slate-900 h-8 text-xs"
                    />
                  </div>
                  <div className="overflow-x-auto max-h-56 overflow-y-auto rounded-lg border border-slate-800">
                    <table className="w-full text-left text-[11px] font-mono text-slate-300">
                      <thead className="sticky top-0 bg-slate-900 text-[10px] uppercase text-slate-400 border-b border-slate-800">
                        <tr>
                          <th className="px-2.5 py-2">Examen</th>
                          <th className="px-2.5 py-2">Cierre</th>
                          <th className="px-2.5 py-2 text-right">Imágenes</th>
                          <th className="px-2.5 py-2 text-right">Avisos Embrague</th>
                          <th className="px-2.5 py-2 text-right">Evidencia</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-slate-800/70">
                        {(showAllStudies ? filteredCompletedStudies : filteredCompletedStudies.slice(0, 8)).map((st, idx) => (
                          <tr key={`${st.exam_number}-${st.epoch}-${idx}`} className="hover:bg-slate-900/70">
                            <td className="px-2.5 py-1.5 font-bold text-emerald-300 whitespace-nowrap">
                              #{st.exam_number}
                              {st.protocol ? <span className="text-slate-500 font-normal ml-1">P{st.protocol}</span> : null}
                            </td>
                            <td className="px-2.5 py-1.5 text-slate-400 whitespace-nowrap">{st.timestamp}</td>
                            <td className="px-2.5 py-1.5 text-right text-cyan-300 font-bold whitespace-nowrap">
                              {st.completed_images} {st.scan_mode ? `(${st.scan_mode})` : ""}
                            </td>
                            <td className="px-2.5 py-1.5 text-right whitespace-nowrap">
                              <span className={st.clutch_warnings_in_window > 0 ? "text-yellow-300 font-bold" : "text-slate-500"}>
                                {st.clutch_warnings_in_window}
                              </span>
                            </td>
                            <td className="px-2.5 py-1.5 text-right">
                              <button
                                type="button"
                                onClick={() => openInspector(`Examen #${st.exam_number} — Estudio Completado (200109110)`, [st.event])}
                                className="inline-flex items-center gap-1 text-cyan-400 hover:text-cyan-300"
                                title="Ver bloque original SR..EN"
                              >
                                <Eye className="w-3.5 h-3.5" />
                              </button>
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                  {filteredCompletedStudies.length > 8 && (
                    <button
                      type="button"
                      onClick={() => setShowAllStudies((v) => !v)}
                      className="text-xs font-mono text-cyan-400 hover:text-cyan-300 underline"
                    >
                      {showAllStudies
                        ? "Mostrar menos estudios"
                        : `Ver todos los ${filteredCompletedStudies.length} estudios completados`}
                    </button>
                  )}
                </>
              ) : (
                <div className="p-3 rounded-lg bg-slate-900/60 border border-slate-800 text-xs text-slate-400">
                  No se detectaron registros de cierre de estudio prospectivo con imágenes (&gt;0) en este archivo.
                </div>
              )}
            </div>
          </div>

          <div className="p-2.5 rounded-lg bg-emerald-950/25 border border-emerald-800/40 text-[11px] text-emerald-200/90">
            <strong>Criterio Anti-Falso Positivo (US-09):</strong> {falsePos.methodological_note}
          </div>

          <div className="text-[11px] font-mono text-slate-500 flex items-center gap-1.5">
            <BookOpen className="w-3.5 h-3.5 shrink-0" />
            {falsePos.manual_reference}
          </div>
        </Card>
      )}

      {/* ================================================================ */}
      {/* TABLA US-04: CONTEO BRUTO EXACTO POR CÓDIGO ERMES               */}
      {/* ================================================================ */}
      <Card id="conteo-bruto-us04" className="border-slate-800 bg-slate-900/80 overflow-hidden">
        <div className="p-4 border-b border-slate-800 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
          <div>
            <h3 className="text-sm font-bold text-slate-100">
              US-04 · Tabla de Conteo Bruto Exacto por Código Ermes ({raw_counts_summary.distinct_codes} códigos distintos)
            </h3>
            <p className="text-xs text-slate-400">
              Total acumulado sin deduplicar: {raw_counts_summary.total_raw_records.toLocaleString()} registros · Mostrando{" "}
              <strong className="text-cyan-300">{filteredRawCodes.length}</strong> de {raw_counts_summary.distinct_codes} códigos
              {activeCategoryFilter ? ` (categoría ${activeCategoryFilter})` : ""}
            </p>
          </div>
          <div className="relative w-full sm:w-72">
            <Search className="w-4 h-4 text-slate-500 absolute left-3 top-2.5" />
            <Input
              type="text"
              placeholder="Filtrar código, host o categoría..."
              value={codeSearch}
              onChange={(e) => setCodeSearch(e.target.value)}
              className="pl-9 bg-slate-950/70 h-9 text-xs"
            />
          </div>
        </div>

        <div className="overflow-x-auto max-h-[420px] overflow-y-auto">
          <table className="w-full text-left text-xs text-slate-300">
            <thead className="sticky top-0 bg-slate-950 text-[11px] uppercase text-slate-400 border-b border-slate-800">
              <tr>
                <th className="px-4 py-2.5">Código Ermes</th>
                <th className="px-4 py-2.5 text-right">Conteo Bruto</th>
                <th className="px-4 py-2.5 text-right">% del Total</th>
                <th className="px-4 py-2.5">Categoría (US-03)</th>
                <th className="px-4 py-2.5">Host / GE Original</th>
                <th className="px-4 py-2.5">Muestra del Mensaje</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60 font-mono">
              {filteredRawCodes.map((row) => (
                <tr key={row.ermes_code} className="hover:bg-slate-800/40">
                  <td className="px-4 py-2 font-bold text-amber-300 whitespace-nowrap">
                    <button
                      type="button"
                      onClick={() => openLogsWithParams({ search: row.ermes_code })}
                      title={`Buscar código ${row.ermes_code} en el Visor de Logs`}
                      className="inline-flex items-center gap-1 hover:text-cyan-300 underline-offset-2 hover:underline"
                    >
                      {row.ermes_code}
                      <ExternalLink className="w-3 h-3 opacity-60" />
                    </button>
                  </td>
                  <td className="px-4 py-2 text-right font-bold text-slate-100 whitespace-nowrap">
                    {row.count.toLocaleString()}
                  </td>
                  <td className="px-4 py-2 text-right text-cyan-300 whitespace-nowrap">
                    {row.percentage.toFixed(2)}%
                  </td>
                  <td className="px-4 py-2 whitespace-nowrap">
                    <AlarmBadge category={row.alarm_category} label={row.alarm_category_label} />
                  </td>
                  <td className="px-4 py-2 whitespace-nowrap text-slate-400">
                    <span className="text-blue-300">{row.primary_host || "-"}</span>
                    {row.original_severity ? ` · ${row.original_severity}` : ""}
                  </td>
                  <td className="px-4 py-2 font-sans text-slate-300 max-w-md truncate" title={row.sample_message}>
                    {row.sample_message || "—"}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </Card>

      {/* ================================================================ */}
      {/* US-10 • BASE DE REFERENCIAS TÉCNICAS GE Y UMBRALES VERSIONADOS  */}
      {/* ================================================================ */}
      {knowledge_base && (
        <Card id="referencias-ge-us10" className="p-5 bg-slate-900/80 border-blue-900/60 space-y-5">
          <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-3 border-b border-slate-800 pb-4">
            <div>
              <div className="flex flex-wrap items-center gap-2">
                <span className="px-2 py-0.5 rounded bg-blue-950 text-blue-300 border border-blue-700/60 font-mono text-[10px] font-bold">
                  US-10 • CATÁLOGO VERSIONADO
                </span>
                <span className="px-2 py-0.5 rounded bg-slate-950 text-cyan-300 border border-slate-700 font-mono text-[10px]">
                  MITF v{knowledge_base.mitf_version} • Ruleset v{knowledge_base.ruleset_version}
                </span>
                <span className="px-2 py-0.5 rounded bg-amber-950/70 text-amber-300 border border-amber-700/50 font-mono text-[10px]">
                  {knowledge_base.primary_manual}
                </span>
              </div>
              <h3 className="text-base font-bold text-slate-100 mt-2 flex items-center gap-2">
                <BookOpen className="w-4 h-4 text-blue-400" />
                Base de Referencias Técnicas GE &amp; Parámetros de Correlación Auditables
              </h3>
              <p className="text-xs text-slate-400 mt-1">
                {knowledge_base.equipment_reference} · {knowledge_base.timezone_policy}
              </p>
            </div>
            <span className="font-mono text-xs text-slate-400 shrink-0">
              {knowledge_base.manual_references.length} referencias • {knowledge_base.threshold_descriptors.length} umbrales activos
            </span>
          </div>

          {/* Parámetros y Ventanas Versionadas */}
          <div className="space-y-2.5">
            <h4 className="text-xs font-bold uppercase tracking-wider text-slate-300 flex items-center gap-1.5">
              <SlidersHorizontal className="w-3.5 h-3.5 text-cyan-400" />
              Parámetros y Ventanas Temporales Registradas en esta Ejecución
            </h4>
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-2.5">
              {knowledge_base.threshold_descriptors.map((td) => (
                <div
                  key={td.key}
                  className="p-3 rounded-lg bg-slate-950/80 border border-slate-800 space-y-1"
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="text-xs font-semibold text-slate-200">{td.label}</span>
                    <span className="px-2 py-0.5 rounded bg-cyan-950/80 text-cyan-300 border border-cyan-700/50 font-mono text-xs font-bold shrink-0">
                      {td.value} {td.unit}
                    </span>
                  </div>
                  <p className="text-[11px] text-slate-400 leading-snug">{td.purpose}</p>
                </div>
              ))}
            </div>
          </div>

          {/* Catálogo Oficial de Referencias Técnicas GE */}
          <div className="space-y-2.5">
            <h4 className="text-xs font-bold uppercase tracking-wider text-slate-300 flex items-center gap-1.5">
              <BookOpen className="w-3.5 h-3.5 text-blue-400" />
              Referencias Oficiales del Manual {knowledge_base.primary_manual}
            </h4>
            <div className="grid grid-cols-1 lg:grid-cols-2 gap-3">
              {knowledge_base.manual_references.map((ref) => (
                <div
                  key={ref.id}
                  className="p-3.5 rounded-lg bg-slate-950/80 border border-slate-800 space-y-2"
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <div className="flex items-center gap-1.5">
                      <span className="px-1.5 py-0.5 rounded bg-blue-950 text-blue-300 border border-blue-800/60 font-mono text-[10px] font-bold">
                        {ref.id}
                      </span>
                      <span className="px-1.5 py-0.5 rounded bg-slate-900 text-slate-300 border border-slate-700 font-mono text-[10px]">
                        {ref.us_ref}
                      </span>
                      <AlarmBadge category={ref.default_alarm_category} />
                    </div>
                    {ref.confirmation_required && (
                      <span className="px-1.5 py-0.5 rounded bg-amber-950/70 text-amber-300 border border-amber-700/40 font-mono text-[10px]">
                        Requiere confirmación física
                      </span>
                    )}
                  </div>
                  <div>
                    <div className="text-xs font-bold text-slate-100">{ref.title}</div>
                    <div className="text-[11px] font-mono text-blue-300/90 mt-0.5">
                      {ref.manual_document} — {ref.section}
                    </div>
                  </div>
                  <div className="flex flex-wrap items-center gap-1.5 font-mono text-[10px]">
                    <span className="text-slate-500">Códigos:</span>
                    {ref.ermes_codes.map((c) => (
                      <span
                        key={c}
                        className="px-1.5 py-0.5 rounded bg-slate-900 text-amber-300 border border-slate-800"
                      >
                        {c}
                      </span>
                    ))}
                  </div>
                  <p className="text-[11px] text-slate-300 leading-relaxed">
                    <strong className="text-slate-200">Impacto:</strong> {ref.impact_summary}
                  </p>
                  <p className="text-[11px] text-slate-400 leading-relaxed">
                    <strong className="text-cyan-300">Guía de verificación:</strong> {ref.verification_guidance}
                  </p>
                </div>
              ))}
            </div>
          </div>

          {/* Reglas Metodológicas */}
          <div className="p-3.5 rounded-lg bg-slate-950/70 border border-slate-800 space-y-1.5">
            <div className="text-xs font-bold text-slate-200">Reglas Metodológicas Vigentes (v{knowledge_base.ruleset_version})</div>
            <ul className="list-disc pl-4 space-y-1 text-[11px] text-slate-400">
              {knowledge_base.methodology_rules.map((rule, idx) => (
                <li key={idx}>{rule}</li>
              ))}
            </ul>
          </div>
        </Card>
      )}

      {/* Modal Inspector de Eventos Vinculados (Trazabilidad Forense) */}
      <Dialog
        open={!!inspectEvents}
        onClose={() => setInspectEvents(null)}
        title={inspectTitle || "Eventos Vinculados"}
        description={`${inspectEvents?.length ?? 0} registros trazados al archivo ${file_meta.filename} (SHA-256: ${file_meta.file_sha256.slice(0, 14)}…)`}
      >
        {inspectEvents && (
          <div className="space-y-3 max-h-[65vh] overflow-y-auto pr-1">
            {inspectEvents.map((ev, idx) => (
              <div
                key={`${ev.sr_id}-${ev.byte_offset}-${idx}`}
                className="p-3 rounded-lg bg-slate-950 border border-slate-800 space-y-2 text-xs font-mono"
              >
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex items-center gap-2">
                    <span className="font-bold text-slate-100">{ev.sr_id}</span>
                    <span className="text-amber-300 font-bold">Ermes {ev.ermes_code}</span>
                    <AlarmBadge category={ev.alarm_category} label={ev.alarm_category_label} />
                  </div>
                  <span className="text-slate-400">
                    {ev.timestamp} (epoch {ev.epoch})
                  </span>
                </div>

                <div className="flex flex-wrap items-center gap-3 text-[11px] text-slate-400">
                  <span>
                    Líneas <strong className="text-slate-200">{ev.line_start}–{ev.line_end}</strong>
                  </span>
                  <span>Offset {ev.byte_offset} B</span>
                  <span>Host: {ev.host}{ev.process ? ` / ${ev.process}` : ""}</span>
                  {ev.exam_series_scan && (
                    <span className="text-cyan-300">Scan: {ev.exam_series_scan}</span>
                  )}
                  {(ev.exception_class || ev.original_severity) && (
                    <span>
                      GE: {[ev.exception_class, ev.original_severity].filter(Boolean).join(" / ")}
                    </span>
                  )}
                </div>

                <div className="p-2 rounded bg-slate-900/80 text-slate-200 font-sans text-xs whitespace-pre-wrap">
                  {ev.message}
                </div>

                {ev.raw_block && (
                  <div>
                    <button
                      type="button"
                      onClick={() => setExpandedRawIdx(expandedRawIdx === idx ? null : idx)}
                      className="inline-flex items-center gap-1 text-[11px] text-cyan-400 hover:text-cyan-300"
                    >
                      <Code2 className="w-3.5 h-3.5" />
                      {expandedRawIdx === idx ? "Ocultar bloque SR..EN" : "Ver bloque original SR..EN"}
                    </button>
                    {expandedRawIdx === idx && (
                      <pre className="mt-1.5 p-2.5 rounded bg-black/80 border border-slate-800 text-[10px] text-slate-300 overflow-x-auto max-h-48 whitespace-pre-wrap">
                        {ev.raw_block}
                      </pre>
                    )}
                  </div>
                )}
              </div>
            ))}
          </div>
        )}
      </Dialog>
    </div>
  )
}

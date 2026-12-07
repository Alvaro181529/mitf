"use client"

import React, { useState, useEffect, useCallback, useMemo } from "react"
import {
  CTDiagnosticReport,
  IncidentEventRef,
  AlarmCategory,
} from "@/types"
import { fetchCTDiagnosticsSummary } from "@/lib/api"
import { useApp } from "@/context/AppContext"
import { Card } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Dialog } from "@/components/ui/dialog"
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
  Layers,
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
        <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-yellow-950/80 text-yellow-200 border border-yellow-500/50 font-mono text-[10px] font-semibold">
          <AlertCircle className="w-3 h-3 text-yellow-400" /> {label || "Warning"}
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
  const { selectedServerId } = useApp()
  const effectiveServerId = serverId ?? selectedServerId ?? undefined

  const [report, setReport] = useState<CTDiagnosticReport | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [copiedHash, setCopiedHash] = useState(false)
  const [codeSearch, setCodeSearch] = useState("")
  const [showAllImgEpisodes, setShowAllImgEpisodes] = useState(false)

  // Modal Inspector de Evidencia / Eventos Vinculados
  const [inspectTitle, setInspectTitle] = useState<string>("")
  const [inspectEvents, setInspectEvents] = useState<IncidentEventRef[] | null>(null)
  const [expandedRawIdx, setExpandedRawIdx] = useState<number | null>(null)

  const loadReport = useCallback(async () => {
    try {
      setLoading(true)
      setError(null)
      const data = await fetchCTDiagnosticsSummary({
        server_id: effectiveServerId,
        top_codes: 0, // traer tabla completa de códigos distintos para US-04
      })
      setReport(data)
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Error cargando diagnóstico CT99")
    } finally {
      setLoading(false)
    }
  }, [effectiveServerId])

  useEffect(() => {
    loadReport()
  }, [loadReport])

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

  const filteredRawCodes = useMemo(() => {
    const list = report?.raw_counts_summary?.code_counts || []
    const q = codeSearch.trim().toLowerCase()
    if (!q) return list
    return list.filter(
      (c) =>
        c.ermes_code.toLowerCase().includes(q) ||
        c.primary_host.toLowerCase().includes(q) ||
        (c.sample_message || "").toLowerCase().includes(q) ||
        c.alarm_category.toLowerCase().includes(q) ||
        c.alarm_category_label.toLowerCase().includes(q)
    )
  }, [report, codeSearch])

  if (loading) {
    return (
      <div className="flex flex-col items-center justify-center p-16 text-slate-400 gap-3">
        <RefreshCw className="h-7 w-7 animate-spin text-cyan-400" />
        <p className="text-sm font-mono">
          Ejecutando conteo bruto (US-04) y correlacionando casos CT99 (US-05..US-08)...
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

  const { file_meta, alarm_summary, raw_counts_summary, cases, thresholds } = report
  const clutch = cases.mesa_embrague
  const filterB = cases.filtro_b_aborto
  const imgAlloc = cases.reserva_imagenes
  const pduJedi = cases.pdu_jedi

  const formatBytes = (bytes?: number) => {
    if (bytes === undefined || bytes === null) return "N/A"
    const mb = bytes / (1024 * 1024)
    return `${bytes.toLocaleString()} B (${mb.toFixed(1)} MB)`
  }

  return (
    <div className="space-y-6">
      {/* Cabecera Ejecutiva + Metadatos de Auditoría */}
      <div className="p-5 rounded-xl border border-slate-800 bg-gradient-to-r from-cyan-950/35 via-slate-900 to-slate-900 space-y-3">
        <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-4">
          <div>
            <h2 className="text-xl font-bold text-slate-100 flex items-center gap-2">
              <Stethoscope className="w-5 h-5 text-cyan-400" />
              Diagnóstico Forense &amp; Correlación de Casos GE CT99 (US-04 a US-08)
            </h2>
            <p className="text-sm text-slate-400 mt-1">
              Conteo bruto exacto sin deduplicación separado de incidentes agrupados · Evidencia numérica y trazabilidad íntegra al log fuente
            </p>
          </div>
          <Button variant="outline" size="sm" onClick={loadReport} disabled={loading} className="gap-1.5 self-start lg:self-auto">
            <RefreshCw className={`w-4 h-4 ${loading ? "animate-spin" : ""}`} />
            Recalcular Diagnóstico
          </Button>
        </div>

        {/* Barra de Trazabilidad Forense */}
        <div className="flex flex-wrap items-center justify-between gap-3 pt-3 border-t border-slate-800/80 text-[11px] font-mono text-slate-300">
          <div className="flex flex-wrap items-center gap-3">
            <span className="inline-flex items-center gap-1.5 text-cyan-300 font-semibold">
              <Fingerprint className="w-3.5 h-3.5" />
              {file_meta.filename}
            </span>
            <button
              type="button"
              onClick={handleCopyHash}
              title={`SHA-256: ${file_meta.file_sha256}`}
              className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-slate-950 border border-slate-700 hover:border-cyan-500/60 transition-colors"
            >
              <span className="text-slate-500">SHA-256:</span>
              <span>{file_meta.file_sha256.slice(0, 16)}…</span>
              {copiedHash ? <Check className="w-3 h-3 text-emerald-400" /> : <Copy className="w-3 h-3 text-slate-500" />}
            </button>
            <span className="inline-flex items-center gap-1.5">
              <Clock className="w-3.5 h-3.5 text-slate-500" />
              {file_meta.first_timestamp} → {file_meta.last_timestamp}
              <span className="px-1.5 py-0.5 rounded bg-amber-950/70 text-amber-300 border border-amber-600/40 text-[10px]">
                TZ sin confirmar
              </span>
            </span>
          </div>
          <div className="flex flex-wrap items-center gap-2 text-slate-400">
            <span className="px-2 py-0.5 rounded bg-slate-950 border border-slate-800">
              Ventana PDU: ±{thresholds.pdu_jedi_window_seconds}s
            </span>
            <span className="px-2 py-0.5 rounded bg-slate-950 border border-slate-800">
              Ventana Reserva: ±{thresholds.image_reservation_window_seconds}s
            </span>
            <span className="px-2 py-0.5 rounded bg-blue-950/60 text-blue-300 border border-blue-800/50">
              MITF v{report.mitf_version}
            </span>
          </div>
        </div>
      </div>

      {/* US-04: Separación explícita Conteo Bruto vs. Incidentes Agrupados + 4 Categorías US-03 */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <Card className="p-4 bg-slate-900/80 border-slate-800">
          <div className="flex items-center justify-between text-xs text-slate-400">
            <span>Conteo Bruto Total (US-04)</span>
            <Database className="w-4 h-4 text-cyan-400" />
          </div>
          <div className="text-2xl font-bold font-mono text-slate-100 mt-1.5">
            {raw_counts_summary.total_raw_records.toLocaleString()}
          </div>
          <div className="text-[11px] font-mono text-cyan-400 mt-1">
            Sin deduplicar • {raw_counts_summary.distinct_codes} códigos distintos
          </div>
        </Card>

        <Card className="p-4 bg-slate-900/80 border-slate-800">
          <div className="flex items-center justify-between text-xs text-slate-400">
            <span>Incidentes Agrupados</span>
            <Layers className="w-4 h-4 text-purple-400" />
          </div>
          <div className="text-2xl font-bold font-mono text-purple-300 mt-1.5">
            {raw_counts_summary.grouped_incidents_count}
          </div>
          <div className="text-[11px] font-mono text-slate-400 mt-1">
            Casos correlacionados (US-05..US-08)
          </div>
        </Card>

        <Card className="p-4 bg-slate-900/80 border-slate-800">
          <div className="flex items-center justify-between text-xs text-slate-400">
            <span>Críticas / Mayores (US-03)</span>
            <AlertOctagon className="w-4 h-4 text-rose-400" />
          </div>
          <div className="flex items-baseline gap-2 mt-1.5 font-mono">
            <span className="text-2xl font-bold text-rose-300">{alarm_summary.critical}</span>
            <span className="text-slate-500">/</span>
            <span className="text-xl font-bold text-orange-300">{alarm_summary.major}</span>
          </div>
          <div className="text-[11px] font-mono text-slate-400 mt-1">
            Críticas (Safe State/PDU) • Mayores (Abort/Reserva)
          </div>
        </Card>

        <Card className="p-4 bg-slate-900/80 border-slate-800">
          <div className="flex items-center justify-between text-xs text-slate-400">
            <span>Menores / Warnings / Info</span>
            <AlertTriangle className="w-4 h-4 text-amber-400" />
          </div>
          <div className="flex items-baseline gap-1.5 mt-1.5 font-mono text-lg font-bold">
            <span className="text-amber-300">{alarm_summary.minor.toLocaleString()}</span>
            <span className="text-slate-600">/</span>
            <span className="text-yellow-300">{alarm_summary.warning.toLocaleString()}</span>
            <span className="text-slate-600">/</span>
            <span className="text-slate-400">{alarm_summary.info.toLocaleString()}</span>
          </div>
          <div className="text-[11px] font-mono text-slate-400 mt-1">
            Total alarmas: {alarm_summary.total_alarms.toLocaleString()}
          </div>
        </Card>
      </div>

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
      <div className="grid grid-cols-1 xl:grid-cols-2 gap-5">
        {/* CASO 4 (US-08): PDU / JEDI */}
        <Card className="p-5 bg-slate-900/80 border-rose-900/60 space-y-4">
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
        <Card className="p-5 bg-slate-900/80 border-yellow-900/50 space-y-4">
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
        <Card className="p-5 bg-slate-900/80 border-orange-900/50 space-y-4">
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
        <Card className="p-5 bg-slate-900/80 border-orange-900/50 space-y-4">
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
      {/* TABLA US-04: CONTEO BRUTO EXACTO POR CÓDIGO ERMES               */}
      {/* ================================================================ */}
      <Card className="border-slate-800 bg-slate-900/80 overflow-hidden">
        <div className="p-4 border-b border-slate-800 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
          <div>
            <h3 className="text-sm font-bold text-slate-100">
              US-04 · Tabla de Conteo Bruto Exacto por Código Ermes ({raw_counts_summary.distinct_codes} códigos distintos)
            </h3>
            <p className="text-xs text-slate-400">
              Total acumulado sin deduplicar: {raw_counts_summary.total_raw_records.toLocaleString()} registros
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
                    {row.ermes_code}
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

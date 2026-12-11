"use client"

import React, { useState, useEffect, useMemo } from "react"
import { LogEntry, IncidentEventRef, FileTraceMeta, AlarmCategory } from "@/types"
import { Dialog } from "@/components/ui/dialog"
import { Button } from "@/components/ui/button"
import {
  AlertOctagon,
  ShieldAlert,
  AlertTriangle,
  AlertCircle,
  Info,
  Fingerprint,
  Clock,
  Stethoscope,
  Code2,
  Copy,
  Check,
  ChevronLeft,
  ChevronRight,
  Hash,
  FileText,
  Filter,
  Wrench,
  Cpu,
  HardDrive,
} from "lucide-react"

export type TraceableEvent = Partial<LogEntry> &
  Partial<IncidentEventRef> & {
    ermes_code: string
    host: string
    severity: string
    message: string
  }

interface TraceabilityExplorerModalProps {
  open: boolean
  onClose: () => void
  title?: string
  events: TraceableEvent[]
  initialIndex?: number
  fileMeta?: FileTraceMeta | null
  fallbackFilename?: string
  onFilterByCode?: (ermesCode: string) => void
  onFilterByExam?: (exam: string) => void
  onAutoFillATREC?: (event: TraceableEvent) => void
}

function renderCategoryPill(category?: AlarmCategory, label?: string) {
  const cat = (category || "").toUpperCase()
  switch (cat) {
    case "CRITICAL":
      return (
        <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-rose-950/90 text-rose-200 border border-rose-500/60 font-mono text-[11px] font-bold">
          <AlertOctagon className="w-3.5 h-3.5 text-rose-400" /> {label || "Crítica"}
        </span>
      )
    case "MAJOR":
      return (
        <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-orange-950/90 text-orange-200 border border-orange-500/60 font-mono text-[11px] font-bold">
          <ShieldAlert className="w-3.5 h-3.5 text-orange-400" /> {label || "Mayor"}
        </span>
      )
    case "MINOR":
      return (
        <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-amber-950/90 text-amber-200 border border-amber-500/50 font-mono text-[11px] font-semibold">
          <AlertTriangle className="w-3.5 h-3.5 text-amber-400" /> {label || "Menor"}
        </span>
      )
    case "WARNING":
      return (
        <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-sky-950/85 text-sky-200 border border-sky-400/55 font-mono text-[11px] font-semibold">
          <AlertCircle className="w-3.5 h-3.5 text-yellow-300" /> {label || "Advertencia"}
        </span>
      )
    default:
      return (
        <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-slate-800/90 text-slate-300 border border-slate-600/60 font-mono text-[11px]">
          <Info className="w-3.5 h-3.5 text-slate-400" /> {label || "Info"}
        </span>
      )
  }
}

function formatBytesReadable(bytes?: number) {
  if (bytes === undefined || bytes === null) return "N/A"
  const mb = bytes / (1024 * 1024)
  return `${bytes.toLocaleString()} B (${mb.toFixed(1)} MB)`
}

interface ExplorerBodyProps {
  events: TraceableEvent[]
  initialIndex: number
  fileMeta?: FileTraceMeta | null
  fallbackFilename?: string
  onClose: () => void
  onFilterByCode?: (ermesCode: string) => void
  onFilterByExam?: (exam: string) => void
  onAutoFillATREC?: (event: TraceableEvent) => void
}

function TraceabilityExplorerBody({
  events,
  initialIndex,
  fileMeta,
  fallbackFilename,
  onClose,
  onFilterByCode,
  onFilterByExam,
  onAutoFillATREC,
}: ExplorerBodyProps) {
  const safeInitial = Math.min(Math.max(0, initialIndex), Math.max(0, events.length - 1))
  const [currentIndex, setCurrentIndex] = useState(safeInitial)
  const [copiedSha, setCopiedSha] = useState(false)
  const [copiedRaw, setCopiedRaw] = useState(false)
  const [copiedJson, setCopiedJson] = useState(false)
  const [rawExpanded, setRawExpanded] = useState(true)
  const [wrapLines, setWrapLines] = useState(true)

  const total = events.length
  const activeIdx = Math.min(Math.max(0, currentIndex), Math.max(0, total - 1))
  const ev = events[activeIdx]

  // Navegación rápida por teclado (← / → / Esc)
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        onClose()
      } else if (e.key === "ArrowLeft" && total > 1) {
        setCurrentIndex((prev) => Math.max(0, prev - 1))
      } else if (e.key === "ArrowRight" && total > 1) {
        setCurrentIndex((prev) => Math.min(total - 1, prev + 1))
      }
    }
    window.addEventListener("keydown", onKeyDown)
    return () => window.removeEventListener("keydown", onKeyDown)
  }, [onClose, total])

  const rawLines = useMemo(() => {
    if (!ev?.raw_block) return []
    const normalized = ev.raw_block.replace(/\r\n/g, "\n")
    const lines = normalized.split("\n")
    // Eliminar última línea vacía si proviene de un salto de línea final
    if (lines.length > 1 && lines[lines.length - 1] === "") {
      lines.pop()
    }
    const baseLine = ev.line_start && ev.line_start > 0 ? ev.line_start : 1
    return lines.map((text, idx) => ({
      lineNo: baseLine + idx,
      text,
      isBoundary: /^(\s*SR\s+\d+|\s*EN\s+\d+)/.test(text),
    }))
  }, [ev])

  if (!ev) return null

  const filename = ev.source_filename || fileMeta?.filename || fallbackFilename || "gesys_ct99.log"
  const sha256 = ev.file_sha256 || fileMeta?.file_sha256 || ""
  const displayTimestamp = ev.timestamp || ev.timestamp_formatted || ev.date || "Sin fecha"
  const examIdentifier = ev.exam_series_scan || ev.exam_number || ""
  const tzUnconfirmed =
    ev.timezone_status === "unconfirmed" ||
    fileMeta?.timezone_status === "unconfirmed" ||
    !ev.timezone_status

  const hasStudyData = Boolean(
    ev.exam_series_scan ||
      ev.exam_number ||
      ev.scan_type ||
      ev.scan_mode ||
      ev.protocol ||
      ev.scan_seq_id ||
      ev.channel ||
      ev.motor_position !== undefined ||
      ev.encoder_position !== undefined ||
      ev.target_position !== undefined ||
      ev.requested_bytes !== undefined ||
      ev.requested_images !== undefined ||
      ev.completed_images !== undefined
  )

  const hasMRIData = Boolean(
    ev.multicoil_channel ||
      ev.multicoil_current ||
      ev.multicoil_mask ||
      ev.prescan_status ||
      ev.successful_scans !== undefined
  )

  const encoderTargetDelta =
    ev.encoder_position !== undefined && ev.target_position !== undefined
      ? ev.encoder_position - ev.target_position
      : null

  const copyText = (value: string, setter: (v: boolean) => void) => {
    if (!value) return
    navigator.clipboard.writeText(value)
    setter(true)
    setTimeout(() => setter(false), 1800)
  }

  return (
    <div className="space-y-4">
      {/* Navegador de eventos vinculados cuando hay más de 1 registro */}
      {total > 1 && (
        <div className="p-2.5 rounded-lg bg-slate-950/90 border border-slate-800 space-y-2">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2 text-xs font-mono text-slate-300">
              <span className="px-2 py-0.5 rounded bg-cyan-950/80 text-cyan-300 border border-cyan-700/50 font-bold">
                Evento {activeIdx + 1} / {total}
              </span>
              <span className="text-slate-500 hidden sm:inline">
                Usa ← / → para recorrer la trazabilidad completa
              </span>
            </div>
            <div className="flex items-center gap-1.5">
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={activeIdx <= 0}
                onClick={() => setCurrentIndex((i) => Math.max(0, i - 1))}
                className="h-7 px-2 text-xs gap-1"
              >
                <ChevronLeft className="w-3.5 h-3.5" /> Anterior
              </Button>
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={activeIdx >= total - 1}
                onClick={() => setCurrentIndex((i) => Math.min(total - 1, i + 1))}
                className="h-7 px-2 text-xs gap-1"
              >
                Siguiente <ChevronRight className="w-3.5 h-3.5" />
              </Button>
            </div>
          </div>

          {total <= 20 && (
            <div className="flex flex-wrap gap-1.5 max-h-20 overflow-y-auto pt-1">
              {events.map((item, idx) => {
                const selected = idx === activeIdx
                return (
                  <button
                    key={`${item.sr_id || idx}-${item.byte_offset ?? idx}-${idx}`}
                    type="button"
                    onClick={() => setCurrentIndex(idx)}
                    className={`px-2 py-0.5 rounded text-[11px] font-mono border transition-colors ${
                      selected
                        ? "bg-cyan-950/90 text-cyan-200 border-cyan-500/70 font-bold"
                        : "bg-slate-900 text-slate-400 border-slate-800 hover:border-slate-600 hover:text-slate-200"
                    }`}
                  >
                    #{idx + 1} {item.sr_id || "Reg"} · {item.ermes_code || "—"}
                  </button>
                )
              })}
            </div>
          )}
        </div>
      )}

      {/* 1. Clasificación MITF (US-03) + Severidad GE Original intacta */}
      <div className="p-3.5 rounded-xl bg-slate-950/90 border border-slate-800 space-y-2.5">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex flex-wrap items-center gap-2">
            <span className="px-2 py-0.5 rounded bg-slate-900 border border-slate-700 font-mono text-xs font-bold text-slate-100">
              {ev.sr_id || "Registro"}
            </span>
            <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-amber-950/70 text-amber-300 border border-amber-700/50 font-mono text-xs font-bold">
              <Hash className="w-3 h-3" />
              Ermes {ev.ermes_code || "N/A"}
            </span>
            {renderCategoryPill(ev.alarm_category, ev.alarm_category_label)}
          </div>

          <div className="flex flex-wrap items-center gap-1.5">
            {onFilterByCode && ev.ermes_code && (
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => {
                  onFilterByCode(ev.ermes_code)
                  onClose()
                }}
                className="h-7 px-2.5 text-[11px] gap-1 border-amber-700/50 text-amber-200 hover:bg-amber-950/50"
              >
                <Filter className="w-3 h-3" /> Filtrar código {ev.ermes_code}
              </Button>
            )}
            {onFilterByExam && examIdentifier && (
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => {
                  onFilterByExam(examIdentifier)
                  onClose()
                }}
                className="h-7 px-2.5 text-[11px] gap-1 border-cyan-700/50 text-cyan-200 hover:bg-cyan-950/50"
              >
                <Stethoscope className="w-3 h-3" /> Filtrar estudio {examIdentifier}
              </Button>
            )}
          </div>
        </div>

        <div className="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-slate-800/80 text-[11px] font-mono text-slate-400">
          <span>
            Severidad GE Original:{" "}
            <strong className="text-slate-100">
              {[ev.exception_class, ev.original_severity || ev.severity].filter(Boolean).join(" / ") ||
                "N/D"}
            </strong>
            {ev.severity_code !== undefined ? ` (código ${ev.severity_code})` : ""}
          </span>
          {ev.alarm_rule_reason && (
            <span className="text-cyan-300" title="Regla determinista aplicada por MITFV2">
              {ev.alarm_rule_reason}
            </span>
          )}
        </div>
      </div>

      {/* 2. Rejilla de Origen del Archivo + Marcas de Tiempo */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-3 text-xs">
        {/* Bloque A: Origen exacto en el archivo fuente */}
        <div className="p-3.5 rounded-xl bg-slate-950/70 border border-slate-800 space-y-2 font-mono">
          <div className="text-[10px] uppercase tracking-wider text-cyan-300 font-bold flex items-center gap-1.5">
            <Fingerprint className="w-3.5 h-3.5" />
            Origen en Archivo Fuente (US-01 / US-13)
          </div>

          <div className="space-y-1.5 text-[11px]">
            <div className="flex items-center justify-between gap-2">
              <span className="text-slate-500">Archivo:</span>
              <span className="text-slate-200 font-semibold truncate">{filename}</span>
            </div>

            <div className="flex items-center justify-between gap-2">
              <span className="text-slate-500">Líneas exactas:</span>
              <span className="text-cyan-300 font-bold">
                {ev.line_start
                  ? `L${ev.line_start} – L${ev.line_end ?? ev.line_start} (${
                      (ev.line_end ?? ev.line_start) - ev.line_start + 1
                    } líns)`
                  : "No indexado"}
              </span>
            </div>

            <div className="flex items-center justify-between gap-2">
              <span className="text-slate-500">Byte Offset / Longitud:</span>
              <span className="text-slate-300">
                {(ev.byte_offset ?? 0).toLocaleString()} B
                {ev.byte_length ? ` · ${ev.byte_length.toLocaleString()} B` : ""}
              </span>
            </div>

            {sha256 && (
              <div className="flex items-center justify-between gap-2 pt-1 border-t border-slate-800/80">
                <span className="text-slate-500 shrink-0">SHA-256:</span>
                <button
                  type="button"
                  onClick={() => copyText(sha256, setCopiedSha)}
                  title={`SHA-256 completo: ${sha256} (clic para copiar)`}
                  className="inline-flex items-center gap-1.5 text-slate-300 hover:text-cyan-300 truncate"
                >
                  <span className="truncate max-w-[190px]">{sha256}</span>
                  {copiedSha ? (
                    <Check className="w-3.5 h-3.5 text-emerald-400 shrink-0" />
                  ) : (
                    <Copy className="w-3.5 h-3.5 text-slate-500 shrink-0" />
                  )}
                </button>
              </div>
            )}
          </div>
        </div>

        {/* Bloque B: Marcas de tiempo + Equipo / Subsistema */}
        <div className="p-3.5 rounded-xl bg-slate-950/70 border border-slate-800 space-y-2 font-mono">
          <div className="text-[10px] uppercase tracking-wider text-blue-300 font-bold flex items-center justify-between gap-1.5">
            <span className="inline-flex items-center gap-1.5">
              <Clock className="w-3.5 h-3.5" />
              Marcas de Tiempo &amp; Subsistema
            </span>
            {tzUnconfirmed && (
              <span
                className="px-1.5 py-0.5 rounded bg-amber-950/70 text-amber-300 border border-amber-600/40 text-[9px] font-normal normal-case"
                title="Horario reportado por el equipo; zona horaria sin confirmar"
              >
                TZ sin confirmar
              </span>
            )}
          </div>

          <div className="space-y-1.5 text-[11px]">
            <div className="flex items-center justify-between gap-2">
              <span className="text-slate-500">Timestamp:</span>
              <span className="text-slate-100 font-semibold">{displayTimestamp}</span>
            </div>

            {ev.timestamp_raw && (
              <div className="flex items-center justify-between gap-2">
                <span className="text-slate-500">Fecha literal GE:</span>
                <span className="text-slate-300 truncate">{ev.timestamp_raw}</span>
              </div>
            )}

            <div className="flex items-center justify-between gap-2">
              <span className="text-slate-500">Epoch / Secuencia:</span>
              <span className="text-slate-300">
                {ev.epoch ?? ev.timestamp_epoch ?? "N/A"}
                {ev.event_seq !== undefined ? ` · seq ${ev.event_seq}` : ""}
              </span>
            </div>

            <div className="flex items-center justify-between gap-2 pt-1 border-t border-slate-800/80">
              <span className="text-slate-500">Host / Proceso:</span>
              <span className="text-blue-300 font-semibold truncate">
                {ev.host || "N/A"}
                {ev.process ? ` / ${ev.process}` : ""}
              </span>
            </div>

            {(ev.system_function || ev.source_file) && (
              <div className="flex flex-col gap-0.5 text-[10px] text-slate-400">
                {ev.system_function && (
                  <div className="truncate" title={ev.system_function}>
                    <span className="text-slate-500">Función:</span> {ev.system_function}
                  </div>
                )}
                {ev.source_file && (
                  <div className="truncate" title={ev.source_file}>
                    <span className="text-slate-500">Módulo GE:</span> {ev.source_file}
                    {ev.source_line ? `:${ev.source_line}` : ""}
                  </div>
                )}
              </div>
            )}
          </div>
        </div>
      </div>

      {/* 3. Datos del Estudio y Evidencia Técnica Extraída (US-02 / US-13) */}
      {hasStudyData && (
        <div className="p-3.5 rounded-xl bg-cyan-950/20 border border-cyan-700/40 space-y-2.5 text-xs font-mono">
          <div className="text-[10px] uppercase tracking-wider text-cyan-300 font-bold flex items-center gap-1.5">
            <Stethoscope className="w-3.5 h-3.5" />
            Datos del Estudio &amp; Evidencia Técnica (US-02)
          </div>

          <div className="grid grid-cols-2 sm:grid-cols-3 gap-2.5">
            {(ev.exam_series_scan || ev.exam_number) && (
              <div className="p-2 rounded-lg bg-slate-950/80 border border-slate-800">
                <span className="text-[10px] text-slate-500 block">Exam / Serie / Scan</span>
                <span className="text-cyan-200 font-bold">
                  {ev.exam_series_scan || `Exam ${ev.exam_number}`}
                </span>
              </div>
            )}
            {ev.scan_type && (
              <div className="p-2 rounded-lg bg-slate-950/80 border border-slate-800">
                <span className="text-[10px] text-slate-500 block">Tipo / Modo Scan</span>
                <span className="text-slate-200 font-semibold">
                  {ev.scan_type}
                  {ev.scan_mode && !ev.scan_type.includes(ev.scan_mode) ? ` (${ev.scan_mode})` : ""}
                </span>
              </div>
            )}
            {ev.protocol && (
              <div className="p-2 rounded-lg bg-slate-950/80 border border-slate-800">
                <span className="text-[10px] text-slate-500 block">Protocolo</span>
                <span className="text-slate-200 font-semibold">{ev.protocol}</span>
              </div>
            )}
            {ev.scan_seq_id && (
              <div className="p-2 rounded-lg bg-slate-950/80 border border-slate-800">
                <span className="text-[10px] text-slate-500 block">Scan Seq ID</span>
                <span className="text-slate-200 font-semibold">{ev.scan_seq_id}</span>
              </div>
            )}
            {ev.channel && (
              <div className="p-2 rounded-lg bg-slate-950/80 border border-amber-800/40">
                <span className="text-[10px] text-slate-500 block">Canal Detectado</span>
                <span className="text-amber-300 font-bold">Canal {ev.channel}</span>
              </div>
            )}
            {(ev.motor_position !== undefined ||
              ev.encoder_position !== undefined ||
              ev.target_position !== undefined) && (
              <div className="p-2 rounded-lg bg-slate-950/80 border border-orange-800/40 sm:col-span-2">
                <span className="text-[10px] text-slate-500 block">
                  Posición Motor / Encoder / Objetivo
                </span>
                <span className="text-orange-300 font-bold">
                  M: {ev.motor_position ?? "—"} · E: {ev.encoder_position ?? "—"} · Obj:{" "}
                  {ev.target_position ?? "—"}
                  {encoderTargetDelta !== null ? ` (Δ ${encoderTargetDelta})` : ""}
                </span>
              </div>
            )}
            {ev.requested_bytes !== undefined && (
              <div className="p-2 rounded-lg bg-slate-950/80 border border-rose-800/40">
                <span className="text-[10px] text-slate-500 block flex items-center gap-1">
                  <HardDrive className="w-3 h-3" /> Bytes Solicitados
                </span>
                <span className="text-rose-300 font-bold">
                  {formatBytesReadable(ev.requested_bytes)}
                </span>
              </div>
            )}
            {ev.requested_images !== undefined && (
              <div className="p-2 rounded-lg bg-slate-950/80 border border-rose-800/40">
                <span className="text-[10px] text-slate-500 block">Reserva de Imágenes</span>
                <span className="text-rose-300 font-bold">
                  {ev.allocated_images ?? 0} asignadas / {ev.requested_images} solicitadas
                </span>
              </div>
            )}
            {ev.completed_images !== undefined && (
              <div className="p-2 rounded-lg bg-slate-950/80 border border-emerald-800/40">
                <span className="text-[10px] text-slate-500 block">Imágenes Completadas</span>
                <span className="text-emerald-300 font-bold">
                  {ev.completed_images} imgs ({ev.scan_mode || "Estudio OK"})
                </span>
              </div>
            )}
          </div>
        </div>
      )}

      {/* 3b. Telemetría MRI y Dispositivo/Serie si están presentes */}
      {(hasMRIData || ev.serial_number || ev.device) && (
        <div className="p-3 rounded-xl bg-purple-950/20 border border-purple-700/40 space-y-2 text-xs font-mono">
          <div className="text-[10px] uppercase tracking-wider text-purple-300 font-bold flex items-center gap-1.5">
            <Cpu className="w-3.5 h-3.5" />
            Hardware &amp; Telemetría Adicional
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-x-4 gap-y-1 text-[11px]">
            {ev.device && (
              <div>
                <span className="text-slate-500">Dispositivo: </span>
                <span className="text-slate-200">{ev.device}</span>
              </div>
            )}
            {ev.serial_number && (
              <div>
                <span className="text-slate-500">N° de Serie: </span>
                <span className="text-slate-200">{ev.serial_number}</span>
              </div>
            )}
            {ev.multicoil_channel && (
              <div>
                <span className="text-slate-500">Canal Multicoil: </span>
                <span className="text-rose-300 font-semibold">{ev.multicoil_channel}</span>
              </div>
            )}
            {ev.multicoil_current && (
              <div>
                <span className="text-slate-500">Corriente Bias: </span>
                <span className="text-rose-300 font-semibold">{ev.multicoil_current}</span>
              </div>
            )}
            {ev.multicoil_mask && (
              <div>
                <span className="text-slate-500">Máscara Fallo: </span>
                <span className="text-amber-300">{ev.multicoil_mask}</span>
              </div>
            )}
            {ev.prescan_status && (
              <div>
                <span className="text-slate-500">Estado Prescan: </span>
                <span className="text-amber-300 font-semibold">{ev.prescan_status}</span>
              </div>
            )}
            {ev.successful_scans !== undefined && (
              <div>
                <span className="text-slate-500">Adquisiciones: </span>
                <span className="text-cyan-300 font-semibold">
                  {ev.successful_scans} OK / {ev.failed_scans ?? 0} Fallos
                </span>
              </div>
            )}
          </div>
        </div>
      )}

      {/* 4. Mensaje completo de diagnóstico */}
      <div className="space-y-1.5">
        <div className="text-[11px] font-semibold text-slate-400 uppercase tracking-wider flex items-center gap-1.5">
          <FileText className="w-3.5 h-3.5 text-slate-400" />
          Mensaje Técnico Parseado
        </div>
        <div className="p-3 rounded-xl bg-slate-950 border border-slate-800 font-mono text-xs text-slate-200 whitespace-pre-wrap max-h-36 overflow-y-auto">
          {ev.message || "Sin mensaje técnico disponible"}
        </div>
      </div>

      {/* 5. Texto Original Íntegro SR..EN con numeración real de línea del archivo fuente */}
      <div className="rounded-xl border border-slate-800 bg-slate-950/90 overflow-hidden">
        <div className="flex flex-wrap items-center justify-between gap-2 px-3.5 py-2 bg-slate-900/90 border-b border-slate-800">
          <button
            type="button"
            onClick={() => setRawExpanded((v) => !v)}
            className="inline-flex items-center gap-1.5 text-xs font-mono font-bold text-cyan-300 hover:text-cyan-200"
          >
            <Code2 className="w-3.5 h-3.5" />
            Texto Original del Archivo ({ev.sr_id || "SR..EN"}
            {ev.line_start ? ` · L${ev.line_start}–${ev.line_end ?? ev.line_start}` : ""})
            <span className="text-[10px] font-normal text-slate-400 ml-1">
              [{rawExpanded ? "ocultar" : "mostrar"}]
            </span>
          </button>

          <div className="flex items-center gap-2">
            {rawLines.length > 0 && (
              <>
                <button
                  type="button"
                  onClick={() => setWrapLines((v) => !v)}
                  className="px-2 py-0.5 rounded bg-slate-950 border border-slate-700 text-[10px] font-mono text-slate-300 hover:border-slate-500"
                >
                  {wrapLines ? "Ajuste: ON" : "Ajuste: OFF"}
                </button>
                <button
                  type="button"
                  onClick={() => copyText(ev.raw_block || "", setCopiedRaw)}
                  className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-slate-950 border border-slate-700 text-[10px] font-mono text-slate-200 hover:border-cyan-500/60"
                >
                  {copiedRaw ? (
                    <Check className="w-3 h-3 text-emerald-400" />
                  ) : (
                    <Copy className="w-3 h-3 text-slate-400" />
                  )}
                  {copiedRaw ? "Bloque copiado" : "Copiar SR..EN"}
                </button>
              </>
            )}
          </div>
        </div>

        {rawExpanded && (
          <div className="max-h-60 overflow-auto bg-black/80 font-mono text-[11px] leading-relaxed">
            {rawLines.length > 0 ? (
              <div className="divide-y divide-slate-900/60">
                {rawLines.map((line) => (
                  <div
                    key={line.lineNo}
                    className={`flex items-start ${
                      line.isBoundary ? "bg-cyan-950/25 text-cyan-200 font-semibold" : "text-slate-300"
                    }`}
                  >
                    <span className="select-none w-16 shrink-0 px-2.5 py-0.5 text-right text-[10px] text-slate-500 bg-slate-950/90 border-r border-slate-800/80">
                      {line.lineNo}
                    </span>
                    <span
                      className={`px-3 py-0.5 flex-1 ${
                        wrapLines ? "whitespace-pre-wrap break-all" : "whitespace-pre"
                      }`}
                    >
                      {line.text === "" ? " " : line.text}
                    </span>
                  </div>
                ))}
              </div>
            ) : (
              <div className="p-3 text-slate-500 text-xs">
                El registro no incluyó un bloque SR..EN sin procesar.
              </div>
            )}
          </div>
        )}
      </div>

      {/* Pie de acciones */}
      <div className="flex flex-col sm:flex-row items-center justify-between gap-2.5 pt-3 border-t border-slate-800">
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={() => copyText(JSON.stringify(ev, null, 2), setCopiedJson)}
          className="w-full sm:w-auto gap-1.5 text-xs"
        >
          {copiedJson ? (
            <Check className="w-3.5 h-3.5 text-emerald-400" />
          ) : (
            <Copy className="w-3.5 h-3.5" />
          )}
          {copiedJson ? "JSON copiado" : "Copiar JSON forense"}
        </Button>

        <div className="flex flex-wrap items-center gap-2 w-full sm:w-auto justify-end">
          {onAutoFillATREC && (
            <Button
              type="button"
              variant="default"
              size="sm"
              onClick={() => onAutoFillATREC(ev)}
              className="w-full sm:w-auto gap-1.5 text-xs bg-blue-600 hover:bg-blue-500 text-white"
            >
              <Wrench className="w-3.5 h-3.5" />
              Auto-completar en ATREC
            </Button>
          )}
          <Button
            type="button"
            variant="secondary"
            size="sm"
            onClick={onClose}
            className="w-full sm:w-auto text-xs"
          >
            Cerrar
          </Button>
        </div>
      </div>
    </div>
  )
}

export function TraceabilityExplorerModal({
  open,
  onClose,
  title,
  events,
  initialIndex = 0,
  fileMeta,
  fallbackFilename,
  onFilterByCode,
  onFilterByExam,
  onAutoFillATREC,
}: TraceabilityExplorerModalProps) {
  const filename = fileMeta?.filename || fallbackFilename || "gesys_ct99.log"
  const shortSha = fileMeta?.file_sha256 ? `${fileMeta.file_sha256.slice(0, 14)}…` : ""
  const description =
    events.length > 1
      ? `Explorador de Trazabilidad US-13 · ${events.length} eventos vinculados en ${filename}${
          shortSha ? ` (SHA-256: ${shortSha})` : ""
        }`
      : `Explorador de Trazabilidad US-13 · ${filename}${shortSha ? ` (SHA-256: ${shortSha})` : ""}`

  // Clave estable para reinicializar el índice activo al abrir un nuevo evento/episodio sin setState en useEffect
  const sessionKey = `${open ? "1" : "0"}-${initialIndex}-${events.length}-${title || ""}-${
    events[initialIndex]?.sr_id || ""
  }-${events[initialIndex]?.byte_offset ?? ""}`

  return (
    <Dialog
      open={open && events.length > 0}
      onClose={onClose}
      title={title || "Explorador de Trazabilidad de Evento"}
      description={description}
      className="max-w-4xl max-h-[92vh] overflow-y-auto"
    >
      <TraceabilityExplorerBody
        key={sessionKey}
        events={events}
        initialIndex={initialIndex}
        fileMeta={fileMeta}
        fallbackFilename={fallbackFilename}
        onClose={onClose}
        onFilterByCode={onFilterByCode}
        onFilterByExam={onFilterByExam}
        onAutoFillATREC={onAutoFillATREC}
      />
    </Dialog>
  )
}

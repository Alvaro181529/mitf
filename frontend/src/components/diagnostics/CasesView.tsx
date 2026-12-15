"use client"

import React, { useMemo, useState } from "react"
import { CTDiagnosticReport, IncidentEventRef } from "@/types"
import { AlarmCategoryFilterValue } from "@/components/AlarmCategoryKPIPanel"
import { AlarmCategoryBadge } from "@/components/ui/AlarmCategoryBadge"
import { PaginationBar } from "@/components/ui/PaginationBar"
import { Card } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { CONFIRMATION_LABELS, formatBytes } from "./shared"
import {
  Search,
  X,
  Zap,
  BedDouble,
  Sliders,
  HardDrive,
  Eye,
  BookOpen,
  CheckCircle2,
} from "lucide-react"

interface CasesViewProps {
  cases: CTDiagnosticReport["cases"]
  onInspect: (title: string, events: IncidentEventRef[]) => void
}

export function CasesView({ cases, onInspect }: CasesViewProps) {
  const clutch = cases.mesa_embrague
  const filterB = cases.filtro_b_aborto
  const imgAlloc = cases.reserva_imagenes
  const pduJedi = cases.pdu_jedi

  const [categoryFilter, setCategoryFilter] = useState<AlarmCategoryFilterValue>("")
  const [caseSearch, setCaseSearch] = useState("")
  const [onlyDetected, setOnlyDetected] = useState(false)
  const [imgEpSearch, setImgEpSearch] = useState("")
  const [imgEpPage, setImgEpPage] = useState(1)
  const [imgEpPageSize, setImgEpPageSize] = useState(5)

  const detectedCount = [
    pduJedi.detected,
    clutch.detected,
    filterB.detected,
    imgAlloc.detected,
  ].filter(Boolean).length

  const filteredImgEpisodes = useMemo(() => {
    const list = imgAlloc.episodes || []
    const q = imgEpSearch.trim().toLowerCase()
    if (!q) return list
    return list.filter(
      (ep) =>
        ep.episode_id.toLowerCase().includes(q) ||
        ep.timestamp_start.toLowerCase().includes(q) ||
        ep.codes_present.some((c) => c.toLowerCase().includes(q)) ||
        (ep.exam_series_scan || "").toLowerCase().includes(q)
    )
  }, [imgAlloc.episodes, imgEpSearch])

  const pagedImgEpisodes = useMemo(() => {
    const totalPages = Math.max(1, Math.ceil(filteredImgEpisodes.length / imgEpPageSize))
    const safePage = Math.min(imgEpPage, totalPages)
    const start = (safePage - 1) * imgEpPageSize
    return filteredImgEpisodes.slice(start, start + imgEpPageSize)
  }, [filteredImgEpisodes, imgEpPage, imgEpPageSize])

  const qCase = caseSearch.trim().toLowerCase()
  const matchCard = (detected: boolean, category: string, searchable: string) => {
    if (onlyDetected && !detected) return false
    if (categoryFilter && category !== categoryFilter) return false
    if (!qCase) return true
    return searchable.toLowerCase().includes(qCase)
  }

  const showPDU = matchCard(
    pduJedi.detected,
    "CRITICAL",
    `caso 4 pdu jedi rotor kss hemit bus dc gate 260100090 260118236 260118238 260118276 260100192 ${pduJedi.episodes
      .map((e) => `${e.episode_id} ${e.hypothesis}`)
      .join(" ")}`
  )
  const showClutch = matchCard(
    clutch.detected,
    "WARNING",
    `caso 1 mesa embrague cradle clutch canal 2 260134640 260134642 ${clutch.hypothesis} ${clutch.manual_reference}`
  )
  const showFilterB = matchCard(
    filterB.detected,
    "MAJOR",
    `caso 2 filtro b colimador aborto escaneo motor encoder ccb 260133189 260101023 245043 245213 ${filterB.episodes
      .map((e) => `${e.episode_id} ${e.exam_series_scan || ""} ${e.hypothesis}`)
      .join(" ")}`
  )
  const showImg = matchCard(
    imgAlloc.detected,
    "MAJOR",
    `caso 3 reserva imagenes dms scanrx espacio 210000441 200502003 200109012 ${imgAlloc.episodes
      .map((e) => `${e.episode_id} ${e.timestamp_start}`)
      .join(" ")}`
  )

  const visibleCount = [showPDU, showClutch, showFilterB, showImg].filter(Boolean).length

  return (
    <div className="space-y-4">
      <Card className="p-4 bg-slate-900/75 border-slate-800 space-y-3">
        <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-3">
          <div className="relative flex-1 max-w-md">
            <Search className="w-4 h-4 text-slate-500 absolute left-3 top-2.5" />
            <Input
              type="text"
              placeholder="Buscar por caso, subsistema, código Ermes o estudio..."
              value={caseSearch}
              onChange={(e) => setCaseSearch(e.target.value)}
              className="pl-9 pr-8 bg-slate-950/70 h-9 text-xs"
            />
            {caseSearch && (
              <button
                type="button"
                onClick={() => setCaseSearch("")}
                title="Limpiar búsqueda"
                className="absolute right-2.5 top-2.5 text-slate-500 hover:text-slate-200"
              >
                <X className="w-4 h-4" />
              </button>
            )}
          </div>

          <div className="flex flex-wrap items-center gap-1.5 font-mono text-[11px]">
            {[
              { key: "" as AlarmCategoryFilterValue, label: "Todas (4)" },
              { key: "CRITICAL" as AlarmCategoryFilterValue, label: "Críticas" },
              { key: "MAJOR" as AlarmCategoryFilterValue, label: "Mayores" },
              { key: "WARNING" as AlarmCategoryFilterValue, label: "Advertencias" },
            ].map((opt) => (
              <button
                key={opt.key || "all"}
                type="button"
                onClick={() => setCategoryFilter(opt.key)}
                className={`px-2.5 py-1 rounded-lg border transition-colors ${
                  categoryFilter === opt.key
                    ? "bg-cyan-950/80 text-cyan-200 border-cyan-500/70"
                    : "bg-slate-950/70 text-slate-400 border-slate-800 hover:border-slate-600"
                }`}
              >
                {opt.label}
              </button>
            ))}
            <button
              type="button"
              onClick={() => setOnlyDetected((v) => !v)}
              className={`px-2.5 py-1 rounded-lg border transition-colors ${
                onlyDetected
                  ? "bg-emerald-950/80 text-emerald-200 border-emerald-500/70"
                  : "bg-slate-950/70 text-slate-400 border-slate-800 hover:border-slate-600"
              }`}
            >
              Solo detectados ({detectedCount})
            </button>
          </div>
        </div>
        <p className="text-[11px] text-slate-400">
          Mostrando <strong className="text-slate-200">{visibleCount}</strong> de 4 casos de referencia · Las hipótesis técnicas mantienen estado explícito de verificación en campo.
        </p>
      </Card>

      {visibleCount === 0 ? (
        <Card className="p-8 bg-slate-900/60 border-slate-800 text-center space-y-3">
          <p className="text-xs text-slate-400 font-mono">
            Ningún caso coincide con los filtros de búsqueda seleccionados.
          </p>
          <Button
            variant="outline"
            size="sm"
            onClick={() => {
              setCaseSearch("")
              setCategoryFilter("")
              setOnlyDetected(false)
            }}
          >
            Restablecer filtros
          </Button>
        </Card>
      ) : (
        <div className="grid grid-cols-1 xl:grid-cols-2 gap-5">
          {/* CASO 4: CASCADA PDU / JEDI */}
          {showPDU && (
            <Card className="p-5 bg-slate-900/80 border-rose-900/60 space-y-4">
              <div className="flex items-start justify-between gap-3">
                <div>
                  <div className="flex items-center gap-2">
                    <span className="px-2 py-0.5 rounded bg-rose-950 text-rose-300 border border-rose-700/60 font-mono text-[10px] font-bold">
                      CASO 4 · SISTEMA ELÉCTRICO
                    </span>
                    <AlarmCategoryBadge category="CRITICAL" label="Crítica" />
                  </div>
                  <h3 className="text-base font-bold text-slate-100 mt-2 flex items-center gap-2">
                    <Zap className="w-4 h-4 text-rose-400" />
                    Cascada Eléctrica PDU / JEDI / Detención de Rotor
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
                    ? `${pduJedi.total_episodes} episodio(s) · ${pduJedi.total_cascade_events} eventos`
                    : "Sin episodios"}
                </span>
              </div>

              {pduJedi.detected ? (
                <div className="space-y-3">
                  {pduJedi.episodes.map((ep) => {
                    const steps = [
                      { code: "260100090", name: "KSS Abierto", ok: ep.has_kss_open },
                      { code: "260118236", name: "Bus DC", ok: ep.has_dc_bus_error },
                      { code: "260118238", name: "Fuente Gate", ok: ep.has_gate_supply_error },
                      { code: "260118276", name: "Error HEMIT", ok: ep.has_hemit_error },
                      { code: "260100192", name: "Paro Rotor", ok: ep.has_rotor_stop },
                    ]
                    return (
                      <div key={ep.episode_id} className="p-3.5 rounded-lg bg-slate-950/80 border border-slate-800 space-y-3">
                        <div className="flex flex-wrap items-center justify-between gap-2 text-xs font-mono">
                          <span className="text-rose-300 font-bold">{ep.episode_id}</span>
                          <span className="text-slate-300">
                            {ep.timestamp_start} → {ep.timestamp_end} ({ep.duration_seconds}s)
                          </span>
                          <span className="px-2 py-0.5 rounded bg-rose-950 text-rose-200 border border-rose-700/50 text-[10px]">
                            {ep.codes_present.length}/5 códigos{" "}
                            {ep.complete_cascade ? "(Secuencia completa)" : "(Secuencia parcial)"}
                          </span>
                        </div>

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
                            onClick={() => onInspect(`${ep.episode_id} — Cascada PDU / JEDI`, ep.events)}
                            className="h-7 text-xs text-cyan-400 hover:text-cyan-300 gap-1"
                          >
                            <Eye className="w-3.5 h-3.5" /> Inspeccionar {ep.events.length} eventos
                          </Button>
                        </div>
                      </div>
                    )
                  })}
                </div>
              ) : (
                <div className="p-4 rounded-lg bg-slate-950/50 border border-slate-800 text-xs text-slate-400 flex items-center gap-2">
                  <CheckCircle2 className="w-4 h-4 text-emerald-400 shrink-0" />
                  No se detectaron episodios de apertura KSS ni cascada eléctrica JEDI en este archivo.
                </div>
              )}

              <div className="text-[11px] font-mono text-slate-500 flex items-center gap-1.5">
                <BookOpen className="w-3.5 h-3.5 shrink-0" />
                {pduJedi.episodes[0]?.manual_reference || "GE 5866660-8EN, Rev. 30 — PDU KSS / JEDI HVDC / Rotor HEMIT"}
              </div>
            </Card>
          )}

          {/* CASO 1: MESA / EMBRAGUE */}
          {showClutch && (
            <Card className="p-5 bg-slate-900/80 border-sky-900/60 space-y-4">
              <div className="flex items-start justify-between gap-3">
                <div>
                  <div className="flex items-center gap-2">
                    <span className="px-2 py-0.5 rounded bg-sky-950 text-sky-300 border border-sky-700/60 font-mono text-[10px] font-bold">
                      CASO 1 · MESA / EMBRAGUE
                    </span>
                    <AlarmCategoryBadge category="WARNING" label="Advertencia" />
                  </div>
                  <h3 className="text-base font-bold text-slate-100 mt-2 flex items-center gap-2">
                    <BedDouble className="w-4 h-4 text-yellow-400" />
                    Recurrencia en Línea de Embrague de Camilla (Cradle Clutch)
                  </h3>
                </div>
                <span
                  className={`px-2.5 py-1 rounded-lg font-mono text-xs font-bold border ${
                    clutch.detected
                      ? "bg-sky-950/70 text-sky-200 border-sky-500/60"
                      : "bg-emerald-950/50 text-emerald-300 border-emerald-700/50"
                  }`}
                >
                  {clutch.detected ? `${clutch.percentage_of_total.toFixed(1)}% del total` : "No detectado"}
                </span>
              </div>

              <div className="grid grid-cols-3 gap-2.5 font-mono">
                <div className="p-3 rounded-lg bg-slate-950/80 border border-slate-800">
                  <div className="text-[10px] text-slate-500">260134640 (Avance)</div>
                  <div className="text-lg font-bold text-sky-300 mt-0.5">
                    {clutch.code_260134640_count.toLocaleString()}
                  </div>
                </div>
                <div className="p-3 rounded-lg bg-slate-950/80 border border-slate-800">
                  <div className="text-[10px] text-slate-500">260134642 (Retroceso)</div>
                  <div className="text-lg font-bold text-sky-300 mt-0.5">
                    {clutch.code_260134642_count.toLocaleString()}
                  </div>
                </div>
                <div className="p-3 rounded-lg bg-slate-950/80 border border-sky-800/40">
                  <div className="text-[10px] text-slate-400">Total / Canal</div>
                  <div className="text-lg font-bold text-slate-100 mt-0.5">
                    {clutch.total_clutch_warnings.toLocaleString()}
                    <span className="text-xs text-yellow-300 ml-1.5">
                      Canal {clutch.channels_detected.join(",") || "—"}
                    </span>
                  </div>
                </div>
              </div>

              <p className="text-xs text-slate-300 leading-relaxed">{clutch.hypothesis}</p>

              <div className="p-2.5 rounded-lg bg-sky-950/25 border border-sky-800/40 text-[11px] text-sky-200/90 leading-relaxed">
                <strong>Criterio de interpretación:</strong> {clutch.methodological_note}
              </div>

              <div className="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-slate-800/80 text-[11px]">
                <span className="px-2 py-0.5 rounded bg-amber-950/70 text-amber-300 border border-amber-600/40 font-mono">
                  {CONFIRMATION_LABELS[clutch.confirmation_status] || clutch.confirmation_status}
                </span>
                {clutch.sample_events.length > 0 && (
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() => onInspect("Caso 1 — Muestra de Eventos Mesa / Embrague", clutch.sample_events)}
                    className="h-7 text-xs text-cyan-400 hover:text-cyan-300 gap-1"
                  >
                    <Eye className="w-3.5 h-3.5" /> Inspeccionar muestra ({clutch.sample_events.length})
                  </Button>
                )}
              </div>

              <div className="text-[11px] font-mono text-slate-500 flex items-center gap-1.5">
                <BookOpen className="w-3.5 h-3.5 shrink-0" />
                {clutch.manual_reference}
              </div>
            </Card>
          )}

          {/* CASO 2: FILTRO B / ABORTO */}
          {showFilterB && (
            <Card className="p-5 bg-slate-900/80 border-orange-900/50 space-y-4">
              <div className="flex items-start justify-between gap-3">
                <div>
                  <div className="flex items-center gap-2">
                    <span className="px-2 py-0.5 rounded bg-orange-950 text-orange-300 border border-orange-700/60 font-mono text-[10px] font-bold">
                      CASO 2 · COLIMADOR
                    </span>
                    <AlarmCategoryBadge category="MAJOR" label="Mayor" />
                  </div>
                  <h3 className="text-base font-bold text-slate-100 mt-2 flex items-center gap-2">
                    <Sliders className="w-4 h-4 text-orange-400" />
                    Filtro B / Colimador e Interrupción de Escaneo
                  </h3>
                </div>
                <span
                  className={`px-2.5 py-1 rounded-lg font-mono text-xs font-bold border ${
                    filterB.detected
                      ? "bg-orange-950/70 text-orange-200 border-orange-500/60"
                      : "bg-slate-800/80 text-slate-300 border-slate-700"
                  }`}
                >
                  {filterB.detected ? `${filterB.total_episodes} episodio(s)` : "0 episodios en este archivo"}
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
                            Estudio {ep.exam_series_scan}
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
                          <strong>Advertencia de coincidencia temporal:</strong> {ep.ordering_warning}
                        </div>
                      )}

                      <p className="text-xs text-slate-300">{ep.hypothesis}</p>

                      <div className="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-slate-800/80 text-[11px]">
                        <span className="font-mono text-slate-400">Códigos: {ep.codes_present.join(" → ")}</span>
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => onInspect(`${ep.episode_id} — Filtro B / Interrupción`, ep.events)}
                          className="h-7 text-xs text-cyan-400 hover:text-cyan-300 gap-1"
                        >
                          <Eye className="w-3.5 h-3.5" /> Inspeccionar {ep.events.length} eventos
                        </Button>
                      </div>
                    </div>
                  ))}
                </div>
              ) : (
                <div className="p-4 rounded-lg bg-slate-950/60 border border-slate-800 space-y-1.5 text-xs text-slate-400">
                  <div className="flex items-center gap-2 text-slate-300 font-medium">
                    <CheckCircle2 className="w-4 h-4 text-emerald-400 shrink-0" />
                    Correlador activo sin eventos de fallo de Filtro B en el archivo actual
                  </div>
                  <p className="text-[11px] text-slate-500 font-mono leading-relaxed">
                    Supervisa la secuencia 260133189 → 260101023 (CCB) → 245043 / 245213 correlacionada por Examen/Serie/Escaneo y desviación entre Motor, Encoder y Objetivo.
                  </p>
                </div>
              )}

              <div className="text-[11px] font-mono text-slate-500 flex items-center gap-1.5">
                <BookOpen className="w-3.5 h-3.5 shrink-0" />
                GE 5866660-8EN, Rev. 30 — Collimator Functional Diagnostic Tests (Filter B / Home Signal)
              </div>
            </Card>
          )}

          {/* CASO 3: RESERVA DE IMÁGENES */}
          {showImg && (
            <Card className="p-5 bg-slate-900/80 border-orange-900/50 space-y-4">
              <div className="flex items-start justify-between gap-3">
                <div>
                  <div className="flex items-center gap-2">
                    <span className="px-2 py-0.5 rounded bg-orange-950 text-orange-300 border border-orange-700/60 font-mono text-[10px] font-bold">
                      CASO 3 · ALMACENAMIENTO / DMS
                    </span>
                    <AlarmCategoryBadge category="MAJOR" label="Mayor" />
                  </div>
                  <h3 className="text-base font-bold text-slate-100 mt-2 flex items-center gap-2">
                    <HardDrive className="w-4 h-4 text-orange-400" />
                    Fallo en Reserva de Espacio de Imágenes (DMS / scanRx)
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
                    ? `${imgAlloc.total_episodes} episodios · ${imgAlloc.total_failed_events} eventos`
                    : "Sin fallos"}
                </span>
              </div>

              {imgAlloc.detected ? (
                <div className="space-y-3">
                  <div className="grid grid-cols-2 gap-2.5 font-mono text-xs">
                    <div className="p-3 rounded-lg bg-slate-950/80 border border-slate-800">
                      <span className="text-[10px] text-slate-500 block">Máximo Solicitado</span>
                      <span className="text-sm font-bold text-rose-300">
                        {formatBytes(imgAlloc.max_requested_bytes)}
                      </span>
                    </div>
                    <div className="p-3 rounded-lg bg-slate-950/80 border border-slate-800">
                      <span className="text-[10px] text-slate-500 block">Imágenes No Asignadas</span>
                      <span className="text-sm font-bold text-orange-300">
                        {imgAlloc.max_requested_images.toLocaleString()} imgs (0 asignadas)
                      </span>
                    </div>
                  </div>

                  <div className="relative">
                    <Search className="w-3.5 h-3.5 text-slate-500 absolute left-2.5 top-2.5" />
                    <Input
                      type="text"
                      placeholder="Buscar episodio por ID, fecha o código..."
                      value={imgEpSearch}
                      onChange={(e) => {
                        setImgEpSearch(e.target.value)
                        setImgEpPage(1)
                      }}
                      className="pl-8 pr-7 bg-slate-950/90 h-8 text-xs"
                    />
                    {imgEpSearch && (
                      <button
                        type="button"
                        onClick={() => {
                          setImgEpSearch("")
                          setImgEpPage(1)
                        }}
                        className="absolute right-2 top-2 text-slate-500 hover:text-slate-200"
                      >
                        <X className="w-3.5 h-3.5" />
                      </button>
                    )}
                  </div>

                  {pagedImgEpisodes.length > 0 ? (
                    <div className="space-y-2">
                      {pagedImgEpisodes.map((ep) => (
                        <div
                          key={ep.episode_id}
                          className="p-2.5 rounded-lg bg-slate-950/70 border border-slate-800 flex flex-wrap items-center justify-between gap-2 text-xs font-mono"
                        >
                          <div>
                            <span className="text-orange-300 font-bold mr-2">{ep.episode_id}</span>
                            <span className="text-slate-300">{ep.timestamp_start}</span>
                            <div className="text-[10px] text-slate-400 mt-0.5">
                              {ep.codes_present.join(" → ")} · {formatBytes(ep.requested_bytes)} ·{" "}
                              {ep.requested_images ?? "?"} imgs ({ep.allocated_images ?? 0} asig.)
                            </div>
                          </div>
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => onInspect(`${ep.episode_id} — Reserva de Imágenes`, ep.events)}
                            className="h-7 px-2 text-[11px] text-cyan-400 hover:text-cyan-300"
                          >
                            <Eye className="w-3.5 h-3.5 mr-1" /> {ep.events.length} ev.
                          </Button>
                        </div>
                      ))}
                    </div>
                  ) : (
                    <div className="p-3 rounded-lg bg-slate-950/60 border border-slate-800 text-xs text-slate-400 text-center">
                      No hay episodios que coincidan con &ldquo;{imgEpSearch}&rdquo;.
                    </div>
                  )}

                  <PaginationBar
                    totalItems={filteredImgEpisodes.length}
                    currentPage={imgEpPage}
                    pageSize={imgEpPageSize}
                    pageSizeOptions={[5, 10, 25]}
                    itemLabel="episodios"
                    compact
                    onPageChange={setImgEpPage}
                    onPageSizeChange={(sz) => {
                      setImgEpPageSize(sz)
                      setImgEpPage(1)
                    }}
                  />

                  <div className="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-slate-800/80 text-[11px]">
                    <span className="px-2 py-0.5 rounded bg-amber-950/70 text-amber-300 border border-amber-600/40 font-mono">
                      {CONFIRMATION_LABELS[imgAlloc.episodes[0].confirmation_status]}
                    </span>
                  </div>
                </div>
              ) : (
                <div className="p-4 rounded-lg bg-slate-950/50 border border-slate-800 text-xs text-slate-400 flex items-center gap-2">
                  <CheckCircle2 className="w-4 h-4 text-emerald-400 shrink-0" />
                  No se registraron fallos de reserva de espacio de imágenes (210000441 / 200502003 / 200109012).
                </div>
              )}

              <div className="text-[11px] font-mono text-slate-500 flex items-center gap-1.5">
                <BookOpen className="w-3.5 h-3.5 shrink-0" />
                GE 5866660-8EN, Rev. 30 — Image Management / DMS Storage &amp; Scan Request Allocation
              </div>
            </Card>
          )}
        </div>
      )}
    </div>
  )
}

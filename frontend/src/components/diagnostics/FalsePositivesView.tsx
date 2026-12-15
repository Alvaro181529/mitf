"use client"

import React, { useMemo, useState } from "react"
import {
  CTDiagnosticThresholds,
  FalsePositiveControl,
  IncidentEventRef,
} from "@/types"
import { PaginationBar } from "@/components/ui/PaginationBar"
import { Card } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Input, Select } from "@/components/ui/input"
import {
  ShieldCheck,
  Scale,
  Hand,
  FileCheck2,
  Search,
  X,
  Eye,
  BookOpen,
} from "lucide-react"

interface FalsePositivesViewProps {
  falsePos: FalsePositiveControl
  thresholds: CTDiagnosticThresholds
  onInspect: (title: string, events: IncidentEventRef[]) => void
}

export function FalsePositivesView({
  falsePos,
  thresholds,
  onInspect,
}: FalsePositivesViewProps) {
  const [stopSearch, setStopSearch] = useState("")
  const [stopTypeFilter, setStopTypeFilter] = useState<"all" | "correlated" | "single">("all")
  const [stopPage, setStopPage] = useState(1)
  const [stopPageSize, setStopPageSize] = useState(10)

  const [studySearch, setStudySearch] = useState("")
  const [studyClutchFilter, setStudyClutchFilter] = useState<
    "all" | "with_clutch" | "without_clutch"
  >("all")
  const [studyPage, setStudyPage] = useState(1)
  const [studyPageSize, setStudyPageSize] = useState(10)

  const filteredStops = useMemo(() => {
    const q = stopSearch.trim().toLowerCase()
    return falsePos.operator_stops.filter((ep) => {
      if (stopTypeFilter === "correlated" && !ep.correlated_pair) return false
      if (stopTypeFilter === "single" && ep.correlated_pair) return false
      if (!q) return true
      return (
        ep.episode_id.toLowerCase().includes(q) ||
        ep.timestamp_start.toLowerCase().includes(q) ||
        (ep.exam_series_scan || "").toLowerCase().includes(q) ||
        ep.codes_present.some((c) => c.toLowerCase().includes(q))
      )
    })
  }, [falsePos.operator_stops, stopSearch, stopTypeFilter])

  const pagedStops = useMemo(() => {
    const totalPages = Math.max(1, Math.ceil(filteredStops.length / stopPageSize))
    const safePage = Math.min(stopPage, totalPages)
    const start = (safePage - 1) * stopPageSize
    return filteredStops.slice(start, start + stopPageSize)
  }, [filteredStops, stopPage, stopPageSize])

  const filteredStudies = useMemo(() => {
    const q = studySearch.trim().toLowerCase()
    return falsePos.completed_studies.filter((st) => {
      if (studyClutchFilter === "with_clutch" && st.clutch_warnings_in_window <= 0) return false
      if (studyClutchFilter === "without_clutch" && st.clutch_warnings_in_window > 0) return false
      if (!q) return true
      return (
        st.exam_number.toLowerCase().includes(q) ||
        (st.protocol || "").toLowerCase().includes(q) ||
        (st.scan_mode || "").toLowerCase().includes(q) ||
        (st.timestamp || "").toLowerCase().includes(q)
      )
    })
  }, [falsePos.completed_studies, studySearch, studyClutchFilter])

  const pagedStudies = useMemo(() => {
    const totalPages = Math.max(1, Math.ceil(filteredStudies.length / studyPageSize))
    const safePage = Math.min(studyPage, totalPages)
    const start = (safePage - 1) * studyPageSize
    return filteredStudies.slice(start, start + studyPageSize)
  }, [filteredStudies, studyPage, studyPageSize])

  return (
    <Card className="p-5 bg-slate-900/85 border-emerald-900/60 space-y-5">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-3">
        <div>
          <div className="flex flex-wrap items-center gap-2">
            <span className="px-2 py-0.5 rounded bg-emerald-950 text-emerald-300 border border-emerald-700/60 font-mono text-[10px] font-bold">
              CASO 5 · VALIDACIÓN CLÍNICA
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
            Separación de Paros del Operador y Continuidad Clínica ante Avisos de Embrague
          </h3>
          <p className="text-xs text-slate-300 mt-1 leading-relaxed">{falsePos.summary}</p>
        </div>
        <span className="px-2.5 py-1 rounded-lg bg-slate-950 border border-slate-800 font-mono text-[11px] text-emerald-300 self-start shrink-0">
          {falsePos.manual_ref_id || "REF-GE-FALSE-POS"}
        </span>
      </div>

      <div className="grid grid-cols-1 xl:grid-cols-2 gap-5">
        {/* Panel 5A: Paros manuales del operador */}
        <div className="p-4 rounded-xl bg-slate-950/75 border border-slate-800 space-y-3">
          <div className="flex items-center justify-between gap-2">
            <h4 className="text-sm font-bold text-slate-100 flex items-center gap-2">
              <Hand className="w-4 h-4 text-amber-400" />
              Paros Manuales del Operador (OPERATOR_STOP)
            </h4>
            <span className="px-2 py-0.5 rounded bg-amber-950/70 text-amber-200 border border-amber-600/40 font-mono text-[10px]">
              No es fallo de hardware
            </span>
          </div>

          <div className="grid grid-cols-3 gap-2 font-mono text-xs">
            <div className="p-2.5 rounded-lg bg-slate-900 border border-slate-800">
              <span className="text-[10px] text-slate-500 block">Episodios de Paro</span>
              <span className="text-base font-bold text-amber-300">
                {falsePos.operator_stop_episodes_count}
              </span>
            </div>
            <div className="p-2.5 rounded-lg bg-slate-900 border border-slate-800">
              <span className="text-[10px] text-slate-500 block">Pares Correlacionados</span>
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
              <div className="flex flex-col sm:flex-row gap-2">
                <div className="relative flex-1">
                  <Search className="w-3.5 h-3.5 text-slate-500 absolute left-2.5 top-2.5" />
                  <Input
                    type="text"
                    placeholder="Buscar por episodio, fecha, estudio o código..."
                    value={stopSearch}
                    onChange={(e) => {
                      setStopSearch(e.target.value)
                      setStopPage(1)
                    }}
                    className="pl-8 pr-7 bg-slate-900 h-8 text-xs"
                  />
                  {stopSearch && (
                    <button
                      type="button"
                      onClick={() => {
                        setStopSearch("")
                        setStopPage(1)
                      }}
                      className="absolute right-2 top-2 text-slate-500 hover:text-slate-200"
                    >
                      <X className="w-3.5 h-3.5" />
                    </button>
                  )}
                </div>
                <Select
                  value={stopTypeFilter}
                  onChange={(e) => {
                    setStopTypeFilter(e.target.value as "all" | "correlated" | "single")
                    setStopPage(1)
                  }}
                  aria-label="Filtrar tipo de paro manual"
                  className="bg-slate-900 h-8 text-xs sm:w-44"
                >
                  <option value="all">Todos ({falsePos.operator_stops.length})</option>
                  <option value="correlated">Pares confirmados</option>
                  <option value="single">Eventos individuales</option>
                </Select>
              </div>

              {pagedStops.length > 0 ? (
                <div className="space-y-2">
                  {pagedStops.map((ep) => (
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
                              Estudio {ep.exam_series_scan}
                            </span>
                          )}
                        </div>
                        <div className="text-[10px] text-slate-400">
                          {ep.codes_present.join(" + ")} ·{" "}
                          <span className={ep.correlated_pair ? "text-emerald-300" : "text-slate-400"}>
                            {ep.correlated_pair ? "Par pulsador GSCB + aborto confirmado" : "Evento individual"}
                          </span>
                        </div>
                      </div>
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => onInspect(`${ep.episode_id} — Paro Manual del Operador`, ep.events)}
                        className="h-7 px-2 text-[11px] text-cyan-400 hover:text-cyan-300"
                      >
                        <Eye className="w-3.5 h-3.5 mr-1" /> {ep.events.length} ev.
                      </Button>
                    </div>
                  ))}
                </div>
              ) : (
                <div className="p-4 rounded-lg bg-slate-900/60 border border-slate-800 text-xs text-slate-400 text-center">
                  No se encontraron paros manuales con el filtro aplicado.
                </div>
              )}

              <PaginationBar
                totalItems={filteredStops.length}
                currentPage={stopPage}
                pageSize={stopPageSize}
                pageSizeOptions={[10, 25, 50]}
                itemLabel="paros"
                compact
                onPageChange={setStopPage}
                onPageSizeChange={(sz) => {
                  setStopPageSize(sz)
                  setStopPage(1)
                }}
              />
            </>
          ) : (
            <div className="p-3 rounded-lg bg-slate-900/60 border border-slate-800 text-xs text-slate-400">
              No se detectaron paros manuales del operador (260114056 / 245279) en este archivo.
            </div>
          )}
        </div>

        {/* Panel 5B: Estudios completados exitosamente */}
        <div className="p-4 rounded-xl bg-slate-950/75 border border-slate-800 space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <h4 className="text-sm font-bold text-slate-100 flex items-center gap-2">
              <FileCheck2 className="w-4 h-4 text-emerald-400" />
              Estudios Finalizados con Éxito (Código 200109110)
            </h4>
            <span className="font-mono text-[10px] text-slate-400">
              Ventana previa de embrague: {thresholds.clutch_study_window_seconds}s
            </span>
          </div>

          <div className="grid grid-cols-3 gap-2 font-mono text-xs">
            <div className="p-2.5 rounded-lg bg-slate-900 border border-slate-800">
              <span className="text-[10px] text-slate-500 block">Estudios Exitosos</span>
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
              <span className="text-[10px] text-slate-500 block">Con Avisos Previos</span>
              <span className="text-base font-bold text-yellow-300">
                {falsePos.completed_studies_with_nearby_clutch_count.toLocaleString()}
              </span>
            </div>
          </div>

          {falsePos.completed_studies.length > 0 ? (
            <>
              <div className="flex flex-col sm:flex-row gap-2">
                <div className="relative flex-1">
                  <Search className="w-3.5 h-3.5 text-slate-500 absolute left-2.5 top-2.5" />
                  <Input
                    type="text"
                    placeholder="Buscar por número de examen, protocolo o fecha..."
                    value={studySearch}
                    onChange={(e) => {
                      setStudySearch(e.target.value)
                      setStudyPage(1)
                    }}
                    className="pl-8 pr-7 bg-slate-900 h-8 text-xs"
                  />
                  {studySearch && (
                    <button
                      type="button"
                      onClick={() => {
                        setStudySearch("")
                        setStudyPage(1)
                      }}
                      className="absolute right-2 top-2 text-slate-500 hover:text-slate-200"
                    >
                      <X className="w-3.5 h-3.5" />
                    </button>
                  )}
                </div>
                <Select
                  value={studyClutchFilter}
                  onChange={(e) => {
                    setStudyClutchFilter(
                      e.target.value as "all" | "with_clutch" | "without_clutch"
                    )
                    setStudyPage(1)
                  }}
                  aria-label="Filtrar estudios por avisos de embrague"
                  className="bg-slate-900 h-8 text-xs sm:w-44"
                >
                  <option value="all">Todos ({falsePos.completed_studies.length})</option>
                  <option value="with_clutch">Con avisos previos</option>
                  <option value="without_clutch">Sin avisos previos</option>
                </Select>
              </div>

              {pagedStudies.length > 0 ? (
                <div className="overflow-x-auto rounded-lg border border-slate-800">
                  <table className="w-full text-left text-[11px] font-mono text-slate-300">
                    <thead className="bg-slate-900 text-[10px] uppercase text-slate-400 border-b border-slate-800">
                      <tr>
                        <th className="px-2.5 py-2">Examen</th>
                        <th className="px-2.5 py-2">Finalización</th>
                        <th className="px-2.5 py-2 text-right">Imágenes</th>
                        <th className="px-2.5 py-2 text-right">Avisos Embrague</th>
                        <th className="px-2.5 py-2 text-right">Evidencia</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-800/70">
                      {pagedStudies.map((st, idx) => (
                        <tr key={`${st.exam_number}-${st.epoch}-${idx}`} className="hover:bg-slate-900/70">
                          <td className="px-2.5 py-1.5 font-bold text-emerald-300 whitespace-nowrap">
                            #{st.exam_number}
                            {st.protocol ? (
                              <span className="text-slate-500 font-normal ml-1">P{st.protocol}</span>
                            ) : null}
                          </td>
                          <td className="px-2.5 py-1.5 text-slate-400 whitespace-nowrap">{st.timestamp}</td>
                          <td className="px-2.5 py-1.5 text-right text-cyan-300 font-bold whitespace-nowrap">
                            {st.completed_images} {st.scan_mode ? `(${st.scan_mode})` : ""}
                          </td>
                          <td className="px-2.5 py-1.5 text-right whitespace-nowrap">
                            <span
                              className={
                                st.clutch_warnings_in_window > 0
                                  ? "text-yellow-300 font-bold"
                                  : "text-slate-500"
                              }
                            >
                              {st.clutch_warnings_in_window}
                            </span>
                          </td>
                          <td className="px-2.5 py-1.5 text-right">
                            <button
                              type="button"
                              onClick={() =>
                                onInspect(
                                  `Examen #${st.exam_number} — Estudio Completado (200109110)`,
                                  [st.event]
                                )
                              }
                              className="inline-flex items-center gap-1 text-cyan-400 hover:text-cyan-300"
                              title="Inspeccionar registro original SR..EN"
                            >
                              <Eye className="w-3.5 h-3.5" />
                            </button>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              ) : (
                <div className="p-4 rounded-lg bg-slate-900/60 border border-slate-800 text-xs text-slate-400 text-center">
                  No se encontraron estudios con los criterios de búsqueda actuales.
                </div>
              )}

              <PaginationBar
                totalItems={filteredStudies.length}
                currentPage={studyPage}
                pageSize={studyPageSize}
                pageSizeOptions={[10, 25, 50]}
                itemLabel="estudios"
                compact
                onPageChange={setStudyPage}
                onPageSizeChange={(sz) => {
                  setStudyPageSize(sz)
                  setStudyPage(1)
                }}
              />
            </>
          ) : (
            <div className="p-3 rounded-lg bg-slate-900/60 border border-slate-800 text-xs text-slate-400">
              No se detectaron cierres de estudios prospectivos con imágenes (&gt;0) en este archivo.
            </div>
          )}
        </div>
      </div>

      <div className="p-3 rounded-lg bg-emerald-950/25 border border-emerald-800/40 text-xs text-emerald-200/90 leading-relaxed">
        <strong>Criterio Anti-Falso Positivo:</strong> {falsePos.methodological_note}
      </div>

      <div className="text-[11px] font-mono text-slate-500 flex items-center gap-1.5">
        <BookOpen className="w-3.5 h-3.5 shrink-0" />
        {falsePos.manual_reference}
      </div>
    </Card>
  )
}

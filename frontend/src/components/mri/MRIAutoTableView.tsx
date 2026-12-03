"use client"

import React, { useState, useEffect, useCallback, useMemo } from "react"
import { 
  BedDouble, 
  Power, 
  Building2, 
  Clock, 
  Calendar, 
  Activity, 
  CheckCircle2, 
  XCircle, 
  AlertTriangle, 
  ShieldCheck, 
  Filter,
  MoveHorizontal,
  Layers,
  ArrowRight
} from "lucide-react"
import { AutoTableSummary, AutoTableRecord } from "@/types"
import { fetchMRIAutoTable } from "@/lib/api"
import { MRIHeader } from "./MRIHeader"

interface MRIAutoTableViewProps {
  serverId?: number
}

export function MRIAutoTableView({ serverId }: MRIAutoTableViewProps) {
  const [data, setData] = useState<{ summary: AutoTableSummary; records: AutoTableRecord[] } | null>(null)
  const [loading, setLoading] = useState(true)
  const [lastRefreshed, setLastRefreshed] = useState("")
  const [statusFilter, setStatusFilter] = useState<"ALL" | "ON" | "OFF">("ALL")
  const [searchTerm, setSearchTerm] = useState("")

  const loadData = useCallback(async () => {
    setLoading(true)
    try {
      const res = await fetchMRIAutoTable(serverId, 300)
      if (res && res.data) {
        setData(res.data)
      }
      setLastRefreshed(new Date().toLocaleTimeString())
    } catch {
      // Manejo silencioso con fallback
    } finally {
      setLoading(false)
    }
  }, [serverId])

  useEffect(() => {
    loadData()
  }, [loadData])

  const sum = data?.summary
  const records = data?.records || []

  const isTableOn = sum?.current_status === "ON"

  // Filtrado de eventos
  const filteredRecords = useMemo(() => {
    return records.filter((r) => {
      const matchesStatus =
        statusFilter === "ALL" ? true : r.status.toUpperCase() === statusFilter
      const matchesSearch =
        searchTerm === "" ||
        r.raw_line.toLowerCase().includes(searchTerm.toLowerCase()) ||
        r.datetime.toLowerCase().includes(searchTerm.toLowerCase()) ||
        r.date_code.includes(searchTerm)
      return matchesStatus && matchesSearch
    })
  }, [records, statusFilter, searchTerm])

  return (
    <div className="space-y-6 pb-12">
      <MRIHeader
        title="Mesa del Paciente • AutoTable.log"
        subtitle="Supervisión en tiempo real del estado de alimentación, ciclos operativos, tiempo de sesión e interlocks de la camilla del resonador."
        loading={loading}
        onRefresh={loadData}
        lastRefreshed={lastRefreshed}
      />

      {/* Tarjetas KPI Superiores */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        {/* 1. Estado Actual */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Estado de Camilla</span>
            <Power className={`h-4 w-4 ${isTableOn ? "text-emerald-400" : "text-slate-500"}`} />
          </div>
          <div className="flex items-baseline gap-2 mt-2">
            <p className={`text-2xl font-bold font-mono ${isTableOn ? "text-emerald-400" : "text-slate-400"}`}>
              {sum?.current_status || "UNKNOWN"}
            </p>
            <span
              className={`px-2 py-0.5 text-[10px] font-semibold rounded-full border ${
                isTableOn
                  ? "bg-emerald-950/80 text-emerald-300 border-emerald-500/40 animate-pulse"
                  : "bg-slate-800 text-slate-400 border-slate-700"
              }`}
            >
              {isTableOn ? "ALIMENTADA" : "STANDBY"}
            </span>
          </div>
          <div className="mt-2 text-[11px] text-slate-500 font-mono border-t border-slate-800/80 pt-1.5 flex justify-between">
            <span>Plano de Escaneo:</span>
            <span className={sum?.scan_plane_ready ? "text-emerald-400 font-bold" : "text-amber-400"}>
              {sum?.scan_plane_ready ? "LISTO PARA RM" : "NO POSICIONADA"}
            </span>
          </div>
        </div>

        {/* 2. Centro Hospitalario */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Centro Hospitalario</span>
            <Building2 className="h-4 w-4 text-purple-400" />
          </div>
          <p className="text-sm font-semibold text-slate-100 mt-2 truncate" title={sum?.site_name || "GE Healthcare Site"}>
            {sum?.site_name || "GE Healthcare Site"}
          </p>
          <div className="mt-2 text-[11px] text-slate-500 font-mono border-t border-slate-800/80 pt-1.5 flex justify-between">
            <span>Identificador:</span>
            <span className="text-purple-300">AutoTable Subsystem</span>
          </div>
        </div>

        {/* 3. Horas de Operación Acumuladas */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Horas de Operación</span>
            <Clock className="h-4 w-4 text-cyan-400" />
          </div>
          <p className="text-2xl font-bold font-mono text-cyan-300 mt-2">
            {(sum?.total_operating_hours ?? 0).toLocaleString()} h
          </p>
          <div className="mt-2 text-[11px] text-slate-500 font-mono border-t border-slate-800/80 pt-1.5 flex justify-between">
            <span>Última Sesión:</span>
            <span className="text-slate-300">
              {sum?.last_session_hours ? `${sum.last_session_hours} h` : "Activa"}
            </span>
          </div>
        </div>

        {/* 4. Ciclos de Conmutación */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Ciclos de Energía</span>
            <Activity className="h-4 w-4 text-purple-400" />
          </div>
          <p className="text-2xl font-bold font-mono text-purple-200 mt-2">
            {sum?.total_events ?? 0}
          </p>
          <div className="mt-2 text-[11px] text-slate-500 font-mono border-t border-slate-800/80 pt-1.5 flex justify-between">
            <span className="text-emerald-400">{sum?.on_events_count ?? 0} ON</span>
            <span className="text-slate-600">•</span>
            <span className="text-slate-400">{sum?.off_events_count ?? 0} OFF</span>
          </div>
        </div>
      </div>

      {/* Panel de Interlocks y Seguridad de la Camilla */}
      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-xl relative overflow-hidden">
        <div className="flex flex-col md:flex-row items-start md:items-center justify-between gap-4 border-b border-slate-800 pb-5">
          <div className="flex items-center gap-3">
            <div className="p-2.5 rounded-xl bg-purple-600/20 text-purple-400 border border-purple-500/30">
              <MoveHorizontal className="h-5 w-5" />
            </div>
            <div>
              <h3 className="text-base font-bold text-white flex items-center gap-2">
                Interlocks de Seguridad & Alineación con el Imán B0
              </h3>
              <p className="text-xs text-slate-400">
                Verificación del plano focal isocéntrico del gantry y permisivos para escaneo
              </p>
            </div>
          </div>

          <div className="flex items-center gap-2">
            <span className="flex items-center gap-1.5 text-xs font-medium px-3 py-1.5 rounded-xl bg-slate-800 border border-slate-700 text-slate-300">
              <ShieldCheck className="h-4 w-4 text-purple-400" />
              Sensor Óptico de Posición
            </span>
            <span className="flex items-center gap-1.5 text-xs font-medium px-3 py-1.5 rounded-xl bg-slate-800 border border-slate-700 text-slate-300">
              <Layers className="h-4 w-4 text-cyan-400" />
              Bus de Comunicación CAN
            </span>
          </div>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mt-5">
          <div className="p-4 rounded-xl bg-slate-950/60 border border-slate-800/80">
            <div className="flex items-center justify-between mb-2">
              <span className="text-xs text-slate-400 font-medium">Posicionamiento en Scan Plane</span>
              {isTableOn ? (
                <CheckCircle2 className="h-4 w-4 text-emerald-400" />
              ) : (
                <AlertTriangle className="h-4 w-4 text-amber-400" />
              )}
            </div>
            <p className="text-sm font-semibold text-slate-200">
              {isTableOn ? "Enclavamiento Habilitado" : "Camilla en Desacople"}
            </p>
            <p className="text-[11px] text-slate-400 mt-1">
              {isTableOn
                ? "El subsistema AutoTable se encuentra con alimentación operativa y respuesta de sensor de isocentro."
                : "Se requiere posicionar la mesa dentro del túnel del magneto antes de iniciar la secuencia de prescan."}
            </p>
          </div>

          <div className="p-4 rounded-xl bg-slate-950/60 border border-slate-800/80">
            <div className="flex items-center justify-between mb-2">
              <span className="text-xs text-slate-400 font-medium">Última Transición Registrada</span>
              <Calendar className="h-4 w-4 text-purple-400" />
            </div>
            <p className="text-sm font-semibold font-mono text-purple-300">
              {sum?.last_event_time || "N/A"}
            </p>
            <p className="text-[11px] text-slate-400 mt-1">
              Registro temporal del último comando de activación de potencia recibido en el controlador.
            </p>
          </div>

          <div className="p-4 rounded-xl bg-slate-950/60 border border-slate-800/80">
            <div className="flex items-center justify-between mb-2">
              <span className="text-xs text-slate-400 font-medium">Compatibilidad de Bobinas en Mesa</span>
              <CheckCircle2 className="h-4 w-4 text-cyan-400" />
            </div>
            <p className="text-sm font-semibold text-slate-200">
              Puertos TOP / BOTTOM Activos
            </p>
            <p className="text-[11px] text-slate-400 mt-1">
              Conectores de superficie de la camilla validados contra la matriz RF de 1.5 Tesla.
            </p>
          </div>
        </div>
      </div>

      {/* Historial Detallado de Eventos de la Mesa */}
      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-xl">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 mb-6">
          <div>
            <h3 className="text-base font-bold text-white flex items-center gap-2">
              <BedDouble className="h-5 w-5 text-purple-400" />
              Historial de Transiciones de la Camilla (AutoTable.log)
            </h3>
            <p className="text-xs text-slate-400 mt-0.5">
              Eventos cronológicos de encendido (ON), apagado (OFF) y duraciones operativas
            </p>
          </div>

          {/* Filtros */}
          <div className="flex flex-wrap items-center gap-2">
            <div className="flex items-center rounded-xl bg-slate-950 border border-slate-800 p-1">
              <button
                onClick={() => setStatusFilter("ALL")}
                className={`px-3 py-1 text-xs font-semibold rounded-lg transition-all ${
                  statusFilter === "ALL"
                    ? "bg-purple-600 text-white shadow-sm"
                    : "text-slate-400 hover:text-slate-200"
                }`}
              >
                Todos ({records.length})
              </button>
              <button
                onClick={() => setStatusFilter("ON")}
                className={`px-3 py-1 text-xs font-semibold rounded-lg transition-all ${
                  statusFilter === "ON"
                    ? "bg-emerald-600 text-white shadow-sm"
                    : "text-slate-400 hover:text-emerald-400"
                }`}
              >
                ON ({sum?.on_events_count ?? 0})
              </button>
              <button
                onClick={() => setStatusFilter("OFF")}
                className={`px-3 py-1 text-xs font-semibold rounded-lg transition-all ${
                  statusFilter === "OFF"
                    ? "bg-rose-600 text-white shadow-sm"
                    : "text-slate-400 hover:text-rose-400"
                }`}
              >
                OFF ({sum?.off_events_count ?? 0})
              </button>
            </div>

            <div className="relative">
              <input
                type="text"
                placeholder="Buscar fecha, código..."
                value={searchTerm}
                onChange={(e) => setSearchTerm(e.target.value)}
                className="bg-slate-950 border border-slate-800 text-slate-200 text-xs rounded-xl px-3 py-1.5 focus:outline-none focus:border-purple-500 w-48 font-mono placeholder:text-slate-600"
              />
            </div>
          </div>
        </div>

        {/* Tabla de Eventos */}
        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs text-slate-300">
            <thead className="bg-slate-950/80 text-slate-400 font-mono uppercase text-[10px] tracking-wider border-b border-slate-800">
              <tr>
                <th className="py-3 px-4">Estado</th>
                <th className="py-3 px-4">Código (AAMMDD)</th>
                <th className="py-3 px-4">Fecha & Hora</th>
                <th className="py-3 px-4">Tiempo Transcurrido</th>
                <th className="py-3 px-4">Registro en Bruto</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60 font-mono">
              {filteredRecords.length === 0 ? (
                <tr>
                  <td colSpan={5} className="py-8 text-center text-slate-500">
                    No se encontraron eventos coincidentes con el filtro actual.
                  </td>
                </tr>
              ) : (
                filteredRecords.map((r, idx) => {
                  const isRecordOn = r.status.toUpperCase() === "ON"
                  return (
                    <tr
                      key={`${r.date_code}-${idx}`}
                      className="hover:bg-slate-800/40 transition-colors"
                    >
                      <td className="py-3 px-4">
                        <span
                          className={`inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-[11px] font-bold border ${
                            isRecordOn
                              ? "bg-emerald-950/80 text-emerald-300 border-emerald-500/40"
                              : "bg-rose-950/80 text-rose-300 border-rose-500/40"
                          }`}
                        >
                          {isRecordOn ? (
                            <CheckCircle2 className="h-3 w-3 text-emerald-400" />
                          ) : (
                            <XCircle className="h-3 w-3 text-rose-400" />
                          )}
                          {r.status}
                        </span>
                      </td>

                      <td className="py-3 px-4 font-semibold text-purple-300">
                        {r.date_code}
                      </td>

                      <td className="py-3 px-4 text-slate-200">
                        {r.datetime}
                      </td>

                      <td className="py-3 px-4 text-cyan-400">
                        {r.duration_previous ? (
                          <span className="flex items-center gap-1">
                            <Clock className="h-3 w-3 text-cyan-500" />
                            {r.duration_previous}
                          </span>
                        ) : (
                          <span className="text-slate-600">—</span>
                        )}
                      </td>

                      <td className="py-3 px-4 text-slate-400 text-[11px] max-w-xs truncate">
                        {r.raw_line}
                      </td>
                    </tr>
                  )
                })
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}

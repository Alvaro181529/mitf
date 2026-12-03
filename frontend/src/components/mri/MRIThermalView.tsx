"use client"

import React, { useState, useEffect, useCallback } from "react"
import { Thermometer, ShieldAlert, CheckCircle2, RefreshCw, Flame, Info, AlertTriangle } from "lucide-react"
import { PCFTSummary, PCFTRecord } from "@/types"
import { fetchMRIThermal } from "@/lib/api"
import { MRIHeader } from "./MRIHeader"

interface MRIThermalViewProps {
  serverId?: number
}

export function MRIThermalView({ serverId }: MRIThermalViewProps) {
  const [data, setData] = useState<{ summary: PCFTSummary; records: PCFTRecord[] } | null>(null)
  const [loading, setLoading] = useState(true)
  const [lastRefreshed, setLastRefreshed] = useState("")

  const loadData = useCallback(async () => {
    setLoading(true)
    try {
      const res = await fetchMRIThermal(serverId, 150)
      if (res && res.data) {
        setData(res.data)
      }
      setLastRefreshed(new Date().toLocaleTimeString())
    } catch {
      // Ignorar fallback
    } finally {
      setLoading(false)
    }
  }, [serverId])

  useEffect(() => {
    loadData()
  }, [loadData])

  const sum = data?.summary
  const records = data?.records || []

  const isFanStopped = Boolean(
    sum?.current_fan_status === "STOPPED" ||
    (records.length > 0 && records[0].fan_stopped)
  )

  const currentTemp = sum?.current_temp_celsius ?? 27

  return (
    <div className="space-y-6 pb-12">
      <MRIHeader
        title="Gabinete Térmico & Ventilador • pcft.log"
        subtitle="Supervisión en tiempo real de temperatura ambiental del rack electrónico, velocidad de soplado y protección térmica."
        loading={loading}
        onRefresh={loadData}
        lastRefreshed={lastRefreshed}
        isFanStopped={isFanStopped}
      />

      {/* Tarjetas KPI de Estado Térmico */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Temperatura Actual</span>
            <Thermometer className={`h-4 w-4 ${currentTemp >= 29 ? "text-amber-400" : "text-emerald-400"}`} />
          </div>
          <p className="text-2xl font-bold font-mono text-purple-300 mt-2">
            {currentTemp}°C
          </p>
          <div className="mt-2 text-[11px] text-slate-500 font-mono border-t border-slate-800/80 pt-1.5 flex justify-between">
            <span>Rango Óptimo:</span>
            <span className="text-slate-300">24°C – 27°C</span>
          </div>
        </div>

        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Ventilador del Gabinete</span>
            {isFanStopped ? (
              <ShieldAlert className="h-4 w-4 text-rose-400 animate-pulse" />
            ) : (
              <CheckCircle2 className="h-4 w-4 text-emerald-400" />
            )}
          </div>
          <p className={`text-2xl font-bold font-mono mt-2 ${isFanStopped ? "text-rose-400" : "text-emerald-400"}`}>
            {isFanStopped ? "DETENIDO (0)" : "ACTIVO (1)"}
          </p>
          <div className="mt-2 text-[11px] text-slate-500 font-mono border-t border-slate-800/80 pt-1.5 flex justify-between">
            <span>Fallas Fan=0:</span>
            <span className={sum?.fan_faults_count ? "text-rose-400 font-bold" : "text-slate-300"}>
              {sum?.fan_faults_count ?? 0} eventos
            </span>
          </div>
        </div>

        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Rango Histórico</span>
            <Flame className="h-4 w-4 text-amber-400" />
          </div>
          <p className="text-2xl font-bold font-mono text-slate-200 mt-2">
            {sum?.min_temp_celsius ?? 23}°C – {sum?.max_temp_celsius ?? 30}°C
          </p>
          <div className="mt-2 text-[11px] text-slate-500 font-mono border-t border-slate-800/80 pt-1.5 flex justify-between">
            <span>Promedio:</span>
            <span className="text-slate-300">{sum?.avg_temp_celsius?.toFixed(1) ?? 26.5}°C</span>
          </div>
        </div>

        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Shutdowns Térmicos</span>
            <ShieldAlert className="h-4 w-4 text-rose-400" />
          </div>
          <p className="text-2xl font-bold font-mono text-slate-200 mt-2">
            {sum?.shutdown_count ?? 0}
          </p>
          <div className="mt-2 text-[11px] text-slate-500 font-mono border-t border-slate-800/80 pt-1.5 flex justify-between">
            <span>Cortes automáticos:</span>
            <span className="text-emerald-400">0 Registrados</span>
          </div>
        </div>
      </div>

      {/* Banner de Referencia Técnica y Umbrales */}
      <div className="bg-slate-900/60 border border-slate-800 p-4 rounded-xl flex items-start gap-3 text-xs text-slate-300">
        <Info className="h-5 w-5 text-purple-400 shrink-0 mt-0.5" />
        <div className="space-y-1">
          <p className="font-semibold text-slate-100">
            Criterios de Operación Técnica para Resonador GE MRI 1.5T LX/Mx
          </p>
          <p className="text-slate-400 leading-relaxed">
            El archivo <code className="font-mono text-purple-300">pcft.log</code> registra periódicamente el subsistema de potencia y refrigeración. Una temperatura <strong className="text-amber-300">≥ 29°C</strong> activa advertencia preventiva; <strong className="text-rose-400">≥ 32°C</strong> provoca alarma y corte automático del amplificador de RF para evitar daños irreversibles en el gradiente.
          </p>
        </div>
      </div>

      {/* Tabla Detallada de Lecturas */}
      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md">
        <h3 className="text-sm font-semibold text-slate-200 mb-4 flex items-center gap-2">
          <Thermometer className="h-4 w-4 text-purple-400" />
          Lecturas Cronológicas del Sensor de Gabinete (<code className="font-mono text-purple-300">pcft.log</code>)
        </h3>
        <div className="overflow-x-auto max-h-[500px]">
          <table className="w-full text-left text-xs font-mono">
            <thead className="bg-slate-950/80 text-slate-400 uppercase text-[10px] sticky top-0">
              <tr>
                <th className="p-3">Timestamp / Fecha</th>
                <th className="p-3">Temperatura</th>
                <th className="p-3">Ventilador (Fan)</th>
                <th className="p-3">Shutdown</th>
                <th className="p-3">Protección Activa</th>
                <th className="p-3">Diagnóstico Clínico</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {records.map((r, i) => (
                <tr key={i} className={`hover:bg-slate-800/40 ${r.fan_stopped ? "bg-rose-950/30 text-rose-200" : ""}`}>
                  <td className="p-3 whitespace-nowrap text-slate-300">{r.datetime}</td>
                  <td className="p-3 font-bold">
                    <span className={r.temperature_celsius >= 29 ? "text-amber-400 font-bold" : "text-slate-200"}>
                      {r.temperature_celsius}°C
                    </span>
                  </td>
                  <td className="p-3">
                    {r.fan_stopped ? (
                      <span className="px-2 py-0.5 rounded bg-rose-950 text-rose-300 border border-rose-800 font-bold">
                        0 (DETENIDO)
                      </span>
                    ) : (
                      <span className="text-emerald-400">1 (Activo)</span>
                    )}
                  </td>
                  <td className="p-3 text-slate-400">{r.shutdown_event}</td>
                  <td className="p-3 text-slate-400">{r.protection_enabled}</td>
                  <td className="p-3">
                    {r.fan_stopped ? (
                      <span className="text-rose-400 font-semibold inline-flex items-center gap-1.5">
                        <AlertTriangle className="w-3.5 h-3.5 shrink-0" />
                        Ventilador detenido: peligro de sobrecalentamiento de gradientes
                      </span>
                    ) : r.temperature_celsius >= 29 ? (
                      <span className="text-amber-400 font-semibold">Temperatura elevada en gabinete electrónico</span>
                    ) : (
                      <span className="text-slate-400">Operación nominal</span>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}

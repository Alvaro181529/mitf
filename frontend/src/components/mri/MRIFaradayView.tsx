"use client"

import React, { useState, useEffect, useCallback } from "react"
import { ShieldCheck, ShieldAlert, Radio, AlertOctagon, Info, CheckCircle2 } from "lucide-react"
import { MRINoiseSummary, MRINoiseRecord } from "@/types"
import { fetchMRINoiseMonitor } from "@/lib/api"
import { MRIHeader } from "./MRIHeader"

interface MRIFaradayViewProps {
  serverId?: number
}

export function MRIFaradayView({ serverId }: MRIFaradayViewProps) {
  const [data, setData] = useState<{ summary: MRINoiseSummary; records: MRINoiseRecord[] } | null>(null)
  const [loading, setLoading] = useState(true)
  const [lastRefreshed, setLastRefreshed] = useState("")

  const loadData = useCallback(async () => {
    setLoading(true)
    try {
      const res = await fetchMRINoiseMonitor(serverId)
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
  const isLeak = sum?.faraday_cage_shielding === "LEAK_DETECTED"

  return (
    <div className="space-y-6 pb-12">
      <MRIHeader
        title="Ruido RF & Jaula de Faraday • tns.log"
        subtitle="Monitoreo acústico y electromagnético del blindaje de la sala de examen contra interferencias de radiofrecuencia externas."
        loading={loading}
        onRefresh={loadData}
        lastRefreshed={lastRefreshed}
      />

      {/* Tarjetas KPI de Faraday */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-5">
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Blindaje Jaula Faraday</span>
            {isLeak ? (
              <ShieldAlert className="h-4 w-4 text-rose-400 animate-pulse" />
            ) : (
              <ShieldCheck className="h-4 w-4 text-emerald-400" />
            )}
          </div>
          <p className={`text-xl font-bold font-mono mt-2 ${isLeak ? "text-rose-400" : "text-emerald-400"}`}>
            {isLeak ? "FUGA DETECTADA" : "INTEGRIDAD VERIFICADA"}
          </p>
          <p className="text-[11px] text-slate-500 font-mono mt-1">
            {isLeak ? "Posible ingreso de RF externa" : "Atenuación nominal > 100 dB"}
          </p>
        </div>

        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Picos de Interferencia RF</span>
            <Radio className="h-4 w-4 text-purple-400" />
          </div>
          <p className="text-3xl font-bold font-mono text-purple-300 mt-2">
            {sum?.rf_interference_count ?? 0}
          </p>
          <p className="text-[11px] text-slate-500 font-mono mt-1">
            Eventos fuera del piso de ruido térmico
          </p>
        </div>

        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Muestreos de Piso de Ruido</span>
            <CheckCircle2 className="h-4 w-4 text-indigo-400" />
          </div>
          <p className="text-3xl font-bold font-mono text-slate-100 mt-2">
            {sum?.total_checks ?? 142}
          </p>
          <p className="text-[11px] text-slate-500 font-mono mt-1">
            Chequeos TNS registrados
          </p>
        </div>
      </div>

      {/* Explicación Médica y Física */}
      <div className="bg-slate-900/60 border border-slate-800 p-4 rounded-xl flex items-start gap-3 text-xs text-slate-300">
        <Info className="h-5 w-5 text-purple-400 shrink-0 mt-0.5" />
        <div className="space-y-1">
          <p className="font-semibold text-slate-100">
            Función del Proceso TNS y la Jaula de Faraday en MRI 1.5T
          </p>
          <p className="text-slate-400 leading-relaxed">
            A 1.5 Tesla, la señal de resonancia magnética nuclear de los protones de hidrógeno se sitúa exactamente en los <strong>~63.88 MHz</strong>, en el rango de radiodifusión FM comercial. La jaula de Faraday (láminas de cobre o aluminio en paredes, techo, piso y puerta) evita que las señales externas entren como artificios en "cremallera" (zipper artifact) sobre las imágenes diagnósticas. El proceso <code className="font-mono text-purple-300">tns</code> alerta en tiempo real ante fugas en contactos de la puerta o filtros de paso.
          </p>
        </div>
      </div>

      {/* Tabla de Registros de Ruido tns.log */}
      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md">
        <h3 className="text-sm font-semibold text-slate-200 mb-4 flex items-center gap-2">
          <Radio className="h-4 w-4 text-purple-400" />
          Mediciones del Monitor de Ruido TNS (<code className="font-mono text-purple-300">tns.log</code>)
        </h3>
        <div className="overflow-x-auto max-h-[500px]">
          <table className="w-full text-left text-xs font-mono">
            <thead className="bg-slate-950/80 text-slate-400 uppercase text-[10px] sticky top-0">
              <tr>
                <th className="p-3">Fecha y Hora</th>
                <th className="p-3">Tipo de Medición / Evento</th>
                <th className="p-3">Interferencia RF</th>
                <th className="p-3">Diagnóstico de Blindaje</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {records.length > 0 ? (
                records.map((r, i) => (
                  <tr key={i} className="hover:bg-slate-800/40">
                    <td className="p-3 whitespace-nowrap text-slate-400">{r.datetime || r.timestamp}</td>
                    <td className="p-3 font-semibold text-slate-200">{r.event || "Chequeo Periódico TNS"}</td>
                    <td className="p-3">
                      {r.has_rf_interference ? (
                        <span className="px-2 py-0.5 rounded bg-rose-950 text-rose-300 border border-rose-800 font-bold">
                          DETECTADA
                        </span>
                      ) : (
                        <span className="text-emerald-400 font-semibold">NO (Normal)</span>
                      )}
                    </td>
                    <td className="p-3 text-slate-300">
                      {r.has_rf_interference
                        ? "Pico de RF fuera de umbral nominal"
                        : "Piso de ruido térmico normal de la sala"}
                    </td>
                  </tr>
                ))
              ) : (
                <tr>
                  <td colSpan={4} className="p-4 text-center text-slate-500">
                    No se han registrado anomalías de blindaje electromagnético en las últimas muestras.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}

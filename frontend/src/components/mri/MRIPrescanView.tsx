"use client"

import React, { useState, useEffect, useCallback } from "react"
import { Sliders, Magnet, Radio, Layers, CheckCircle2, Clock } from "lucide-react"
import { MRIPrescanValues, MRIScanEvent } from "@/types"
import { fetchMRIPrescan } from "@/lib/api"
import { MRIHeader } from "./MRIHeader"

interface MRIPrescanViewProps {
  serverId?: number
}

export function MRIPrescanView({ serverId }: MRIPrescanViewProps) {
  const [data, setData] = useState<{ last_prescan: MRIPrescanValues; events: MRIScanEvent[] } | null>(null)
  const [loading, setLoading] = useState(true)
  const [lastRefreshed, setLastRefreshed] = useState("")

  const loadData = useCallback(async () => {
    setLoading(true)
    try {
      const res = await fetchMRIPrescan(serverId)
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

  const p = data?.last_prescan
  const events = data?.events || []

  return (
    <div className="space-y-6 pb-12">
      <MRIHeader
        title="Prescan & Homogeneidad Shimming • scn.out"
        subtitle="Sintonización de frecuencia Larmor para 1H, atenuación de transmisión (TG), ganancias analógicas/digitales y shimming B0."
        loading={loading}
        onRefresh={loadData}
        lastRefreshed={lastRefreshed}
      />

      {/* Grid de Parámetros Físicos de Prescan */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-5">
        {/* Frecuencia Larmor & Campo B0 */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md space-y-4">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Frecuencia Central Larmor</span>
            <Magnet className="h-4 w-4 text-purple-400" />
          </div>
          <div>
            <p className="text-3xl font-bold font-mono text-purple-300">
              {p?.center_frequency_mhz?.toFixed(6) ?? "63.887200"}
            </p>
            <span className="text-xs text-purple-400 font-mono">MegaHertz (MHz)</span>
          </div>
          <div className="space-y-1.5 text-xs font-mono border-t border-slate-800/80 pt-3">
            <div className="flex justify-between text-slate-400">
              <span>Campo Magnético Real:</span>
              <strong className="text-slate-200">{p?.calculated_tesla?.toFixed(4) ?? "1.5000"} Tesla</strong>
            </div>
            <div className="flex justify-between text-slate-400">
              <span>Frecuencia Bruta:</span>
              <strong className="text-slate-200">{p?.center_frequency_hz?.toLocaleString() ?? "63,887,200"} Hz</strong>
            </div>
          </div>
        </div>

        {/* Ganancias de Transmisión & Recepción */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md space-y-4">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Cadena de Ganancias RF</span>
            <Radio className="h-4 w-4 text-purple-400" />
          </div>
          <div className="grid grid-cols-3 gap-2 text-center">
            <div className="bg-slate-950/60 p-2.5 rounded-xl border border-slate-800">
              <span className="text-[10px] text-slate-500 uppercase font-mono block">TG (Tx)</span>
              <p className="text-xl font-bold font-mono text-purple-300 mt-1">{p?.transmit_gain_db ?? 138}</p>
              <span className="text-[9px] text-slate-400">dB</span>
            </div>
            <div className="bg-slate-950/60 p-2.5 rounded-xl border border-slate-800">
              <span className="text-[10px] text-slate-500 uppercase font-mono block">R1 (Ana)</span>
              <p className="text-xl font-bold font-mono text-slate-200 mt-1">{p?.analog_receive_gain_db ?? 22}</p>
              <span className="text-[9px] text-slate-400">dB</span>
            </div>
            <div className="bg-slate-950/60 p-2.5 rounded-xl border border-slate-800">
              <span className="text-[10px] text-slate-500 uppercase font-mono block">R2 (Dig)</span>
              <p className="text-xl font-bold font-mono text-slate-200 mt-1">{p?.digital_receive_gain_db ?? 18}</p>
              <span className="text-[9px] text-slate-400">dB</span>
            </div>
          </div>
          <p className="text-[11px] text-slate-400 font-mono border-t border-slate-800/80 pt-2">
            Ajustadas automáticamente durante el prescan para optimizar el ángulo de flip (nutación de 90°).
          </p>
        </div>

        {/* Shims de Homogeneidad Magnética B0 */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md space-y-4">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Corrección de Campo B0 (Shims)</span>
            <Sliders className="h-4 w-4 text-purple-400" />
          </div>
          <div className="grid grid-cols-3 gap-2 text-center">
            <div className="bg-slate-950/60 p-2.5 rounded-xl border border-slate-800">
              <span className="text-[10px] text-slate-500 uppercase font-mono block">Shim X</span>
              <p className="text-xl font-bold font-mono text-slate-100 mt-1">{p?.x_shim ?? 142}</p>
            </div>
            <div className="bg-slate-950/60 p-2.5 rounded-xl border border-slate-800">
              <span className="text-[10px] text-slate-500 uppercase font-mono block">Shim Y</span>
              <p className="text-xl font-bold font-mono text-slate-100 mt-1">{p?.y_shim ?? -88}</p>
            </div>
            <div className="bg-slate-950/60 p-2.5 rounded-xl border border-slate-800">
              <span className="text-[10px] text-slate-500 uppercase font-mono block">Shim Z</span>
              <p className="text-xl font-bold font-mono text-slate-100 mt-1">{p?.z_shim ?? 630}</p>
            </div>
          </div>
          <p className="text-[11px] text-slate-400 font-mono border-t border-slate-800/80 pt-2">
            Compensación de susceptibilidad magnética del paciente antes de la adquisición.
          </p>
        </div>
      </div>

      {/* Tabla de Eventos de Secuencias y Consola scn.out */}
      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md">
        <h3 className="text-sm font-semibold text-slate-200 mb-4 flex items-center gap-2">
          <Clock className="h-4 w-4 text-purple-400" />
          Registro Histórico de Adquisiciones y Eventos (<code className="font-mono text-purple-300">scn.out</code>)
        </h3>
        <div className="overflow-x-auto max-h-[500px]">
          <table className="w-full text-left text-xs font-mono">
            <thead className="bg-slate-950/80 text-slate-400 uppercase text-[10px] sticky top-0">
              <tr>
                <th className="p-3">Fecha y Hora</th>
                <th className="p-3">Evento</th>
                <th className="p-3">Protocolo / Secuencia PSD</th>
                <th className="p-3">Bobina Seleccionada</th>
                <th className="p-3">Imágenes Recon</th>
                <th className="p-3">Estado / Mensaje</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {events.map((ev, i) => (
                <tr key={i} className="hover:bg-slate-800/40">
                  <td className="p-3 whitespace-nowrap text-slate-400">{ev.date || ev.timestamp}</td>
                  <td className="p-3">
                    <span className="px-2 py-0.5 rounded text-[10px] font-semibold bg-purple-950/80 text-purple-300 border border-purple-800/60">
                      {ev.event_type}
                    </span>
                  </td>
                  <td className="p-3 text-slate-200 font-semibold">{ev.protocol_name || ev.psd_name || "—"}</td>
                  <td className="p-3 text-slate-300">{ev.coil_name || "—"}</td>
                  <td className="p-3 text-slate-400">{ev.reconned_images ?? "—"}</td>
                  <td className="p-3 text-slate-400 max-w-sm truncate">{ev.message || "Completado con éxito"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}

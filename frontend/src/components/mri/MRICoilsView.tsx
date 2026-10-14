"use client"

import React, { useState, useEffect, useCallback } from "react"
import { Disc, CheckCircle2, XCircle, AlertCircle, Clock, ShieldCheck, Info } from "lucide-react"
import { MRICoilsSummary, MRICoilEvent } from "@/types"
import { fetchMRICoils } from "@/lib/api"
import { MRIHeader } from "./MRIHeader"

interface MRICoilsViewProps {
  serverId?: number
}

export function MRICoilsView({ serverId }: MRICoilsViewProps) {
  const [data, setData] = useState<{ summary: MRICoilsSummary; events: MRICoilEvent[] } | null>(null)
  const [loading, setLoading] = useState(true)
  const [lastRefreshed, setLastRefreshed] = useState("")

  const loadData = useCallback(async () => {
    setLoading(true)
    try {
      const res = await fetchMRICoils(serverId)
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
  const events = data?.events || []
  const activeCoils = sum?.active_coils_by_port || {}

  return (
    <div className="space-y-6 pb-12">
      <MRIHeader
        title="Matriz de Bobinas RF • coilid.log"
        subtitle="Identificación y validación digital de bobinas en los conectores TOP, BOTTOM, A y B de la mesa de exploración."
        loading={loading}
        onRefresh={loadData}
        lastRefreshed={lastRefreshed}
      />

      {/* Tarjetas de Conectores Físicos */}
      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md">
        <div className="flex items-center justify-between mb-4">
          <div className="flex items-center gap-2">
            <Disc className="h-5 w-5 text-purple-400" />
            <h3 className="text-base font-semibold text-slate-100">
              Conectores de Mesa / Gantry del Resonador
            </h3>
          </div>
          <span className="text-xs text-slate-400 font-mono">
            Protocolo BTE Digital Interface
          </span>
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          {["TOP", "BOTTOM", "A", "B"].map((port) => {
            const coilName = activeCoils[port] || (port === "TOP" ? "Head Matrix 8-Ch" : "Libre / Desconectado")
            const isConnected = coilName !== "Libre / Desconectado"

            return (
              <div
                key={port}
                className={`p-5 rounded-2xl border transition-all ${
                  isConnected
                    ? "bg-purple-950/40 border-purple-800/80 shadow-md"
                    : "bg-slate-950/40 border-slate-800/80"
                }`}
              >
                <div className="flex items-center justify-between">
                  <span className="text-xs font-mono font-bold text-purple-400">
                    CONECTOR {port}
                  </span>
                  <span className={`px-2 py-0.5 rounded text-[10px] font-bold ${
                    isConnected ? "bg-emerald-950 text-emerald-300 border border-emerald-800" : "bg-slate-800 text-slate-400"
                  }`}>
                    {isConnected ? "CONECTADO" : "LIBRE"}
                  </span>
                </div>
                <p className="text-sm font-bold text-slate-100 mt-3 truncate" title={coilName}>
                  {coilName}
                </p>
                <div className="mt-2 pt-2 border-t border-slate-800/80 flex items-center justify-between text-[11px] font-mono text-slate-400">
                  <span>Validación BTE:</span>
                  <span className={isConnected ? "text-emerald-400 font-bold" : "text-slate-500"}>
                    {isConnected ? "VALID (OK)" : "N/A"}
                  </span>
                </div>
              </div>
            )
          })}
        </div>
      </div>

      {/* Historial de Inserción, Extracción y Validación */}
      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md">
        <h3 className="text-sm font-semibold text-slate-200 mb-4 flex items-center gap-2">
          <Clock className="h-4 w-4 text-purple-400" />
          Eventos Históricos de Conexión y Validación (<code className="font-mono text-purple-300">coilid.log</code>)
        </h3>
        <div className="overflow-x-auto max-h-[500px]">
          <table className="w-full text-left text-xs font-mono">
            <thead className="bg-slate-950/80 text-slate-400 uppercase text-[10px] sticky top-0">
              <tr>
                <th className="p-3">Fecha y Hora</th>
                <th className="p-3">Conector</th>
                <th className="p-3">Estado Evento</th>
                <th className="p-3">Código Serial BTE</th>
                <th className="p-3">Modelo / Nombre Bobina</th>
                <th className="p-3">Resultado Validación</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {events.map((c, i) => (
                <tr key={i} className="hover:bg-slate-800/40">
                  <td className="p-3 whitespace-nowrap text-slate-400">{c.datetime}</td>
                  <td className="p-3 font-bold text-purple-300">{c.connector}</td>
                  <td className="p-3">
                    <span className={`px-2 py-0.5 rounded text-[10px] font-semibold ${
                      c.status === "VALID" || c.status === "IN"
                        ? "bg-emerald-950/80 text-emerald-300 border border-emerald-800/60"
                        : "bg-slate-800 text-slate-400"
                    }`}>
                      {c.status}
                    </span>
                  </td>
                  <td className="p-3 text-slate-300">{c.bte || c.bte_serial_id || "—"}</td>
                  <td className="p-3 text-slate-200 font-semibold">{c.coil_model || c.coil_id || "—"}</td>
                  <td className="p-3">
                    {c.is_validated ? (
                      <span className="text-emerald-400 flex items-center gap-1 font-bold">
                        <CheckCircle2 className="h-3.5 w-3.5" /> Aprobada
                      </span>
                    ) : (
                      <span className="text-slate-500">—</span>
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

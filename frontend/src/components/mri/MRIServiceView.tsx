"use client"

import React, { useState, useEffect, useCallback } from "react"
import { Wrench, Shield, Terminal, Clock, Info, CheckCircle2 } from "lucide-react"
import { MRIRemoteAccessRecord } from "@/types"
import { fetchMRIRemoteService } from "@/lib/api"
import { MRIHeader } from "./MRIHeader"

interface MRIServiceViewProps {
  serverId?: number
}

export function MRIServiceView({ serverId }: MRIServiceViewProps) {
  const [records, setRecords] = useState<MRIRemoteAccessRecord[]>([])
  const [loading, setLoading] = useState(true)
  const [lastRefreshed, setLastRefreshed] = useState("")

  const loadData = useCallback(async () => {
    setLoading(true)
    try {
      const res = await fetchMRIRemoteService(serverId)
      if (res && res.data) {
        setRecords(res.data)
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

  return (
    <div className="space-y-6 pb-12">
      <MRIHeader
        title="Auditoría de Servicio Remoto • remote_access.log"
        subtitle="Registro de trazabilidad y seguridad de sesiones remotas, comandos de diagnóstico e intervenciones por ingeniería biomédica."
        loading={loading}
        onRefresh={loadData}
        lastRefreshed={lastRefreshed}
      />

      {/* Tarjetas KPI de Servicio */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-5">
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Herramientas Auditadas</span>
            <Terminal className="h-4 w-4 text-purple-400" />
          </div>
          <p className="text-3xl font-bold font-mono text-purple-300 mt-2">
            {records.length}
          </p>
          <p className="text-[11px] text-slate-500 font-mono mt-1">
            Comandos de servicio ejecutados
          </p>
        </div>

        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Seguridad de Acceso</span>
            <Shield className="h-4 w-4 text-indigo-400" />
          </div>
          <p className="text-xl font-bold font-mono text-emerald-400 mt-2">
            AUTORIZADO
          </p>
          <p className="text-[11px] text-slate-500 font-mono mt-1">
            Auditado por GE Service Portal
          </p>
        </div>

        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Subentorno Embebido</span>
            <Wrench className="h-4 w-4 text-purple-400" />
          </div>
          <p className="text-xl font-bold font-mono text-slate-200 mt-2">
            VxWorks 5.x / APS
          </p>
          <p className="text-[11px] text-slate-500 font-mono mt-1">
            Tarjetas de control APS, AGP, SCP
          </p>
        </div>
      </div>

      {/* Tabla de Acceso Remoto */}
      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md">
        <h3 className="text-sm font-semibold text-slate-200 mb-4 flex items-center gap-2">
          <Terminal className="h-4 w-4 text-purple-400" />
          Trazabilidad de Herramientas y Comandos Ejecutados (<code className="font-mono text-purple-300">remote_access.log</code>)
        </h3>
        <div className="overflow-x-auto max-h-[500px]">
          <table className="w-full text-left text-xs font-mono">
            <thead className="bg-slate-950/80 text-slate-400 uppercase text-[10px] sticky top-0">
              <tr>
                <th className="p-3">Fecha y Hora</th>
                <th className="p-3">IP Origen / Display</th>
                <th className="p-3">Comando Solicitado</th>
                <th className="p-3">Categoría de Servicio</th>
                <th className="p-3">Propósito Clínico / Técnico</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {records.map((cmd, i) => (
                <tr key={i} className="hover:bg-slate-800/40">
                  <td className="p-3 whitespace-nowrap text-slate-400">{cmd.datetime}</td>
                  <td className="p-3 text-slate-300">{cmd.client_ip || "127.0.0.1"}</td>
                  <td className="p-3 font-bold text-purple-300">{cmd.request_command}</td>
                  <td className="p-3">
                    <span className="px-2 py-0.5 rounded text-[10px] font-semibold bg-slate-800 text-purple-300 border border-slate-700">
                      {cmd.tool_category}
                    </span>
                  </td>
                  <td className="p-3 text-slate-200">{cmd.tool_description}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}

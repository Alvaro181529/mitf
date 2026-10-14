"use client"

import React, { useState, useEffect, useCallback } from "react"
import { AlertTriangle, Code2, FileCode, CheckCircle2, Info } from "lucide-react"
import { PSDSyserrSummary, PSDSyserrRecord } from "@/types"
import { fetchMRIEPICErrors } from "@/lib/api"
import { MRIHeader } from "./MRIHeader"

interface MRIEpicViewProps {
  serverId?: number
}

export function MRIEpicView({ serverId }: MRIEpicViewProps) {
  const [data, setData] = useState<{ summary: PSDSyserrSummary; records: PSDSyserrRecord[] } | null>(null)
  const [loading, setLoading] = useState(true)
  const [lastRefreshed, setLastRefreshed] = useState("")

  const loadData = useCallback(async () => {
    setLoading(true)
    try {
      const res = await fetchMRIEPICErrors(serverId)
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

  return (
    <div className="space-y-6 pb-12">
      <MRIHeader
        title="Secuencias & Errores EPIC • psd_syserr.log"
        subtitle="Detección y diagnóstico de anomalías en variables de control (CV) durante la ejecución de secuencias de pulsos PSD en el resonador."
        loading={loading}
        onRefresh={loadData}
        lastRefreshed={lastRefreshed}
      />

      {/* Tarjetas KPI de Errores EPIC */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-5">
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Total de Errores Registrados</span>
            <AlertTriangle className="h-4 w-4 text-purple-400" />
          </div>
          <p className="text-3xl font-bold font-mono text-purple-300 mt-2">
            {sum?.total_errors ?? records.length}
          </p>
          <p className="text-[11px] text-slate-500 font-mono mt-1">
            En ejecuciones de secuencias FSE / Spin Echo
          </p>
        </div>

        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Variables CV Afectadas</span>
            <Code2 className="h-4 w-4 text-indigo-400" />
          </div>
          <p className="text-3xl font-bold font-mono text-slate-100 mt-2">
            {sum?.unique_variables ?? 6}
          </p>
          <p className="text-[11px] text-slate-500 font-mono mt-1">
            Control Variables en fuentes .e
          </p>
        </div>

        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Plataforma de Compilación</span>
            <FileCode className="h-4 w-4 text-purple-400" />
          </div>
          <p className="text-xl font-bold font-mono text-slate-200 mt-2">
            EPIC 12M5 / FSE 26.0
          </p>
          <p className="text-[11px] text-slate-500 font-mono mt-1">
            GE Healthcare Systems
          </p>
        </div>
      </div>

      {/* Nota Técnica de Impacto Clínico */}
      <div className="bg-slate-900/60 border border-slate-800 p-4 rounded-xl flex items-start gap-3 text-xs text-slate-300">
        <Info className="h-5 w-5 text-purple-400 shrink-0 mt-0.5" />
        <div className="space-y-1">
          <p className="font-semibold text-slate-100">
            Importancia Clínica de los Errores EPIC en Resonancia Magnética
          </p>
          <p className="text-slate-400 leading-relaxed">
            Las variables de control (CV) regulan el tiempo de eco (TE), tiempo de repetición (TR) y factores turbo en las secuencias FSE. Errores como <code className="font-mono text-purple-300">pigeosrot</code> o <code className="font-mono text-purple-300">IRinCFH</code> pueden originar artificios de fase, fallas en la inversión-recuperación (STIR/FLAIR) o cancelaciones imprevistas de la serie por parte del reconstructor.
          </p>
        </div>
      </div>

      {/* Tabla Detallada de Errores con Impacto Clínico */}
      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md">
        <h3 className="text-sm font-semibold text-slate-200 mb-4 flex items-center gap-2">
          <AlertTriangle className="h-4 w-4 text-purple-400" />
          Listado de Errores de Secuencia y Diagnóstico Clínico (<code className="font-mono text-purple-300">psd_syserr.log</code>)
        </h3>
        <div className="overflow-x-auto max-h-[500px]">
          <table className="w-full text-left text-xs font-mono">
            <thead className="bg-slate-950/80 text-slate-400 uppercase text-[10px] sticky top-0">
              <tr>
                <th className="p-3">Timestamp</th>
                <th className="p-3">Variable CV</th>
                <th className="p-3">Archivo .e & Línea</th>
                <th className="p-3">Código Error</th>
                <th className="p-3">Impacto Clínico y Causa Raíz</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {records.map((r, i) => (
                <tr key={i} className="hover:bg-slate-800/40">
                  <td className="p-3 whitespace-nowrap text-slate-400">{r.timestamp}</td>
                  <td className="p-3 font-bold text-amber-400">{r.variable_name}</td>
                  <td className="p-3 text-slate-300">{r.source_file}:{r.line_number}</td>
                  <td className="p-3 text-slate-400">0x{r.error_code?.toString(16)}</td>
                  <td className="p-3 text-slate-200">{r.clinical_impact || r.message}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}

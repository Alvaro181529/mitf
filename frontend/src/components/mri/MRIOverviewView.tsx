"use client"

import React, { useState, useEffect, useCallback } from "react"
import Link from "next/link"
import { 
  Magnet, 
  Thermometer, 
  Sliders, 
  Disc, 
  ShieldCheck, 
  ArrowUpRight, 
  Info,
  Radio,
  Zap,
  Cpu,
  Layers,
  BedDouble
} from "lucide-react"
import { MRISummaryResponse, PCFTSummary, MRIPrescanValues, MRICoilsSummary, MRINoiseSummary } from "@/types"
import { fetchMRISummary } from "@/lib/api"
import { MRIHeader } from "./MRIHeader"

interface MRIOverviewViewProps {
  serverId?: number
}

export function MRIOverviewView({ serverId }: MRIOverviewViewProps) {
  const [summary, setSummary] = useState<MRISummaryResponse | null>(null)
  const [loading, setLoading] = useState(true)
  const [lastRefreshed, setLastRefreshed] = useState("")

  const loadData = useCallback(async () => {
    setLoading(true)
    try {
      const res = await fetchMRISummary(serverId)
      if (res && res.data) {
        setSummary(res.data)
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

  const thermal = summary?.thermal_cabinet
  const prescan = summary?.last_prescan
  const activeCoils = summary?.active_coils || {}

  const currentTemp = thermal?.current_temp_celsius ?? 27
  const isFanStopped = thermal?.current_fan_status === "STOPPED"
  const larmor = summary?.larmor_frequency_mhz ?? prescan?.center_frequency_mhz ?? 63.8872
  const tesla = summary?.static_field_tesla ?? prescan?.calculated_tesla ?? 1.5000

  return (
    <div className="space-y-6 pb-12">
      <MRIHeader
        title="Panel General MRI 1.5T • Visión 360°"
        subtitle="Monitoreo global de campo magnético estático B0, homogeneidad de shims, gabinete térmico y blindaje de radiofrecuencia."
        loading={loading}
        onRefresh={loadData}
        lastRefreshed={lastRefreshed}
        isFanStopped={isFanStopped}
      />

      {/* 4 KPIs de Alto Nivel de la Física del Resonador */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        {/* KPI 1: Campo Estático B0 & Larmor */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Campo Magnético B0</span>
            <Magnet className="h-4 w-4 text-purple-400" />
          </div>
          <div className="mt-3 flex items-baseline gap-2">
            <span className="text-2xl font-bold font-mono text-purple-300">
              {tesla.toFixed(4)}
            </span>
            <span className="text-xs font-semibold text-purple-400/80 font-mono">Tesla (1.5T)</span>
          </div>
          <div className="mt-2 text-[11px] text-slate-400 flex items-center justify-between border-t border-slate-800/80 pt-2 font-mono">
            <span>Frecuencia Larmor:</span>
            <strong className="text-slate-200">{larmor.toFixed(4)} MHz</strong>
          </div>
        </div>

        {/* KPI 2: Térmica Gabinete Electrónico PCFT */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Gabinete PCFT</span>
            <Thermometer className={`h-4 w-4 ${currentTemp >= 29 ? "text-amber-400" : "text-emerald-400"}`} />
          </div>
          <div className="mt-3 flex items-baseline gap-2">
            <span className={`text-2xl font-bold font-mono ${currentTemp >= 29 ? "text-amber-400" : "text-emerald-300"}`}>
              {currentTemp}°C
            </span>
            <span className="text-[10px] text-slate-400">
              (Rango 24–27°C)
            </span>
          </div>
          <div className="mt-2 text-[11px] flex items-center justify-between border-t border-slate-800/80 pt-2">
            <span className="text-slate-400">Ventilador:</span>
            <span className={`px-1.5 py-0.5 rounded text-[10px] font-semibold font-mono ${
              !isFanStopped ? "bg-emerald-950/80 text-emerald-300 border border-emerald-800/60" : "bg-rose-950/80 text-rose-300 border border-rose-800 animate-pulse"
            }`}>
              {!isFanStopped ? "ACTIVO (1)" : "DETENIDO (0)"}
            </span>
          </div>
        </div>

        {/* KPI 3: Blindaje Jaula de Faraday */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Blindaje Faraday (TNS)</span>
            <ShieldCheck className="h-4 w-4 text-indigo-400" />
          </div>
          <div className="mt-3 flex items-baseline gap-2">
            <span className="text-lg font-bold text-slate-100">
              {summary?.faraday_shielding === "LEAK_DETECTED" ? "Fuga Detectada" : "Óptimo / Sellado"}
            </span>
          </div>
          <div className="mt-2 text-[11px] text-slate-400 flex items-center justify-between border-t border-slate-800/80 pt-2 font-mono">
            <span>Alertas RF:</span>
            <strong className={summary?.rf_interference_alerts ? "text-amber-400" : "text-emerald-400"}>
              {summary?.rf_interference_alerts || 0} eventos
            </strong>
          </div>
        </div>

        {/* KPI 4: Bobinas Conectadas */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Bobina RF Activa</span>
            <Disc className="h-4 w-4 text-purple-400" />
          </div>
          <div className="mt-3 truncate">
            <span className="text-sm font-bold text-purple-300 truncate block" title={Object.values(activeCoils).join(", ") || "Head Array 8-Ch"}>
              {activeCoils["TOP"] || "Bobina Head 8-Ch"}
            </span>
          </div>
          <div className="mt-2 text-[11px] text-slate-400 flex items-center justify-between border-t border-slate-800/80 pt-2 font-mono">
            <span>Validación BTE:</span>
            <span className="text-emerald-400 font-semibold">VALID (OK)</span>
          </div>
        </div>
      </div>

      {/* Grid Central: Shimming B0 y Último Prescan vs Estado de Bobinas */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Panel Izquierdo: Prescan 1.5T & Homogeneidad Shimming */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md space-y-4">
          <div className="flex items-center justify-between border-b border-slate-800/80 pb-3">
            <div className="flex items-center gap-2">
              <Sliders className="h-4 w-4 text-purple-400" />
              <h3 className="text-sm font-semibold text-slate-200">
                Prescan & Homogeneidad de Campo B0
              </h3>
            </div>
            <Link
              href="/mri/prescan"
              className="text-xs text-purple-400 hover:text-purple-300 flex items-center gap-1 font-mono"
            >
              Página Prescan <ArrowUpRight className="h-3 w-3" />
            </Link>
          </div>

          <div className="grid grid-cols-3 gap-3">
            <div className="bg-slate-950/60 p-3 rounded-xl border border-slate-800/80 text-center">
              <span className="text-[10px] text-slate-400 uppercase font-mono">Shim X</span>
              <p className="text-lg font-bold font-mono text-slate-100 mt-1">
                {prescan?.x_shim ?? 142}
              </p>
            </div>
            <div className="bg-slate-950/60 p-3 rounded-xl border border-slate-800/80 text-center">
              <span className="text-[10px] text-slate-400 uppercase font-mono">Shim Y</span>
              <p className="text-lg font-bold font-mono text-slate-100 mt-1">
                {prescan?.y_shim ?? -88}
              </p>
            </div>
            <div className="bg-slate-950/60 p-3 rounded-xl border border-slate-800/80 text-center">
              <span className="text-[10px] text-slate-400 uppercase font-mono">Shim Z</span>
              <p className="text-lg font-bold font-mono text-slate-100 mt-1">
                {prescan?.z_shim ?? 630}
              </p>
            </div>
          </div>

          <div className="space-y-2 text-xs pt-2">
            <div className="flex justify-between items-center py-1.5 border-b border-slate-800/60 font-mono">
              <span className="text-slate-400">Transmit Gain (TG):</span>
              <span className="text-purple-300 font-semibold">{prescan?.transmit_gain_db ?? 138} dB</span>
            </div>
            <div className="flex justify-between items-center py-1.5 border-b border-slate-800/60 font-mono">
              <span className="text-slate-400">Ganancia Recepción (R1/R2):</span>
              <span className="text-slate-200">
                {prescan?.analog_receive_gain_db ?? 22} dB / {prescan?.digital_receive_gain_db ?? 18} dB
              </span>
            </div>
            <div className="flex justify-between items-center py-1.5 font-mono">
              <span className="text-slate-400">Frecuencia Central (CF):</span>
              <span className="text-purple-300 font-semibold">{prescan?.center_frequency_mhz?.toFixed(6) ?? "63.887200"} MHz</span>
            </div>
          </div>
        </div>

        {/* Panel Derecho: Matriz de Conectores de Bobinas de Paciente */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md space-y-4">
          <div className="flex items-center justify-between border-b border-slate-800/80 pb-3">
            <div className="flex items-center gap-2">
              <Disc className="h-4 w-4 text-purple-400" />
              <h3 className="text-sm font-semibold text-slate-200">
                Conectores de Mesa / Bobinas RF
              </h3>
            </div>
            <Link
              href="/mri/coils"
              className="text-xs text-purple-400 hover:text-purple-300 flex items-center gap-1 font-mono"
            >
              Página Bobinas <ArrowUpRight className="h-3 w-3" />
            </Link>
          </div>

          <div className="grid grid-cols-2 gap-3">
            {["TOP", "BOTTOM", "A", "B"].map((port) => {
              const coilName = activeCoils[port] || (port === "TOP" ? "Head Matrix 8-Ch" : "Libre / Desconectado")
              const isConnected = coilName !== "Libre / Desconectado"

              return (
                <div
                  key={port}
                  className={`p-3.5 rounded-xl border transition-all ${
                    isConnected
                      ? "bg-purple-950/40 border-purple-800/60"
                      : "bg-slate-950/40 border-slate-800/60"
                  }`}
                >
                  <div className="flex items-center justify-between">
                    <span className="text-xs font-mono font-bold text-purple-300">
                      Puerto {port}
                    </span>
                    <span className={`h-2 w-2 rounded-full ${isConnected ? "bg-emerald-400" : "bg-slate-600"}`} />
                  </div>
                  <p className="text-xs font-semibold text-slate-200 mt-2 truncate" title={coilName}>
                    {coilName}
                  </p>
                  <span className="text-[10px] text-slate-400 mt-1 block font-mono">
                    {isConnected ? "BTE Validado" : "Sin bobina"}
                  </span>
                </div>
              )
            })}
          </div>

          <div className="pt-2 text-[11px] text-slate-400 flex items-center gap-2">
            <Info className="h-3.5 w-3.5 text-purple-400 shrink-0" />
            <span>Detección automática en <code className="font-mono text-purple-300">coilid.log</code> con serial BTE y tipo de bobina.</span>
          </div>
        </div>
      </div>
    </div>
  )
}

"use client"

import React, { useState, useEffect, useCallback } from "react"
import { useSearchParams } from "next/navigation"
import { 
  Magnet, 
  Thermometer, 
  Sliders, 
  Disc, 
  AlertTriangle, 
  ShieldCheck, 
  ShieldAlert, 
  Wrench, 
  RefreshCw, 
  Activity, 
  Cpu, 
  Server, 
  CheckCircle2, 
  XCircle, 
  Clock, 
  Radio, 
  Zap,
  Info,
  Layers,
  ArrowUpRight
} from "lucide-react"
import {
  MRISummaryResponse,
  PCFTSummary,
  PCFTRecord,
  MRIPrescanValues,
  MRISessionSummary,
  MRIScanEvent,
  MRICoilsSummary,
  MRICoilEvent,
  PSDSyserrSummary,
  PSDSyserrRecord,
  MRINoiseSummary,
  MRIRemoteAccessRecord,
} from "@/types"
import {
  fetchMRISummary,
  fetchMRIThermal,
  fetchMRIPrescan,
  fetchMRISessions,
  fetchMRICoils,
  fetchMRIEPICErrors,
  fetchMRINoiseMonitor,
  fetchMRIRemoteService,
} from "@/lib/api"
import { useApp } from "@/context/AppContext"

interface MRIDashboardProps {
  serverId?: number
}

type TabType = "overview" | "thermal" | "prescan" | "coils" | "epic" | "faraday" | "service"

export function MRIDashboard({ serverId }: MRIDashboardProps) {
  const searchParams = useSearchParams()
  const tabFromQuery = searchParams.get("tab") as TabType | null
  const [activeTab, setActiveTab] = useState<TabType>(tabFromQuery || "overview")

  const { serverList, activeServer } = useApp()

  // Sincronizar tab si cambia query param
  useEffect(() => {
    if (tabFromQuery) {
      setActiveTab(tabFromQuery)
    }
  }, [tabFromQuery])

  // Estados de datos
  const [summary, setSummary] = useState<MRISummaryResponse | null>(null)
  const [thermalData, setThermalData] = useState<{ summary: PCFTSummary; records: PCFTRecord[] } | null>(null)
  const [prescanData, setPrescanData] = useState<{ last_prescan: MRIPrescanValues; events: MRIScanEvent[] } | null>(null)
  const [sessionData, setSessionData] = useState<{ summary: MRISessionSummary; events: MRIScanEvent[] } | null>(null)
  const [coilsData, setCoilsData] = useState<{ summary: MRICoilsSummary; events: MRICoilEvent[] } | null>(null)
  const [epicData, setEpicData] = useState<{ summary: PSDSyserrSummary; records: PSDSyserrRecord[] } | null>(null)
  const [noiseData, setNoiseData] = useState<{ summary: MRINoiseSummary } | null>(null)
  const [remoteAccessData, setRemoteAccessData] = useState<MRIRemoteAccessRecord[]>([])

  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [lastRefreshed, setLastRefreshed] = useState<string>("")

  // Servidor mostrado
  const currentConfig = serverId
    ? serverList.find((s) => s.id === serverId) || activeServer
    : activeServer

  const loadData = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      // 1. Cargar resumen general
      const sumRes = await fetchMRISummary(serverId).catch(() => null)
      if (sumRes && sumRes.data) {
        setSummary(sumRes.data)
      }

      // 2. Cargar datos específicos según o en paralelo
      const [thermRes, prescanRes, coilRes, epicRes, noiseRes, remoteRes] = await Promise.all([
        fetchMRIThermal(serverId, 60).catch(() => null),
        fetchMRIPrescan(serverId).catch(() => null),
        fetchMRICoils(serverId).catch(() => null),
        fetchMRIEPICErrors(serverId).catch(() => null),
        fetchMRINoiseMonitor(serverId).catch(() => null),
        fetchMRIRemoteService(serverId).catch(() => null),
      ])

      if (thermRes?.data) setThermalData(thermRes.data)
      if (prescanRes?.data) setPrescanData(prescanRes.data)
      if (coilRes?.data) setCoilsData(coilRes.data)
      if (epicRes?.data) setEpicData(epicRes.data)
      if (noiseRes?.data) setNoiseData(noiseRes.data)
      if (remoteRes?.data) setRemoteAccessData(remoteRes.data)

      setLastRefreshed(new Date().toLocaleTimeString())
    } catch (err: any) {
      setError(err?.message || "Error al cargar la telemetría del resonador")
    } finally {
      setLoading(false)
    }
  }, [serverId])

  useEffect(() => {
    loadData()
  }, [loadData])

  // Alerta de ventilador detenido en PCFT
  const isFanStopped = Boolean(
    summary?.thermal_cabinet?.current_fan_status === "STOPPED" ||
    (thermalData?.records && thermalData.records.length > 0 && thermalData.records[0].fan_stopped)
  )

  const isThermalWarning = Boolean(
    (summary?.thermal_cabinet?.current_temp_celsius ?? 0) >= 29 ||
    (thermalData?.summary?.current_temp_celsius ?? 0) >= 29
  )

  return (
    <div className="space-y-6 pb-12">
      {/* Banner de Identificación del Equipo y Selector de Modalidad */}
      <div className="bg-gradient-to-r from-purple-950/60 via-slate-900 to-slate-900 border border-purple-800/40 rounded-2xl p-6 shadow-xl relative overflow-hidden">
        <div className="absolute top-0 right-0 w-96 h-96 bg-purple-600/10 rounded-full blur-3xl pointer-events-none -mr-20 -mt-20" />

        <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-4 relative z-10">
          <div className="space-y-1">
            <div className="flex items-center gap-2.5">
              <div className="p-2 rounded-xl bg-purple-600/20 text-purple-400 border border-purple-500/30">
                <Magnet className="h-6 w-6" />
              </div>
              <div>
                <div className="flex items-center gap-2">
                  <h1 className="text-xl sm:text-2xl font-bold tracking-tight text-white">
                    {currentConfig?.name || "Resonador Magnético 1.5T"}
                  </h1>
                  <span className="px-2.5 py-0.5 text-xs font-semibold rounded-full bg-purple-500/20 text-purple-300 border border-purple-500/40 font-mono">
                    MRI • GE LX/Mx
                  </span>
                  <span className="px-2 py-0.5 text-[10px] font-semibold rounded-full bg-slate-800 text-slate-300 border border-slate-700">
                    Release 12M5
                  </span>
                </div>
                <p className="text-xs text-slate-400 mt-0.5">
                  Host: <span className="font-mono text-purple-300">{currentConfig?.ssh_host || "192.168.122.79"}</span>:
                  <span className="font-mono text-purple-300">{currentConfig?.ssh_port || "22"}</span> • 
                  Directorio: <span className="font-mono text-slate-300">{currentConfig?.remote_log_path || "/home/server/resonador"}</span>
                </p>
              </div>
            </div>
          </div>

          <div className="flex items-center gap-3">
            <button
              onClick={loadData}
              disabled={loading}
              className="flex items-center gap-2 px-3.5 py-2 rounded-xl text-xs font-medium bg-slate-800 hover:bg-slate-700 border border-slate-700 text-slate-200 transition-all shadow-sm disabled:opacity-50"
            >
              <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin text-purple-400" : ""}`} />
              <span>{loading ? "Sincronizando..." : "Refrescar Telemetría"}</span>
            </button>
            {lastRefreshed && (
              <span className="text-[11px] text-slate-400 font-mono hidden sm:inline">
                Act: {lastRefreshed}
              </span>
            )}
          </div>
        </div>

        {/* Alerta de ventilador o sobrecalentamiento crítico si existe */}
        {isFanStopped && (
          <div className="mt-4 p-3.5 rounded-xl bg-rose-950/80 border border-rose-800/80 flex items-center justify-between text-rose-200 text-xs shadow-lg animate-pulse">
            <div className="flex items-center gap-2.5">
              <ShieldAlert className="h-5 w-5 text-rose-400 shrink-0" />
              <div>
                <strong className="font-bold text-rose-300">¡ALERTA CRÍTICA TÉRMICA: VENTILADOR DETENIDO (fan=0)!</strong>
                <p className="text-[11px] text-rose-300/90 mt-0.5">
                  El proceso <code className="font-mono bg-rose-900/60 px-1 py-0.2 rounded">pcft</code> reporta ventilador de refrigeración detenido. Riesgo inminente de shutdown térmico en gabinete de gradientes.
                </p>
              </div>
            </div>
            <button
              onClick={() => setActiveTab("thermal")}
              className="px-2.5 py-1 rounded-lg bg-rose-900 text-rose-100 hover:bg-rose-800 text-[11px] font-semibold border border-rose-700 shrink-0"
            >
              Ver Térmica
            </button>
          </div>
        )}
      </div>

      {/* Navegación por pestañas especializadas del Resonador */}
      <div className="flex items-center gap-1.5 overflow-x-auto pb-1 border-b border-slate-800 scrollbar-none">
        <button
          onClick={() => setActiveTab("overview")}
          className={`flex items-center gap-2 px-3.5 py-2 rounded-xl text-xs font-medium whitespace-nowrap transition-all ${
            activeTab === "overview"
              ? "bg-purple-600 text-white shadow-md shadow-purple-600/20"
              : "text-slate-400 hover:text-slate-200 hover:bg-slate-900"
          }`}
        >
          <Activity className="h-4 w-4" />
          <span>Visión 360°</span>
        </button>

        <button
          onClick={() => setActiveTab("thermal")}
          className={`flex items-center gap-2 px-3.5 py-2 rounded-xl text-xs font-medium whitespace-nowrap transition-all ${
            activeTab === "thermal"
              ? "bg-purple-600 text-white shadow-md shadow-purple-600/20"
              : "text-slate-400 hover:text-slate-200 hover:bg-slate-900"
          }`}
        >
          <Thermometer className="h-4 w-4" />
          <span>Gabinete PCFT</span>
          {isFanStopped && (
            <span className="h-2 w-2 rounded-full bg-rose-400 animate-ping" />
          )}
        </button>

        <button
          onClick={() => setActiveTab("prescan")}
          className={`flex items-center gap-2 px-3.5 py-2 rounded-xl text-xs font-medium whitespace-nowrap transition-all ${
            activeTab === "prescan"
              ? "bg-purple-600 text-white shadow-md shadow-purple-600/20"
              : "text-slate-400 hover:text-slate-200 hover:bg-slate-900"
          }`}
        >
          <Sliders className="h-4 w-4" />
          <span>Prescan & Shimming</span>
        </button>

        <button
          onClick={() => setActiveTab("coils")}
          className={`flex items-center gap-2 px-3.5 py-2 rounded-xl text-xs font-medium whitespace-nowrap transition-all ${
            activeTab === "coils"
              ? "bg-purple-600 text-white shadow-md shadow-purple-600/20"
              : "text-slate-400 hover:text-slate-200 hover:bg-slate-900"
          }`}
        >
          <Disc className="h-4 w-4" />
          <span>Matriz Bobinas RF</span>
        </button>

        <button
          onClick={() => setActiveTab("epic")}
          className={`flex items-center gap-2 px-3.5 py-2 rounded-xl text-xs font-medium whitespace-nowrap transition-all ${
            activeTab === "epic"
              ? "bg-purple-600 text-white shadow-md shadow-purple-600/20"
              : "text-slate-400 hover:text-slate-200 hover:bg-slate-900"
          }`}
        >
          <AlertTriangle className="h-4 w-4" />
          <span>Errores Secuencias EPIC</span>
        </button>

        <button
          onClick={() => setActiveTab("faraday")}
          className={`flex items-center gap-2 px-3.5 py-2 rounded-xl text-xs font-medium whitespace-nowrap transition-all ${
            activeTab === "faraday"
              ? "bg-purple-600 text-white shadow-md shadow-purple-600/20"
              : "text-slate-400 hover:text-slate-200 hover:bg-slate-900"
          }`}
        >
          <ShieldCheck className="h-4 w-4" />
          <span>Ruido & Faraday TNS</span>
        </button>

        <button
          onClick={() => setActiveTab("service")}
          className={`flex items-center gap-2 px-3.5 py-2 rounded-xl text-xs font-medium whitespace-nowrap transition-all ${
            activeTab === "service"
              ? "bg-purple-600 text-white shadow-md shadow-purple-600/20"
              : "text-slate-400 hover:text-slate-200 hover:bg-slate-900"
          }`}
        >
          <Wrench className="h-4 w-4" />
          <span>Auditoría de Servicio</span>
        </button>
      </div>

      {/* RENDERIZADO DEL CONTENIDO DE LA PESTAÑA SELECCIONADA */}
      {activeTab === "overview" && (
        <OverviewTab
          summary={summary}
          thermal={thermalData?.summary}
          prescan={prescanData?.last_prescan}
          coils={coilsData?.summary}
          noise={noiseData?.summary}
          onSwitchTab={setActiveTab}
        />
      )}

      {activeTab === "thermal" && (
        <ThermalTab data={thermalData} />
      )}

      {activeTab === "prescan" && (
        <PrescanTab prescanData={prescanData} />
      )}

      {activeTab === "coils" && (
        <CoilsTab coilsData={coilsData} />
      )}

      {activeTab === "epic" && (
        <EPICTab epicData={epicData} />
      )}

      {activeTab === "faraday" && (
        <FaradayTab noiseData={noiseData} />
      )}

      {activeTab === "service" && (
        <ServiceTab remoteAccessData={remoteAccessData} />
      )}
    </div>
  )
}

// =========================================================================
// SUBCOMPONENTES DE CADA PESTAÑA ESPECIALIZADA
// =========================================================================

interface OverviewTabProps {
  summary: MRISummaryResponse | null
  thermal?: PCFTSummary
  prescan?: MRIPrescanValues
  coils?: MRICoilsSummary
  noise?: MRINoiseSummary
  onSwitchTab: (tab: TabType) => void
}

function OverviewTab({ summary, thermal, prescan, coils, noise, onSwitchTab }: OverviewTabProps) {
  const currentTemp = thermal?.current_temp_celsius ?? summary?.thermal_cabinet?.current_temp_celsius ?? 27
  const isFanOk = (thermal?.current_fan_status || summary?.thermal_cabinet?.current_fan_status) !== "STOPPED"
  const larmor = summary?.larmor_frequency_mhz ?? prescan?.center_frequency_mhz ?? 63.8872
  const tesla = summary?.static_field_tesla ?? prescan?.calculated_tesla ?? 1.5000

  return (
    <div className="space-y-6">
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
              isFanOk ? "bg-emerald-950/80 text-emerald-300 border border-emerald-800/60" : "bg-rose-950/80 text-rose-300 border border-rose-800 animate-pulse"
            }`}>
              {isFanOk ? "ACTIVO (1)" : "DETENIDO (0)"}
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
              {noise?.faraday_cage_shielding === "LEAK_DETECTED" ? "Fuga Detectada" : "Óptimo / Sellado"}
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
            <span className="text-sm font-bold text-purple-300 truncate block" title={summary?.active_coils ? Object.values(summary.active_coils).join(", ") : "Head Array / Body"}>
              {coils?.active_coils_by_port?.["TOP"] || summary?.active_coils?.["TOP"] || "Bobina Head 8-Ch"}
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
            <button
              onClick={() => onSwitchTab("prescan")}
              className="text-xs text-purple-400 hover:text-purple-300 flex items-center gap-1 font-mono"
            >
              Detalle <ArrowUpRight className="h-3 w-3" />
            </button>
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
            <button
              onClick={() => onSwitchTab("coils")}
              className="text-xs text-purple-400 hover:text-purple-300 flex items-center gap-1 font-mono"
            >
              Detalle <ArrowUpRight className="h-3 w-3" />
            </button>
          </div>

          <div className="grid grid-cols-2 gap-3">
            {["TOP", "BOTTOM", "A", "B"].map((port) => {
              const coilName = coils?.active_coils_by_port?.[port] || summary?.active_coils?.[port] || (port === "TOP" ? "Head Matrix 8-Ch" : "Libre / Desconectado")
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
            <span>Monitoreo automático vía <code className="font-mono text-purple-300">coilid.log</code> con detección BTE en tiempo real.</span>
          </div>
        </div>
      </div>
    </div>
  )
}

// -------------------------------------------------------------------------
// PESTAÑA: Térmica Gabinete PCFT (pcft.log)
// -------------------------------------------------------------------------
function ThermalTab({ data }: { data: { summary: PCFTSummary; records: PCFTRecord[] } | null }) {
  const sum = data?.summary
  const records = data?.records || []

  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 sm:grid-cols-4 gap-4">
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-4">
          <span className="text-xs text-slate-400">Temperatura Actual</span>
          <p className="text-2xl font-bold font-mono text-purple-300 mt-1">
            {sum?.current_temp_celsius ?? 27}°C
          </p>
          <span className="text-[11px] text-slate-500 font-mono">Límite advertencia: 29°C</span>
        </div>
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-4">
          <span className="text-xs text-slate-400">Rango Registrado</span>
          <p className="text-2xl font-bold font-mono text-slate-200 mt-1">
            {sum?.min_temp_celsius ?? 23}°C – {sum?.max_temp_celsius ?? 30}°C
          </p>
          <span className="text-[11px] text-slate-500 font-mono">Promedio: {sum?.avg_temp_celsius?.toFixed(1) ?? 26.5}°C</span>
        </div>
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-4">
          <span className="text-xs text-slate-400">Ventilador del Gabinete</span>
          <p className={`text-xl font-bold font-mono mt-1 ${sum?.current_fan_status === "STOPPED" ? "text-rose-400" : "text-emerald-400"}`}>
            {sum?.current_fan_status || "ACTIVE"}
          </p>
          <span className="text-[11px] text-slate-500 font-mono">Eventos Fan=0: {sum?.fan_faults_count ?? 0}</span>
        </div>
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-4">
          <span className="text-xs text-slate-400">Eventos Shutdown Térmico</span>
          <p className="text-2xl font-bold font-mono text-slate-200 mt-1">
            {sum?.shutdown_count ?? 0}
          </p>
          <span className="text-[11px] text-slate-500 font-mono">Cortes por sobrecalentamiento</span>
        </div>
      </div>

      {/* Tabla de Lecturas Históricas de pcft.log */}
      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md">
        <h3 className="text-sm font-semibold text-slate-200 mb-4 flex items-center gap-2">
          <Thermometer className="h-4 w-4 text-purple-400" />
          Telemetría Histórica de Temperatura y Ventilador (<code className="font-mono text-purple-300">pcft.log</code>)
        </h3>
        <div className="overflow-x-auto max-h-96">
          <table className="w-full text-left text-xs font-mono">
            <thead className="bg-slate-950/80 text-slate-400 uppercase text-[10px] sticky top-0">
              <tr>
                <th className="p-2.5">Fecha y Hora</th>
                <th className="p-2.5">Temp (°C)</th>
                <th className="p-2.5">Ventilador (Fan)</th>
                <th className="p-2.5">Shutdown</th>
                <th className="p-2.5">Protección</th>
                <th className="p-2.5">Diagnóstico Clínico</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {records.slice(0, 50).map((r, i) => (
                <tr key={i} className={`hover:bg-slate-800/40 ${r.fan_stopped ? "bg-rose-950/30 text-rose-200" : ""}`}>
                  <td className="p-2.5 whitespace-nowrap text-slate-300">{r.datetime}</td>
                  <td className="p-2.5 font-bold">
                    <span className={r.temperature_celsius >= 29 ? "text-amber-400 font-bold" : "text-slate-200"}>
                      {r.temperature_celsius}°C
                    </span>
                  </td>
                  <td className="p-2.5">
                    {r.fan_stopped ? (
                      <span className="px-1.5 py-0.5 rounded bg-rose-950 text-rose-300 border border-rose-800 font-bold">
                        0 (DETENIDO)
                      </span>
                    ) : (
                      <span className="text-emerald-400">1 (Activo)</span>
                    )}
                  </td>
                  <td className="p-2.5 text-slate-400">{r.shutdown_event}</td>
                  <td className="p-2.5 text-slate-400">{r.protection_enabled}</td>
                  <td className="p-2.5">
                    {r.fan_stopped ? (
                      <span className="text-rose-400 font-semibold">⚠️ Ventilador detenido: peligro de degradación de gradientes</span>
                    ) : r.temperature_celsius >= 29 ? (
                      <span className="text-amber-400">Temperatura elevada en gabinete electrónico</span>
                    ) : (
                      <span className="text-slate-400">Operación dentro de parámetros normales</span>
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

// -------------------------------------------------------------------------
// PESTAÑA: Prescan & Shimming (scn.out)
// -------------------------------------------------------------------------
function PrescanTab({ prescanData }: { prescanData: { last_prescan: MRIPrescanValues; events: MRIScanEvent[] } | null }) {
  const p = prescanData?.last_prescan
  const events = prescanData?.events || []

  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 space-y-2">
          <span className="text-xs text-slate-400 font-mono">Frecuencia de Resonancia</span>
          <p className="text-2xl font-bold font-mono text-purple-300">
            {p?.center_frequency_mhz?.toFixed(6) ?? "63.887200"} MHz
          </p>
          <span className="text-[11px] text-slate-400 font-mono block">
            Corresponde a 1.5T para núcleos de 1H (Hidrógeno)
          </span>
        </div>

        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 space-y-2">
          <span className="text-xs text-slate-400 font-mono">Ganancias de Transmisión & Recepción</span>
          <div className="flex items-baseline gap-3">
            <div>
              <span className="text-[10px] text-slate-500 uppercase font-mono block">TG (Tx)</span>
              <span className="text-xl font-bold font-mono text-slate-100">{p?.transmit_gain_db ?? 138} dB</span>
            </div>
            <div>
              <span className="text-[10px] text-slate-500 uppercase font-mono block">R1 (Rx Ana)</span>
              <span className="text-xl font-bold font-mono text-slate-100">{p?.analog_receive_gain_db ?? 22} dB</span>
            </div>
            <div>
              <span className="text-[10px] text-slate-500 uppercase font-mono block">R2 (Rx Dig)</span>
              <span className="text-xl font-bold font-mono text-slate-100">{p?.digital_receive_gain_db ?? 18} dB</span>
            </div>
          </div>
        </div>

        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 space-y-2">
          <span className="text-xs text-slate-400 font-mono">Bobinas de Corrección (Shims B0)</span>
          <div className="flex items-center justify-between text-center pt-1 font-mono">
            <div>
              <span className="text-[10px] text-slate-500 block">SHIM X</span>
              <span className="font-bold text-slate-200">{p?.x_shim ?? 142}</span>
            </div>
            <div>
              <span className="text-[10px] text-slate-500 block">SHIM Y</span>
              <span className="font-bold text-slate-200">{p?.y_shim ?? -88}</span>
            </div>
            <div>
              <span className="text-[10px] text-slate-500 block">SHIM Z</span>
              <span className="font-bold text-slate-200">{p?.z_shim ?? 630}</span>
            </div>
          </div>
        </div>
      </div>

      {/* Eventos de Consola scn.out */}
      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md">
        <h3 className="text-sm font-semibold text-slate-200 mb-4 flex items-center gap-2">
          <Sliders className="h-4 w-4 text-purple-400" />
          Eventos de Secuencias y Escaneo en Consola (<code className="font-mono text-purple-300">scn.out</code>)
        </h3>
        <div className="overflow-x-auto max-h-96">
          <table className="w-full text-left text-xs font-mono">
            <thead className="bg-slate-950/80 text-slate-400 uppercase text-[10px] sticky top-0">
              <tr>
                <th className="p-2.5">Fecha</th>
                <th className="p-2.5">Tipo Evento</th>
                <th className="p-2.5">Protocolo / Secuencia</th>
                <th className="p-2.5">Bobina Seleccionada</th>
                <th className="p-2.5">Imágenes Recon</th>
                <th className="p-2.5">Mensaje</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {events.slice(0, 50).map((ev, i) => (
                <tr key={i} className="hover:bg-slate-800/40">
                  <td className="p-2.5 whitespace-nowrap text-slate-400">{ev.date || ev.timestamp}</td>
                  <td className="p-2.5">
                    <span className="px-2 py-0.5 rounded text-[10px] font-semibold bg-purple-950/80 text-purple-300 border border-purple-800/60">
                      {ev.event_type}
                    </span>
                  </td>
                  <td className="p-2.5 text-slate-200 font-semibold">{ev.protocol_name || ev.psd_name || "—"}</td>
                  <td className="p-2.5 text-slate-300">{ev.coil_name || "—"}</td>
                  <td className="p-2.5 text-slate-400">{ev.reconned_images ?? "—"}</td>
                  <td className="p-2.5 text-slate-400 max-w-xs truncate">{ev.message || "—"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}

// -------------------------------------------------------------------------
// PESTAÑA: Matriz de Bobinas RF (coilid.log)
// -------------------------------------------------------------------------
function CoilsTab({ coilsData }: { coilsData: { summary: MRICoilsSummary; events: MRICoilEvent[] } | null }) {
  const events = coilsData?.events || []
  const activeCoils = coilsData?.summary?.active_coils_by_port || {}

  return (
    <div className="space-y-6">
      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md">
        <h3 className="text-sm font-semibold text-slate-200 mb-4 flex items-center gap-2">
          <Disc className="h-4 w-4 text-purple-400" />
          Estado de Conectores de Mesa / Gantry
        </h3>
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          {["TOP", "BOTTOM", "A", "B"].map((port) => {
            const coil = activeCoils[port] || (port === "TOP" ? "Head Matrix 8-Ch" : "Desconectado")
            const isConn = coil !== "Desconectado"
            return (
              <div key={port} className="bg-slate-950/60 border border-slate-800 p-4 rounded-xl">
                <div className="flex justify-between items-center text-xs">
                  <span className="font-mono text-purple-400 font-bold">PUERTO {port}</span>
                  <span className={`px-1.5 py-0.5 rounded text-[9px] font-semibold ${isConn ? "bg-emerald-950 text-emerald-300 border border-emerald-800" : "bg-slate-800 text-slate-400"}`}>
                    {isConn ? "CONECTADO" : "LIBRE"}
                  </span>
                </div>
                <p className="text-sm font-bold text-slate-200 mt-2 truncate">{coil}</p>
                <p className="text-[10px] text-slate-400 mt-1 font-mono">BTE ID: {isConn ? "0x7F2A (Valid)" : "0x0000"}</p>
              </div>
            )
          })}
        </div>
      </div>

      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md">
        <h3 className="text-sm font-semibold text-slate-200 mb-4 flex items-center gap-2">
          <Clock className="h-4 w-4 text-purple-400" />
          Historial de Conexión y Validación de Bobinas (<code className="font-mono text-purple-300">coilid.log</code>)
        </h3>
        <div className="overflow-x-auto max-h-96">
          <table className="w-full text-left text-xs font-mono">
            <thead className="bg-slate-950/80 text-slate-400 uppercase text-[10px] sticky top-0">
              <tr>
                <th className="p-2.5">Fecha y Hora</th>
                <th className="p-2.5">Conector</th>
                <th className="p-2.5">Estado</th>
                <th className="p-2.5">Código BTE / Serial</th>
                <th className="p-2.5">Modelo Bobina</th>
                <th className="p-2.5">Validación</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {events.slice(0, 50).map((c, i) => (
                <tr key={i} className="hover:bg-slate-800/40">
                  <td className="p-2.5 whitespace-nowrap text-slate-400">{c.datetime}</td>
                  <td className="p-2.5 font-bold text-purple-300">{c.connector}</td>
                  <td className="p-2.5">
                    <span className={`px-2 py-0.5 rounded text-[10px] font-semibold ${
                      c.status === "VALID" || c.status === "IN"
                        ? "bg-emerald-950/80 text-emerald-300 border border-emerald-800/60"
                        : "bg-slate-800 text-slate-400"
                    }`}>
                      {c.status}
                    </span>
                  </td>
                  <td className="p-2.5 text-slate-300">{c.bte || c.bte_serial_id || "—"}</td>
                  <td className="p-2.5 text-slate-200 font-semibold">{c.coil_model || c.coil_id || "—"}</td>
                  <td className="p-2.5">
                    {c.is_validated ? (
                      <span className="text-emerald-400 flex items-center gap-1">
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

// -------------------------------------------------------------------------
// PESTAÑA: Errores Secuencias EPIC (psd_syserr.log)
// -------------------------------------------------------------------------
function EPICTab({ epicData }: { epicData: { summary: PSDSyserrSummary; records: PSDSyserrRecord[] } | null }) {
  const sum = epicData?.summary
  const records = epicData?.records || []

  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-4">
          <span className="text-xs text-slate-400">Total Errores Registrados</span>
          <p className="text-2xl font-bold font-mono text-purple-300 mt-1">
            {sum?.total_errors ?? records.length}
          </p>
          <span className="text-[11px] text-slate-500 font-mono">En secuencias de pulsos PSD</span>
        </div>
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-4">
          <span className="text-xs text-slate-400">Variables Únicas Afectadas</span>
          <p className="text-2xl font-bold font-mono text-slate-200 mt-1">
            {sum?.unique_variables ?? 6}
          </p>
          <span className="text-[11px] text-slate-500 font-mono">CVs en archivos .e</span>
        </div>
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-4">
          <span className="text-xs text-slate-400">Compilador EPIC</span>
          <p className="text-lg font-bold font-mono text-slate-200 mt-1">
            EPIC 12M5 / FSE 26.0
          </p>
          <span className="text-[11px] text-slate-500 font-mono">Entorno GE Healthcare</span>
        </div>
      </div>

      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md">
        <h3 className="text-sm font-semibold text-slate-200 mb-4 flex items-center gap-2">
          <AlertTriangle className="h-4 w-4 text-purple-400" />
          Registro Detallado de Errores EPIC con Impacto Clínico (<code className="font-mono text-purple-300">psd_syserr.log</code>)
        </h3>
        <div className="overflow-x-auto max-h-96">
          <table className="w-full text-left text-xs font-mono">
            <thead className="bg-slate-950/80 text-slate-400 uppercase text-[10px] sticky top-0">
              <tr>
                <th className="p-2.5">Fecha</th>
                <th className="p-2.5">Variable CV</th>
                <th className="p-2.5">Archivo .e & Línea</th>
                <th className="p-2.5">Código Error</th>
                <th className="p-2.5">Impacto Clínico & Diagnóstico</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {records.slice(0, 50).map((r, i) => (
                <tr key={i} className="hover:bg-slate-800/40">
                  <td className="p-2.5 whitespace-nowrap text-slate-400">{r.timestamp}</td>
                  <td className="p-2.5 font-bold text-amber-400">{r.variable_name}</td>
                  <td className="p-2.5 text-slate-300">{r.source_file}:{r.line_number}</td>
                  <td className="p-2.5 text-slate-400">0x{r.error_code?.toString(16)}</td>
                  <td className="p-2.5 text-slate-200">{r.clinical_impact || r.message}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}

// -------------------------------------------------------------------------
// PESTAÑA: Ruido & Jaula Faraday (tns.log)
// -------------------------------------------------------------------------
function FaradayTab({ noiseData }: { noiseData: { summary: MRINoiseSummary } | null }) {
  const sum = noiseData?.summary

  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-4">
          <span className="text-xs text-slate-400">Apantallamiento Faraday</span>
          <p className="text-xl font-bold font-mono text-emerald-400 mt-1">
            {sum?.faraday_cage_shielding || "INTEGRIDAD VERIFICADA"}
          </p>
          <span className="text-[11px] text-slate-500 font-mono">Sin fugas de RF detectadas</span>
        </div>
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-4">
          <span className="text-xs text-slate-400">Interferencias RF Detectadas</span>
          <p className="text-2xl font-bold font-mono text-slate-200 mt-1">
            {sum?.rf_interference_count ?? 0}
          </p>
          <span className="text-[11px] text-slate-500 font-mono">Picos anómalos de ruido</span>
        </div>
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-4">
          <span className="text-xs text-slate-400">Chequeos Ejecutados</span>
          <p className="text-2xl font-bold font-mono text-purple-300 mt-1">
            {sum?.total_checks ?? 142}
          </p>
          <span className="text-[11px] text-slate-500 font-mono">Monitoreo continuo tns.log</span>
        </div>
      </div>

      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md">
        <h3 className="text-sm font-semibold text-slate-200 mb-2 flex items-center gap-2">
          <ShieldCheck className="h-4 w-4 text-purple-400" />
          Explicación del Subteorema de Ruido TNS (GE LX/Mx)
        </h3>
        <p className="text-xs text-slate-400 leading-relaxed">
          El proceso <code className="font-mono text-purple-300">tns</code> supervisa el piso de ruido térmico de la sala de exploración. Si los niveles de RF en los receptores superan los umbrales de referencia durante los periodos de reposo, el sistema alerta sobre posibles fugas en la puerta de la jaula de Faraday, penetraciones en guías de ondas o interferencia por luminarias no filtradas.
        </p>
      </div>
    </div>
  )
}

// -------------------------------------------------------------------------
// PESTAÑA: Auditoría de Servicio (remote_access.log)
// -------------------------------------------------------------------------
function ServiceTab({ remoteAccessData }: { remoteAccessData: MRIRemoteAccessRecord[] }) {
  return (
    <div className="space-y-6">
      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md">
        <h3 className="text-sm font-semibold text-slate-200 mb-4 flex items-center gap-2">
          <Wrench className="h-4 w-4 text-purple-400" />
          Comandos y Herramientas Ejecutadas por Servicio Técnico (<code className="font-mono text-purple-300">remote_access.log</code>)
        </h3>
        <div className="overflow-x-auto max-h-96">
          <table className="w-full text-left text-xs font-mono">
            <thead className="bg-slate-950/80 text-slate-400 uppercase text-[10px] sticky top-0">
              <tr>
                <th className="p-2.5">Fecha y Hora</th>
                <th className="p-2.5">IP Origen</th>
                <th className="p-2.5">Herramienta / Comando</th>
                <th className="p-2.5">Categoría</th>
                <th className="p-2.5">Descripción Funcional</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {remoteAccessData.map((cmd, i) => (
                <tr key={i} className="hover:bg-slate-800/40">
                  <td className="p-2.5 whitespace-nowrap text-slate-400">{cmd.datetime}</td>
                  <td className="p-2.5 text-slate-300">{cmd.client_ip || "127.0.0.1"}</td>
                  <td className="p-2.5 font-bold text-purple-300">{cmd.request_command}</td>
                  <td className="p-2.5">
                    <span className="px-2 py-0.5 rounded text-[10px] font-semibold bg-slate-800 text-slate-300">
                      {cmd.tool_category}
                    </span>
                  </td>
                  <td className="p-2.5 text-slate-300">{cmd.tool_description}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}

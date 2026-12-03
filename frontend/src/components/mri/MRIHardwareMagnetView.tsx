"use client"

import React, { useState, useEffect, useCallback, useMemo } from "react"
import {
  Magnet,
  Cpu,
  Zap,
  Radio,
  ShieldCheck,
  FileCode2,
  HardDrive,
  CheckCircle2,
  AlertTriangle,
  Search,
  Activity,
  Snowflake,
  Sliders,
  Server,
  Layers,
} from "lucide-react"
import { MRIHardwareMagnetSummary } from "@/types"
import { fetchMRIHardwareMagnet } from "@/lib/api"
import { MRIHeader } from "./MRIHeader"

interface MRIHardwareMagnetViewProps {
  serverId?: number
}

export function MRIHardwareMagnetView({ serverId }: MRIHardwareMagnetViewProps) {
  const [data, setData] = useState<MRIHardwareMagnetSummary | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [lastRefreshed, setLastRefreshed] = useState("")
  const [subsystemFilter, setSubsystemFilter] = useState("ALL")
  const [boardSearch, setBoardSearch] = useState("")

  const loadData = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const res = await fetchMRIHardwareMagnet(serverId)
      if (res && res.data) {
        setData(res.data)
      }
      setLastRefreshed(new Date().toLocaleTimeString())
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Error cargando telemetría de hardware e imán")
    } finally {
      setLoading(false)
    }
  }, [serverId])

  useEffect(() => {
    loadData()
  }, [loadData])

  const boards = data?.hardware_boards || []
  const audits = data?.config_audits || []

  const subsystems = useMemo(() => {
    const set = new Set<string>()
    boards.forEach((b) => set.add(b.subsystem))
    return Array.from(set).sort()
  }, [boards])

  const filteredBoards = useMemo(() => {
    return boards.filter((b) => {
      const matchSub = subsystemFilter === "ALL" || b.subsystem === subsystemFilter
      const q = boardSearch.trim().toLowerCase()
      const matchSearch =
        !q ||
        b.name.toLowerCase().includes(q) ||
        b.location.toLowerCase().includes(q) ||
        b.subsystem.toLowerCase().includes(q) ||
        b.last_seen_date.toLowerCase().includes(q)
      return matchSub && matchSearch
    })
  }, [boards, subsystemFilter, boardSearch])

  const modifiedAuditsCount = useMemo(
    () => audits.filter((a) => a.changed).length,
    [audits]
  )

  return (
    <div className="space-y-6 pb-12">
      <MRIHeader
        title="Hardware, Imán 1.5T & Criogenia • HART & Configurelx2mx"
        subtitle="Monitoreo del campo estático (15,000 Gauss), detección de placa UTNS, bobina de gradientes Type 2, límites RF/SAR y auditoría de /w/config/MRconfig.cfg."
        loading={loading}
        onRefresh={loadData}
        lastRefreshed={lastRefreshed}
      />

      {error && (
        <div className="bg-rose-950/30 border border-rose-800/60 rounded-2xl p-4 text-sm text-rose-300 flex items-center gap-2">
          <AlertTriangle className="h-4 w-4 text-rose-400 shrink-0" />
          <span>{error}</span>
        </div>
      )}

      {/* 4 Tarjetas KPI Principales */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        {/* 1. Campo Magnético y Criogenia */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Campo Magnético B0</span>
            <Magnet className="h-4 w-4 text-purple-400" />
          </div>
          <div className="flex items-baseline gap-2 mt-2">
            <p className="text-2xl font-bold font-mono text-purple-300">
              {(data?.magnet_strength_gauss ?? 15000).toLocaleString()} G
            </p>
            <span className="px-2 py-0.5 text-[10px] font-bold rounded-full bg-purple-950/80 text-purple-300 border border-purple-500/40 font-mono">
              {(data?.magnet_strength_tesla ?? 1.5).toFixed(2)} T
            </span>
          </div>
          <div className="mt-2 text-[11px] text-slate-500 font-mono border-t border-slate-800/80 pt-1.5 flex items-center justify-between">
            <span className="flex items-center gap-1 text-cyan-400">
              <Snowflake className="h-3 w-3" />
              Larmor: {(data?.larmor_frequency_mhz ?? 63.866).toFixed(3)} MHz
            </span>
            <span className="text-slate-300">ResShim={data?.res_shim_power_sup ?? 0}</span>
          </div>
        </div>

        {/* 2. Placa UTNS (Universal Transceiver / Noise Suppressor) */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Placa UTNS (Transceptor)</span>
            {data?.utns_board_detected ? (
              <CheckCircle2 className="h-4 w-4 text-emerald-400" />
            ) : (
              <AlertTriangle className="h-4 w-4 text-amber-400" />
            )}
          </div>
          <div className="flex items-baseline gap-2 mt-2">
            <p className={`text-xl font-bold font-mono ${data?.utns_board_detected ? "text-emerald-400" : "text-amber-400"}`}>
              {data?.utns_board_detected ? data.utns_board_name || "UTNS 3 Board" : "NO DETECTADA"}
            </p>
          </div>
          <div className="mt-2 text-[11px] text-slate-500 font-mono border-t border-slate-800/80 pt-1.5 flex justify-between">
            <span className="text-slate-300 truncate" title={data?.utns_board_slot}>
              {data?.utns_board_slot || "RRF Slot 12 Rear"}
            </span>
            <span className="text-purple-300">{data?.utns_config_override || "HART"}</span>
          </div>
        </div>

        {/* 3. Bobina de Gradientes */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Bobina de Gradientes</span>
            <Zap className="h-4 w-4 text-amber-400" />
          </div>
          <div className="flex items-baseline gap-2 mt-2">
            <p className="text-2xl font-bold font-mono text-amber-300">
              Type {data?.gradient_coil_type ?? 2}
            </p>
            <span className="text-xs font-mono text-slate-400">
              {data?.grad_cont_irms_amps ?? 185} A RMS
            </span>
          </div>
          <div className="mt-2 text-[11px] text-slate-500 font-mono border-t border-slate-800/80 pt-1.5 flex justify-between">
            <span>Delay X/Y/Z: {data?.gradient_system_delay_us ?? 152} µs</span>
            <span className="text-slate-300">MaxShim: {data?.max_grad_shim ?? 280}</span>
          </div>
        </div>

        {/* 4. Motor de Reconstrucción & Normativa */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 hover:border-purple-500/40 transition-all shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Motor Recon & Normativa</span>
            <Cpu className="h-4 w-4 text-cyan-400" />
          </div>
          <div className="flex items-baseline gap-2 mt-2">
            <p className="text-2xl font-bold font-mono text-cyan-300">
              {data?.recon_processors ?? 4} × {data?.recon_processor_type || "PPC"}
            </p>
            <span className="px-2 py-0.5 text-[10px] font-bold rounded-full bg-cyan-950/80 text-cyan-300 border border-cyan-500/40 font-mono">
              {data?.governing_body || "FDA2"}
            </span>
          </div>
          <div className="mt-2 text-[11px] text-slate-500 font-mono border-t border-slate-800/80 pt-1.5 flex justify-between">
            <span>RAM Recon: {data?.recon_memory || "801 Mbytes"}</span>
            <span className="text-slate-300">{data?.total_boards_detected ?? 0} FRUs</span>
          </div>
        </div>
      </div>

      {/* Dos Paneles Técnicos: Gradientes & dB/dt vs RF & SAR */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Panel 1: Gradientes, Criogenia y Límites dB/dt */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-xl space-y-4">
          <div className="flex items-center justify-between border-b border-slate-800 pb-3">
            <div className="flex items-center gap-2.5">
              <div className="p-2 rounded-xl bg-amber-500/15 text-amber-400 border border-amber-500/30">
                <Sliders className="h-4 w-4" />
              </div>
              <div>
                <h3 className="text-sm font-bold text-white">
                  Gradientes (GRSubsystemHWO) & Seguridad dB/dt
                </h3>
                <p className="text-[11px] text-slate-400">
                  Parámetros de potencia continua, tiempos de actualización y protección IEC/FDA
                </p>
              </div>
            </div>
            <span className="text-[10px] font-mono px-2 py-0.5 rounded bg-slate-800 text-amber-300 border border-slate-700">
              {data?.gradient_coil_label || "Type 2 (Whole-Body / EchoSpeed)"}
            </span>
          </div>

          <div className="grid grid-cols-2 sm:grid-cols-3 gap-3 font-mono">
            <div className="p-3 rounded-xl bg-slate-950/60 border border-slate-800/80">
              <span className="text-[10px] text-slate-400 block">GradContIrms</span>
              <span className="text-base font-bold text-amber-300">{data?.grad_cont_irms_amps ?? 185} A</span>
            </div>
            <div className="p-3 rounded-xl bg-slate-950/60 border border-slate-800/80">
              <span className="text-[10px] text-slate-400 block">System Delay</span>
              <span className="text-base font-bold text-slate-100">{data?.gradient_system_delay_us ?? 152} µs</span>
            </div>
            <div className="p-3 rounded-xl bg-slate-950/60 border border-slate-800/80">
              <span className="text-[10px] text-slate-400 block">Update Time</span>
              <span className="text-base font-bold text-slate-100">{data?.gradient_update_time_us ?? 4} µs</span>
            </div>
            <div className="p-3 rounded-xl bg-slate-950/60 border border-slate-800/80">
              <span className="text-[10px] text-slate-400 block">dB/dt Normal</span>
              <span className="text-base font-bold text-emerald-400">{data?.dbdt_normal_limit ?? 80}%</span>
            </div>
            <div className="p-3 rounded-xl bg-slate-950/60 border border-slate-800/80">
              <span className="text-[10px] text-slate-400 block">dB/dt 1st Control</span>
              <span className="text-base font-bold text-amber-400">{data?.dbdt_first_control_limit ?? 100}%</span>
            </div>
            <div className="p-3 rounded-xl bg-slate-950/60 border border-slate-800/80">
              <span className="text-[10px] text-slate-400 block">dB/dt HW Limit</span>
              <span className="text-base font-bold text-rose-400">{data?.dbdt_hardware_limit ?? 150}%</span>
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3 text-xs font-mono pt-1">
            <div className="flex justify-between items-center p-2.5 rounded-lg bg-slate-950/40 border border-slate-800/60">
              <span className="text-slate-400">Modo Criogénico:</span>
              <span className="text-cyan-300 font-semibold truncate ml-2">{data?.cryo_mode || "Superconductor 1.5T"}</span>
            </div>
            <div className="flex justify-between items-center p-2.5 rounded-lg bg-slate-950/40 border border-slate-800/60">
              <span className="text-slate-400">IsoVectorZ / Limit:</span>
              <span className="text-slate-200">{data?.iso_vector_z ?? 8865} / {data?.table_limit ?? 31750}</span>
            </div>
          </div>
        </div>

        {/* Panel 2: Amplificador RF, Receptores DRF y SAR */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-xl space-y-4">
          <div className="flex items-center justify-between border-b border-slate-800 pb-3">
            <div className="flex items-center gap-2.5">
              <div className="p-2 rounded-xl bg-purple-500/15 text-purple-400 border border-purple-500/30">
                <Radio className="h-4 w-4" />
              </div>
              <div>
                <h3 className="text-sm font-bold text-white">
                  Subsistema RF (RFSubsystemHWO) & Límites SAR
                </h3>
                <p className="text-[11px] text-slate-400">
                  Potencia máxima de transmisión RF, canales DRF digitales y escala Power Monitor
                </p>
              </div>
            </div>
            <span className="text-[10px] font-mono px-2 py-0.5 rounded bg-purple-950/80 text-purple-300 border border-purple-500/30">
              {data?.num_drfs ?? 8} Canales DRF
            </span>
          </div>

          <div className="grid grid-cols-2 sm:grid-cols-3 gap-3 font-mono">
            <div className="p-3 rounded-xl bg-slate-950/60 border border-slate-800/80">
              <span className="text-[10px] text-slate-400 block">Max B1 Peak</span>
              <span className="text-base font-bold text-purple-300">{(data?.max_b1_peak ?? 25).toFixed(1)} µT</span>
            </div>
            <div className="p-3 rounded-xl bg-slate-950/60 border border-slate-800/80">
              <span className="text-[10px] text-slate-400 block">RF Power (Body)</span>
              <span className="text-base font-bold text-slate-100">{(data?.max_rf_output_power_body_w ?? 16000).toLocaleString()} W</span>
            </div>
            <div className="p-3 rounded-xl bg-slate-950/60 border border-slate-800/80">
              <span className="text-[10px] text-slate-400 block">RF Power (Head)</span>
              <span className="text-base font-bold text-slate-100">{(data?.max_rf_output_power_head_w ?? 2000).toLocaleString()} W</span>
            </div>
            <div className="p-3 rounded-xl bg-slate-950/60 border border-slate-800/80">
              <span className="text-[10px] text-slate-400 block">Max Energy (B/H)</span>
              <span className="text-base font-bold text-cyan-300">
                {data?.max_rf_energy_body ?? 60} / {data?.max_rf_energy_head ?? 6} kJ
              </span>
            </div>
            <div className="p-3 rounded-xl bg-slate-950/60 border border-slate-800/80">
              <span className="text-[10px] text-slate-400 block">RF Duty Cycle</span>
              <span className="text-base font-bold text-emerald-400">{Math.round((data?.max_rf_duty_cycle ?? 0.6) * 100)}%</span>
            </div>
            <div className="p-3 rounded-xl bg-slate-950/60 border border-slate-800/80">
              <span className="text-[10px] text-slate-400 block">RF Delay</span>
              <span className="text-base font-bold text-slate-100">{data?.rf_delay_us ?? 56} µs</span>
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3 text-xs font-mono pt-1">
            <div className="flex justify-between items-center p-2.5 rounded-lg bg-slate-950/40 border border-slate-800/60">
              <span className="text-slate-400">PM Full Scale SAR (Body):</span>
              <span className="text-purple-300 font-semibold">{(data?.pm_full_scale_sar_body ?? 22000).toLocaleString()}</span>
            </div>
            <div className="flex justify-between items-center p-2.5 rounded-lg bg-slate-950/40 border border-slate-800/60">
              <span className="text-slate-400">PM Full Scale SAR (Head):</span>
              <span className="text-purple-300 font-semibold">{(data?.pm_full_scale_sar_head ?? 3300).toLocaleString()}</span>
            </div>
          </div>
        </div>
      </div>

      {/* Auditoría de Configuración /w/config/MRconfig.cfg y HWO XML */}
      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-xl space-y-4">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4 border-b border-slate-800 pb-4">
          <div className="flex items-center gap-3">
            <div className="p-2.5 rounded-xl bg-cyan-500/15 text-cyan-400 border border-cyan-500/30">
              <FileCode2 className="h-5 w-5" />
            </div>
            <div>
              <h3 className="text-base font-bold text-white flex items-center gap-2">
                Auditoría de Configuración • {data?.mr_config_path || "/w/config/MRconfig.cfg"}
              </h3>
              <p className="text-xs text-slate-400">
                Sincronización de archivos <code className="font-mono text-cyan-300">.cfg / .dat</code> hacia objetos XML de hardware (<code className="font-mono text-slate-300">Configurelx2mx.log</code>)
              </p>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-2 font-mono text-xs">
            <span className="px-3 py-1 rounded-xl bg-slate-950 border border-slate-800 text-slate-300">
              Última Modificación MRconfig: <strong className="text-cyan-300">{data?.mr_config_last_modified || "N/A"}</strong>
            </span>
            <span className={`px-3 py-1 rounded-xl border font-semibold ${
              modifiedAuditsCount > 0
                ? "bg-amber-950/60 border-amber-500/40 text-amber-300"
                : "bg-emerald-950/60 border-emerald-500/40 text-emerald-300"
            }`}>
              {modifiedAuditsCount} modificados / {audits.length} auditados
            </span>
          </div>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs text-slate-300 font-mono">
            <thead className="bg-slate-950/80 text-slate-400 uppercase text-[10px] tracking-wider border-b border-slate-800">
              <tr>
                <th className="py-2.5 px-4">Estado</th>
                <th className="py-2.5 px-4">Objeto Hardware (HWO XML)</th>
                <th className="py-2.5 px-4">Archivo Fuente (.cfg / .dat)</th>
                <th className="py-2.5 px-4">Timestamp Fuente</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {audits.length === 0 ? (
                <tr>
                  <td colSpan={4} className="py-6 text-center text-slate-500 font-sans">
                    No se encontraron registros de auditoría en Configurelx2mx.log.
                  </td>
                </tr>
              ) : (
                audits.map((a, idx) => (
                  <tr key={`${a.hwo_file}-${a.source_config_file}-${idx}`} className="hover:bg-slate-800/40 transition-colors">
                    <td className="py-2.5 px-4 whitespace-nowrap">
                      <span className={`inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-bold border ${
                        a.changed
                          ? "bg-amber-950/80 text-amber-300 border-amber-500/40"
                          : "bg-emerald-950/80 text-emerald-300 border-emerald-500/40"
                      }`}>
                        {a.changed ? (
                          <AlertTriangle className="h-3 w-3 text-amber-400" />
                        ) : (
                          <ShieldCheck className="h-3 w-3 text-emerald-400" />
                        )}
                        {a.status}
                      </span>
                    </td>
                    <td className="py-2.5 px-4 text-purple-300 font-semibold">{a.hwo_file}</td>
                    <td className="py-2.5 px-4 text-slate-200">{a.source_config_file}</td>
                    <td className="py-2.5 px-4 text-slate-400">{a.source_mod_time || "—"}</td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>

      {/* Inventario HART de Tarjetas Electrónicas y FRUs */}
      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-xl space-y-4">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <div className="p-2.5 rounded-xl bg-purple-600/20 text-purple-400 border border-purple-500/30">
              <HardDrive className="h-5 w-5" />
            </div>
            <div>
              <h3 className="text-base font-bold text-white">
                Inventario HART de Tarjetas y FRUs ({filteredBoards.length} / {boards.length})
              </h3>
              <p className="text-xs text-slate-400">
                Placas electrónicas detectadas en gabinetes MGD, RRF, Gradientes, Driver Modules y Mesa (<code className="font-mono text-purple-300">HART_History.log</code>)
              </p>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <select
              value={subsystemFilter}
              onChange={(e) => setSubsystemFilter(e.target.value)}
              className="bg-slate-950 border border-slate-800 text-slate-200 text-xs rounded-xl px-3 py-1.5 focus:outline-none focus:border-purple-500 font-mono"
            >
              <option value="ALL">Todos los Subsistemas ({boards.length})</option>
              {subsystems.map((sub) => (
                <option key={sub} value={sub}>
                  {sub}
                </option>
              ))}
            </select>

            <div className="relative">
              <Search className="absolute left-2.5 top-2 h-3.5 w-3.5 text-slate-500" />
              <input
                type="text"
                placeholder="Buscar UTNS, MCD1, DCB, Slot..."
                value={boardSearch}
                onChange={(e) => setBoardSearch(e.target.value)}
                className="bg-slate-950 border border-slate-800 text-slate-200 text-xs rounded-xl pl-8 pr-3 py-1.5 focus:outline-none focus:border-purple-500 w-56 font-mono placeholder:text-slate-600"
              />
            </div>
          </div>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs text-slate-300 font-mono">
            <thead className="bg-slate-950/80 text-slate-400 uppercase text-[10px] tracking-wider border-b border-slate-800">
              <tr>
                <th className="py-2.5 px-4">Tarjeta / Módulo FRU</th>
                <th className="py-2.5 px-4">Subsistema</th>
                <th className="py-2.5 px-4">Ubicación / Slot Físico</th>
                <th className="py-2.5 px-4">Último Registro HART</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {filteredBoards.length === 0 ? (
                <tr>
                  <td colSpan={4} className="py-8 text-center text-slate-500 font-sans">
                    No se encontraron tarjetas HART que coincidan con el filtro aplicado.
                  </td>
                </tr>
              ) : (
                filteredBoards.map((b, idx) => {
                  const isUTNS = b.name.toUpperCase().includes("UTNS")
                  const isMCD = b.name.toUpperCase().includes("MULTICOIL") || b.location.toUpperCase().includes("DCB")
                  return (
                    <tr
                      key={`${b.name}-${idx}`}
                      className={`hover:bg-slate-800/40 transition-colors ${isUTNS ? "bg-emerald-950/15" : ""}`}
                    >
                      <td className="py-2.5 px-4 font-semibold text-slate-100 flex items-center gap-2">
                        {isUTNS ? (
                          <CheckCircle2 className="h-3.5 w-3.5 text-emerald-400 shrink-0" />
                        ) : isMCD ? (
                          <Activity className="h-3.5 w-3.5 text-purple-400 shrink-0" />
                        ) : (
                          <Layers className="h-3.5 w-3.5 text-slate-500 shrink-0" />
                        )}
                        <span className={isUTNS ? "text-emerald-300" : ""}>{b.name}</span>
                      </td>
                      <td className="py-2.5 px-4">
                        <span className="px-2 py-0.5 rounded bg-slate-800/80 text-purple-300 border border-slate-700 text-[10px]">
                          {b.subsystem}
                        </span>
                      </td>
                      <td className="py-2.5 px-4 text-cyan-300">{b.location}</td>
                      <td className="py-2.5 px-4 text-slate-400">{b.last_seen_date}</td>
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

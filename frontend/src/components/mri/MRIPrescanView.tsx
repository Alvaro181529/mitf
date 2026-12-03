"use client"

import React, { useState, useEffect, useCallback } from "react"
import {
  Sliders,
  Magnet,
  Radio,
  Clock,
  FileText,
  Zap,
  Activity,
  CheckCircle2,
  XCircle,
  Waves,
  Layers,
} from "lucide-react"
import { MRIPrescanTelemetryResponse } from "@/types"
import { fetchMRIPrescan } from "@/lib/api"
import { MRIHeader } from "./MRIHeader"

interface MRIPrescanViewProps {
  serverId?: number
}

export function MRIPrescanView({ serverId }: MRIPrescanViewProps) {
  const [data, setData] = useState<MRIPrescanTelemetryResponse | null>(null)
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
      // Mantener estado previo en caso de fallo transitorio
    } finally {
      setLoading(false)
    }
  }, [serverId])

  useEffect(() => {
    loadData()
  }, [loadData])

  const p = data?.last_prescan
  const mx = data?.mx_trace
  const events = data?.events || []
  const scnFiles = data?.scn_source_files || []
  const mxFiles = mx?.source_files || []
  const prescanHistory = mx?.prescan_history || []
  const b1Factors = mx?.b1_factors || []

  // Precisión exacta de 6 decimales desde Hz cuando esté disponible
  const exactLarmorMHz =
    p && p.center_frequency_hz > 0
      ? p.center_frequency_hz / 1_000_000
      : p?.center_frequency_mhz || 0

  const exactTesla =
    exactLarmorMHz > 0 ? exactLarmorMHz / 42.576 : p?.calculated_tesla || 0

  const noiseChannels = p?.receiver_noise_std_dev || []
  const maxNoise = Math.max(2.0, ...noiseChannels)

  return (
    <div className="space-y-6 pb-12">
      <MRIHeader
        title="Prescan Multi-Log & Factores B1 • scn.out* + MxTraceFile.log"
        subtitle="Sintonización Larmor 1H, ganancias analógicas/digitales (ARG/DRG), shimming B0 y factores Max B1 transmitidos desde TA App."
        loading={loading}
        onRefresh={loadData}
        lastRefreshed={lastRefreshed}
      />

      {/* Barra de Fuentes Multi-Log Activas */}
      <div className="bg-slate-900/70 border border-slate-800 rounded-xl px-4 py-3 flex flex-wrap items-center justify-between gap-3 text-xs font-mono">
        <div className="flex flex-wrap items-center gap-2">
          <span className="inline-flex items-center gap-1.5 text-slate-400">
            <FileText className="h-3.5 w-3.5 text-purple-400" />
            Fuentes analizadas:
          </span>
          {scnFiles.map((f) => (
            <span
              key={f}
              className={`px-2 py-0.5 rounded border ${
                f === data?.prescan_source
                  ? "bg-purple-950/90 text-purple-200 border-purple-500/60 font-semibold"
                  : "bg-slate-950/70 text-slate-300 border-slate-700"
              }`}
            >
              {f}
              {f === data?.prescan_source ? " (Prescan activo)" : ""}
            </span>
          ))}
          {mxFiles.map((f) => (
            <span
              key={f}
              className="px-2 py-0.5 rounded border bg-cyan-950/60 text-cyan-200 border-cyan-700/60"
            >
              {f}
            </span>
          ))}
        </div>
        <div className="flex items-center gap-4 text-slate-400">
          <span>
            SmartPrescan Runs:{" "}
            <strong className="text-slate-200">{mx?.total_smart_prescan_runs ?? 0}</strong>
          </span>
          <span>
            Eventos HWS Gain:{" "}
            <strong className="text-slate-200">{mx?.hws_gain_events_count ?? 0}</strong>
          </span>
        </div>
      </div>

      {/* Grid Principal de Parámetros Físicos de Prescan */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-5">
        {/* Frecuencia Larmor & Campo B0 */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md space-y-4">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Frecuencia Central Larmor</span>
            <Magnet className="h-4 w-4 text-purple-400" />
          </div>
          <div>
            <p className="text-3xl font-bold font-mono text-purple-300">
              {exactLarmorMHz > 0 ? exactLarmorMHz.toFixed(6) : "—"}
            </p>
            <span className="text-xs text-purple-400 font-mono">MegaHertz (MHz)</span>
          </div>
          <div className="space-y-1.5 text-xs font-mono border-t border-slate-800/80 pt-3">
            <div className="flex justify-between text-slate-400">
              <span>Campo Magnético Real:</span>
              <strong className="text-slate-200">
                {exactTesla > 0 ? `${exactTesla.toFixed(4)} Tesla` : "—"}
              </strong>
            </div>
            <div className="flex justify-between text-slate-400">
              <span>Frecuencia Bruta:</span>
              <strong className="text-slate-200">
                {p && p.center_frequency_hz > 0
                  ? `${p.center_frequency_hz.toLocaleString()} Hz`
                  : "—"}
              </strong>
            </div>
            <div className="flex justify-between text-slate-400">
              <span>Ruido Medio Rx (StdDev):</span>
              <strong className="text-emerald-300">
                {p && p.avg_noise_std_dev > 0 ? p.avg_noise_std_dev.toFixed(3) : "—"}
              </strong>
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
              <p className="text-xl font-bold font-mono text-purple-300 mt-1">
                {p?.transmit_gain_db ?? 0}
              </p>
              <span className="text-[9px] text-slate-400">dB</span>
            </div>
            <div className="bg-slate-950/60 p-2.5 rounded-xl border border-slate-800">
              <span className="text-[10px] text-slate-500 uppercase font-mono block">R1 (ARG)</span>
              <p className="text-xl font-bold font-mono text-cyan-300 mt-1">
                {p?.analog_receive_gain_db ?? 0}
              </p>
              <span className="text-[9px] text-slate-400">dB</span>
            </div>
            <div className="bg-slate-950/60 p-2.5 rounded-xl border border-slate-800">
              <span className="text-[10px] text-slate-500 uppercase font-mono block">R2 (DRG)</span>
              <p className="text-xl font-bold font-mono text-emerald-300 mt-1">
                {p?.digital_receive_gain_db ?? 0}
              </p>
              <span className="text-[9px] text-slate-400">dB</span>
            </div>
          </div>
          <p className="text-[11px] text-slate-400 font-mono border-t border-slate-800/80 pt-2">
            TG (Transmisión), ARG (Ganancia Analógica R1) y DRG (Ganancia Digital R2) calibrados para nutación RF de 90°.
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
              <p className="text-xl font-bold font-mono text-slate-100 mt-1">{p?.x_shim ?? 0}</p>
            </div>
            <div className="bg-slate-950/60 p-2.5 rounded-xl border border-slate-800">
              <span className="text-[10px] text-slate-500 uppercase font-mono block">Shim Y</span>
              <p className="text-xl font-bold font-mono text-slate-100 mt-1">{p?.y_shim ?? 0}</p>
            </div>
            <div className="bg-slate-950/60 p-2.5 rounded-xl border border-slate-800">
              <span className="text-[10px] text-slate-500 uppercase font-mono block">Shim Z</span>
              <p className="text-xl font-bold font-mono text-slate-100 mt-1">{p?.z_shim ?? 0}</p>
            </div>
          </div>
          <div className="space-y-1 text-[11px] font-mono border-t border-slate-800/80 pt-2 text-slate-400">
            <div className="flex justify-between">
              <span>Última Bobina Rx:</span>
              <strong className="text-slate-200">{mx?.last_rf_coil || "—"}</strong>
            </div>
            <div className="flex justify-between">
              <span>Plano / Canales:</span>
              <strong className="text-slate-200">
                {mx?.last_scan_plane || "—"} ({mx?.last_channels || 0} ch)
              </strong>
            </div>
          </div>
        </div>
      </div>

      {/* Telemetría Avanzada de MxTraceFile.log: Factor Max B1 + Ruido por Canal */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-5">
        {/* Factor Max B1 Transmitido (TA App) */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md space-y-4">
          <div className="flex items-center justify-between">
            <h3 className="text-sm font-semibold text-slate-200 flex items-center gap-2">
              <Zap className="h-4 w-4 text-amber-400" />
              Factor Max B1 Transmitido (<code className="font-mono text-cyan-300">TA App</code>)
            </h3>
            <span className="text-[10px] font-mono px-2 py-0.5 rounded bg-amber-950/70 text-amber-300 border border-amber-800/60">
              MxTraceFile.log
            </span>
          </div>

          <div className="flex items-end justify-between bg-slate-950/70 border border-slate-800 rounded-xl p-4">
            <div>
              <span className="text-[10px] uppercase font-mono text-slate-400 block">
                Max B1 Transmitido Actual
              </span>
              <p className="text-3xl font-bold font-mono text-amber-300 mt-1">
                {mx && mx.last_max_b1_ut > 0 ? mx.last_max_b1_ut.toFixed(3) : "—"}
                <span className="text-sm font-normal text-amber-400/80 ml-1.5">µT</span>
              </p>
            </div>
            <div className="text-right text-xs font-mono text-slate-400 space-y-1">
              <div>
                Bobina Rx:{" "}
                <strong className="text-cyan-300">{mx?.last_rf_coil || "—"}</strong>
              </div>
              <div>
                Gradiente:{" "}
                <strong className="text-slate-200">
                  {mx?.last_gradient_coil_type ? `Type ${mx.last_gradient_coil_type}` : "—"}
                </strong>
              </div>
            </div>
          </div>

          {b1Factors.length > 0 ? (
            <div className="space-y-2">
              <span className="text-[10px] uppercase font-mono text-slate-500">
                Nodos TA App Reportados ({b1Factors.length})
              </span>
              <div className="divide-y divide-slate-800/70 border border-slate-800/80 rounded-xl overflow-hidden bg-slate-950/50">
                {b1Factors.slice(0, 6).map((b1, idx) => (
                  <div
                    key={idx}
                    className="px-3 py-2 flex items-center justify-between text-xs font-mono"
                  >
                    <div className="flex items-center gap-2">
                      <span className="px-1.5 py-0.5 rounded bg-amber-950/60 text-amber-300 border border-amber-800/50">
                        {b1.root_node}
                      </span>
                      <span className="text-slate-400 truncate max-w-[220px]">{b1.timestamp}</span>
                    </div>
                    <div className="flex items-center gap-2">
                      <strong className="text-slate-100">{b1.max_b1_ut.toFixed(3)} µT</strong>
                      <span className="text-[10px] text-slate-500">{b1.source_file}</span>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          ) : (
            <p className="text-xs font-mono text-slate-500">
              No se detectaron eventos Produce Max B1 from TA App en las trazas actuales.
            </p>
          )}
        </div>

        {/* Perfil de Ruido de Recepción por Canal */}
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md space-y-4">
          <div className="flex items-center justify-between">
            <h3 className="text-sm font-semibold text-slate-200 flex items-center gap-2">
              <Waves className="h-4 w-4 text-cyan-400" />
              Ruido de Recepción por Canal (StdDev)
            </h3>
            <span className="text-[10px] font-mono px-2 py-0.5 rounded bg-slate-950 text-slate-300 border border-slate-800">
              {noiseChannels.length} canales Rx
            </span>
          </div>

          {noiseChannels.length > 0 ? (
            <div className="grid grid-cols-4 sm:grid-cols-8 gap-2">
              {noiseChannels.map((val, idx) => {
                const isBaseline = val === 1
                const pct = Math.min(100, Math.max(12, Math.round((val / maxNoise) * 100)))
                return (
                  <div
                    key={idx}
                    className="bg-slate-950/70 border border-slate-800 rounded-lg p-2 flex flex-col items-center justify-between h-24"
                  >
                    <span className="text-[9px] font-mono text-slate-500">CH{idx + 1}</span>
                    <div className="w-full flex-1 flex items-end justify-center py-1">
                      <div
                        className={`w-3 rounded-t transition-all ${
                          isBaseline
                            ? "bg-slate-700/70"
                            : val > 2.5
                            ? "bg-amber-400"
                            : "bg-cyan-400"
                        }`}
                        style={{ height: `${pct}%` }}
                      />
                    </div>
                    <span
                      className={`text-[10px] font-mono font-semibold ${
                        isBaseline ? "text-slate-500" : "text-cyan-200"
                      }`}
                    >
                      {val.toFixed(2)}
                    </span>
                  </div>
                )
              })}
            </div>
          ) : (
            <p className="text-xs font-mono text-slate-500">
              Sin vector receiverNoiseStdDev disponible en el último prescan.
            </p>
          )}

          {mx?.last_receiver_noise && mx.last_receiver_noise.length > 0 && (
            <div className="border-t border-slate-800/80 pt-3 flex flex-wrap items-center justify-between gap-2 text-xs font-mono">
              <span className="text-slate-400">Último vector SmartPrescan RN:</span>
              <div className="flex flex-wrap gap-1.5">
                {mx.last_receiver_noise.map((v, i) => (
                  <span
                    key={i}
                    className="px-2 py-0.5 rounded bg-slate-950 border border-slate-800 text-slate-300"
                  >
                    C{i + 1}: {v.toFixed(2)}
                  </span>
                ))}
              </div>
            </div>
          )}
        </div>
      </div>

      {/* Historial de Calibraciones SmartPrescan (MxTraceFile.log*) */}
      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md">
        <div className="flex flex-wrap items-center justify-between gap-2 mb-4">
          <h3 className="text-sm font-semibold text-slate-200 flex items-center gap-2">
            <Activity className="h-4 w-4 text-cyan-400" />
            Historial de Calibraciones SmartPrescan (
            <code className="font-mono text-cyan-300">MxTraceFile.log*</code>)
          </h3>
          <span className="text-xs font-mono text-slate-400">
            {prescanHistory.length} calibraciones completadas
          </span>
        </div>

        {prescanHistory.length > 0 ? (
          <div className="overflow-x-auto max-h-[420px]">
            <table className="w-full text-left text-xs font-mono">
              <thead className="bg-slate-950/90 text-slate-400 uppercase text-[10px] sticky top-0">
                <tr>
                  <th className="p-3">Fecha y Hora</th>
                  <th className="p-3">Bobina / Plano</th>
                  <th className="p-3">Larmor (MHz)</th>
                  <th className="p-3">TG</th>
                  <th className="p-3">ARG (R1)</th>
                  <th className="p-3">DRG (R2)</th>
                  <th className="p-3">Shims (X / Y / Z)</th>
                  <th className="p-3">Guardado</th>
                  <th className="p-3">Origen</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800/60">
                {prescanHistory.map((rec, idx) => (
                  <tr key={idx} className="hover:bg-slate-800/40">
                    <td className="p-3 whitespace-nowrap text-slate-400">{rec.timestamp}</td>
                    <td className="p-3 whitespace-nowrap">
                      <span className="text-slate-200 font-semibold">{rec.rf_coil || "—"}</span>
                      {rec.scan_plane && (
                        <span className="ml-2 text-[10px] text-slate-400">
                          {rec.scan_plane}
                          {rec.channels ? ` • ${rec.channels}ch` : ""}
                        </span>
                      )}
                    </td>
                    <td className="p-3 text-purple-300 font-semibold">
                      {(rec.center_frequency_hz / 1_000_000).toFixed(6)}
                    </td>
                    <td className="p-3 text-purple-200">{rec.transmit_gain_db} dB</td>
                    <td className="p-3 text-cyan-300">{rec.analog_receive_gain_db} dB</td>
                    <td className="p-3 text-emerald-300">{rec.digital_receive_gain_db} dB</td>
                    <td className="p-3 whitespace-nowrap text-slate-300">
                      {rec.x_shim} / {rec.y_shim} / {rec.z_shim}
                    </td>
                    <td className="p-3">
                      <div className="flex items-center gap-1">
                        {[
                          { label: "CF", ok: rec.save_cf },
                          { label: "TG", ok: rec.save_tg },
                          { label: "SH", ok: rec.save_auto_shim },
                          { label: "RN", ok: rec.save_rn },
                        ].map((flag) => (
                          <span
                            key={flag.label}
                            className={`inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded text-[9px] border ${
                              flag.ok
                                ? "bg-emerald-950/70 text-emerald-300 border-emerald-800/60"
                                : "bg-slate-950/70 text-slate-500 border-slate-800"
                            }`}
                          >
                            {flag.ok ? (
                              <CheckCircle2 className="h-2.5 w-2.5" />
                            ) : (
                              <XCircle className="h-2.5 w-2.5" />
                            )}
                            {flag.label}
                          </span>
                        ))}
                      </div>
                    </td>
                    <td className="p-3 text-slate-500 whitespace-nowrap">{rec.source_file}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <p className="text-xs font-mono text-slate-500">
            No se encontraron registros updateSmartPrescanDetails en MxTraceFile.log*.
          </p>
        )}
      </div>

      {/* Tabla de Eventos de Secuencias y Consola scn.out* */}
      <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-6 shadow-md">
        <div className="flex flex-wrap items-center justify-between gap-2 mb-4">
          <h3 className="text-sm font-semibold text-slate-200 flex items-center gap-2">
            <Clock className="h-4 w-4 text-purple-400" />
            Registro Histórico de Adquisiciones y Eventos (
            <code className="font-mono text-purple-300">
              {scnFiles.length > 0 ? scnFiles.join(" + ") : "scn.out"}
            </code>
            )
          </h3>
          <span className="inline-flex items-center gap-1.5 text-xs font-mono text-slate-400">
            <Layers className="h-3.5 w-3.5 text-purple-400" />
            {events.length} eventos
          </span>
        </div>
        <div className="overflow-x-auto max-h-[460px]">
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
              {[...events].reverse().map((ev, i) => (
                <tr key={i} className="hover:bg-slate-800/40">
                  <td className="p-3 whitespace-nowrap text-slate-400">
                    {ev.date ? `${ev.date} ${ev.timestamp}` : ev.timestamp}
                  </td>
                  <td className="p-3">
                    <span
                      className={`px-2 py-0.5 rounded text-[10px] font-semibold border ${
                        ev.event_type === "PRESCAN"
                          ? "bg-cyan-950/80 text-cyan-300 border-cyan-800/60"
                          : ev.event_type === "SCAN_STOP"
                          ? "bg-emerald-950/80 text-emerald-300 border-emerald-800/60"
                          : "bg-purple-950/80 text-purple-300 border-purple-800/60"
                      }`}
                    >
                      {ev.event_type}
                    </span>
                  </td>
                  <td className="p-3 text-slate-200 font-semibold">
                    {ev.protocol_name || ev.psd_name || "—"}
                  </td>
                  <td className="p-3 text-slate-300">{ev.coil_name || "—"}</td>
                  <td className="p-3 text-slate-400">
                    {ev.reconned_images !== undefined && ev.reconned_images > 0
                      ? ev.reconned_images
                      : ev.scanned_images !== undefined && ev.scanned_images > 0
                      ? `${ev.scanned_images} scan`
                      : "—"}
                  </td>
                  <td className="p-3 text-slate-400 max-w-md truncate">
                    {ev.message || "Completado con éxito"}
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

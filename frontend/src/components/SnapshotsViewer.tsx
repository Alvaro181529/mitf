"use client"

import React, { useState, useEffect } from "react"
import { LogFileSyncStatus, HardwareTelemetrySnapshot } from "@/types"
import { fetchLogSyncStatus, fetchHardwareSnapshots } from "@/lib/api"
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { formatDate } from "@/lib/utils"
import {
  Database,
  History,
  RefreshCw,
  FileCheck2,
  HardDrive,
  Activity,
  Layers,
  CheckCircle2,
  AlertTriangle,
  Clock,
  Sparkles,
  Server,
  Zap,
} from "lucide-react"

interface SnapshotsViewerProps {
  serverId?: number
}

export function SnapshotsViewer({ serverId }: SnapshotsViewerProps) {
  const [activeTab, setActiveTab] = useState<"sync" | "telemetry">("sync")
  const [syncStatusList, setSyncStatusList] = useState<LogFileSyncStatus[]>([])
  const [snapshots, setSnapshots] = useState<HardwareTelemetrySnapshot[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [lastRefreshed, setLastRefreshed] = useState<Date>(new Date())

  const loadData = async () => {
    try {
      setLoading(true)
      setError(null)
      const [syncRes, snapRes] = await Promise.all([
        fetchLogSyncStatus(serverId).catch(() => ({ data: [] })),
        fetchHardwareSnapshots(serverId, 100).catch(() => ({ data: [] })),
      ])
      setSyncStatusList(syncRes.data || [])
      setSnapshots(snapRes.data || [])
      setLastRefreshed(new Date())
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : "Error cargando snapshots y registros de sincronización"
      setError(msg)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadData()
  }, [serverId])

  // Calcular métricas acumuladas
  const totalParsedRecords = syncStatusList.reduce((acc, item) => acc + (item.total_records_parsed || 0), 0)
  const totalNewInserted = syncStatusList.reduce((acc, item) => acc + (item.new_records_inserted || 0), 0)
  const latestSyncDate = syncStatusList.length > 0
    ? syncStatusList.map((s) => s.updated_at).sort().reverse()[0]
    : null

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 bg-slate-900/80 p-5 rounded-xl border border-slate-800">
        <div>
          <h2 className="text-xl font-bold tracking-tight text-slate-100 flex items-center gap-2">
            <Database className="h-5 w-5 text-blue-400" />
            Historial de Sincronización y Snapshots en Base de Datos
          </h2>
          <p className="text-sm text-slate-400 mt-1">
            Auditoría de persistencia en PostgreSQL: marcas de tiempo, deduplicación de logs e instantáneas de telemetría
          </p>
        </div>
        <div className="flex items-center gap-3">
          <Button variant="outline" size="sm" onClick={loadData} disabled={loading} className="gap-1.5">
            <RefreshCw className={`h-4 w-4 ${loading ? "animate-spin" : ""}`} />
            Actualizar
          </Button>
        </div>
      </div>

      {/* KPI Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        {/* Card 1: Archivos Sincronizados */}
        <Card className="border-slate-800 bg-slate-900/60 shadow-sm">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-xs font-semibold text-slate-400 uppercase tracking-wider">
              Archivos Auditados
            </CardTitle>
            <FileCheck2 className="w-4 h-4 text-blue-400" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-slate-100 font-mono">
              {syncStatusList.length}
            </div>
            <p className="text-[11px] text-slate-400 mt-1">
              Fuentes monitoreadas contra duplicados
            </p>
          </CardContent>
        </Card>

        {/* Card 2: Registros Nuevos Persistidos */}
        <Card className="border-slate-800 bg-slate-900/60 shadow-sm">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-xs font-semibold text-slate-400 uppercase tracking-wider">
              Nuevos Insertados
            </CardTitle>
            <Sparkles className="w-4 h-4 text-emerald-400" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-emerald-400 font-mono">
              {totalNewInserted.toLocaleString()}
            </div>
            <p className="text-[11px] text-slate-400 mt-1">
              De {totalParsedRecords.toLocaleString()} analizados
            </p>
          </CardContent>
        </Card>

        {/* Card 3: Snapshots de Telemetría */}
        <Card className="border-slate-800 bg-slate-900/60 shadow-sm">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-xs font-semibold text-slate-400 uppercase tracking-wider">
              Snapshots de Hardware
            </CardTitle>
            <Activity className="w-4 h-4 text-indigo-400" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-indigo-400 font-mono">
              {snapshots.length}
            </div>
            <p className="text-[11px] text-slate-400 mt-1">
              Momentos de salud de tubo y gantry
            </p>
          </CardContent>
        </Card>

        {/* Card 4: Última Sincronización */}
        <Card className="border-slate-800 bg-slate-900/60 shadow-sm">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-xs font-semibold text-slate-400 uppercase tracking-wider">
              Última Sincronización
            </CardTitle>
            <Clock className="w-4 h-4 text-amber-400" />
          </CardHeader>
          <CardContent>
            <div className="text-sm font-semibold text-amber-300 font-mono truncate">
              {latestSyncDate ? formatDate(latestSyncDate) : "Sin registros previos"}
            </div>
            <p className="text-[11px] text-slate-400 mt-1">
              Persistencia activa PostgreSQL
            </p>
          </CardContent>
        </Card>
      </div>

      {/* Tabs Selector */}
      <div className="flex items-center gap-2 border-b border-slate-800 pb-2">
        <button
          type="button"
          onClick={() => setActiveTab("sync")}
          className={`flex items-center gap-2 px-4 py-2 rounded-lg text-xs font-semibold transition-colors ${
            activeTab === "sync"
              ? "bg-blue-600/20 text-blue-400 border border-blue-500/40"
              : "text-slate-400 hover:text-slate-200 hover:bg-slate-900/60"
          }`}
        >
          <FileCheck2 className="w-4 h-4" />
          Auditoría de Archivos y Duplicados ({syncStatusList.length})
        </button>
        <button
          type="button"
          onClick={() => setActiveTab("telemetry")}
          className={`flex items-center gap-2 px-4 py-2 rounded-lg text-xs font-semibold transition-colors ${
            activeTab === "telemetry"
              ? "bg-indigo-600/20 text-indigo-400 border border-indigo-500/40"
              : "text-slate-400 hover:text-slate-200 hover:bg-slate-900/60"
          }`}
        >
          <History className="w-4 h-4" />
          Snapshots Históricos de Telemetría ({snapshots.length})
        </button>
      </div>

      {/* Content */}
      {loading ? (
        <div className="flex justify-center p-12 text-slate-400">
          <RefreshCw className="h-6 w-6 animate-spin mr-2 text-blue-500" />
          <span>Consultando registros de auditoría en la base de datos...</span>
        </div>
      ) : error ? (
        <Card className="border-rose-900 bg-rose-950/20 p-6 text-center text-rose-300">
          {error}
        </Card>
      ) : activeTab === "sync" ? (
        /* TAB 1: Sincronización de Archivos */
        syncStatusList.length === 0 ? (
          <Card className="border-slate-800 bg-slate-900/40 p-8 text-center text-slate-400">
            <Database className="w-8 h-8 text-slate-600 mx-auto mb-2" />
            <p className="font-semibold text-slate-300">No hay registros de sincronización aún</p>
            <p className="text-xs text-slate-500 mt-1">
              Los registros de auditoría se generan automáticamente cuando el backend procesa y parsea los archivos de log del tomógrafo.
            </p>
          </Card>
        ) : (
          <div className="rounded-xl border border-slate-800 overflow-hidden bg-slate-900/60">
            <div className="overflow-x-auto">
              <table className="w-full text-left text-xs">
                <thead className="bg-slate-950/80 text-xs uppercase text-slate-400 border-b border-slate-800 font-mono">
                  <tr>
                    <th className="px-4 py-3">Archivo</th>
                    <th className="px-4 py-3">Servidor</th>
                    <th className="px-4 py-3">Tamaño / Líneas</th>
                    <th className="px-4 py-3">Checksum SHA-256</th>
                    <th className="px-4 py-3 text-right">Parseados</th>
                    <th className="px-4 py-3 text-right">Nuevos en BD</th>
                    <th className="px-4 py-3">Primer Registro (Created)</th>
                    <th className="px-4 py-3">Última Sincronización</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-800 font-mono">
                  {syncStatusList.map((item) => (
                    <tr key={item.id} className="hover:bg-slate-800/40 transition-colors">
                      <td className="px-4 py-3 font-semibold text-blue-400 flex items-center gap-2">
                        <FileCheck2 className="w-4 h-4 text-blue-500 shrink-0" />
                        <span className="truncate max-w-[200px]" title={item.filename}>
                          {item.filename}
                        </span>
                      </td>
                      <td className="px-4 py-3 text-slate-300">
                        <Badge variant="outline" className="text-slate-400 border-slate-700">
                          ID #{item.server_id}
                        </Badge>
                      </td>
                      <td className="px-4 py-3 text-slate-300">
                        <div>{item.file_size || "N/A"}</div>
                        <div className="text-[10px] text-slate-400">{item.last_lines_read} líneas leídas</div>
                      </td>
                      <td className="px-4 py-3 text-slate-400 font-mono text-[10px]">
                        <span className="bg-slate-950 px-2 py-0.5 rounded border border-slate-800" title={item.file_checksum}>
                          {item.file_checksum ? item.file_checksum.substring(0, 12) + "…" : "—"}
                        </span>
                      </td>
                      <td className="px-4 py-3 text-right text-slate-300">
                        {item.total_records_parsed.toLocaleString()}
                      </td>
                      <td className="px-4 py-3 text-right">
                        <span className="text-emerald-400 font-semibold bg-emerald-950/60 px-2 py-0.5 rounded border border-emerald-800/60">
                          +{item.new_records_inserted.toLocaleString()}
                        </span>
                      </td>
                      <td className="px-4 py-3 text-slate-400 text-[11px]">
                        {formatDate(item.created_at)}
                      </td>
                      <td className="px-4 py-3 text-blue-300 text-[11px] font-semibold">
                        {formatDate(item.updated_at)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        )
      ) : (
        /* TAB 2: Snapshots Históricos de Hardware */
        snapshots.length === 0 ? (
          <Card className="border-slate-800 bg-slate-900/40 p-8 text-center text-slate-400">
            <Activity className="w-8 h-8 text-slate-600 mx-auto mb-2" />
            <p className="font-semibold text-slate-300">No hay snapshots de hardware registrados aún</p>
            <p className="text-xs text-slate-500 mt-1">
              Las capturas de telemetría (mAs acumulados, revoluciones y temperatura de ánodo) se guardan cada vez que el sistema monitorea el equipo.
            </p>
          </Card>
        ) : (
          <div className="rounded-xl border border-slate-800 overflow-hidden bg-slate-900/60">
            <div className="overflow-x-auto">
              <table className="w-full text-left text-xs">
                <thead className="bg-slate-950/80 text-xs uppercase text-slate-400 border-b border-slate-800 font-mono">
                  <tr>
                    <th className="px-4 py-3">Momento Capturado (Recorded At)</th>
                    <th className="px-4 py-3">Servidor</th>
                    <th className="px-4 py-3">Estado Tubo RX</th>
                    <th className="px-4 py-3">mAs Acumulado</th>
                    <th className="px-4 py-3">Vida Tubo (%)</th>
                    <th className="px-4 py-3">Temp. Ánodo (°C)</th>
                    <th className="px-4 py-3">Estado Gantry</th>
                    <th className="px-4 py-3">Revoluciones Gantry</th>
                    <th className="px-4 py-3">Vida Rotor (%)</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-800 font-mono">
                  {snapshots.map((snap) => {
                    const isTubeCritical = snap.tube_status === "CRITICAL"
                    const isTubeWarning = snap.tube_status === "WARNING"

                    return (
                      <tr key={snap.id} className="hover:bg-slate-800/40 transition-colors">
                        <td className="px-4 py-3 text-slate-200 font-semibold flex items-center gap-1.5">
                          <Clock className="w-3.5 h-3.5 text-blue-400 shrink-0" />
                          {formatDate(snap.recorded_at)}
                        </td>
                        <td className="px-4 py-3 text-slate-300">
                          <Badge variant="outline" className="text-slate-400 border-slate-700">
                            ID #{snap.server_id}
                          </Badge>
                        </td>
                        <td className="px-4 py-3">
                          <Badge
                            variant={isTubeCritical ? "destructive" : isTubeWarning ? "warning" : "success"}
                            className="text-[10px]"
                          >
                            {snap.tube_status || "NORMAL"}
                          </Badge>
                        </td>
                        <td className="px-4 py-3 text-slate-300">
                          {snap.accumulated_mas.toLocaleString()} mAs
                        </td>
                        <td className="px-4 py-3 font-semibold">
                          <span
                            className={
                              snap.usage_percentage_tube > 80
                                ? "text-rose-400"
                                : snap.usage_percentage_tube > 50
                                ? "text-amber-400"
                                : "text-emerald-400"
                            }
                          >
                            {snap.usage_percentage_tube.toFixed(1)}%
                          </span>
                        </td>
                        <td className="px-4 py-3 font-semibold text-slate-200">
                          {snap.anode_temp_celsius.toFixed(1)} °C
                        </td>
                        <td className="px-4 py-3">
                          <Badge
                            variant={snap.gantry_status === "CRITICAL" ? "destructive" : "outline"}
                            className="text-[10px] text-slate-300"
                          >
                            {snap.gantry_status || "OPERATIONAL"}
                          </Badge>
                        </td>
                        <td className="px-4 py-3 text-slate-300">
                          {snap.accumulated_revolutions.toLocaleString()} revs
                        </td>
                        <td className="px-4 py-3 font-semibold text-indigo-400">
                          {snap.usage_percentage_gantry.toFixed(1)}%
                        </td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          </div>
        )
      )}
    </div>
  )
}

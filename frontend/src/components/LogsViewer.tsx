"use client"

import React, { useState, useEffect, useMemo, useCallback } from "react"
import { LogEntry, LogPagination, ATRECInitialData, MRILogStats, LogFileInfo } from "@/types"
import { fetchLogs, fetchLogFiles } from "@/lib/api"
import { useApp } from "@/context/AppContext"
import { Card } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input, Select } from "@/components/ui/input"
import { Dialog } from "@/components/ui/dialog"
import {
  FileText,
  Search,
  RefreshCw,
  AlertTriangle,
  ShieldAlert,
  Info,
  ChevronLeft,
  ChevronRight,
  ChevronUp,
  ChevronDown,
  ArrowUpDown,
  Eye,
  Copy,
  Check,
  Wrench,
  Magnet,
  Disc,
  Sliders,
  BedDouble,
  Activity,
  FolderOpen,
  X,
} from "lucide-react"

export const HOST_FRIENDLY_NAMES: Record<string, { label: string; subsystemId: number }> = {
  // Subsistemas CT99
  tubemgr: { label: "Tubo RX / Alta Tensión", subsystemId: 1 },
  scanRx: { label: "Recepción de Disparo RX", subsystemId: 1 },
  rotmgr: { label: "Rotor / Motor del Gantry", subsystemId: 2 },
  tgp: { label: "Mesa del Paciente / Couch", subsystemId: 3 },
  tablemgr: { label: "Mesa / Posicionamiento", subsystemId: 3 },
  dasmgr: { label: "Adquisición de Datos DAS", subsystemId: 4 },
  dms: { label: "Detectores y Offset", subsystemId: 4 },
  gscb: { label: "Consola / Botones de Paro", subsystemId: 5 },
  scanmgr: { label: "Gestión de Escaneo / E-Stop", subsystemId: 5 },
  visScript: { label: "Script de Visualización", subsystemId: 5 },
  imagecreate: { label: "Reconstrucción de Imagen", subsystemId: 4 },
  Svc_Notepad: { label: "Notas del Sistema / Svc", subsystemId: 5 },
  orp_subsys: { label: "Subsistema Óptico / ORP", subsystemId: 4 },
  fwmgr: { label: "Gestor de Firmware", subsystemId: 5 },
  // Procesos y subsistemas MRI GE Signa LX/Mx
  "lx-mr": { label: "Host Resonador LX/Mx", subsystemId: 1 },
  NSP: { label: "DCB / Multicoil RF (NSP)", subsystemId: 1 },
  psc: { label: "Controlador Prescan (PSC)", subsystemId: 2 },
  scn: { label: "Gestor de Escaneo (SCN)", subsystemId: 2 },
  mrt_commentator: { label: "Sistema & Config (MRT)", subsystemId: 5 },
  hostMonitor: { label: "Monitor Host / Watchdog", subsystemId: 5 },
  arserver: { label: "Servidor de Archivo (AR)", subsystemId: 4 },
  netserver: { label: "Red / IMS Netserver", subsystemId: 4 },
  geSyslogd: { label: "Daemon Syslog GE", subsystemId: 5 },
}

type SortField = "sr_id" | "severity" | "date" | "host" | "ermes_code" | "message"
type SortOrder = "asc" | "desc" | null

interface LogsViewerProps {
  serverId?: number
  onAutoFillATREC?: (data: ATRECInitialData) => void
}

export function LogsViewer({ serverId, onAutoFillATREC }: LogsViewerProps) {
  const { activeModality, activeServer, serverList } = useApp()

  const currentServerConfig = useMemo(() => {
    if (serverId) {
      return serverList.find((s) => s.id === serverId) || activeServer
    }
    return activeServer
  }, [serverId, serverList, activeServer])

  const isMRIServer = useMemo(() => {
    return (
      activeModality === "MRI" ||
      currentServerConfig?.modality === "MRI" ||
      Boolean(currentServerConfig?.remote_log_path?.includes("resonador"))
    )
  }, [activeModality, currentServerConfig])

  const [logs, setLogs] = useState<LogEntry[]>([])
  const [mriStats, setMriStats] = useState<MRILogStats | null>(null)
  const [availableFiles, setAvailableFiles] = useState<LogFileInfo[]>([])
  const [selectedFile, setSelectedFile] = useState<string>("")
  const [currentLoadedFile, setCurrentLoadedFile] = useState<string>("")

  const [pagination, setPagination] = useState<LogPagination>({
    current_page: 1,
    total_pages: 1,
    total_records: 0,
    limit: 50,
    has_next: false,
    has_prev: false,
  })
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  // Filtros
  const [severityFilter, setSeverityFilter] = useState("")
  const [hostFilter, setHostFilter] = useState("")
  const [categoryFilter, setCategoryFilter] = useState("")
  const [searchQuery, setSearchQuery] = useState("")
  const [page, setPage] = useState(1)

  // Ordenamiento interactivo por cabeceras
  const [sortField, setSortField] = useState<SortField | null>(null)
  const [sortOrder, setSortOrder] = useState<SortOrder>(null)

  // Modal Detalle
  const [selectedLog, setSelectedLog] = useState<LogEntry | null>(null)
  const [copied, setCopied] = useState(false)

  // Resetear archivo y filtros al cambiar de servidor o modalidad
  useEffect(() => {
    setSelectedFile(isMRIServer ? "gesys_lx-mr.log" : "gesys_ct99.log")
    setHostFilter("")
    setCategoryFilter("")
    setSeverityFilter("")
    setPage(1)
  }, [serverId, isMRIServer])

  // Cargar lista de archivos GE syslog disponibles (gesys_lx-mr.log, .clg, gesys_ct99.log)
  useEffect(() => {
    let active = true
    fetchLogFiles(serverId)
      .then((res) => {
        if (!active || !res?.files) return
        const gesysFiles = res.files.filter(
          (f) =>
            f.name.startsWith("gesys_") ||
            f.name.endsWith(".clg")
        )
        // Ordenar poniendo el log principal primero
        gesysFiles.sort((a, b) => {
          if (a.name === "gesys_lx-mr.log" || a.name === "gesys_ct99.log") return -1
          if (b.name === "gesys_lx-mr.log" || b.name === "gesys_ct99.log") return 1
          return b.mod_time.localeCompare(a.mod_time)
        })
        setAvailableFiles(gesysFiles)
      })
      .catch(() => {
        // Fallback silencioso a opciones predeterminadas
      })
    return () => {
      active = false
    }
  }, [serverId])

  const loadLogs = useCallback(async () => {
    try {
      setLoading(true)
      setError(null)
      const fileToLoad = selectedFile || (isMRIServer ? "gesys_lx-mr.log" : "gesys_ct99.log")
      const res = await fetchLogs({
        server_id: serverId,
        file: fileToLoad,
        category: categoryFilter || undefined,
        severity: severityFilter || undefined,
        host: hostFilter || undefined,
        search: searchQuery || undefined,
        page,
        limit: 50,
      })
      setLogs(res.data || [])
      setPagination(res.pagination)
      setMriStats(res.mri_stats || null)
      setCurrentLoadedFile(res.current_file || res.server_info?.current_file || fileToLoad)
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : "Error cargando logs"
      setError(msg)
    } finally {
      setLoading(false)
    }
  }, [serverId, selectedFile, isMRIServer, categoryFilter, severityFilter, hostFilter, searchQuery, page])

  useEffect(() => {
    loadLogs()
  }, [loadLogs])

  const handleSearchSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    setPage(1)
    loadLogs()
  }

  const toggleCategoryFilter = (cat: string) => {
    setCategoryFilter((prev) => (prev === cat ? "" : cat))
    setPage(1)
  }

  const handleSort = (field: SortField) => {
    if (sortField === field) {
      if (sortOrder === "asc") {
        setSortOrder("desc")
      } else if (sortOrder === "desc") {
        setSortField(null)
        setSortOrder(null)
      } else {
        setSortOrder("asc")
      }
    } else {
      setSortField(field)
      setSortOrder("asc")
    }
  }

  const getLogHostKey = (log: LogEntry) => {
    if (log.host === "lx-mr" && log.process) return log.process
    return log.host || log.process || ""
  }

  // Lista ordenada en memoria
  const sortedLogs = useMemo(() => {
    if (!sortField || !sortOrder) return logs

    return [...logs].sort((a, b) => {
      let valA: string | number = ""
      let valB: string | number = ""

      switch (sortField) {
        case "sr_id": {
          const numA = parseInt((a.sr_id || "").replace(/\D/g, ""), 10) || 0
          const numB = parseInt((b.sr_id || "").replace(/\D/g, ""), 10) || 0
          return sortOrder === "asc" ? numA - numB : numB - numA
        }
        case "severity": {
          valA = a.severity_code ?? 0
          valB = b.severity_code ?? 0
          return sortOrder === "asc" ? (valA as number) - (valB as number) : (valB as number) - (valA as number)
        }
        case "date": {
          valA = a.epoch ?? a.timestamp_epoch ?? (a.timestamp || a.timestamp_formatted || a.date ? new Date(a.timestamp || a.timestamp_formatted || a.date).getTime() : 0)
          valB = b.epoch ?? b.timestamp_epoch ?? (b.timestamp || b.timestamp_formatted || b.date ? new Date(b.timestamp || b.timestamp_formatted || b.date).getTime() : 0)
          return sortOrder === "asc" ? (valA as number) - (valB as number) : (valB as number) - (valA as number)
        }
        case "host": {
          const keyA = getLogHostKey(a)
          const keyB = getLogHostKey(b)
          const nameA = HOST_FRIENDLY_NAMES[keyA]?.label || keyA
          const nameB = HOST_FRIENDLY_NAMES[keyB]?.label || keyB
          return sortOrder === "asc"
            ? nameA.localeCompare(nameB)
            : nameB.localeCompare(nameA)
        }
        case "ermes_code": {
          valA = a.ermes_code || ""
          valB = b.ermes_code || ""
          return sortOrder === "asc"
            ? String(valA).localeCompare(String(valB))
            : String(valB).localeCompare(String(valA))
        }
        case "message": {
          valA = a.message || ""
          valB = b.message || ""
          return sortOrder === "asc"
            ? String(valA).localeCompare(String(valB))
            : String(valB).localeCompare(String(valA))
        }
        default:
          return 0
      }
    })
  }, [logs, sortField, sortOrder])

  const renderSortIndicator = (field: SortField) => {
    if (sortField !== field || !sortOrder) {
      return <ArrowUpDown className="w-3.5 h-3.5 text-slate-500 opacity-60 group-hover:opacity-100 transition-opacity" />
    }
    if (sortOrder === "asc") {
      return <ChevronUp className="w-3.5 h-3.5 text-blue-400 font-bold" />
    }
    return <ChevronDown className="w-3.5 h-3.5 text-blue-400 font-bold" />
  }

  const getSubsystemIdFromHost = (host: string, process?: string): number => {
    const key = host === "lx-mr" && process ? process : host
    if (!key) return 1
    const match = HOST_FRIENDLY_NAMES[key]
    if (match) return match.subsystemId
    const lower = key.toLowerCase()
    if (lower.includes("tube") || lower.includes("hvg") || lower.includes("nsp")) return 1
    if (lower.includes("rot") || lower.includes("gantry") || lower.includes("psc") || lower.includes("scn")) return 2
    if (lower.includes("table") || lower.includes("couch") || lower.includes("tgp")) return 3
    if (lower.includes("das") || lower.includes("det") || lower.includes("dms") || lower.includes("net")) return 4
    if (lower.includes("gscb") || lower.includes("scanmgr") || lower.includes("stop")) return 5
    return 1
  }

  const getHostDisplayName = (host: string, process?: string): string => {
    const key = host === "lx-mr" && process ? process : host
    const match = HOST_FRIENDLY_NAMES[key]
    return match ? `${match.label} (${key})` : key || "Desconocido"
  }

  const handleCopyJson = () => {
    if (!selectedLog) return
    navigator.clipboard.writeText(JSON.stringify(selectedLog, null, 2))
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }

  const handleCreateATRECFromLog = () => {
    if (!selectedLog) return
    const subId = getSubsystemIdFromHost(selectedLog.host, selectedLog.process)
    const errCode = selectedLog.ermes_code || ""

    let mappedSeverity: "WARNING" | "MAJOR" | "CRITICAL" = "WARNING"
    if (selectedLog.severity_code >= 3 || selectedLog.severity?.includes("Fatal") || selectedLog.severity?.includes("Hard")) {
      mappedSeverity = "CRITICAL"
    } else if (selectedLog.severity_code === 2 || selectedLog.severity?.includes("Soft")) {
      mappedSeverity = "MAJOR"
    }

    const extraMRI = [
      selectedLog.multicoil_channel ? `Canal Multicoil: ${selectedLog.multicoil_channel}` : "",
      selectedLog.multicoil_current ? `Corriente Bias: ${selectedLog.multicoil_current}` : "",
      selectedLog.multicoil_mask ? `Máscara de fallo: ${selectedLog.multicoil_mask}` : "",
      selectedLog.prescan_status ? `Estado Prescan: ${selectedLog.prescan_status}` : "",
    ]
      .filter(Boolean)
      .join("\n")

    const desc = `[Falla detectada en ${selectedLog.sr_id || "Registro"} • ${currentLoadedFile}] Host/Proceso: ${getHostDisplayName(
      selectedLog.host,
      selectedLog.process
    )}.
Severidad: ${selectedLog.severity || "Nivel " + selectedLog.severity_code}.
Mensaje: ${selectedLog.message || "Sin descripción adicional"}${extraMRI ? `\n${extraMRI}` : ""}${
      selectedLog.source_file ? `\nOrigen: ${selectedLog.source_file}${selectedLog.source_line ? `:${selectedLog.source_line}` : ""}` : ""
    }${selectedLog.serial_number ? `\nDispositivo/Serial: ${selectedLog.device || ""} - ${selectedLog.serial_number}` : ""}`

    if (onAutoFillATREC) {
      onAutoFillATREC({
        subsystem_id: subId,
        severity: mappedSeverity,
        error_code: errCode,
        description: desc,
        source_log_id: selectedLog.sr_id || undefined,
      })
    }
  }

  const getSeverityBadge = (severity: string, code: number) => {
    if (code >= 3 || severity?.includes("Fatal") || severity?.includes("Hard")) {
      return (
        <Badge variant="destructive" className="gap-1 font-mono text-[10px]">
          <ShieldAlert className="w-3 h-3" /> ERROR / CRÍTICO
        </Badge>
      )
    }
    if (code === 2 || severity?.includes("Soft") || severity?.includes("Pri/")) {
      return (
        <Badge variant="warning" className="gap-1 font-mono text-[10px]">
          <AlertTriangle className="w-3 h-3" /> ADVERTENCIA
        </Badge>
      )
    }
    return (
      <Badge variant="secondary" className="gap-1 font-mono text-[10px]">
        <Info className="w-3 h-3" /> INFO (Nivel {code})
      </Badge>
    )
  }

  const renderMRICategoryBadge = (log: LogEntry) => {
    switch (log.mri_category) {
      case "MULTICOIL_BIAS_FAULT":
        return (
          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-rose-950/90 text-rose-300 border border-rose-500/40 text-[10px] font-mono font-semibold mr-2">
            <Disc className="w-3 h-3 text-rose-400" />
            {log.multicoil_channel || "Multicoil Bias"}
            {log.multicoil_current ? ` • ${log.multicoil_current}` : ""}
          </span>
        )
      case "PRESCAN_FAILURE":
        return (
          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-amber-950/90 text-amber-300 border border-amber-500/40 text-[10px] font-mono font-semibold mr-2">
            <Sliders className="w-3 h-3 text-amber-400" />
            Fallo Prescan
          </span>
        )
      case "TABLE_INTERLOCK":
        return (
          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-purple-950/90 text-purple-300 border border-purple-500/40 text-[10px] font-mono font-semibold mr-2">
            <BedDouble className="w-3 h-3 text-purple-400" />
            Interlock Camilla
          </span>
        )
      case "SCAN_COUNTERS":
        return (
          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-cyan-950/90 text-cyan-300 border border-cyan-500/40 text-[10px] font-mono font-semibold mr-2">
            <Activity className="w-3 h-3 text-cyan-400" />
            Scans: {log.successful_scans ?? 0} OK / {log.failed_scans ?? 0} Fail
          </span>
        )
      default:
        return null
    }
  }

  const isMRIView = isMRIServer || Boolean(mriStats) || currentLoadedFile.includes("gesys_lx-mr")

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className={`flex flex-col lg:flex-row lg:items-center justify-between gap-4 p-5 rounded-xl border ${
        isMRIView
          ? "bg-gradient-to-r from-purple-950/50 via-slate-900 to-slate-900 border-purple-800/40"
          : "bg-slate-900/80 border-slate-800"
      }`}>
        <div>
          <h2 className="text-xl font-bold tracking-tight text-slate-100 flex items-center gap-2">
            {isMRIView ? (
              <Magnet className="h-5 w-5 text-purple-400" />
            ) : (
              <FileText className="h-5 w-5 text-blue-400" />
            )}
            {isMRIView
              ? "Visor de Logs del Resonador GE (gesys_lx-mr.log)"
              : "Visor de Eventos y Diagnóstico GE CT99"}
          </h2>
          <p className="text-sm text-slate-400 mt-1">
            {isMRIView
              ? "Análisis de eventos Ermes MRI: Fallos de bias de multicoil (open circuit), controladores de prescan, interlocks de camilla y contadores de adquisición"
              : "Exploración de registros de errores, alertas y advertencias de los 5 subsistemas de la máquina"}
          </p>
          {mriStats?.last_software_version && (
            <div className="flex flex-wrap items-center gap-2 mt-2 font-mono text-[11px] text-slate-400">
              <span className="px-2 py-0.5 rounded bg-purple-950/60 text-purple-300 border border-purple-700/40">
                SW Release: {mriStats.last_software_version}
              </span>
              <span className="px-2 py-0.5 rounded bg-slate-800/80 text-slate-300 border border-slate-700">
                Archivo activo: {currentLoadedFile}
              </span>
            </div>
          )}
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {/* Selector de Archivo de Log */}
          <div className="flex items-center gap-2 bg-slate-950/80 border border-slate-800 rounded-lg px-2.5 py-1">
            <FolderOpen className={`w-4 h-4 ${isMRIView ? "text-purple-400" : "text-blue-400"}`} />
            <select
              value={selectedFile}
              onChange={(e) => {
                setSelectedFile(e.target.value)
                setPage(1)
              }}
              className="bg-transparent text-xs font-mono text-slate-200 focus:outline-none py-1 pr-2"
              aria-label="Seleccionar archivo de log del sistema"
            >
              {isMRIServer ? (
                <option value="gesys_lx-mr.log" className="bg-slate-900">
                  gesys_lx-mr.log (Resonador Principal)
                </option>
              ) : (
                <option value="gesys_ct99.log" className="bg-slate-900">
                  gesys_ct99.log (Tomógrafo Principal)
                </option>
              )}
              {availableFiles
                .filter((f) => f.name !== (isMRIServer ? "gesys_lx-mr.log" : "gesys_ct99.log"))
                .map((f) => (
                  <option key={f.full_path} value={f.name} className="bg-slate-900">
                    {f.name} ({f.size})
                  </option>
                ))}
            </select>
          </div>

          <Button variant="outline" size="sm" onClick={loadLogs} disabled={loading} className="gap-1.5">
            <RefreshCw className={`h-4 w-4 ${loading ? "animate-spin" : ""}`} />
            Recargar
          </Button>
        </div>
      </div>

      {/* KPIs de Diagnóstico Rápido MRI (Filtros interactivos en 1 clic) */}
      {mriStats && (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          <button
            type="button"
            onClick={() => toggleCategoryFilter("MULTICOIL_BIAS_FAULT")}
            className={`text-left rounded-xl p-4 border transition-all ${
              categoryFilter === "MULTICOIL_BIAS_FAULT"
                ? "bg-rose-950/50 border-rose-500 ring-1 ring-rose-500/40"
                : "bg-slate-900/80 border-slate-800 hover:border-rose-500/50"
            }`}
          >
            <div className="flex items-center justify-between text-slate-400">
              <span className="text-xs font-medium">Multicoil Bias Fault (Open Circuit)</span>
              <Disc className="w-4 h-4 text-rose-400" />
            </div>
            <div className="flex items-baseline justify-between mt-2">
              <span className="text-2xl font-bold font-mono text-rose-300">
                {mriStats.multicoil_faults_count}
              </span>
              <span className="text-[10px] font-mono text-rose-400">Ermes 2252301 • DCB</span>
            </div>
          </button>

          <button
            type="button"
            onClick={() => toggleCategoryFilter("PRESCAN_FAILURE")}
            className={`text-left rounded-xl p-4 border transition-all ${
              categoryFilter === "PRESCAN_FAILURE"
                ? "bg-amber-950/50 border-amber-500 ring-1 ring-amber-500/40"
                : "bg-slate-900/80 border-slate-800 hover:border-amber-500/50"
            }`}
          >
            <div className="flex items-center justify-between text-slate-400">
              <span className="text-xs font-medium">Fallos Controlador Prescan</span>
              <Sliders className="w-4 h-4 text-amber-400" />
            </div>
            <div className="flex items-baseline justify-between mt-2">
              <span className="text-2xl font-bold font-mono text-amber-300">
                {mriStats.prescan_failures_count}
              </span>
              <span className="text-[10px] font-mono text-amber-400">Manual / Auto PSC</span>
            </div>
          </button>

          <button
            type="button"
            onClick={() => toggleCategoryFilter("TABLE_INTERLOCK")}
            className={`text-left rounded-xl p-4 border transition-all ${
              categoryFilter === "TABLE_INTERLOCK"
                ? "bg-purple-950/50 border-purple-500 ring-1 ring-purple-500/40"
                : "bg-slate-900/80 border-slate-800 hover:border-purple-500/50"
            }`}
          >
            <div className="flex items-center justify-between text-slate-400">
              <span className="text-xs font-medium">Interlocks de Camilla</span>
              <BedDouble className="w-4 h-4 text-purple-400" />
            </div>
            <div className="flex items-baseline justify-between mt-2">
              <span className="text-2xl font-bold font-mono text-purple-300">
                {mriStats.table_interlocks_count}
              </span>
              <span className="text-[10px] font-mono text-purple-400">Table Scan Plane</span>
            </div>
          </button>

          <button
            type="button"
            onClick={() => toggleCategoryFilter("SCAN_COUNTERS")}
            className={`text-left rounded-xl p-4 border transition-all ${
              categoryFilter === "SCAN_COUNTERS"
                ? "bg-cyan-950/50 border-cyan-500 ring-1 ring-cyan-500/40"
                : "bg-slate-900/80 border-slate-800 hover:border-cyan-500/50"
            }`}
          >
            <div className="flex items-center justify-between text-slate-400">
              <span className="text-xs font-medium">Contadores de Adquisición</span>
              <Activity className="w-4 h-4 text-cyan-400" />
            </div>
            <div className="flex items-baseline justify-between mt-2">
              <span className="text-xl font-bold font-mono text-cyan-300">
                {mriStats.total_successful_scans} OK / {mriStats.total_failed_scans} Fail
              </span>
              <span className="text-[10px] font-mono text-cyan-400">{mriStats.scan_counter_events} reportes</span>
            </div>
          </button>
        </div>
      )}

      {/* Barra de Filtros y Búsqueda */}
      <Card className="border-slate-800 bg-slate-900/60 p-4 space-y-3">
        <form onSubmit={handleSearchSubmit} className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
          <div className="relative">
            <Search className="absolute left-3 top-2.5 h-4 w-4 text-slate-500" />
            <Input
              type="text"
              placeholder={isMRIView ? "Buscar Multicoil, Prescan, Ermes #..." : "Buscar por mensaje, error o SR ID..."}
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="pl-9 bg-slate-950/60"
            />
          </div>

          <div>
            <Select
              value={severityFilter}
              onChange={(e) => {
                setSeverityFilter(e.target.value)
                setPage(1)
              }}
              className="bg-slate-950/60"
            >
              <option value="">Todas las Severidades</option>
              <option value="3">Nivel 3 (Crítico / Pri/Hard)</option>
              <option value="2">Nivel 2 (Advertencias / Pri/Soft)</option>
              <option value="1">Nivel 1 (Información / Info)</option>
            </Select>
          </div>

          <div>
            <Select
              value={hostFilter}
              onChange={(e) => {
                setHostFilter(e.target.value)
                setPage(1)
              }}
              className="bg-slate-950/60"
            >
              <option value="">Todos los Subsistemas / Procesos</option>
              {isMRIView ? (
                <>
                  <option value="NSP">NSP (DCB / Multicoil RF)</option>
                  <option value="psc">psc (Controlador Prescan)</option>
                  <option value="scn">scn (Gestor de Escaneo)</option>
                  <option value="mrt_commentator">mrt_commentator (Sistema / Config)</option>
                  <option value="hostMonitor">hostMonitor (Watchdog Host)</option>
                  <option value="arserver">arserver (Archivo Central)</option>
                  <option value="netserver">netserver (Red / IMS)</option>
                  <option value="geSyslogd">geSyslogd (Daemon Syslog)</option>
                </>
              ) : (
                <>
                  <option value="tubemgr">tubemgr (Tubo RX / HVG)</option>
                  <option value="scanRx">scanRx (Disparo RX)</option>
                  <option value="rotmgr">rotmgr (Rotor del Gantry)</option>
                  <option value="tgp">tgp (Mesa Paciente)</option>
                  <option value="tablemgr">tablemgr (Posicionamiento)</option>
                  <option value="dasmgr">dasmgr (Adquisición DAS)</option>
                  <option value="dms">dms (Detectores)</option>
                  <option value="gscb">gscb (Consola y Paro)</option>
                  <option value="scanmgr">scanmgr (Escaneo)</option>
                  <option value="imagecreate">imagecreate (Reconstrucción)</option>
                  <option value="orp_subsys">orp_subsys (Óptica)</option>
                  <option value="fwmgr">fwmgr (Firmware)</option>
                </>
              )}
            </Select>
          </div>

          <div className="flex items-center gap-2">
            <Button type="submit" variant="default" size="sm" className="w-full">
              Aplicar Filtros
            </Button>
            {(categoryFilter || severityFilter || hostFilter || searchQuery) && (
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => {
                  setCategoryFilter("")
                  setSeverityFilter("")
                  setHostFilter("")
                  setSearchQuery("")
                  setPage(1)
                }}
                title="Limpiar filtros"
              >
                <X className="w-4 h-4" />
              </Button>
            )}
          </div>
        </form>

        {categoryFilter && (
          <div className="flex items-center gap-2 text-xs font-mono text-purple-300">
            <span>Filtro de diagnóstico MRI activo:</span>
            <span className="px-2 py-0.5 rounded bg-purple-950 border border-purple-500/40">
              {categoryFilter}
            </span>
            <button
              type="button"
              onClick={() => setCategoryFilter("")}
              className="text-slate-400 hover:text-white underline"
            >
              Quitar filtro
            </button>
          </div>
        )}
      </Card>

      {/* Tabla de Logs */}
      {loading ? (
        <div className="flex justify-center p-12 text-slate-400">
          <RefreshCw className={`h-6 w-6 animate-spin mr-2 ${isMRIView ? "text-purple-500" : "text-blue-500"}`} />
          <span>
            {isMRIView
              ? "Extrayendo y analizando eventos Ermes desde gesys_lx-mr.log..."
              : "Extrayendo y parseando registros desde el servidor tomógrafo..."}
          </span>
        </div>
      ) : error ? (
        <Card className="border-rose-900 bg-rose-950/20 p-6 text-center text-rose-300">
          {error}
        </Card>
      ) : logs.length === 0 ? (
        <Card className="border-slate-800 bg-slate-900/40 p-8 text-center text-slate-400">
          No se encontraron registros de eventos con los filtros aplicados.
        </Card>
      ) : (
        <Card className="border-slate-800 bg-slate-900/80 overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm text-slate-300">
              <thead className="bg-slate-950/80 text-xs uppercase text-slate-400 border-b border-slate-800 select-none">
                <tr>
                  <th
                    onClick={() => handleSort("sr_id")}
                    className="px-4 py-3 cursor-pointer hover:bg-slate-900/80 hover:text-slate-200 transition-colors group"
                  >
                    <div className="flex items-center gap-1.5">
                      <span>Registro</span>
                      {renderSortIndicator("sr_id")}
                    </div>
                  </th>

                  <th
                    onClick={() => handleSort("severity")}
                    className="px-4 py-3 cursor-pointer hover:bg-slate-900/80 hover:text-slate-200 transition-colors group"
                  >
                    <div className="flex items-center gap-1.5">
                      <span>Severidad</span>
                      {renderSortIndicator("severity")}
                    </div>
                  </th>

                  <th
                    onClick={() => handleSort("date")}
                    className="px-4 py-3 cursor-pointer hover:bg-slate-900/80 hover:text-slate-200 transition-colors group"
                  >
                    <div className="flex items-center gap-1.5">
                      <span>Fecha / Hora</span>
                      {renderSortIndicator("date")}
                    </div>
                  </th>

                  <th
                    onClick={() => handleSort("host")}
                    className="px-4 py-3 cursor-pointer hover:bg-slate-900/80 hover:text-slate-200 transition-colors group"
                  >
                    <div className="flex items-center gap-1.5">
                      <span>Componente / Proceso</span>
                      {renderSortIndicator("host")}
                    </div>
                  </th>

                  <th
                    onClick={() => handleSort("ermes_code")}
                    className="px-4 py-3 cursor-pointer hover:bg-slate-900/80 hover:text-slate-200 transition-colors group"
                  >
                    <div className="flex items-center gap-1.5">
                      <span>Ermes #</span>
                      {renderSortIndicator("ermes_code")}
                    </div>
                  </th>

                  <th
                    onClick={() => handleSort("message")}
                    className="px-4 py-3 cursor-pointer hover:bg-slate-900/80 hover:text-slate-200 transition-colors group"
                  >
                    <div className="flex items-center gap-1.5">
                      <span>Mensaje / Detalle Técnico</span>
                      {renderSortIndicator("message")}
                    </div>
                  </th>

                  <th className="px-4 py-3 text-right">Acción</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800/60 font-mono text-xs">
                {sortedLogs.map((log, idx) => {
                  const hostKey = getLogHostKey(log)
                  const friendlyInfo = HOST_FRIENDLY_NAMES[hostKey]
                  const displayName = friendlyInfo ? friendlyInfo.label : hostKey || "N/A"

                  return (
                    <tr
                      key={log.sr_id ? `${log.sr_id}-${log.epoch ?? idx}-${idx}` : idx}
                      onClick={() => setSelectedLog(log)}
                      className="hover:bg-slate-800/50 cursor-pointer transition-colors"
                    >
                      <td className="px-4 py-2.5 font-bold text-slate-200 whitespace-nowrap">
                        {log.sr_id || `Línea #${idx + 1}`}
                      </td>
                      <td className="px-4 py-2.5 whitespace-nowrap">
                        {getSeverityBadge(log.severity, log.severity_code)}
                      </td>
                      <td className="px-4 py-2.5 text-slate-400 whitespace-nowrap">
                        {log.timestamp || log.timestamp_formatted || log.date}
                      </td>
                      <td className="px-4 py-2.5 text-blue-300 whitespace-nowrap" title={`${log.host} / ${log.process}`}>
                        {displayName}
                      </td>
                      <td className="px-4 py-2.5 text-amber-300 font-bold whitespace-nowrap">
                        {log.ermes_code || "-"}
                      </td>
                      <td className="px-4 py-2.5 text-slate-300 max-w-md truncate font-sans text-xs">
                        {renderMRICategoryBadge(log)}
                        <span>{log.message}</span>
                      </td>
                      <td className="px-4 py-2.5 text-right whitespace-nowrap">
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={(e) => {
                            e.stopPropagation()
                            setSelectedLog(log)
                          }}
                          className="h-7 px-2 text-xs text-blue-400 hover:text-blue-300"
                        >
                          <Eye className="w-3.5 h-3.5 mr-1" /> Ver
                        </Button>
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>

          {/* Paginación */}
          <div className="flex flex-col sm:flex-row items-center justify-between gap-3 p-4 bg-slate-950/60 border-t border-slate-800 text-xs text-slate-400">
            <div>
              Mostrando página <strong>{pagination.current_page}</strong> de{" "}
              <strong>{pagination.total_pages}</strong> ({pagination.total_records.toLocaleString()} registros totales)
              {sortField && (
                <span className="ml-2 text-blue-400 font-mono text-[11px] inline-flex items-center gap-1">
                  (Ordenado por {sortField}{" "}
                  {sortOrder === "asc" ? (
                    <>
                      <ChevronUp className="w-3 h-3 inline" /> Asc
                    </>
                  ) : (
                    <>
                      <ChevronDown className="w-3 h-3 inline" /> Desc
                    </>
                  )}
                  )
                </span>
              )}
            </div>
            <div className="flex items-center gap-2">
              <Button
                variant="outline"
                size="sm"
                disabled={!pagination.has_prev || loading}
                onClick={() => setPage((p) => Math.max(1, p - 1))}
                className="gap-1 h-8"
              >
                <ChevronLeft className="w-4 h-4" /> Anterior
              </Button>
              <Button
                variant="outline"
                size="sm"
                disabled={!pagination.has_next || loading}
                onClick={() => setPage((p) => p + 1)}
                className="gap-1 h-8"
              >
                Siguiente <ChevronRight className="w-4 h-4" />
              </Button>
            </div>
          </div>
        </Card>
      )}

      {/* Modal de Detalle del Log */}
      <Dialog
        open={!!selectedLog}
        onClose={() => setSelectedLog(null)}
        title={selectedLog?.sr_id || (isMRIView ? "Detalle de Evento GE MRI" : "Detalle de Evento GE CT99")}
        description={`Código Ermes: ${selectedLog?.ermes_code || "N/A"} • Archivo: ${currentLoadedFile}`}
      >
        {selectedLog && (
          <div className="space-y-4">
            <div className="flex items-center justify-between bg-slate-950 p-3 rounded-lg border border-slate-800">
              <span className="text-xs text-slate-400">Nivel de Severidad:</span>
              {getSeverityBadge(selectedLog.severity, selectedLog.severity_code)}
            </div>

            <div className="grid grid-cols-2 gap-3 text-xs">
              <div className="bg-slate-950/60 p-3 rounded-lg border border-slate-800/80">
                <span className="text-slate-500 block mb-1">Fecha y Hora</span>
                <span className="font-mono text-slate-200">
                  {selectedLog.timestamp || selectedLog.timestamp_formatted || selectedLog.date}
                </span>
              </div>
              <div className="bg-slate-950/60 p-3 rounded-lg border border-slate-800/80">
                <span className="text-slate-500 block mb-1">Subsistema / Proceso</span>
                <span className="font-medium text-blue-300">
                  {getHostDisplayName(selectedLog.host, selectedLog.process)}
                </span>
              </div>
            </div>

            {/* Panel Enriquecido de Diagnóstico MRI */}
            {(selectedLog.multicoil_channel || selectedLog.prescan_status || selectedLog.successful_scans !== undefined) && (
              <div className="bg-purple-950/30 border border-purple-700/40 rounded-lg p-3 space-y-2 text-xs font-mono">
                <div className="text-[10px] uppercase tracking-wider text-purple-300 font-bold">
                  Telemetría Extraída (MRI Ermes Parser)
                </div>
                {selectedLog.multicoil_channel && (
                  <div className="flex justify-between">
                    <span className="text-slate-400">Canal Afectado:</span>
                    <span className="text-rose-300 font-semibold">{selectedLog.multicoil_channel}</span>
                  </div>
                )}
                {selectedLog.multicoil_current && (
                  <div className="flex justify-between">
                    <span className="text-slate-400">Corriente Bias:</span>
                    <span className="text-rose-300 font-semibold">{selectedLog.multicoil_current}</span>
                  </div>
                )}
                {selectedLog.multicoil_mask && (
                  <div className="flex justify-between">
                    <span className="text-slate-400">Máscara de Fallo:</span>
                    <span className="text-amber-300">{selectedLog.multicoil_mask}</span>
                  </div>
                )}
                {selectedLog.prescan_status && (
                  <div className="flex justify-between">
                    <span className="text-slate-400">Estado Prescan:</span>
                    <span className="text-amber-300 font-semibold">{selectedLog.prescan_status}</span>
                  </div>
                )}
                {selectedLog.successful_scans !== undefined && (
                  <div className="flex justify-between">
                    <span className="text-slate-400">Adquisiciones Reportadas:</span>
                    <span className="text-cyan-300 font-semibold">
                      {selectedLog.successful_scans} exitosos / {selectedLog.failed_scans ?? 0} fallidos
                    </span>
                  </div>
                )}
              </div>
            )}

            <div className="space-y-1.5">
              <label className="text-xs font-semibold text-slate-400 uppercase tracking-wider">
                Mensaje de Diagnóstico / Detalle
              </label>
              <div className="bg-slate-950 p-3 rounded-lg border border-slate-800 font-mono text-xs text-slate-200 whitespace-pre-wrap max-h-40 overflow-y-auto">
                {selectedLog.message || "Sin mensaje técnico disponible"}
              </div>
            </div>

            {(selectedLog.source_file || selectedLog.device || selectedLog.process) && (
              <div className="bg-slate-950/40 p-3 rounded-lg border border-slate-800/60 space-y-1 text-xs font-mono text-slate-400">
                {selectedLog.source_file && (
                  <div>
                    <span className="text-slate-500">Origen:</span> {selectedLog.source_file}
                    {selectedLog.source_line ? `:${selectedLog.source_line}` : ""}
                  </div>
                )}
                {selectedLog.process && (
                  <div>
                    <span className="text-slate-500">Proceso:</span> {selectedLog.process} (Host: {selectedLog.host})
                  </div>
                )}
                {selectedLog.serial_number && (
                  <div>
                    <span className="text-slate-500">Serie / Dev:</span> {selectedLog.device} (S/N:{" "}
                    {selectedLog.serial_number})
                  </div>
                )}
              </div>
            )}

            <div className="flex flex-col sm:flex-row items-center justify-between gap-3 pt-4 border-t border-slate-800">
              <Button
                variant="outline"
                size="sm"
                onClick={handleCopyJson}
                className="w-full sm:w-auto gap-1.5 text-xs"
              >
                {copied ? <Check className="w-3.5 h-3.5 text-emerald-400" /> : <Copy className="w-3.5 h-3.5" />}
                {copied ? "Copiado" : "Copiar JSON"}
              </Button>

              <div className="flex items-center gap-2 w-full sm:w-auto">
                {onAutoFillATREC && (
                  <Button
                    variant="default"
                    size="sm"
                    onClick={handleCreateATRECFromLog}
                    className="w-full sm:w-auto gap-1.5 text-xs bg-blue-600 hover:bg-blue-500 text-white"
                  >
                    <Wrench className="w-3.5 h-3.5" />
                    Auto-completar en ATREC
                  </Button>
                )}
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={() => setSelectedLog(null)}
                  className="w-full sm:w-auto text-xs"
                >
                  Cerrar
                </Button>
              </div>
            </div>
          </div>
        )}
      </Dialog>
    </div>
  )
}

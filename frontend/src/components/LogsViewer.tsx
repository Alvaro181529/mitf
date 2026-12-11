"use client"

import React, { useState, useEffect, useMemo } from "react"
import Link from "next/link"
import { useSearchParams } from "next/navigation"
import { AlarmCategoryKPIPanel } from "@/components/AlarmCategoryKPIPanel"
import {
  TraceabilityExplorerModal,
  TraceableEvent,
} from "@/components/TraceabilityExplorerModal"
import {
  LogEntry,
  LogPagination,
  ATRECInitialData,
  MRILogStats,
  LogFileInfo,
  AlarmCategoryCounts,
  FileTraceMeta,
} from "@/types"
import { fetchLogs, fetchLogFiles } from "@/lib/api"
import { useApp } from "@/context/AppContext"
import { Card } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input, Select } from "@/components/ui/input"
import {
  FileText,
  Search,
  RefreshCw,
  AlertTriangle,
  AlertOctagon,
  AlertCircle,
  ShieldAlert,
  Info,
  ChevronLeft,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
  ChevronUp,
  ChevronDown,
  ArrowUpDown,
  Eye,
  Copy,
  Check,
  Magnet,
  Disc,
  Sliders,
  BedDouble,
  Activity,
  FolderOpen,
  X,
  Fingerprint,
  Clock,
  Stethoscope,
  Hash,
  Filter,
} from "lucide-react"

export const HOST_FRIENDLY_NAMES: Record<string, { label: string; subsystemId: number }> = {
  // Subsistemas CT99
  tubemgr: { label: "Tubo RX / Alta Tensión", subsystemId: 1 },
  scanRx: { label: "Recepción de Disparo RX", subsystemId: 1 },
  rotmgr: { label: "Rotor / Motor del Gantry", subsystemId: 2 },
  tgp: { label: "Mesa del Paciente / Couch", subsystemId: 3 },
  tgp_subsys: { label: "Subsistema TGP / Mesa & Colimador", subsystemId: 3 },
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
  jedi: { label: "Generador JEDI / PDU", subsystemId: 1 },
  cdb: { label: "Base de Datos / Reserva Imágenes (CDB)", subsystemId: 4 },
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

const PAGE_SIZE_OPTIONS = [25, 50, 100, 200] as const

const ALARM_CATEGORY_RANK: Record<string, number> = {
  CRITICAL: 5,
  MAJOR: 4,
  MINOR: 3,
  WARNING: 2,
  INFO: 1,
}

const ALARM_CATEGORY_LABELS: Record<string, string> = {
  ALARMS: "Todas las Alarmas",
  CRITICAL: "Crítica",
  MAJOR: "Mayor",
  MINOR: "Menor",
  WARNING: "Advertencia",
  INFO: "Info Operativo",
}

function useDebouncedValue<T>(value: T, delayMs: number): T {
  const [debounced, setDebounced] = useState(value)
  useEffect(() => {
    const id = setTimeout(() => setDebounced(value), delayMs)
    return () => clearTimeout(id)
  }, [value, delayMs])
  return debounced
}

interface LogsViewerProps {
  serverId?: number
  onAutoFillATREC?: (data: ATRECInitialData) => void
}

export function LogsViewer({ serverId, onAutoFillATREC }: LogsViewerProps) {
  const searchParams = useSearchParams()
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

  // Estado inicial sincronizado desde URL (?file=, ?alarm_category=, ?ermes_code=, ?exam=, ?search=, ?host=, ?limit=)
  const [selectedFileOverride, setSelectedFileOverride] = useState<string>(
    () => searchParams.get("file") || ""
  )
  const [alarmCategoryFilter, setAlarmCategoryFilter] = useState<string>(
    () => (searchParams.get("alarm_category") || "").toUpperCase()
  )
  const [ermesCodeFilter, setErmesCodeFilter] = useState<string>(
    () => searchParams.get("ermes_code") || searchParams.get("code") || ""
  )
  const [examFilter, setExamFilter] = useState<string>(() => searchParams.get("exam") || "")
  const [searchQuery, setSearchQuery] = useState<string>(() => searchParams.get("search") || "")
  const [hostFilter, setHostFilter] = useState<string>(() => searchParams.get("host") || "")
  const [severityFilter, setSeverityFilter] = useState<string>(
    () => searchParams.get("severity") || ""
  )
  const [categoryFilter, setCategoryFilter] = useState<string>(
    () => searchParams.get("category") || ""
  )
  const [page, setPage] = useState<number>(() => {
    const p = parseInt(searchParams.get("page") || "1", 10)
    return Number.isFinite(p) && p > 0 ? p : 1
  })
  const [pageSize, setPageSize] = useState<number>(() => {
    const l = parseInt(searchParams.get("limit") || "50", 10)
    return PAGE_SIZE_OPTIONS.includes(l as (typeof PAGE_SIZE_OPTIONS)[number]) ? l : 50
  })
  const [pageJumpInput, setPageJumpInput] = useState<string>("")
  const [forceRefreshNonce, setForceRefreshNonce] = useState<number>(0)

  // Valores debounced (250 ms) para navegación fluida sin sobrecargar peticiones al escribir (US-14)
  const debouncedErmesCode = useDebouncedValue(ermesCodeFilter.trim(), 250)
  const debouncedExam = useDebouncedValue(examFilter.trim(), 250)
  const debouncedSearch = useDebouncedValue(searchQuery.trim(), 250)

  // Datos cargados desde el backend
  const [logs, setLogs] = useState<LogEntry[]>([])
  const [mriStats, setMriStats] = useState<MRILogStats | null>(null)
  const [fileMeta, setFileMeta] = useState<FileTraceMeta | null>(null)
  const [alarmSummary, setAlarmSummary] = useState<AlarmCategoryCounts | null>(null)
  const [availableFiles, setAvailableFiles] = useState<LogFileInfo[]>([])
  const [currentLoadedFile, setCurrentLoadedFile] = useState<string>("")
  const [pagination, setPagination] = useState<LogPagination>({
    current_page: 1,
    total_pages: 1,
    total_records: 0,
    limit: 50,
    has_next: false,
    has_prev: false,
  })
  const [loadedRequestKey, setLoadedRequestKey] = useState<string>("")
  const [hasLoadedOnce, setHasLoadedOnce] = useState<boolean>(false)
  const [error, setError] = useState<string | null>(null)

  // Ordenamiento interactivo por cabeceras
  const [sortField, setSortField] = useState<SortField | null>(null)
  const [sortOrder, setSortOrder] = useState<SortOrder>(null)

  // US-13: Explorador de Trazabilidad (índice sobre sortedLogs)
  const [selectedLogIndex, setSelectedLogIndex] = useState<number | null>(null)
  const [copiedHash, setCopiedHash] = useState(false)

  // Archivo efectivo respetando compatibilidad de modalidad CT vs MRI
  const defaultFile = isMRIServer ? "gesys_lx-mr.log" : "gesys_ct99.log"
  const effectiveFile = useMemo(() => {
    if (!selectedFileOverride) return defaultFile
    if (isMRIServer && selectedFileOverride.includes("ct99")) return defaultFile
    if (!isMRIServer && selectedFileOverride.includes("lx-mr")) return defaultFile
    return selectedFileOverride
  }, [selectedFileOverride, isMRIServer, defaultFile])

  // Clave determinista de petición para detectar recargas sin setState síncrono en useEffect
  const requestKey = useMemo(
    () =>
      JSON.stringify({
        serverId: serverId ?? null,
        file: effectiveFile,
        category: categoryFilter,
        alarm_category: alarmCategoryFilter,
        ermes_code: debouncedErmesCode,
        exam: debouncedExam,
        severity: severityFilter,
        host: hostFilter,
        search: debouncedSearch,
        page,
        limit: pageSize,
        refresh: forceRefreshNonce,
      }),
    [
      serverId,
      effectiveFile,
      categoryFilter,
      alarmCategoryFilter,
      debouncedErmesCode,
      debouncedExam,
      severityFilter,
      hostFilter,
      debouncedSearch,
      page,
      pageSize,
      forceRefreshNonce,
    ]
  )

  const isPending = requestKey !== loadedRequestKey
  const loading = !hasLoadedOnce && isPending
  const isRefreshing = hasLoadedOnce && isPending

  // Sincronización silenciosa de URL para compartir filtros y conservar estado en recargas (US-14)
  useEffect(() => {
    if (typeof window === "undefined") return
    const sp = new URLSearchParams()
    if (effectiveFile && effectiveFile !== defaultFile) sp.set("file", effectiveFile)
    if (alarmCategoryFilter) sp.set("alarm_category", alarmCategoryFilter)
    if (debouncedErmesCode) sp.set("ermes_code", debouncedErmesCode)
    if (debouncedExam) sp.set("exam", debouncedExam)
    if (debouncedSearch) sp.set("search", debouncedSearch)
    if (hostFilter) sp.set("host", hostFilter)
    if (severityFilter) sp.set("severity", severityFilter)
    if (categoryFilter) sp.set("category", categoryFilter)
    if (page > 1) sp.set("page", String(page))
    if (pageSize !== 50) sp.set("limit", String(pageSize))
    const qs = sp.toString()
    const nextUrl = qs ? `${window.location.pathname}?${qs}` : window.location.pathname
    window.history.replaceState(null, "", nextUrl)
  }, [
    effectiveFile,
    defaultFile,
    alarmCategoryFilter,
    debouncedErmesCode,
    debouncedExam,
    debouncedSearch,
    hostFilter,
    severityFilter,
    categoryFilter,
    page,
    pageSize,
  ])

  // Cargar lista de archivos GE syslog disponibles
  useEffect(() => {
    let active = true
    fetchLogFiles(serverId)
      .then((res) => {
        if (!active || !res?.files) return
        const gesysFiles = res.files.filter(
          (f) => f.name.startsWith("gesys_") || f.name.endsWith(".clg")
        )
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

  // Petición principal con AbortController para navegación fluida sin race conditions (US-14)
  useEffect(() => {
    const controller = new AbortController()
    let active = true

    const run = async () => {
      try {
        const res = await fetchLogs(
          {
            server_id: serverId,
            file: effectiveFile,
            category: categoryFilter || undefined,
            alarm_category: alarmCategoryFilter || undefined,
            ermes_code: debouncedErmesCode || undefined,
            exam: debouncedExam || undefined,
            severity: severityFilter || undefined,
            host: hostFilter || undefined,
            search: debouncedSearch || undefined,
            page,
            limit: pageSize,
            refresh: forceRefreshNonce > 0 ? true : undefined,
          },
          { signal: controller.signal }
        )
        if (!active) return
        setLogs(res.data || [])
        setPagination(res.pagination)
        setMriStats(res.mri_stats || null)
        setFileMeta(res.file_meta || null)
        setAlarmSummary(res.alarm_summary || null)
        setCurrentLoadedFile(res.current_file || res.server_info?.current_file || effectiveFile)
        setError(null)
        setHasLoadedOnce(true)
        setLoadedRequestKey(requestKey)
      } catch (err: unknown) {
        if (!active) return
        if (err instanceof DOMException && err.name === "AbortError") return
        const msg = err instanceof Error ? err.message : "Error cargando logs"
        setError(msg)
        setHasLoadedOnce(true)
        setLoadedRequestKey(requestKey)
      }
    }

    void run()
    return () => {
      active = false
      controller.abort()
    }
  }, [
    requestKey,
    serverId,
    effectiveFile,
    categoryFilter,
    alarmCategoryFilter,
    debouncedErmesCode,
    debouncedExam,
    severityFilter,
    hostFilter,
    debouncedSearch,
    page,
    pageSize,
    forceRefreshNonce,
  ])

  const handleManualReload = () => {
    setForceRefreshNonce((n) => n + 1)
  }

  const handleSearchSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    setPage(1)
  }

  const clearAllFilters = () => {
    setCategoryFilter("")
    setAlarmCategoryFilter("")
    setErmesCodeFilter("")
    setExamFilter("")
    setSeverityFilter("")
    setHostFilter("")
    setSearchQuery("")
    setPage(1)
  }

  const applyCodeFilter = (code: string) => {
    setErmesCodeFilter(code)
    setPage(1)
  }

  const applyExamFilter = (exam: string) => {
    setExamFilter(exam)
    setPage(1)
  }

  const toggleCategoryFilter = (cat: string) => {
    setCategoryFilter((prev) => (prev === cat ? "" : cat))
    setPage(1)
  }

  const handleCopySha256 = () => {
    if (!fileMeta?.file_sha256) return
    navigator.clipboard.writeText(fileMeta.file_sha256)
    setCopiedHash(true)
    setTimeout(() => setCopiedHash(false), 2000)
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
          valA = a.alarm_category
            ? ALARM_CATEGORY_RANK[a.alarm_category] ?? a.severity_code ?? 0
            : a.severity_code ?? 0
          valB = b.alarm_category
            ? ALARM_CATEGORY_RANK[b.alarm_category] ?? b.severity_code ?? 0
            : b.severity_code ?? 0
          return sortOrder === "asc"
            ? (valA as number) - (valB as number)
            : (valB as number) - (valA as number)
        }
        case "date": {
          valA =
            a.epoch ??
            a.timestamp_epoch ??
            (a.timestamp || a.timestamp_formatted || a.date
              ? new Date(a.timestamp || a.timestamp_formatted || a.date).getTime()
              : 0)
          valB =
            b.epoch ??
            b.timestamp_epoch ??
            (b.timestamp || b.timestamp_formatted || b.date
              ? new Date(b.timestamp || b.timestamp_formatted || b.date).getTime()
              : 0)
          return sortOrder === "asc"
            ? (valA as number) - (valB as number)
            : (valB as number) - (valA as number)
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
      return (
        <ArrowUpDown className="w-3.5 h-3.5 text-slate-500 opacity-60 group-hover:opacity-100 transition-opacity" />
      )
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
    if (lower.includes("tube") || lower.includes("hvg") || lower.includes("nsp") || lower.includes("jedi")) return 1
    if (lower.includes("rot") || lower.includes("gantry") || lower.includes("psc") || lower.includes("scn")) return 2
    if (lower.includes("table") || lower.includes("couch") || lower.includes("tgp")) return 3
    if (lower.includes("das") || lower.includes("det") || lower.includes("dms") || lower.includes("net") || lower.includes("cdb")) return 4
    if (lower.includes("gscb") || lower.includes("scanmgr") || lower.includes("stop")) return 5
    return 1
  }

  const getHostDisplayName = (host: string, process?: string): string => {
    const key = host === "lx-mr" && process ? process : host
    const match = HOST_FRIENDLY_NAMES[key]
    return match ? `${match.label} (${key})` : key || "Desconocido"
  }

  const handleCreateATRECFromEvent = (target: TraceableEvent) => {
    if (!onAutoFillATREC) return
    const subId = getSubsystemIdFromHost(target.host, target.process)
    const errCode = target.ermes_code || ""
    const sevCode = target.severity_code ?? 0

    let mappedSeverity: "WARNING" | "MAJOR" | "CRITICAL" = "WARNING"
    if (
      target.alarm_category === "CRITICAL" ||
      sevCode >= 3 ||
      target.severity?.includes("Fatal") ||
      target.severity?.includes("Hard")
    ) {
      mappedSeverity = "CRITICAL"
    } else if (
      target.alarm_category === "MAJOR" ||
      target.alarm_category === "MINOR" ||
      sevCode === 2 ||
      target.severity?.includes("Soft")
    ) {
      mappedSeverity = "MAJOR"
    }

    const extraContext = [
      target.alarm_category
        ? `Categoría MITF: ${target.alarm_category_label || target.alarm_category} (${
            target.alarm_rule_reason || "Regla determinista"
          })`
        : "",
      target.exam_series_scan ? `Examen/Serie/Scan: ${target.exam_series_scan}` : "",
      target.line_start
        ? `Trazabilidad: ${target.source_filename || currentLoadedFile} L${target.line_start}-${
            target.line_end
          } (SHA-256: ${(target.file_sha256 || fileMeta?.file_sha256 || "").slice(0, 12)})`
        : "",
      target.multicoil_channel ? `Canal Multicoil: ${target.multicoil_channel}` : "",
      target.multicoil_current ? `Corriente Bias: ${target.multicoil_current}` : "",
      target.multicoil_mask ? `Máscara de fallo: ${target.multicoil_mask}` : "",
      target.prescan_status ? `Estado Prescan: ${target.prescan_status}` : "",
    ]
      .filter(Boolean)
      .join("\n")

    const desc = `[Falla detectada en ${target.sr_id || "Registro"} • ${currentLoadedFile}] Host/Proceso: ${getHostDisplayName(
      target.host,
      target.process
    )}.
Severidad GE Original: ${target.exception_class ? `${target.exception_class} / ` : ""}${
      target.original_severity || target.severity || "Nivel " + sevCode
    }.
Mensaje: ${target.message || "Sin descripción adicional"}${extraContext ? `\n${extraContext}` : ""}${
      target.source_file
        ? `\nOrigen: ${target.source_file}${target.source_line ? `:${target.source_line}` : ""}`
        : ""
    }${target.serial_number ? `\nDispositivo/Serial: ${target.device || ""} - ${target.serial_number}` : ""}`

    onAutoFillATREC({
      subsystem_id: subId,
      severity: mappedSeverity,
      error_code: errCode,
      description: desc,
      source_log_id: target.sr_id || undefined,
    })
  }

  // US-03: Badge de 4 categorías de alarma (+ Info) preservando clase/severidad GE original
  const renderAlarmCategoryBadge = (log: LogEntry, showOriginalSubtext = true) => {
    const cat = (log.alarm_category || "").toUpperCase()
    const origText = [log.exception_class, log.original_severity || log.severity]
      .filter(Boolean)
      .join(" · ")

    let badgeEl: React.ReactNode
    switch (cat) {
      case "CRITICAL":
        badgeEl = (
          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-rose-950/90 text-rose-200 border border-rose-500/60 font-mono text-[10px] font-bold">
            <AlertOctagon className="w-3 h-3 text-rose-400" /> CRÍTICA
          </span>
        )
        break
      case "MAJOR":
        badgeEl = (
          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-orange-950/90 text-orange-200 border border-orange-500/60 font-mono text-[10px] font-bold">
            <ShieldAlert className="w-3 h-3 text-orange-400" /> MAYOR
          </span>
        )
        break
      case "MINOR":
        badgeEl = (
          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-amber-950/90 text-amber-200 border border-amber-500/50 font-mono text-[10px] font-semibold">
            <AlertTriangle className="w-3 h-3 text-amber-400" /> MENOR
          </span>
        )
        break
      case "WARNING":
        badgeEl = (
          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-sky-950/85 text-sky-200 border border-sky-400/55 font-mono text-[10px] font-semibold">
            <AlertCircle className="w-3 h-3 text-yellow-300" /> ADVERTENCIA
          </span>
        )
        break
      case "INFO":
        badgeEl = (
          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-slate-800/90 text-slate-300 border border-slate-600/60 font-mono text-[10px]">
            <Info className="w-3 h-3 text-slate-400" /> INFO
          </span>
        )
        break
      default: {
        if (log.severity_code >= 3 || log.severity?.includes("Fatal") || log.severity?.includes("Hard")) {
          badgeEl = (
            <Badge variant="destructive" className="gap-1 font-mono text-[10px]">
              <ShieldAlert className="w-3 h-3" /> ERROR / CRÍTICO
            </Badge>
          )
        } else if (log.severity_code === 2 || log.severity?.includes("Soft") || log.severity?.includes("Pri/")) {
          badgeEl = (
            <Badge variant="warning" className="gap-1 font-mono text-[10px]">
              <AlertTriangle className="w-3 h-3" /> ADVERTENCIA
            </Badge>
          )
        } else {
          badgeEl = (
            <Badge variant="secondary" className="gap-1 font-mono text-[10px]">
              <Info className="w-3 h-3" /> INFO (Nivel {log.severity_code})
            </Badge>
          )
        }
      }
    }

    return (
      <div className="flex flex-col items-start gap-0.5">
        {badgeEl}
        {showOriginalSubtext && origText && (
          <span className="text-[10px] font-mono text-slate-500 leading-tight" title="Clase / Severidad GE Original">
            {origText}
          </span>
        )}
      </div>
    )
  }

  // US-02 / US-14: Pills inline clicables con contexto clínico y evidencia técnica extraída
  const renderCTClinicalPills = (log: LogEntry) => {
    const pills: React.ReactNode[] = []

    if (log.exam_series_scan || log.exam_number) {
      const targetExam = log.exam_series_scan || log.exam_number || ""
      pills.push(
        <button
          key="exam"
          type="button"
          onClick={(e) => {
            e.stopPropagation()
            applyExamFilter(targetExam)
          }}
          className="inline-flex items-center gap-1 px-1.5 py-0.5 rounded bg-cyan-950/80 hover:bg-cyan-900/90 text-cyan-300 border border-cyan-500/40 hover:border-cyan-400 text-[10px] font-mono font-semibold mr-1.5 transition-colors"
          title={`Filtrar por estudio ${targetExam}${log.scan_type ? ` (${log.scan_type})` : ""}`}
        >
          <Stethoscope className="w-2.5 h-2.5" />
          {log.exam_series_scan || `Exam ${log.exam_number}`}
        </button>
      )
    }

    if (log.channel) {
      pills.push(
        <span
          key="channel"
          className="inline-flex items-center px-1.5 py-0.5 rounded bg-amber-950/80 text-amber-300 border border-amber-500/40 text-[10px] font-mono font-semibold mr-1.5"
        >
          Canal {log.channel}
        </span>
      )
    }

    if (log.motor_position !== undefined && log.encoder_position !== undefined) {
      pills.push(
        <span
          key="pos"
          className="inline-flex items-center px-1.5 py-0.5 rounded bg-orange-950/80 text-orange-300 border border-orange-500/40 text-[10px] font-mono font-semibold mr-1.5"
        >
          M:{log.motor_position} E:{log.encoder_position}
          {log.target_position !== undefined ? ` → Obj:${log.target_position}` : ""}
        </span>
      )
    }

    if (log.requested_images !== undefined) {
      pills.push(
        <span
          key="alloc"
          className="inline-flex items-center px-1.5 py-0.5 rounded bg-rose-950/80 text-rose-300 border border-rose-500/40 text-[10px] font-mono font-semibold mr-1.5"
        >
          Reserva {log.allocated_images ?? 0}/{log.requested_images} imgs
        </span>
      )
    }

    if (log.completed_images !== undefined) {
      pills.push(
        <span
          key="done"
          className="inline-flex items-center px-1.5 py-0.5 rounded bg-emerald-950/80 text-emerald-300 border border-emerald-500/40 text-[10px] font-mono font-semibold mr-1.5"
        >
          {log.completed_images} imgs OK
        </span>
      )
    }

    return pills.length > 0 ? <span className="inline-flex flex-wrap items-center">{pills}</span> : null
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
  const hasAnyActiveFilter = Boolean(
    categoryFilter ||
      alarmCategoryFilter ||
      ermesCodeFilter ||
      examFilter ||
      severityFilter ||
      hostFilter ||
      searchQuery
  )

  // Rango exacto mostrado en la página actual
  const rangeStart =
    pagination.total_records === 0 ? 0 : (pagination.current_page - 1) * pagination.limit + 1
  const rangeEnd = Math.min(
    pagination.total_records,
    pagination.current_page * pagination.limit
  )

  const handlePageJumpSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    const target = parseInt(pageJumpInput, 10)
    if (Number.isFinite(target) && target >= 1 && target <= pagination.total_pages) {
      setPage(target)
      setPageJumpInput("")
    }
  }

  return (
    <div className="space-y-5">
      {/* Header */}
      <div
        className={`flex flex-col lg:flex-row lg:items-center justify-between gap-4 p-5 rounded-xl border ${
          isMRIView
            ? "bg-gradient-to-r from-purple-950/50 via-slate-900 to-slate-900 border-purple-800/40"
            : "bg-slate-900/80 border-slate-800"
        }`}
      >
        <div>
          <h2 className="text-xl font-bold tracking-tight text-slate-100 flex items-center gap-2">
            {isMRIView ? (
              <Magnet className="h-5 w-5 text-purple-400" />
            ) : (
              <FileText className="h-5 w-5 text-blue-400" />
            )}
            {isMRIView
              ? "Visor de Logs del Resonador GE (gesys_lx-mr.log)"
              : "Visor Forense de Registros & Trazabilidad GE CT99"}
          </h2>
          <p className="text-sm text-slate-400 mt-1">
            {isMRIView
              ? "Análisis de eventos Ermes MRI: Fallos de bias de multicoil (open circuit), controladores de prescan, interlocks de camilla y contadores de adquisición"
              : "Filtros en vivo por categoría de alarma, código Ermes y estudio (US-14), con explorador de trazabilidad forense línea por línea SR..EN (US-13)"}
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
              value={effectiveFile}
              onChange={(e) => {
                setSelectedFileOverride(e.target.value)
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
                .filter((f) => f.name !== defaultFile)
                .map((f) => (
                  <option key={f.full_path} value={f.name} className="bg-slate-900">
                    {f.name} ({f.size})
                  </option>
                ))}
            </select>
          </div>

          {!isMRIView && (
            <Link
              href="/diagnostics"
              className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-cyan-800/70 bg-cyan-950/40 hover:bg-cyan-950/70 text-cyan-200 text-xs font-medium transition-colors"
            >
              <Stethoscope className="h-3.5 w-3.5 text-cyan-400" />
              Resumen Ejecutivo
            </Link>
          )}
          <Button
            variant="outline"
            size="sm"
            onClick={handleManualReload}
            disabled={loading || isRefreshing}
            title="Recargar archivo fresco desde el servidor SSH (invalida caché de 30s)"
            className="gap-1.5"
          >
            <RefreshCw className={`h-4 w-4 ${loading || isRefreshing ? "animate-spin" : ""}`} />
            Recargar
          </Button>
        </div>
      </div>

      {/* US-01: Barra de Trazabilidad Forense del Archivo */}
      {fileMeta && (
        <div className="flex flex-wrap items-center justify-between gap-3 px-4 py-2.5 rounded-xl bg-slate-950/80 border border-slate-800/90 text-[11px] font-mono text-slate-300">
          <div className="flex flex-wrap items-center gap-x-4 gap-y-1.5">
            <span className="inline-flex items-center gap-1.5 text-cyan-300 font-semibold">
              <Fingerprint className="w-3.5 h-3.5 text-cyan-400" />
              {fileMeta.filename || currentLoadedFile}
            </span>

            <button
              type="button"
              onClick={handleCopySha256}
              title={`SHA-256 completo: ${fileMeta.file_sha256} (clic para copiar)`}
              className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-slate-900 border border-slate-700/80 hover:border-cyan-500/50 text-slate-300 transition-colors"
            >
              <span className="text-slate-500">SHA-256:</span>
              <span>{fileMeta.file_sha256.slice(0, 14)}…</span>
              {copiedHash ? (
                <Check className="w-3 h-3 text-emerald-400" />
              ) : (
                <Copy className="w-3 h-3 text-slate-500" />
              )}
            </button>

            {fileMeta.first_timestamp && fileMeta.last_timestamp && (
              <span className="inline-flex items-center gap-1.5 text-slate-300">
                <Clock className="w-3.5 h-3.5 text-slate-500" />
                {fileMeta.first_timestamp} → {fileMeta.last_timestamp}
                {fileMeta.timezone_status === "unconfirmed" && (
                  <span
                    className="px-1.5 py-0.5 rounded bg-amber-950/70 text-amber-300 border border-amber-600/40 text-[10px]"
                    title="Horario del equipo, zona horaria sin confirmar"
                  >
                    TZ sin confirmar
                  </span>
                )}
              </span>
            )}
          </div>

          <div className="flex flex-wrap items-center gap-2 text-slate-400">
            <span className="px-2 py-0.5 rounded bg-slate-900 border border-slate-800">
              {fileMeta.total_records.toLocaleString()} registros
            </span>
            <span className="px-2 py-0.5 rounded bg-slate-900 border border-slate-800">
              {fileMeta.distinct_codes} códigos distintos
            </span>
            <span className="px-2 py-0.5 rounded bg-slate-900 border border-slate-800">
              {fileMeta.total_lines.toLocaleString()} líneas
            </span>
            <span className="px-2 py-0.5 rounded bg-blue-950/60 text-blue-300 border border-blue-800/50">
              MITF v{fileMeta.mitf_version}
            </span>
          </div>
        </div>
      )}

      {/* US-11: Panel de Indicadores y Gráfico de Distribución por Categoría */}
      {!mriStats && alarmSummary && (
        <AlarmCategoryKPIPanel
          alarmSummary={alarmSummary}
          activeCategory={alarmCategoryFilter}
          onSelectCategory={(cat) => {
            setAlarmCategoryFilter(cat)
            setPage(1)
          }}
        />
      )}

      {/* KPIs de Diagnóstico Rápido MRI */}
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
              <span className="text-[10px] font-mono text-cyan-400">
                {mriStats.scan_counter_events} reportes
              </span>
            </div>
          </button>
        </div>
      )}

      {/* US-14: Barra Avanzada de Filtros (Categoría, Código Ermes, Estudio, Subsistema, Texto) */}
      <Card className="border-slate-800 bg-slate-900/60 p-4 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
          <span className="font-mono text-[11px] uppercase tracking-wider text-slate-400 flex items-center gap-1.5">
            <Filter className="w-3.5 h-3.5 text-cyan-400" />
            Filtros en vivo (US-14)
          </span>
          <div className="flex items-center gap-2 font-mono text-[11px] text-slate-400">
            {isRefreshing && (
              <span className="inline-flex items-center gap-1.5 text-cyan-300">
                <RefreshCw className="w-3 h-3 animate-spin" />
                Actualizando resultados...
              </span>
            )}
            <span>
              Coincidencias:{" "}
              <strong className="text-slate-100">{pagination.total_records.toLocaleString()}</strong>
            </span>
          </div>
        </div>

        <form
          onSubmit={handleSearchSubmit}
          className={`grid grid-cols-1 sm:grid-cols-2 ${
            isMRIView ? "lg:grid-cols-5" : "lg:grid-cols-6"
          } gap-2.5`}
        >
          {/* 1. Filtro dedicado por Código de Evento Ermes (US-14) */}
          <div className="relative">
            <Hash className="absolute left-3 top-2.5 h-4 w-4 text-amber-400/80" />
            <Input
              type="text"
              placeholder="Código Ermes (ej. 260134640, 260134642)"
              value={ermesCodeFilter}
              onChange={(e) => {
                setErmesCodeFilter(e.target.value)
                setPage(1)
              }}
              aria-label="Filtrar por código de evento Ermes"
              className="pl-9 bg-slate-950/60 font-mono text-xs"
            />
          </div>

          {/* 2. Filtro por Categoría de Alarma (CT) o Severidad (MRI) */}
          {!isMRIView ? (
            <>
              <div>
                <Select
                  value={alarmCategoryFilter}
                  onChange={(e) => {
                    setAlarmCategoryFilter(e.target.value)
                    setPage(1)
                  }}
                  aria-label="Filtrar por categoría de alarma"
                  className="bg-slate-950/60 text-xs"
                >
                  <option value="">Todas las Categorías</option>
                  <option value="ALARMS">Solo Alarmas (Sin Info)</option>
                  <option value="CRITICAL">Crítica</option>
                  <option value="MAJOR">Mayor</option>
                  <option value="MINOR">Menor</option>
                  <option value="WARNING">Advertencia (Warning)</option>
                  <option value="INFO">Info Operativo</option>
                </Select>
              </div>

              {/* 3. Filtro por Identificador de Estudio (Exam/Series/Scan/Protocolo) */}
              <div className="relative">
                <Stethoscope className="absolute left-3 top-2.5 h-4 w-4 text-cyan-400/80" />
                <Input
                  type="text"
                  placeholder="Estudio / Exam/Serie/Scan (ej. 34865/1/1)"
                  value={examFilter}
                  onChange={(e) => {
                    setExamFilter(e.target.value)
                    setPage(1)
                  }}
                  aria-label="Filtrar por identificador de estudio"
                  className="pl-9 bg-slate-950/60 font-mono text-xs"
                />
              </div>
            </>
          ) : (
            <div>
              <Select
                value={severityFilter}
                onChange={(e) => {
                  setSeverityFilter(e.target.value)
                  setPage(1)
                }}
                aria-label="Filtrar por severidad"
                className="bg-slate-950/60 text-xs"
              >
                <option value="">Todas las Severidades</option>
                <option value="3">Nivel 3 (Crítico / Pri/Hard)</option>
                <option value="2">Nivel 2 (Advertencias / Pri/Soft)</option>
                <option value="1">Nivel 1 (Información / Info)</option>
              </Select>
            </div>
          )}

          {/* 4. Búsqueda libre de texto */}
          <div className="relative">
            <Search className="absolute left-3 top-2.5 h-4 w-4 text-slate-500" />
            <Input
              type="text"
              placeholder={
                isMRIView
                  ? "Buscar Multicoil, Prescan, SR ID..."
                  : "Texto libre, archivo .cxx o SR ID..."
              }
              value={searchQuery}
              onChange={(e) => {
                setSearchQuery(e.target.value)
                setPage(1)
              }}
              aria-label="Búsqueda libre en registros"
              className="pl-9 bg-slate-950/60 text-xs"
            />
          </div>

          {/* 5. Subsistema / Proceso */}
          <div>
            <Select
              value={hostFilter}
              onChange={(e) => {
                setHostFilter(e.target.value)
                setPage(1)
              }}
              aria-label="Filtrar por subsistema o proceso"
              className="bg-slate-950/60 text-xs"
            >
              <option value="">Todos los Subsistemas</option>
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
                  <option value="tgp_subsys">tgp_subsys (Mesa / Colimador / JEDI)</option>
                  <option value="tgp">tgp (Mesa Paciente)</option>
                  <option value="tubemgr">tubemgr (Tubo RX / HVG)</option>
                  <option value="scanRx">scanRx (Disparo RX)</option>
                  <option value="rotmgr">rotmgr (Rotor del Gantry)</option>
                  <option value="tablemgr">tablemgr (Posicionamiento)</option>
                  <option value="dasmgr">dasmgr (Adquisición DAS)</option>
                  <option value="dms">dms (Detectores)</option>
                  <option value="gscb">gscb (Consola y Paro)</option>
                  <option value="scanmgr">scanmgr (Escaneo)</option>
                  <option value="imagecreate">imagecreate (Reconstrucción)</option>
                  <option value="orp_subsys">orp_subsys (Óptica / ORP)</option>
                  <option value="fwmgr">fwmgr (Firmware)</option>
                </>
              )}
            </Select>
          </div>

          {/* 6. Tamaño de página + Limpiar */}
          <div className="flex items-center gap-2">
            <Select
              value={String(pageSize)}
              onChange={(e) => {
                setPageSize(Number(e.target.value))
                setPage(1)
              }}
              aria-label="Registros por página"
              className="bg-slate-950/60 font-mono text-xs"
            >
              {PAGE_SIZE_OPTIONS.map((sz) => (
                <option key={sz} value={sz}>
                  {sz} / pág
                </option>
              ))}
            </Select>

            {hasAnyActiveFilter && (
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={clearAllFilters}
                title="Limpiar todos los filtros activos"
                className="shrink-0 px-2.5"
              >
                <X className="w-4 h-4" />
              </Button>
            )}
          </div>
        </form>

        {/* Chips individuales de filtros activos (borrado rápido en 1 clic) */}
        {hasAnyActiveFilter && (
          <div className="flex flex-wrap items-center gap-2 text-xs font-mono pt-1">
            <span className="text-slate-500 text-[11px]">Filtros activos:</span>

            {alarmCategoryFilter && (
              <button
                type="button"
                onClick={() => {
                  setAlarmCategoryFilter("")
                  setPage(1)
                }}
                className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-blue-950/90 text-blue-200 border border-blue-500/50 hover:border-blue-300"
              >
                Categoría: {ALARM_CATEGORY_LABELS[alarmCategoryFilter] || alarmCategoryFilter}
                <X className="w-3 h-3" />
              </button>
            )}

            {ermesCodeFilter && (
              <button
                type="button"
                onClick={() => {
                  setErmesCodeFilter("")
                  setPage(1)
                }}
                className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-amber-950/90 text-amber-200 border border-amber-500/50 hover:border-amber-300"
              >
                Ermes: {ermesCodeFilter}
                <X className="w-3 h-3" />
              </button>
            )}

            {examFilter && (
              <button
                type="button"
                onClick={() => {
                  setExamFilter("")
                  setPage(1)
                }}
                className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-cyan-950/90 text-cyan-200 border border-cyan-500/50 hover:border-cyan-300"
              >
                Estudio: {examFilter}
                <X className="w-3 h-3" />
              </button>
            )}

            {hostFilter && (
              <button
                type="button"
                onClick={() => {
                  setHostFilter("")
                  setPage(1)
                }}
                className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-indigo-950/90 text-indigo-200 border border-indigo-500/50 hover:border-indigo-300"
              >
                Subsistema: {hostFilter}
                <X className="w-3 h-3" />
              </button>
            )}

            {severityFilter && (
              <button
                type="button"
                onClick={() => {
                  setSeverityFilter("")
                  setPage(1)
                }}
                className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-slate-800 text-slate-200 border border-slate-600"
              >
                Severidad: {severityFilter}
                <X className="w-3 h-3" />
              </button>
            )}

            {searchQuery && (
              <button
                type="button"
                onClick={() => {
                  setSearchQuery("")
                  setPage(1)
                }}
                className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-slate-800 text-slate-200 border border-slate-600"
              >
                Texto: &ldquo;{searchQuery}&rdquo;
                <X className="w-3 h-3" />
              </button>
            )}

            {categoryFilter && (
              <button
                type="button"
                onClick={() => {
                  setCategoryFilter("")
                  setPage(1)
                }}
                className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-purple-950/90 text-purple-200 border border-purple-500/50"
              >
                MRI: {categoryFilter}
                <X className="w-3 h-3" />
              </button>
            )}

            <button
              type="button"
              onClick={clearAllFilters}
              className="text-[11px] text-slate-400 hover:text-white underline ml-1"
            >
              Limpiar todos
            </button>
          </div>
        )}
      </Card>

      {/* Tabla de Logs */}
      {loading ? (
        <div className="flex justify-center p-12 text-slate-400">
          <RefreshCw
            className={`h-6 w-6 animate-spin mr-2 ${isMRIView ? "text-purple-500" : "text-blue-500"}`}
          />
          <span>
            {isMRIView
              ? "Extrayendo y analizando eventos Ermes desde gesys_lx-mr.log..."
              : "Extrayendo, trazando y clasificando registros desde el tomógrafo..."}
          </span>
        </div>
      ) : error ? (
        <Card className="border-rose-900 bg-rose-950/20 p-6 text-center text-rose-300 space-y-3">
          <div>{error}</div>
          <Button variant="outline" size="sm" onClick={handleManualReload} className="gap-1.5">
            <RefreshCw className="w-4 h-4" /> Reintentar
          </Button>
        </Card>
      ) : logs.length === 0 ? (
        <Card className="border-slate-800 bg-slate-900/40 p-8 text-center text-slate-400 space-y-3">
          <p>No se encontraron registros de eventos con los filtros aplicados.</p>
          {hasAnyActiveFilter && (
            <Button variant="outline" size="sm" onClick={clearAllFilters}>
              Quitar filtros activos
            </Button>
          )}
        </Card>
      ) : (
        <Card
          className={`border-slate-800 bg-slate-900/80 overflow-hidden transition-opacity ${
            isRefreshing ? "opacity-75" : "opacity-100"
          }`}
        >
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
                      <span>Categoría / GE</span>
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
                      <span>Contexto Clínico &amp; Mensaje Técnico</span>
                      {renderSortIndicator("message")}
                    </div>
                  </th>

                  <th className="px-4 py-3 text-right">Trazabilidad</th>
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
                      onClick={() => setSelectedLogIndex(idx)}
                      className="hover:bg-slate-800/50 cursor-pointer transition-colors"
                    >
                      <td className="px-4 py-2.5 whitespace-nowrap">
                        <div className="font-bold text-slate-200">
                          {log.sr_id || `Línea #${idx + 1}`}
                        </div>
                        {log.line_start ? (
                          <div className="text-[10px] text-slate-500">
                            L{log.line_start}–{log.line_end}
                          </div>
                        ) : null}
                      </td>
                      <td className="px-4 py-2.5 whitespace-nowrap">
                        {renderAlarmCategoryBadge(log, true)}
                      </td>
                      <td className="px-4 py-2.5 text-slate-400 whitespace-nowrap">
                        <div>{log.timestamp || log.timestamp_formatted || log.date}</div>
                        {log.event_seq ? (
                          <div className="text-[10px] text-slate-500">seq {log.event_seq}</div>
                        ) : null}
                      </td>
                      <td
                        className="px-4 py-2.5 text-blue-300 whitespace-nowrap"
                        title={`${log.host} / ${log.process}`}
                      >
                        {displayName}
                      </td>
                      <td className="px-4 py-2.5 whitespace-nowrap">
                        {log.ermes_code ? (
                          <button
                            type="button"
                            onClick={(e) => {
                              e.stopPropagation()
                              applyCodeFilter(log.ermes_code)
                            }}
                            title={`Filtrar por código Ermes ${log.ermes_code}`}
                            className="px-1.5 py-0.5 rounded bg-amber-950/60 hover:bg-amber-900/70 text-amber-300 border border-amber-800/50 hover:border-amber-500/70 font-bold transition-colors"
                          >
                            {log.ermes_code}
                          </button>
                        ) : (
                          <span className="text-slate-500">-</span>
                        )}
                      </td>
                      <td className="px-4 py-2.5 text-slate-300 max-w-md truncate font-sans text-xs">
                        {renderMRICategoryBadge(log)}
                        {renderCTClinicalPills(log)}
                        <span>{log.message}</span>
                      </td>
                      <td className="px-4 py-2.5 text-right whitespace-nowrap">
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={(e) => {
                            e.stopPropagation()
                            setSelectedLogIndex(idx)
                          }}
                          className="h-7 px-2 text-xs text-cyan-400 hover:text-cyan-300"
                        >
                          <Eye className="w-3.5 h-3.5 mr-1" /> Trazar
                        </Button>
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>

          {/* US-14: Barra de Paginación Fluida con Salto Directo y Primera/Última Página */}
          <div className="flex flex-col md:flex-row items-center justify-between gap-3 p-4 bg-slate-950/60 border-t border-slate-800 text-xs text-slate-400">
            <div className="flex flex-wrap items-center gap-2 font-mono">
              <span>
                Mostrando{" "}
                <strong className="text-slate-200">
                  {rangeStart.toLocaleString()}–{rangeEnd.toLocaleString()}
                </strong>{" "}
                de <strong className="text-slate-100">{pagination.total_records.toLocaleString()}</strong>{" "}
                registros
              </span>
              <span className="text-slate-600">•</span>
              <span>
                Pág. <strong className="text-cyan-300">{pagination.current_page}</strong> /{" "}
                <strong>{pagination.total_pages.toLocaleString()}</strong>
              </span>
              {sortField && (
                <span className="text-blue-400 text-[11px] inline-flex items-center gap-1">
                  (Orden: {sortField}{" "}
                  {sortOrder === "asc" ? (
                    <ChevronUp className="w-3 h-3 inline" />
                  ) : (
                    <ChevronDown className="w-3 h-3 inline" />
                  )}
                  )
                </span>
              )}
            </div>

            <div className="flex flex-wrap items-center gap-1.5">
              <Button
                variant="outline"
                size="sm"
                disabled={pagination.current_page <= 1 || isRefreshing}
                onClick={() => setPage(1)}
                title="Primera página"
                className="h-8 px-2"
              >
                <ChevronsLeft className="w-4 h-4" />
              </Button>
              <Button
                variant="outline"
                size="sm"
                disabled={!pagination.has_prev || isRefreshing}
                onClick={() => setPage((p) => Math.max(1, p - 1))}
                className="gap-1 h-8 px-2.5"
              >
                <ChevronLeft className="w-4 h-4" /> Anterior
              </Button>

              {pagination.total_pages > 1 && (
                <form onSubmit={handlePageJumpSubmit} className="flex items-center gap-1 mx-1">
                  <Input
                    type="number"
                    min={1}
                    max={pagination.total_pages}
                    placeholder={String(pagination.current_page)}
                    value={pageJumpInput}
                    onChange={(e) => setPageJumpInput(e.target.value)}
                    aria-label="Ir a página"
                    className="w-16 h-8 text-center font-mono text-xs bg-slate-900 px-1.5"
                  />
                  <Button type="submit" variant="secondary" size="sm" className="h-8 px-2 text-xs">
                    Ir
                  </Button>
                </form>
              )}

              <Button
                variant="outline"
                size="sm"
                disabled={!pagination.has_next || isRefreshing}
                onClick={() => setPage((p) => Math.min(pagination.total_pages, p + 1))}
                className="gap-1 h-8 px-2.5"
              >
                Siguiente <ChevronRight className="w-4 h-4" />
              </Button>
              <Button
                variant="outline"
                size="sm"
                disabled={pagination.current_page >= pagination.total_pages || isRefreshing}
                onClick={() => setPage(pagination.total_pages)}
                title="Última página"
                className="h-8 px-2"
              >
                <ChevronsRight className="w-4 h-4" />
              </Button>
            </div>
          </div>
        </Card>
      )}

      {/* US-13: Explorador de Trazabilidad Forense con navegación Anterior/Siguiente sobre la vista actual */}
      <TraceabilityExplorerModal
        open={selectedLogIndex !== null && sortedLogs.length > 0}
        onClose={() => setSelectedLogIndex(null)}
        title={
          selectedLogIndex !== null && sortedLogs[selectedLogIndex]
            ? `${sortedLogs[selectedLogIndex].sr_id || "Evento"} — Explorador de Trazabilidad`
            : "Explorador de Trazabilidad"
        }
        events={sortedLogs}
        initialIndex={selectedLogIndex ?? 0}
        fileMeta={fileMeta}
        fallbackFilename={currentLoadedFile || effectiveFile}
        onFilterByCode={applyCodeFilter}
        onFilterByExam={applyExamFilter}
        onAutoFillATREC={onAutoFillATREC ? handleCreateATRECFromEvent : undefined}
      />
    </div>
  )
}

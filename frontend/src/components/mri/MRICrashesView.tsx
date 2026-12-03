"use client"

import React, { useState, useEffect, useCallback, useMemo } from "react"
import {
  Bug,
  Search,
  FileCode,
  Terminal,
  AlertOctagon,
  Cpu,
  HardDrive,
  Clock,
  Link2,
  ChevronDown,
  ChevronUp,
  X,
  Layers,
  ShieldAlert,
  Loader2,
} from "lucide-react"
import {
  MRICrashSummaryResponse,
  MRICrashFileEntry,
  MRICrashFileInspection,
} from "@/types"
import { fetchMRICrashes, inspectMRICrashFile } from "@/lib/api"
import { MRIHeader } from "./MRIHeader"

interface MRICrashesViewProps {
  serverId?: number
}

type CategoryFilter = "ALL" | "TRACE_SC_EXCEPTION" | "VXWORKS_EXCEPTION" | "CORE_DUMP"

const QUICK_SEARCH_CHIPS = [
  "2248561",
  "DCB Fault",
  "ScanControl",
  "ErrorTrace",
  "ClientSocket",
  "strncpy",
  "dbwserver",
  "SIGSEGV",
]

function categoryMeta(cat: string) {
  switch (cat) {
    case "TRACE_SC_EXCEPTION":
      return {
        label: "Trace SC",
        badgeClass: "bg-amber-950/80 text-amber-300 border-amber-700/60",
      }
    case "VXWORKS_EXCEPTION":
      return {
        label: "VxWorks Stack",
        badgeClass: "bg-rose-950/80 text-rose-300 border-rose-700/60",
      }
    case "CORE_DUMP":
      return {
        label: "Core ELF",
        badgeClass: "bg-purple-950/80 text-purple-300 border-purple-700/60",
      }
    default:
      return {
        label: cat,
        badgeClass: "bg-slate-800 text-slate-300 border-slate-700",
      }
  }
}

export function MRICrashesView({ serverId }: MRICrashesViewProps) {
  const [overview, setOverview] = useState<MRICrashSummaryResponse | null>(null)
  const [loading, setLoading] = useState(true)
  const [lastRefreshed, setLastRefreshed] = useState("")

  const [categoryFilter, setCategoryFilter] = useState<CategoryFilter>("ALL")
  const [fileQuery, setFileQuery] = useState("")

  const [selectedFile, setSelectedFile] = useState<string>("")
  const [inspection, setInspection] = useState<MRICrashFileInspection | null>(null)
  const [inspecting, setInspecting] = useState(false)
  const [inspectError, setInspectError] = useState<string | null>(null)

  const [searchInput, setSearchInput] = useState("")
  const [activeSearch, setActiveSearch] = useState("")
  const [activeSection, setActiveSection] = useState("")
  const [showDisasm, setShowDisasm] = useState(false)

  const runInspection = useCallback(
    async (filename: string, q = "", section = "") => {
      if (!filename) return
      setInspecting(true)
      setInspectError(null)
      try {
        const res = await inspectMRICrashFile(filename, {
          q: q || undefined,
          section: section || undefined,
          serverId,
        })
        if (res && res.data) {
          setInspection(res.data)
        }
      } catch (err) {
        setInspectError(err instanceof Error ? err.message : "Error inspeccionando archivo")
      } finally {
        setInspecting(false)
      }
    },
    [serverId]
  )

  const loadOverview = useCallback(async () => {
    setLoading(true)
    try {
      const res = await fetchMRICrashes(serverId)
      if (res && res.data) {
        setOverview(res.data)
        setLastRefreshed(new Date().toLocaleTimeString())
        if (res.data.files && res.data.files.length > 0) {
          setSelectedFile((prev) => {
            const exists = res.data.files.some((f) => f.filename === prev)
            const nextFile = exists ? prev : res.data.files[0].filename
            return nextFile
          })
        }
      }
    } catch {
      // Mantener vista anterior
    } finally {
      setLoading(false)
    }
  }, [serverId])

  useEffect(() => {
    loadOverview()
  }, [loadOverview])

  useEffect(() => {
    if (selectedFile) {
      runInspection(selectedFile, activeSearch, activeSection)
    }
  }, [selectedFile, activeSearch, activeSection, runInspection])

  const filteredFiles = useMemo(() => {
    const list = overview?.files || []
    return list.filter((f) => {
      if (categoryFilter !== "ALL" && f.category !== categoryFilter) return false
      if (fileQuery.trim()) {
        const q = fileQuery.toLowerCase()
        return (
          f.filename.toLowerCase().includes(q) ||
          (f.process_name || "").toLowerCase().includes(q) ||
          (f.mod_time || "").toLowerCase().includes(q)
        )
      }
      return true
    })
  }, [overview, categoryFilter, fileQuery])

  const selectedMeta: MRICrashFileEntry | undefined = useMemo(
    () => overview?.files?.find((f) => f.filename === selectedFile),
    [overview, selectedFile]
  )

  const handleSelectFile = (filename: string) => {
    setSelectedFile(filename)
    setActiveSection("")
    setShowDisasm(false)
  }

  const handleSearchSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    setActiveSearch(searchInput.trim())
  }

  const handleClearSearch = () => {
    setSearchInput("")
    setActiveSearch("")
    setActiveSection("")
  }

  return (
    <div className="space-y-6 pb-12">
      <MRIHeader
        title="Inspector Forense de Excepciones & Crashes • Scan Controller"
        subtitle="Análisis de trazas traceSCexception*.txt, stack traces VxWorks SCP (vxExLg-*) y volcados ELF core.dbwserver.*."
        loading={loading}
        onRefresh={loadOverview}
        lastRefreshed={lastRefreshed}
      />

      {/* 4 KPIs Forenses */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Trazas Scan Controller</span>
            <FileCode className="h-4 w-4 text-amber-400" />
          </div>
          <p className="text-2xl font-bold font-mono text-amber-300 mt-2">
            {overview?.trace_sc_exceptions_count ?? 0}
          </p>
          <p className="text-[11px] font-mono text-slate-400 mt-1 border-t border-slate-800/80 pt-2">
            Archivos <code>traceSCexception*.txt</code>
          </p>
        </div>

        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Excepciones VxWorks (SCP)</span>
            <AlertOctagon className="h-4 w-4 text-rose-400" />
          </div>
          <p className="text-2xl font-bold font-mono text-rose-300 mt-2">
            {overview?.vxworks_exceptions_count ?? 0}
          </p>
          <p className="text-[11px] font-mono text-slate-400 mt-1 border-t border-slate-800/80 pt-2 truncate">
            Tarea:{" "}
            <strong className="text-rose-200">{overview?.top_faulted_task || "—"}</strong>{" "}
            ({overview?.top_exception_type || "Sin fallos"})
          </p>
        </div>

        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Core Dumps (dbwserver)</span>
            <HardDrive className="h-4 w-4 text-purple-400" />
          </div>
          <p className="text-2xl font-bold font-mono text-purple-300 mt-2">
            {overview?.core_dumps_count ?? 0}
          </p>
          <p className="text-[11px] font-mono text-slate-400 mt-1 border-t border-slate-800/80 pt-2">
            Volcados ELF i686 (<code>SIGSEGV</code>)
          </p>
        </div>

        <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 shadow-md">
          <div className="flex items-center justify-between text-slate-400">
            <span className="text-xs font-medium">Último Incidente / Símbolo</span>
            <Clock className="h-4 w-4 text-cyan-400" />
          </div>
          <p className="text-sm font-bold font-mono text-slate-100 mt-2.5 truncate">
            {overview?.latest_crash_time || "—"}
          </p>
          <p className="text-[11px] font-mono text-slate-400 mt-2 border-t border-slate-800/80 pt-2 truncate">
            PC:{" "}
            <strong className="text-cyan-300">{overview?.top_nearest_symbol || "—"}</strong>
          </p>
        </div>
      </div>

      {/* Workspace Forense Dividido: Explorador (Izquierda) + Inspector (Derecha) */}
      <div className="grid grid-cols-1 xl:grid-cols-12 gap-6 items-start">
        {/* Panel Izquierdo: Lista de Archivos */}
        <div className="xl:col-span-4 bg-slate-900/80 border border-slate-800 rounded-2xl p-4 shadow-md space-y-3">
          <div className="flex items-center justify-between">
            <h3 className="text-sm font-semibold text-slate-200 flex items-center gap-2">
              <Bug className="h-4 w-4 text-rose-400" />
              Repositorio de Volcados ({filteredFiles.length})
            </h3>
          </div>

          {/* Filtros de Categoría */}
          <div className="grid grid-cols-2 gap-1.5 text-[11px] font-mono">
            {(
              [
                { id: "ALL", label: `Todos (${overview?.total_files ?? 0})` },
                { id: "VXWORKS_EXCEPTION", label: `VxWorks (${overview?.vxworks_exceptions_count ?? 0})` },
                { id: "TRACE_SC_EXCEPTION", label: `Trace SC (${overview?.trace_sc_exceptions_count ?? 0})` },
                { id: "CORE_DUMP", label: `Core ELF (${overview?.core_dumps_count ?? 0})` },
              ] as { id: CategoryFilter; label: string }[]
            ).map((tab) => (
              <button
                key={tab.id}
                type="button"
                onClick={() => setCategoryFilter(tab.id)}
                className={`px-2.5 py-1.5 rounded-lg border text-left transition-colors ${
                  categoryFilter === tab.id
                    ? "bg-purple-600/25 border-purple-500/60 text-purple-200 font-semibold"
                    : "bg-slate-950/60 border-slate-800 text-slate-400 hover:text-slate-200"
                }`}
              >
                {tab.label}
              </button>
            ))}
          </div>

          {/* Filtro por nombre de archivo */}
          <div className="relative">
            <Search className="h-3.5 w-3.5 text-slate-500 absolute left-3 top-1/2 -translate-y-1/2" />
            <input
              type="text"
              value={fileQuery}
              onChange={(e) => setFileQuery(e.target.value)}
              placeholder="Filtrar archivo o fecha..."
              className="w-full bg-slate-950/80 border border-slate-800 rounded-lg pl-8 pr-3 py-1.5 text-xs font-mono text-slate-200 placeholder:text-slate-500 focus:outline-none focus:border-purple-500/60"
            />
          </div>

          {/* Lista scrolleable */}
          <div className="space-y-1.5 max-h-[640px] overflow-y-auto pr-1">
            {filteredFiles.map((f) => {
              const meta = categoryMeta(f.category)
              const isSelected = f.filename === selectedFile
              return (
                <button
                  key={f.filename}
                  type="button"
                  onClick={() => handleSelectFile(f.filename)}
                  className={`w-full text-left p-3 rounded-xl border transition-all ${
                    isSelected
                      ? "bg-purple-950/50 border-purple-500/60 shadow-sm"
                      : "bg-slate-950/50 border-slate-800/80 hover:border-slate-700 hover:bg-slate-900"
                  }`}
                >
                  <div className="flex items-center justify-between gap-2">
                    <span
                      className={`px-1.5 py-0.5 rounded text-[9px] font-mono font-semibold border ${meta.badgeClass}`}
                    >
                      {meta.label}
                    </span>
                    <span className="text-[10px] font-mono text-slate-500">{f.size_human}</span>
                  </div>
                  <p
                    className="text-xs font-mono font-semibold text-slate-100 mt-1.5 truncate"
                    title={f.filename}
                  >
                    {f.filename}
                  </p>
                  <div className="flex items-center justify-between text-[10px] font-mono text-slate-400 mt-1">
                    <span>{f.mod_time || "—"}</span>
                    {f.signal_name && (
                      <span className="text-rose-300 font-semibold">SIG {f.signal}</span>
                    )}
                    {f.paired_file && !f.signal_name && (
                      <span className="inline-flex items-center gap-1 text-cyan-400">
                        <Link2 className="h-2.5 w-2.5" />
                        Emparejado
                      </span>
                    )}
                  </div>
                </button>
              )
            })}
            {filteredFiles.length === 0 && (
              <p className="text-xs font-mono text-slate-500 text-center py-6">
                No hay archivos que coincidan con el filtro actual.
              </p>
            )}
          </div>
        </div>

        {/* Panel Derecho: Visor Forense */}
        <div className="xl:col-span-8 space-y-5">
          {/* Cabecera del archivo + Buscador Forense */}
          <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 shadow-md space-y-4">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div>
                <div className="flex flex-wrap items-center gap-2">
                  {selectedMeta && (
                    <span
                      className={`px-2 py-0.5 rounded text-[10px] font-mono font-semibold border ${
                        categoryMeta(selectedMeta.category).badgeClass
                      }`}
                    >
                      {categoryMeta(selectedMeta.category).label}
                    </span>
                  )}
                  <h2 className="text-sm sm:text-base font-bold font-mono text-white break-all">
                    {selectedFile || "Selecciona un archivo"}
                  </h2>
                </div>
                <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-[11px] font-mono text-slate-400 mt-1.5">
                  {selectedMeta?.mod_time && <span>Fecha: {selectedMeta.mod_time}</span>}
                  {selectedMeta?.size_human && <span>Tamaño: {selectedMeta.size_human}</span>}
                  {inspection?.total_lines ? (
                    <span>Líneas analizadas: {inspection.total_lines.toLocaleString()}</span>
                  ) : null}
                  {inspection?.trace_started_at && (
                    <span className="text-cyan-300">
                      Inicio traza: {inspection.trace_started_at}
                    </span>
                  )}
                </div>
              </div>

              {selectedMeta?.paired_file && (
                <button
                  type="button"
                  onClick={() => handleSelectFile(selectedMeta.paired_file!)}
                  className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-mono bg-cyan-950/70 hover:bg-cyan-900/70 text-cyan-200 border border-cyan-700/60 transition-colors"
                >
                  <Link2 className="h-3.5 w-3.5" />
                  Abrir par: {selectedMeta.paired_file}
                </button>
              )}
            </div>

            {/* Formulario de búsqueda forense */}
            <form onSubmit={handleSearchSubmit} className="flex flex-wrap gap-2">
              <div className="relative flex-1 min-w-[220px]">
                <Search className="h-4 w-4 text-slate-500 absolute left-3 top-1/2 -translate-y-1/2" />
                <input
                  type="text"
                  value={searchInput}
                  onChange={(e) => setSearchInput(e.target.value)}
                  placeholder="Buscar símbolo, código de error, stack frame, opcode (ej: 2248561, DCB Fault, strncpy)..."
                  className="w-full bg-slate-950/90 border border-slate-700 rounded-xl pl-9 pr-8 py-2 text-xs font-mono text-slate-100 placeholder:text-slate-500 focus:outline-none focus:border-purple-500"
                />
                {(searchInput || activeSearch || activeSection) && (
                  <button
                    type="button"
                    onClick={handleClearSearch}
                    title="Limpiar búsqueda"
                    className="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-white"
                  >
                    <X className="h-3.5 w-3.5" />
                  </button>
                )}
              </div>
              <button
                type="submit"
                disabled={inspecting || !selectedFile}
                className="px-4 py-2 rounded-xl text-xs font-semibold bg-purple-600 hover:bg-purple-500 text-white transition-colors disabled:opacity-50"
              >
                Buscar en Traza
              </button>
            </form>

            {/* Chips rápidos de búsqueda forense */}
            <div className="flex flex-wrap items-center gap-1.5 text-[10px] font-mono">
              <span className="text-slate-500 mr-1">Búsquedas rápidas:</span>
              {QUICK_SEARCH_CHIPS.map((chip) => (
                <button
                  key={chip}
                  type="button"
                  onClick={() => {
                    setSearchInput(chip)
                    setActiveSearch(chip)
                  }}
                  className={`px-2 py-0.5 rounded border transition-colors ${
                    activeSearch === chip
                      ? "bg-purple-900/70 text-purple-200 border-purple-500/60"
                      : "bg-slate-950/70 text-slate-400 border-slate-800 hover:text-slate-200 hover:border-slate-700"
                  }`}
                >
                  {chip}
                </button>
              ))}
            </div>
          </div>

          {inspecting && (
            <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-10 flex items-center justify-center gap-3 text-xs font-mono text-slate-300">
              <Loader2 className="h-4 w-4 animate-spin text-purple-400" />
              Analizando traza forense en el servidor remoto...
            </div>
          )}

          {inspectError && !inspecting && (
            <div className="bg-rose-950/50 border border-rose-800/70 rounded-2xl p-4 text-xs font-mono text-rose-200 flex items-center gap-2">
              <ShieldAlert className="h-4 w-4 text-rose-400 shrink-0" />
              {inspectError}
            </div>
          )}

          {/* 1. DETALLE VXWORKS EXCEPTION (vxExLg-*) */}
          {!inspecting && inspection?.vxworks_detail && (
            <div className="space-y-5">
              {/* Registros Hardware y Firma de Excepción */}
              <div className="bg-slate-900/80 border border-rose-900/50 rounded-2xl p-5 shadow-md space-y-4">
                <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-800 pb-3">
                  <h3 className="text-sm font-semibold text-rose-200 flex items-center gap-2">
                    <Cpu className="h-4 w-4 text-rose-400" />
                    Firma de Excepción VxWorks ({inspection.vxworks_detail.generated_by || "scp"})
                  </h3>
                  <span className="px-2.5 py-0.5 rounded-full text-[11px] font-mono font-semibold bg-rose-950/90 text-rose-300 border border-rose-700/60">
                    {inspection.vxworks_detail.exception_type || "Exception"}
                  </span>
                </div>

                <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 text-xs font-mono">
                  <div className="bg-slate-950/70 border border-slate-800 rounded-xl p-3">
                    <span className="text-[10px] text-slate-500 block uppercase">Tarea Fallida</span>
                    <strong className="text-rose-300 text-sm mt-0.5 block">
                      {inspection.vxworks_detail.faulted_task || "—"}
                    </strong>
                  </div>
                  <div className="bg-slate-950/70 border border-slate-800 rounded-xl p-3">
                    <span className="text-[10px] text-slate-500 block uppercase">Vector / PC</span>
                    <strong className="text-amber-300 text-sm mt-0.5 block">
                      {inspection.vxworks_detail.exception_vector || "—"} •{" "}
                      {inspection.vxworks_detail.program_counter || "—"}
                    </strong>
                  </div>
                  <div className="bg-slate-950/70 border border-slate-800 rounded-xl p-3">
                    <span className="text-[10px] text-slate-500 block uppercase">Símbolo Cercano</span>
                    <strong className="text-cyan-300 text-sm mt-0.5 block truncate">
                      {inspection.vxworks_detail.nearest_symbol || "—"}
                    </strong>
                  </div>
                  <div className="bg-slate-950/70 border border-slate-800 rounded-xl p-3">
                    <span className="text-[10px] text-slate-500 block uppercase">DAR / MSR</span>
                    <strong className="text-slate-200 text-xs mt-1 block">
                      {inspection.vxworks_detail.data_access_reg || "—"} /{" "}
                      {inspection.vxworks_detail.machine_state_reg || "—"}
                    </strong>
                  </div>
                </div>

                {/* Stack Trace de la Tarea Fallida */}
                <div className="space-y-2">
                  <h4 className="text-xs font-semibold uppercase font-mono text-slate-400 flex items-center gap-1.5">
                    <Terminal className="h-3.5 w-3.5 text-purple-400" />
                    Faulted Task Stack Trace ({inspection.vxworks_detail.stack_trace.length} frames)
                  </h4>
                  <div className="divide-y divide-slate-800/80 border border-slate-800 rounded-xl overflow-hidden bg-slate-950/80">
                    {inspection.vxworks_detail.stack_trace.map((frame, i) => (
                      <div key={i} className="p-3 font-mono text-xs flex flex-col sm:flex-row sm:items-center gap-2">
                        <span className="px-1.5 py-0.5 rounded bg-slate-800 text-slate-400 text-[10px] w-fit">
                          #{i}
                        </span>
                        <span className="text-purple-300 font-semibold shrink-0">{frame.address}</span>
                        <span className="text-cyan-300 font-semibold break-all">
                          {frame.symbol}
                          {frame.offset && (
                            <span className="text-amber-300 font-normal">{frame.offset}</span>
                          )}
                        </span>
                        {frame.call_target && (
                          <span className="text-slate-400 break-all">→ {frame.call_target}</span>
                        )}
                      </div>
                    ))}
                  </div>
                </div>

                {/* Desensamblado PowerPC colapsable */}
                {inspection.vxworks_detail.disassembly.length > 0 && (
                  <div className="border-t border-slate-800 pt-3">
                    <button
                      type="button"
                      onClick={() => setShowDisasm((v) => !v)}
                      className="inline-flex items-center gap-1.5 text-xs font-mono text-slate-300 hover:text-white"
                    >
                      {showDisasm ? (
                        <ChevronUp className="h-3.5 w-3.5 text-purple-400" />
                      ) : (
                        <ChevronDown className="h-3.5 w-3.5 text-purple-400" />
                      )}
                      {showDisasm ? "Ocultar" : "Mostrar"} Desensamblado PowerPC cerca del PC (
                      {inspection.vxworks_detail.disassembly.length} instrucciones)
                    </button>
                    {showDisasm && (
                      <pre className="mt-3 p-3.5 rounded-xl bg-slate-950 border border-slate-800 text-[11px] font-mono text-slate-300 overflow-x-auto max-h-72">
                        {inspection.vxworks_detail.disassembly.join("\n")}
                      </pre>
                    )}
                  </div>
                )}
              </div>
            </div>
          )}

          {/* 2. DETALLE CORE DUMP ELF (core.dbwserver.*) */}
          {!inspecting && inspection?.core_dump_info && (
            <div className="bg-slate-900/80 border border-purple-900/50 rounded-2xl p-5 shadow-md space-y-4">
              <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-800 pb-3">
                <h3 className="text-sm font-semibold text-purple-200 flex items-center gap-2">
                  <HardDrive className="h-4 w-4 text-purple-400" />
                  Volcado de Memoria ELF • Proceso{" "}
                  <code className="text-white">{inspection.core_dump_info.process_name}</code>
                </h3>
                <span className="px-2.5 py-0.5 rounded-full text-[11px] font-mono font-semibold bg-rose-950/90 text-rose-300 border border-rose-700/60">
                  Señal {inspection.core_dump_info.signal}: {inspection.core_dump_info.signal_name}
                </span>
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-3 gap-3 text-xs font-mono">
                <div className="bg-slate-950/70 border border-slate-800 rounded-xl p-3">
                  <span className="text-[10px] text-slate-500 uppercase block">PID del Proceso</span>
                  <strong className="text-slate-100 text-sm mt-0.5 block">
                    {inspection.core_dump_info.pid}
                  </strong>
                </div>
                <div className="bg-slate-950/70 border border-slate-800 rounded-xl p-3">
                  <span className="text-[10px] text-slate-500 uppercase block">Timestamp Crash</span>
                  <strong className="text-cyan-300 text-xs mt-1 block">
                    {inspection.core_dump_info.crash_time || "—"}
                  </strong>
                </div>
                <div className="bg-slate-950/70 border border-slate-800 rounded-xl p-3">
                  <span className="text-[10px] text-slate-500 uppercase block">
                    Cadenas Forenses Extraídas
                  </span>
                  <strong className="text-purple-300 text-sm mt-0.5 block">
                    {inspection.core_dump_info.extracted_strings.length}
                  </strong>
                </div>
              </div>

              {inspection.core_dump_info.elf_info && (
                <div className="bg-slate-950/80 border border-slate-800 rounded-xl p-3 text-[11px] font-mono text-slate-300 break-all">
                  <span className="text-slate-500 block text-[10px] uppercase mb-1">
                    Cabecera ELF (comando file)
                  </span>
                  {inspection.core_dump_info.elf_info}
                </div>
              )}

              <div className="space-y-2">
                <h4 className="text-xs font-semibold uppercase font-mono text-slate-400">
                  Símbolos y Cadenas de Diagnóstico en Memoria (
                  {activeSearch
                    ? `${inspection.search_matches.length} coincidencias`
                    : `${inspection.core_dump_info.extracted_strings.length} cadenas`}
                  )
                </h4>
                <div className="max-h-80 overflow-y-auto bg-slate-950/80 border border-slate-800 rounded-xl divide-y divide-slate-800/60 font-mono text-xs">
                  {(activeSearch
                    ? inspection.search_matches.map((m) => m.content)
                    : inspection.core_dump_info.extracted_strings
                  ).map((str, i) => (
                    <div key={i} className="px-3 py-1.5 text-slate-300 hover:bg-slate-900/80 break-all">
                      {str}
                    </div>
                  ))}
                </div>
              </div>
            </div>
          )}

          {/* 3. SECCIONES DE TRACE SC EXCEPTION (traceSCexception*.txt) */}
          {!inspecting &&
            inspection &&
            inspection.category === "TRACE_SC_EXCEPTION" &&
            inspection.sections &&
            inspection.sections.length > 0 && (
              <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 shadow-md space-y-3">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <h3 className="text-xs font-semibold uppercase font-mono text-slate-300 flex items-center gap-2">
                    <Layers className="h-3.5 w-3.5 text-amber-400" />
                    Secciones de la Traza ({inspection.sections.length}) — Haz clic para filtrar
                  </h3>
                  {activeSection && (
                    <button
                      type="button"
                      onClick={() => setActiveSection("")}
                      className="text-[11px] font-mono text-purple-300 hover:text-purple-200"
                    >
                      Quitar filtro de sección ({activeSection})
                    </button>
                  )}
                </div>
                <div className="flex flex-wrap gap-1.5 max-h-40 overflow-y-auto">
                  {inspection.sections
                    .filter((s) => s.line_count > 0)
                    .map((sec) => {
                      const isActive = activeSection.toLowerCase() === sec.name.toLowerCase()
                      return (
                        <button
                          key={sec.name}
                          type="button"
                          onClick={() => setActiveSection(isActive ? "" : sec.name)}
                          className={`px-2.5 py-1 rounded-lg text-[11px] font-mono border transition-colors flex items-center gap-1.5 ${
                            isActive
                              ? "bg-purple-600/30 border-purple-400 text-white font-semibold"
                              : sec.error_count > 0
                              ? "bg-rose-950/40 border-rose-800/60 text-rose-200 hover:border-rose-500/70"
                              : "bg-slate-950/70 border-slate-800 text-slate-400 hover:text-slate-200"
                          }`}
                        >
                          <span>{sec.name}</span>
                          <span className="text-[10px] text-slate-500">({sec.line_count})</span>
                          {sec.error_count > 0 && (
                            <span className="px-1 rounded bg-rose-900/90 text-rose-200 text-[9px]">
                              {sec.error_count} err
                            </span>
                          )}
                        </button>
                      )
                    })}
                </div>
              </div>
            )}

          {/* 4. RESULTADOS DE BÚSQUEDA / FILTRO DE SECCIÓN O HIGHLIGHTS DE ERRORES */}
          {!inspecting && inspection && inspection.category !== "CORE_DUMP" && (
            <div className="bg-slate-900/80 border border-slate-800 rounded-2xl p-5 shadow-md space-y-3">
              {activeSearch || activeSection ? (
                <>
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <h3 className="text-sm font-semibold text-slate-200 flex items-center gap-2">
                      <Search className="h-4 w-4 text-purple-400" />
                      Coincidencias Forenses ({inspection.search_matches.length})
                      {activeSearch && (
                        <span className="text-xs font-mono text-purple-300">
                          &quot;{activeSearch}&quot;
                        </span>
                      )}
                      {activeSection && (
                        <span className="text-xs font-mono text-cyan-300">
                          en [{activeSection}]
                        </span>
                      )}
                    </h3>
                  </div>
                  {inspection.search_matches.length > 0 ? (
                    <div className="max-h-[460px] overflow-y-auto rounded-xl border border-slate-800 bg-slate-950/85 divide-y divide-slate-800/70 font-mono text-xs">
                      {inspection.search_matches.map((m, idx) => (
                        <div
                          key={idx}
                          className={`px-3 py-2 flex items-start gap-3 ${
                            m.is_error ? "bg-rose-950/20" : "hover:bg-slate-900/70"
                          }`}
                        >
                          <span className="text-slate-500 shrink-0 w-14 text-right">
                            L{m.line_number}
                          </span>
                          <span className="px-1.5 py-0.5 rounded text-[10px] bg-slate-800 text-cyan-300 shrink-0">
                            {m.section}
                          </span>
                          <span
                            className={`break-all ${
                              m.is_error ? "text-rose-200" : "text-slate-200"
                            }`}
                          >
                            {m.content}
                          </span>
                        </div>
                      ))}
                    </div>
                  ) : (
                    <p className="text-xs font-mono text-slate-500 py-4">
                      No se encontraron coincidencias para la consulta especificada en este archivo.
                    </p>
                  )}
                </>
              ) : (
                <>
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <h3 className="text-sm font-semibold text-slate-200 flex items-center gap-2">
                      <AlertOctagon className="h-4 w-4 text-amber-400" />
                      Hallazgos y Líneas de Error Detectadas Automáticamente (
                      {inspection.error_highlights.length})
                    </h3>
                  </div>
                  {inspection.error_highlights.length > 0 ? (
                    <div className="max-h-[440px] overflow-y-auto rounded-xl border border-slate-800 bg-slate-950/85 divide-y divide-slate-800/70 font-mono text-xs">
                      {inspection.error_highlights.map((h, idx) => (
                        <div key={idx} className="px-3 py-2 flex items-start gap-3 hover:bg-slate-900/70">
                          <span className="text-slate-500 shrink-0 w-14 text-right">
                            L{h.line_number}
                          </span>
                          <span className="px-1.5 py-0.5 rounded text-[10px] bg-amber-950/80 text-amber-300 border border-amber-800/50 shrink-0">
                            {h.section}
                          </span>
                          <span className="text-rose-200 break-all">{h.content}</span>
                        </div>
                      ))}
                    </div>
                  ) : (
                    <p className="text-xs font-mono text-slate-500 py-3">
                      No se detectaron líneas marcadas como error explícito. Utiliza la barra de búsqueda superior o selecciona una sección para explorar la traza.
                    </p>
                  )}
                </>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}

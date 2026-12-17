"use client"

import React from "react"
import Link from "next/link"
import { usePathname } from "next/navigation"
import { 
  Magnet, 
  RefreshCw, 
  ShieldAlert, 
  Activity, 
  Thermometer, 
  Sliders, 
  Disc, 
  AlertTriangle, 
  ShieldCheck, 
  Wrench,
  BedDouble,
  FileText,
  Cpu,
  Bug,
  PlusCircle
} from "lucide-react"
import { useApp } from "@/context/AppContext"
import { buildOpenTicketHref } from "@/lib/fieldServiceApi"

interface MRIHeaderProps {
  title: string
  subtitle?: string
  loading?: boolean
  onRefresh?: () => void
  lastRefreshed?: string
  isFanStopped?: boolean
}

const MRI_PAGES = [
  { href: "/mri", label: "Visión 360°", icon: Activity },
  { href: "/mri/hardware", label: "Imán & Hardware", icon: Cpu },
  { href: "/mri/autotable", label: "Mesa AutoTable", icon: BedDouble },
  { href: "/mri/thermal", label: "Gabinete PCFT", icon: Thermometer },
  { href: "/mri/prescan", label: "Prescan & Shims", icon: Sliders },
  { href: "/mri/coils", label: "Bobinas RF", icon: Disc },
  { href: "/mri/epic", label: "Errores EPIC", icon: AlertTriangle },
  { href: "/mri/faraday", label: "Ruido TNS", icon: ShieldCheck },
  { href: "/logs", label: "Logs GE MRI", icon: FileText },
  { href: "/mri/crashes", label: "Crashes & Trazas", icon: Bug },
  { href: "/mri/service", label: "Servicio Remoto", icon: Wrench },
]

export function MRIHeader({
  title,
  subtitle,
  loading = false,
  onRefresh,
  lastRefreshed,
  isFanStopped = false,
}: MRIHeaderProps) {
  const pathname = usePathname()
  const { selectedServerId, serverList, activeServer } = useApp()

  const currentConfig = selectedServerId
    ? serverList.find((s) => s.id === selectedServerId) || activeServer
    : activeServer

  return (
    <div className="space-y-4">
      {/* Banner Principal del Resonador */}
      <div className="bg-gradient-to-r from-purple-950/60 via-slate-900 to-slate-900 border border-purple-800/40 rounded-2xl p-6 shadow-xl relative overflow-hidden">
        <div className="absolute top-0 right-0 w-96 h-96 bg-purple-600/10 rounded-full blur-3xl pointer-events-none -mr-20 -mt-20" />

        <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-4 relative z-10">
          <div className="space-y-1">
            <div className="flex items-center gap-3">
              <div className="p-2.5 rounded-xl bg-purple-600/20 text-purple-400 border border-purple-500/30 shadow-inner">
                <Magnet className="h-6 w-6" />
              </div>
              <div>
                <div className="flex flex-wrap items-center gap-2">
                  <h1 className="text-xl sm:text-2xl font-bold tracking-tight text-white">
                    {title}
                  </h1>
                  <span className="px-2.5 py-0.5 text-xs font-semibold rounded-full bg-purple-500/20 text-purple-300 border border-purple-500/40 font-mono">
                    MRI • 1.5T LX/Mx
                  </span>
                  <span className="px-2 py-0.5 text-[10px] font-semibold rounded-full bg-slate-800 text-slate-300 border border-slate-700 font-mono">
                    Release 12M5
                  </span>
                </div>
                <p className="text-xs text-slate-400 mt-1">
                  {subtitle || "Telemetría de Criogenia, Gabinete PCFT, Prescan 1.5T, Bobinas RF y Secuencias EPIC"}
                </p>
                <div className="text-[11px] text-slate-400 mt-1 font-mono flex flex-wrap items-center gap-x-3 gap-y-1">
                  <span>
                    Equipo: <strong className="text-slate-200">{currentConfig?.name || "Resonador Principal"}</strong>
                  </span>
                  <span>•</span>
                  <span>
                    Host SSH: <strong className="text-purple-300">{currentConfig?.ssh_host || "192.168.122.79"}:{currentConfig?.ssh_port || "22"}</strong>
                  </span>
                  <span>•</span>
                  <span>
                    Logs: <strong className="text-slate-300">{currentConfig?.remote_log_path || "/home/server/resonador"}</strong>
                  </span>
                </div>
              </div>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-2 shrink-0">
            <Link
              href={buildOpenTicketHref({
                origin: "telemetry_mri",
                modality: "MRI",
                title: isFanStopped
                  ? "Alerta Crítica PCFT: Ventilador detenido (fan=0) en MRI 1.5T"
                  : `Incidencia técnica reportada desde ${title}`,
                description: `Equipo: ${currentConfig?.name || "Resonador Principal"} | Host: ${currentConfig?.ssh_host || "192.168.122.79"} | Ruta logs: ${currentConfig?.remote_log_path || "/home/server/resonador"}`,
                fault_code: isFanStopped ? "PCFT-FAN-0" : undefined,
                priority: isFanStopped ? "P1" : "P2",
                source_file: isFanStopped ? "pcft.log" : "gesys_lx-mr.log",
                manufacturer: "GE Healthcare",
                model: "Signa LX/Mx 1.5T",
              })}
              className="flex items-center gap-1.5 px-3.5 py-2 rounded-xl text-xs font-semibold bg-purple-600 hover:bg-purple-500 text-white transition-all shadow-sm"
              title="Abrir Orden de Trabajo unificada prellenada con la telemetría MRI"
            >
              <PlusCircle className="h-3.5 w-3.5" />
              <span>Abrir OT MRI</span>
            </Link>
            {onRefresh && (
              <button
                type="button"
                onClick={onRefresh}
                disabled={loading}
                className="flex items-center gap-2 px-3.5 py-2 rounded-xl text-xs font-medium bg-slate-800 hover:bg-slate-700 border border-slate-700 text-slate-200 transition-all shadow-sm disabled:opacity-50"
              >
                <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin text-purple-400" : ""}`} />
                <span>{loading ? "Sincronizando..." : "Refrescar"}</span>
              </button>
            )}
            {lastRefreshed && (
              <span className="text-[11px] text-slate-400 font-mono hidden sm:inline">
                Act: {lastRefreshed}
              </span>
            )}
          </div>
        </div>

        {/* Alerta de ventilador detenido en PCFT */}
        {isFanStopped && (
          <div className="mt-4 p-3.5 rounded-xl bg-rose-950/80 border border-rose-800/80 flex items-center justify-between text-rose-200 text-xs shadow-lg animate-pulse">
            <div className="flex items-center gap-2.5">
              <ShieldAlert className="h-5 w-5 text-rose-400 shrink-0" />
              <div>
                <strong className="font-bold text-rose-300">¡ALERTA CRÍTICA TÉRMICA: VENTILADOR DETENIDO (fan=0)!</strong>
                <p className="text-[11px] text-rose-300/90 mt-0.5">
                  El proceso <code className="font-mono bg-rose-900/60 px-1 py-0.2 rounded">pcft</code> reporta ventilador detenido. Riesgo inminente de sobrecalentamiento en gabinetes de gradientes.
                </p>
              </div>
            </div>
            <div className="flex items-center gap-2 shrink-0">
              <Link
                href={buildOpenTicketHref({
                  origin: "telemetry_mri",
                  modality: "MRI",
                  title: "Alerta Crítica Térmica MRI: Ventilador PCFT detenido (fan=0)",
                  description: "El proceso pcft reporta ventilador detenido con riesgo de sobrecalentamiento en gabinetes de gradientes.",
                  fault_code: "PCFT-FAN-0",
                  priority: "P1",
                  source_file: "pcft.log",
                  manufacturer: "GE Healthcare",
                  model: "Signa LX/Mx 1.5T",
                })}
                className="px-2.5 py-1.5 rounded-lg bg-rose-600 hover:bg-rose-500 text-white text-[11px] font-bold shrink-0"
              >
                Abrir OT P1
              </Link>
              {pathname !== "/mri/thermal" && (
                <Link
                  href="/mri/thermal"
                  className="px-2.5 py-1.5 rounded-lg bg-rose-900 text-rose-100 hover:bg-rose-800 text-[11px] font-semibold border border-rose-700 shrink-0"
                >
                  Ver Térmica
                </Link>
              )}
            </div>
          </div>
        )}
      </div>

      {/* Barra de Navegación Rápida entre Páginas del Resonador */}
      <div className="flex items-center gap-1.5 overflow-x-auto pb-1 border-b border-slate-800 scrollbar-none">
        {MRI_PAGES.map((page) => {
          const Icon = page.icon
          const isActive = pathname === page.href

          return (
            <Link
              key={page.href}
              href={page.href}
              className={`flex items-center gap-2 px-3.5 py-2 rounded-xl text-xs font-medium whitespace-nowrap transition-all ${
                isActive
                  ? "bg-purple-600 text-white shadow-md shadow-purple-600/20 font-semibold"
                  : "text-slate-400 hover:text-slate-200 hover:bg-slate-900 border border-transparent"
              }`}
            >
              <Icon className="h-4 w-4 shrink-0" />
              <span>{page.label}</span>
              {page.href === "/mri/thermal" && isFanStopped && (
                <span className="h-2 w-2 rounded-full bg-rose-400 animate-ping ml-0.5" />
              )}
            </Link>
          )
        })}
      </div>
    </div>
  )
}

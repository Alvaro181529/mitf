"use client"

import React from "react"
import { usePathname } from "next/navigation"
import { useApp } from "@/context/AppContext"
import { NAV_ITEMS } from "@/components/Sidebar"
import { Menu, Server } from "lucide-react"
import Link from "next/link"

export function TopNavbar() {
  const pathname = usePathname()
  const {
    selectedServerId,
    serverList,
    activeServer,
    serverStatus,
    setMobileMenuOpen,
  } = useApp()

  const currentConfig = selectedServerId
    ? serverList.find((s) => s.id === selectedServerId) ||
      (activeServer?.id === selectedServerId ? activeServer : null)
    : activeServer

  const displayedHost = currentConfig?.ssh_host || "192.168.122.79"
  const displayedPort = currentConfig?.ssh_port ? `:${currentConfig.ssh_port}` : ":22"
  const displayedName = currentConfig?.name ? ` • ${currentConfig.name}` : ""

  // Determinar estilos visuales tricromáticos:
  // Verde: Si hay conexión SSH activa (connected)
  // Rojo: Si no hay conexión / offline (disconnected)
  // Azul: Si está guardado en la base de datos PostgreSQL (saved_db)
  const isSavedInDB = Boolean(currentConfig?.id && currentConfig.id > 0)
  const effectiveStatus =
    serverStatus === "saved_db" && !isSavedInDB ? "disconnected" : serverStatus

  const getStatusStyles = () => {
    switch (effectiveStatus) {
      case "connected":
        return {
          label: "Conexión Activa",
          badgeText: "Conectado",
          dotColor: "bg-emerald-400",
          textColor: "text-emerald-400",
          borderColor: "border-emerald-800/60 hover:border-emerald-700",
          badgeBg: "bg-emerald-950/80 text-emerald-300 border-emerald-800/60",
        }
      case "disconnected":
        return {
          label: "Sin Conexión",
          badgeText: "Desconectado",
          dotColor: "bg-rose-500",
          textColor: "text-rose-400",
          borderColor: "border-rose-900/60 hover:border-rose-800",
          badgeBg: "bg-rose-950/80 text-rose-300 border-rose-900/60",
        }
      case "saved_db":
      default:
        return {
          label: "Guardado en Base de Datos",
          badgeText: "En BD",
          dotColor: "bg-blue-500",
          textColor: "text-blue-400",
          borderColor: "border-blue-900/60 hover:border-blue-800",
          badgeBg: "bg-blue-950/80 text-blue-300 border-blue-900/60",
        }
    }
  }

  const statusStyles = getStatusStyles()

  const currentNav = NAV_ITEMS.find((item) => {
    if (item.href === "/") {
      return pathname === "/" || pathname === "/hardware"
    }
    return pathname.startsWith(item.href)
  })

  return (
    <header className="sticky top-0 z-30 h-16 w-full border-b border-slate-800/80 bg-slate-950/80 backdrop-blur-md px-4 sm:px-6 lg:px-8 flex items-center justify-between">
      <div className="flex items-center gap-3">
        {/* Toggle mobile sidebar */}
        <button
          type="button"
          onClick={() => setMobileMenuOpen(true)}
          className="lg:hidden p-2 rounded-lg text-slate-400 hover:text-slate-100 hover:bg-slate-900 border border-slate-800"
          title="Abrir menú"
        >
          <Menu className="h-5 w-5" />
        </button>

        <div>
          <h1 className="text-base sm:text-lg font-bold text-slate-100 flex items-center gap-2">
            {currentNav?.label || "Tomógrafo GE CT99"}
          </h1>
          <p className="text-xs text-slate-400 hidden sm:block">
            {currentNav?.description || "Monitoreo Biomédico y Control de Calidad"}
          </p>
        </div>
      </div>

      <div className="flex items-center gap-3">
        {/* Indicador de Servidor Activo con Link directo a Configuración */}
        <Link
          href="/servers"
          className={`flex items-center gap-2 text-xs bg-slate-900/90 hover:bg-slate-800/90 border ${statusStyles.borderColor} px-3 py-1.5 rounded-lg font-mono text-slate-300 transition-colors shadow-sm`}
          title={`Servidor: ${displayedHost}${displayedPort} (${statusStyles.label}) - Clic para gestionar servidores SSH`}
        >
          <span className={`h-2 w-2 rounded-full animate-pulse ${statusStyles.dotColor}`} />
          <span className="hidden sm:inline text-slate-400">Servidor:</span>
          <strong className={`${statusStyles.textColor} font-semibold`}>
            {displayedHost}{displayedPort}
          </strong>
          <span className="text-slate-400 hidden md:inline">{displayedName}</span>
          <span
            className={`text-[10px] px-1.5 py-0.5 rounded border hidden sm:inline-block font-sans font-semibold ${statusStyles.badgeBg}`}
          >
            {statusStyles.badgeText}
          </span>
          {currentConfig?.ssh_mode === "legacy" && (
            <span
              className="text-[9px] px-1.5 py-0.5 rounded border border-amber-800 bg-amber-950/80 text-amber-300 hidden md:inline-block font-sans font-semibold"
              title="Protocolos SSH antiguos CT99 activos"
            >
              LEGACY
            </span>
          )}
          <Server className="w-3.5 h-3.5 text-slate-500 ml-1" />
        </Link>
      </div>
    </header>
  )
}

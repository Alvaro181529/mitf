"use client"

import React, { useState } from "react"
import Link from "next/link"
import { usePathname, useRouter } from "next/navigation"
import { useApp } from "@/context/AppContext"
import { useAuth } from "@/context/AuthContext"
import { canAccessRoute } from "@/lib/routeAccess"
import {
  HeartPulse,
  ChevronLeft,
  ChevronRight,
  ChevronDown,
  ShieldCheck,
  ShieldAlert,
  Database,
  RefreshCw,
  X,
  Magnet,
  Activity,
  PlusCircle,
} from "lucide-react"
import { SUPPORTED_MODALITIES, COMMON_NAV_ITEMS } from "@/config/modalities"
import { EquipmentModality } from "@/types"

export function Sidebar() {
  const pathname = usePathname()
  const router = useRouter()
  const {
    selectedServerId,
    serverList,
    activeServer,
    serverStatus,
    setServerStatus,
    checkServerConnection,
    isCheckingConnection,
    sidebarCollapsed,
    setSidebarCollapsed,
    mobileMenuOpen,
    setMobileMenuOpen,
    activeModality,
    setActiveModality,
  } = useApp()
  const { user, permissions, hasPermission } = useAuth()
  const canReadTelemetry = hasPermission("telemetry:read")
  const canManageServers = hasPermission("assets:write") || hasPermission("users:manage")
  const visibleCommonItems = COMMON_NAV_ITEMS.filter(
    (item) => canAccessRoute(item.href, permissions, user?.role).allowed
  )

  const [expandedGroups, setExpandedGroups] = useState<Record<string, boolean>>({
    "/diagnostics": true,
  })

  const toggleGroup = (href: string) => {
    setExpandedGroups((prev) => ({
      ...prev,
      [href]: !(prev[href] ?? false),
    }))
  }

  // Determinar servidor mostrado
  const currentConfig = selectedServerId
    ? serverList.find((s) => s.id === selectedServerId) || activeServer
    : activeServer

  const effectiveModality = (currentConfig?.modality || activeModality || "CT") as EquipmentModality
  const currentModalityConfig = SUPPORTED_MODALITIES.find((m) => m.id === effectiveModality) || SUPPORTED_MODALITIES[0]

  const serverDisplayText = currentConfig
    ? `${currentConfig.ssh_host}:${currentConfig.ssh_port}`
    : "Sin Host"

  // Estilos tricromáticos de conexión
  const isSavedInDB = Boolean(currentConfig?.id && currentConfig.id > 0)
  const effectiveStatus =
    serverStatus === "saved_db" && !isSavedInDB ? "disconnected" : serverStatus

  const getStatusStyles = () => {
    switch (effectiveStatus) {
      case "connected":
        return {
          label: "Conexión Activa",
          badgeText: "ONLINE",
          pingColor: "bg-emerald-400",
          dotColor: "bg-emerald-500",
          textColor: "text-emerald-400",
          containerBorder: "border-emerald-800/60 hover:border-emerald-700/80",
          badgeBg: "bg-emerald-950/80 text-emerald-300 border-emerald-800/60",
          icon: <ShieldCheck className="h-3.5 w-3.5 text-emerald-400 shrink-0" />,
        }
      case "disconnected":
        return {
          label: "Sin Conexión",
          badgeText: "OFFLINE",
          pingColor: "bg-rose-400",
          dotColor: "bg-rose-500",
          textColor: "text-rose-400",
          containerBorder: "border-rose-900/60 hover:border-rose-800/80",
          badgeBg: "bg-rose-950/80 text-rose-300 border-rose-900/60",
          icon: <ShieldAlert className="h-3.5 w-3.5 text-rose-400 shrink-0" />,
        }
      case "saved_db":
      default:
        return {
          label: "Guardado en Base de Datos",
          badgeText: "EN BD",
          pingColor: "bg-blue-400",
          dotColor: "bg-blue-500",
          textColor: "text-blue-400",
          containerBorder: "border-blue-900/60 hover:border-blue-800/80",
          badgeBg: "bg-blue-950/80 text-blue-300 border-blue-900/60",
          icon: <Database className="h-3.5 w-3.5 text-blue-400 shrink-0" />,
        }
    }
  }

  const statusStyles = getStatusStyles()

  const handleTestConnection = async (e: React.MouseEvent) => {
    e.stopPropagation()
    if (isCheckingConnection) return
    await checkServerConnection(currentConfig?.id)
  }

  const handleBadgeClick = () => {
    if (effectiveStatus === "disconnected" && isSavedInDB) {
      setServerStatus("saved_db")
    } else {
      checkServerConnection(currentConfig?.id)
    }
  }

  const handleSelectModality = (modalityId: EquipmentModality) => {
    setActiveModality(modalityId)
    const targetConfig = SUPPORTED_MODALITIES.find((m) => m.id === modalityId)
    if (targetConfig && targetConfig.basePath !== "#") {
      router.push(targetConfig.basePath)
    }
  }

  return (
    <>
      {/* Mobile Backdrop */}
      {mobileMenuOpen && (
        <div
          onClick={() => setMobileMenuOpen(false)}
          className="fixed inset-0 z-40 bg-black/70 backdrop-blur-sm lg:hidden"
        />
      )}

      {/* Main Sidebar */}
      <aside
        className={`fixed top-0 bottom-0 left-0 z-50 flex flex-col bg-slate-950 border-r border-slate-800 transition-all duration-300 ${
          sidebarCollapsed ? "w-20" : "w-64"
        } ${mobileMenuOpen ? "translate-x-0" : "-translate-x-full lg:translate-x-0"}`}
      >
        {/* Brand / Logo */}
        <div className="flex items-center justify-between h-16 px-4 border-b border-slate-800/80">
          <div className="flex items-center gap-3 overflow-hidden">
            <div className={`p-2 rounded-xl bg-gradient-to-br ${
              effectiveModality === "MRI"
                ? "from-purple-600 to-indigo-700 shadow-purple-500/20"
                : "from-cyan-600 to-blue-700 shadow-cyan-500/20"
            } text-white shadow-md shrink-0 transition-colors`}>
              {effectiveModality === "MRI" ? (
                <Magnet className="h-5 w-5" />
              ) : (
                <HeartPulse className="h-5 w-5" />
              )}
            </div>
            {!sidebarCollapsed && (
              <div className="flex flex-col min-w-0">
                <span className="font-bold text-sm tracking-tight text-slate-100 truncate">
                  MITFV2 <span className={`font-mono text-xs ${effectiveModality === "MRI" ? "text-purple-400" : "text-cyan-400"}`}>
                    {effectiveModality}
                  </span>
                </span>
                <span className="text-[10px] text-slate-400 truncate">
                  {currentModalityConfig.name}
                </span>
              </div>
            )}
          </div>

          {/* Close button on mobile */}
          <button
            onClick={() => setMobileMenuOpen(false)}
            className="p-1.5 rounded-lg text-slate-400 hover:text-slate-200 hover:bg-slate-900 lg:hidden"
          >
            <X className="h-5 w-5" />
          </button>
        </div>

        {/* SELECTOR DE EQUIPOS / MODALIDADES (Solo roles internos con telemetry:read) */}
        {!sidebarCollapsed && canReadTelemetry && (
          <div className="p-3 border-b border-slate-900 bg-slate-950/40">
            <div className="flex items-center justify-between mb-1.5 px-0.5">
              <span className="text-[10px] uppercase tracking-wider font-semibold text-slate-400 font-mono">
                Modalidad Activa
              </span>
              {canManageServers && (
                <Link
                  href="/servers"
                  className="text-[10px] text-purple-400 hover:text-purple-300 flex items-center gap-1 font-mono"
                  title="Configurar más equipos"
                >
                  <PlusCircle className="h-3 w-3" />
                  <span>Gestionar</span>
                </Link>
              )}
            </div>

            <div className="grid grid-cols-2 gap-1.5 bg-slate-900/90 p-1 rounded-xl border border-slate-800/80">
              {SUPPORTED_MODALITIES.filter(m => m.isAvailable).map((mod) => {
                const isSelected = effectiveModality === mod.id
                return (
                  <button
                    key={mod.id}
                    type="button"
                    onClick={() => handleSelectModality(mod.id)}
                    className={`flex items-center justify-center gap-1.5 py-1.5 px-2 rounded-lg text-xs font-semibold transition-all ${
                      isSelected
                        ? mod.id === "MRI"
                          ? "bg-purple-600 text-white shadow-sm shadow-purple-600/30"
                          : "bg-cyan-600 text-white shadow-sm shadow-cyan-600/30"
                        : "text-slate-400 hover:text-slate-200 hover:bg-slate-800/50"
                    }`}
                  >
                    {mod.id === "MRI" ? (
                      <Magnet className="h-3.5 w-3.5 shrink-0" />
                    ) : (
                      <Activity className="h-3.5 w-3.5 shrink-0" />
                    )}
                    <span className="truncate">{mod.badgeText}</span>
                  </button>
                )
              })}
            </div>
          </div>
        )}

        {/* Server Status Badge (Solo roles internos con telemetry:read) */}
        {canReadTelemetry && (
        <div className="p-3 border-b border-slate-900">
          <div
            onClick={handleBadgeClick}
            className={`flex items-center gap-2 p-2 rounded-lg bg-slate-900/80 border transition-all cursor-pointer ${
              statusStyles.containerBorder
            } ${sidebarCollapsed ? "justify-center" : "justify-between"}`}
            title={`Servidor: ${serverDisplayText} • Modalidad: ${effectiveModality} • Estado: ${statusStyles.label}`}
          >
            <div className="flex items-center gap-2 min-w-0">
              <span className="relative flex h-2 w-2 shrink-0">
                <span
                  className={`animate-ping absolute inline-flex h-full w-full rounded-full opacity-75 ${statusStyles.pingColor}`}
                />
                <span
                  className={`relative inline-flex rounded-full h-2 w-2 ${statusStyles.dotColor}`}
                />
              </span>
              {!sidebarCollapsed && (
                <div className="flex flex-col min-w-0">
                  <span
                    className={`text-[11px] font-mono font-semibold truncate ${statusStyles.textColor}`}
                  >
                    {serverDisplayText}
                  </span>
                  <div className="flex items-center gap-1.5 min-w-0">
                    <span
                      className={`text-[8px] px-1 py-0.2 rounded border font-semibold shrink-0 ${
                        effectiveModality === "MRI"
                          ? "bg-purple-950/80 text-purple-300 border-purple-800/80"
                          : "bg-cyan-950/80 text-cyan-300 border-cyan-800/80"
                      }`}
                    >
                      {effectiveModality}
                    </span>
                    <span className="text-[9px] text-slate-400 truncate">
                      {currentConfig?.name || currentModalityConfig.defaultModel}
                    </span>
                    <span
                      className={`text-[8px] px-1 py-0.2 rounded border font-semibold shrink-0 ${statusStyles.badgeBg}`}
                    >
                      {statusStyles.badgeText}
                    </span>
                  </div>
                </div>
              )}
            </div>
            {!sidebarCollapsed && (
              <div className="flex items-center gap-1 shrink-0">
                <button
                  type="button"
                  onClick={handleTestConnection}
                  disabled={isCheckingConnection}
                  title="Verificar conexión SSH ahora"
                  className="p-1 rounded text-slate-400 hover:text-slate-200 hover:bg-slate-800 transition-colors"
                >
                  <RefreshCw
                    className={`h-3 w-3 ${
                      isCheckingConnection ? "animate-spin text-purple-400" : ""
                    }`}
                  />
                </button>
                {statusStyles.icon}
              </div>
            )}
          </div>
        </div>
        )}

        {/* Navigation Links agrupados por Modalidad */}
        <nav className="flex-1 px-3 py-3 space-y-4 overflow-y-auto">
          {/* Sección de la modalidad activa (Solo roles internos con telemetry:read) */}
          {canReadTelemetry && (
          <div className="space-y-1">
            {!sidebarCollapsed && (
              <span className="px-2 text-[10px] uppercase tracking-wider font-semibold text-slate-500 font-mono block mb-1">
                Vistas {currentModalityConfig.shortName}
              </span>
            )}
            {currentModalityConfig.navItems.map((item) => {
              const Icon = item.icon
              const hasChildren = Boolean(item.children && item.children.length > 0)
              const isAnyChildActive = Boolean(
                hasChildren &&
                  item.children?.some((child) => pathname === child.href)
              )
              const isActive = hasChildren
                ? isAnyChildActive || pathname?.startsWith(`${item.href}/`)
                : item.href === "/"
                ? pathname === "/" || pathname === "/hardware"
                : pathname === item.href

              const activeColorClass =
                effectiveModality === "MRI"
                  ? "bg-purple-600/15 text-purple-400 border-purple-500/30 shadow-purple-500/10"
                  : "bg-cyan-600/15 text-cyan-400 border-cyan-500/30 shadow-cyan-500/10"

              const textIconActiveClass =
                effectiveModality === "MRI" ? "text-purple-400" : "text-cyan-400"

              // Elemento con submenú desplegable (dropdown)
              if (hasChildren && item.children) {
                const isOpen = expandedGroups[item.href] ?? isActive

                if (sidebarCollapsed) {
                  return (
                    <Link
                      key={item.href}
                      href={item.href}
                      onClick={() => setMobileMenuOpen(false)}
                      className={`group flex items-center justify-center px-2 py-2.5 rounded-xl text-xs font-medium transition-all duration-150 border ${
                        isActive
                          ? `${activeColorClass} shadow-sm font-semibold`
                          : "border-transparent text-slate-400 hover:text-slate-200 hover:bg-slate-900/80"
                      }`}
                      title={item.label}
                    >
                      <Icon
                        className={`h-4 w-4 shrink-0 transition-colors ${
                          isActive ? textIconActiveClass : "text-slate-400 group-hover:text-slate-200"
                        }`}
                      />
                    </Link>
                  )
                }

                return (
                  <div key={item.href} className="space-y-1">
                    <button
                      type="button"
                      onClick={() => toggleGroup(item.href)}
                      aria-expanded={isOpen}
                      className={`w-full group flex items-center justify-between gap-2 px-3 py-2.5 rounded-xl text-xs font-medium transition-all duration-150 border ${
                        isActive
                          ? `${activeColorClass} shadow-sm font-semibold`
                          : "border-transparent text-slate-400 hover:text-slate-200 hover:bg-slate-900/80"
                      }`}
                    >
                      <span className="flex items-center gap-3 min-w-0">
                        <Icon
                          className={`h-4 w-4 shrink-0 transition-colors ${
                            isActive ? textIconActiveClass : "text-slate-400 group-hover:text-slate-200"
                          }`}
                        />
                        <span className="truncate">{item.label}</span>
                      </span>
                      <ChevronDown
                        className={`h-3.5 w-3.5 shrink-0 transition-transform duration-200 ${
                          isOpen ? "rotate-180 text-cyan-300" : "text-slate-500 group-hover:text-slate-300"
                        }`}
                      />
                    </button>

                    {isOpen && (
                      <div className="ml-4 pl-2.5 border-l border-slate-800/90 space-y-0.5 py-0.5">
                        {item.children.map((child) => {
                          const ChildIcon = child.icon
                          const isChildActive = pathname === child.href
                          return (
                            <Link
                              key={child.href}
                              href={child.href}
                              onClick={() => setMobileMenuOpen(false)}
                              title={child.description}
                              className={`group flex items-center gap-2.5 px-2.5 py-2 rounded-lg text-[11px] transition-all duration-150 border ${
                                isChildActive
                                  ? "bg-cyan-950/60 text-cyan-200 border-cyan-500/40 font-semibold shadow-sm"
                                  : "border-transparent text-slate-400 hover:text-slate-200 hover:bg-slate-900/80"
                              }`}
                            >
                              <ChildIcon
                                className={`h-3.5 w-3.5 shrink-0 transition-colors ${
                                  isChildActive
                                    ? "text-cyan-400"
                                    : "text-slate-500 group-hover:text-slate-300"
                                }`}
                              />
                              <span className="truncate">{child.label}</span>
                            </Link>
                          )
                        })}
                      </div>
                    )}
                  </div>
                )
              }

              return (
                <Link
                  key={item.href}
                  href={item.href}
                  onClick={() => setMobileMenuOpen(false)}
                  className={`group flex items-center gap-3 px-3 py-2.5 rounded-xl text-xs font-medium transition-all duration-150 border ${
                    isActive
                      ? `${activeColorClass} shadow-sm font-semibold`
                      : "border-transparent text-slate-400 hover:text-slate-200 hover:bg-slate-900/80"
                  } ${sidebarCollapsed ? "justify-center px-2" : ""}`}
                  title={sidebarCollapsed ? item.label : undefined}
                >
                  <Icon
                    className={`h-4 w-4 shrink-0 transition-colors ${
                      isActive ? textIconActiveClass : "text-slate-400 group-hover:text-slate-200"
                    }`}
                  />
                  {!sidebarCollapsed && (
                    <div className="flex flex-col min-w-0">
                      <span className="truncate">{item.label}</span>
                    </div>
                  )}
                </Link>
              )
            })}
          </div>
          )}

          {/* Sección Común / Sistema */}
          <div className={`${canReadTelemetry ? "pt-2 border-t border-slate-900/80" : ""} space-y-1`}>
            {!sidebarCollapsed && (
              <span className="px-2 text-[10px] uppercase tracking-wider font-semibold text-slate-500 font-mono block mb-1">
                {canReadTelemetry ? "Sistema & Base de Datos" : "Portal Externo Autorizado"}
              </span>
            )}
            {visibleCommonItems.map((item) => {
              const Icon = item.icon
              const isActive = pathname?.startsWith(item.href)

              return (
                <Link
                  key={item.href}
                  href={item.href}
                  onClick={() => setMobileMenuOpen(false)}
                  className={`group flex items-center gap-3 px-3 py-2.5 rounded-xl text-xs font-medium transition-all duration-150 border ${
                    isActive
                      ? "bg-blue-600/15 text-blue-400 border-blue-500/30 shadow-sm shadow-blue-500/10 font-semibold"
                      : "border-transparent text-slate-400 hover:text-slate-200 hover:bg-slate-900/80"
                  } ${sidebarCollapsed ? "justify-center px-2" : ""}`}
                  title={sidebarCollapsed ? item.label : undefined}
                >
                  <Icon
                    className={`h-4 w-4 shrink-0 transition-colors ${
                      isActive ? "text-blue-400" : "text-slate-400 group-hover:text-slate-200"
                    }`}
                  />
                  {!sidebarCollapsed && (
                    <div className="flex flex-col min-w-0">
                      <span className="truncate">{item.label}</span>
                    </div>
                  )}
                </Link>
              )
            })}
          </div>
        </nav>

        {/* Footer / Collapse Toggle button */}
        <div className="p-3 border-t border-slate-900 hidden lg:block">
          <button
            onClick={() => setSidebarCollapsed(!sidebarCollapsed)}
            className="w-full flex items-center justify-center gap-2 p-2 rounded-lg text-xs text-slate-400 hover:text-slate-200 hover:bg-slate-900 transition-colors"
            title={sidebarCollapsed ? "Expandir barra lateral" : "Colapsar barra lateral"}
          >
            {sidebarCollapsed ? (
              <ChevronRight className="h-4 w-4" />
            ) : (
              <>
                <ChevronLeft className="h-4 w-4" />
                <span>Colapsar Menú</span>
              </>
            )}
          </button>
        </div>
      </aside>
    </>
  )
}

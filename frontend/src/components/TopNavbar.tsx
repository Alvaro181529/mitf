"use client"

import React from "react"
import { usePathname, useRouter } from "next/navigation"
import { useApp } from "@/context/AppContext"
import { useAuth } from "@/context/AuthContext"
import { Menu, Server, Magnet, Activity, LogIn, LogOut, ShieldCheck } from "lucide-react"
import Link from "next/link"
import { SUPPORTED_MODALITIES } from "@/config/modalities"
import { EquipmentModality } from "@/types"
import { NotificationBell } from "@/components/NotificationBell"

export function TopNavbar() {
  const pathname = usePathname()
  const router = useRouter()
  const {
    selectedServerId,
    serverList,
    activeServer,
    serverStatus,
    setMobileMenuOpen,
    activeModality,
    setActiveModality,
  } = useApp()
  const { user, isAuthenticated, logout, hasPermission } = useAuth()
  const canReadTelemetry = hasPermission("telemetry:read")
  const canManageAdmin = user?.role === "superadmin" || hasPermission("users:manage")

  const handleLogout = async () => {
    await logout()
    router.replace("/login")
  }

  const currentConfig = selectedServerId
    ? serverList.find((s) => s.id === selectedServerId) ||
      (activeServer?.id === selectedServerId ? activeServer : null)
    : activeServer

  const effectiveModality = (currentConfig?.modality || activeModality || "CT") as EquipmentModality
  const currentModalityConfig = SUPPORTED_MODALITIES.find((m) => m.id === effectiveModality) || SUPPORTED_MODALITIES[0]

  const displayedHost = currentConfig?.ssh_host || "192.168.122.79"
  const displayedPort = currentConfig?.ssh_port ? `:${currentConfig.ssh_port}` : ":22"
  const displayedName = currentConfig?.name ? ` • ${currentConfig.name}` : ""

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

  const handleSwitchModality = (modalityId: EquipmentModality) => {
    setActiveModality(modalityId)
    const target = SUPPORTED_MODALITIES.find(m => m.id === modalityId)
    if (target && target.basePath !== "#") {
      router.push(target.basePath)
    }
  }

  // Título y descripción dinámicos según la página exacta
  const getHeaderInfo = () => {
    if (pathname === "/mri") {
      return {
        title: "Resonador 1.5T • Visión 360°",
        desc: "Campo magnético B0, Larmor 63.88MHz, criogenia y estado de subsistemas",
      }
    }
    if (pathname === "/mri/thermal") {
      return {
        title: "Gabinete Térmico & Ventilador (PCFT)",
        desc: "Supervisión de pcft.log, paros de ventilador (fan=0) y shutdowns",
      }
    }
    if (pathname === "/mri/prescan") {
      return {
        title: "Prescan & Homogeneidad Shimming B0",
        desc: "Frecuencia Larmor, ganancia TG, R1/R2 y registro scn.out",
      }
    }
    if (pathname === "/mri/coils") {
      return {
        title: "Matriz de Bobinas RF & Puertos",
        desc: "Conectores TOP, BOTTOM, A, B e identificación BTE en coilid.log",
      }
    }
    if (pathname === "/mri/epic") {
      return {
        title: "Secuencias de Pulsos & Errores EPIC",
        desc: "Variables CV de control (.e) con diagnóstico e impacto clínico",
      }
    }
    if (pathname === "/mri/faraday") {
      return {
        title: "Ruido RF & Blindaje Jaula de Faraday",
        desc: "Piso de ruido térmico y detección de fugas electromagnéticas en tns.log",
      }
    }
    if (pathname === "/mri/service") {
      return {
        title: "Auditoría de Servicio Remoto",
        desc: "Trazabilidad de herramientas de ingeniería y comandos en remote_access.log",
      }
    }
    if (pathname === "/" || pathname === "/hardware") {
      return {
        title: "Tomógrafo Computarizado • GE CT99",
        desc: "Monitoreo de Tubo RX, Gantry y Subsistemas TSM",
      }
    }
    if (pathname === "/diagnostics/cases") {
      return {
        title: "Diagnóstico CT99 · Casos Clínicos y Técnicos",
        desc: "Análisis correlacionado de Cascada PDU/JEDI, Mesa/Embrague, Filtro B y Reserva de Imágenes",
      }
    }
    if (pathname === "/diagnostics/false-positives") {
      return {
        title: "Diagnóstico CT99 · Control de Falsos Positivos",
        desc: "Separación de paros manuales del operador y registro de estudios finalizados con éxito",
      }
    }
    if (pathname === "/diagnostics/raw-counts") {
      return {
        title: "Diagnóstico CT99 · Conteo Bruto por Código Ermes",
        desc: "Distribución exacta de eventos sin deduplicar con enlace directo al visor forense",
      }
    }
    if (pathname === "/diagnostics/references") {
      return {
        title: "Diagnóstico CT99 · Referencias Técnicas GE",
        desc: "Catálogo oficial GE 5866660-8EN Rev. 30, parámetros temporales y reglas metodológicas",
      }
    }
    if (pathname?.startsWith("/diagnostics")) {
      return {
        title: "Resumen Ejecutivo & Diagnóstico CT99",
        desc: "Auditoría del archivo fuente, indicadores por categoría e incidentes correlacionados",
      }
    }
    if (pathname?.startsWith("/warmup")) {
      return {
        title: "Calentamiento de Tubo RX",
        desc: "Rutinas térmicas de tubo y eventos de omisión",
      }
    }
    if (pathname?.startsWith("/map")) {
      return {
        title: "Mapa Interactivo de Nodos TSM",
        desc: "Topología visual del tomógrafo y buses de comunicación",
      }
    }
    if (pathname?.startsWith("/atrec")) {
      return {
        title: "Bitácora ATREC & Calibraciones",
        desc: "Mantenimiento preventivo y QA del tomógrafo",
      }
    }
    if (pathname?.startsWith("/logs")) {
      return {
        title: "Visor Forense de Registros & Trazabilidad",
        desc: "Filtros en vivo por categoría de alarma, estudio y código Ermes con inspección del registro original",
      }
    }
    if (pathname?.startsWith("/management")) {
      return {
        title: "Panel Gerencial de Dirección",
        desc: "Seguimiento ejecutivo de OT, decisiones pendientes, autoridad delegada y escalaciones (US-28 / US-29)",
      }
    }
    if (pathname?.startsWith("/telemetry")) {
      return {
        title: "Telemetría Buses CAN & DAS",
        desc: "Trazas de jedi_can_at_error.log y das_errors.log",
      }
    }
    if (pathname === "/field/new") {
      return {
        title: "Nueva Orden de Trabajo (OT)",
        desc: "Alta rápida móvil con UUID idempotente, prioridad P1–P4, titular/respaldo y evidencia fotográfica",
      }
    }
    if (pathname === "/field/advances") {
      return {
        title: "Avances Rápidos de Campo (<2 min)",
        desc: "Publicación ágil de pruebas, observaciones, consultas y próxima acción con adjuntos privados",
      }
    }
    if (pathname === "/field/guides") {
      return {
        title: "Biblioteca de Guías Técnicas",
        desc: "Consulta rápida por fabricante, modelo, código Ermes y síntoma clínico-técnico",
      }
    }
    if (pathname?.startsWith("/field/tickets/")) {
      return {
        title: "Detalle de Orden de Trabajo",
        desc: "Línea de tiempo, responsables, evidencias verificadas SHA-256 y avances en campo",
      }
    }
    if (pathname?.startsWith("/field")) {
      return {
        title: "Inicio de Campo · Gestión Unificada de OT",
        desc: "Mis OT, críticas P1, vencidas, consultas pendientes y tickets manuales + automáticos CT/MRI",
      }
    }
    if (pathname?.startsWith("/login")) {
      return {
        title: "Acceso Individual MITF Field Service",
        desc: "Autenticación con credenciales cifradas (bcrypt), sesiones revocables y permisos RBAC",
      }
    }
    if (pathname?.startsWith("/assets")) {
      return {
        title: "Catálogo de Activos & Evidencias Privadas",
        desc: "Inventario de equipos vinculado a telemetría CT/MRI y bóveda de adjuntos con validación SHA-256",
      }
    }
    if (pathname?.startsWith("/access")) {
      return {
        title: "Usuarios, Matriz RBAC (6 Roles) & Auditoría",
        desc: "Gestión de cuentas individuales, sesiones revocables y bitácora inmutable en UTC",
      }
    }
    if (pathname?.startsWith("/snapshots")) {
      return {
        title: "Snapshots & Base de Datos",
        desc: "Auditoría de sincronización y momentos guardados en PostgreSQL",
      }
    }
    if (pathname?.startsWith("/servers")) {
      return {
        title: "Gestión de Servidores SSH & Equipos",
        desc: "Administración de hosts, puertos, credenciales y modalidades médicas",
      }
    }
    return {
      title: currentModalityConfig.name,
      desc: currentModalityConfig.description,
    }
  }

  const headerInfo = getHeaderInfo()

  return (
    <header className="sticky top-0 z-30 w-full max-w-full border-b border-slate-800/80 bg-slate-950/85 backdrop-blur-md pt-[env(safe-area-inset-top)] pl-[env(safe-area-inset-left)] pr-[env(safe-area-inset-right)]">
      <div className="h-14 sm:h-16 w-full max-w-full px-2.5 sm:px-4 lg:px-6 flex items-center justify-between gap-1.5 sm:gap-3">
        {/* Columna Izquierda: Botón Mobile + Título y Descripción con truncado elástico */}
        <div className="flex items-center gap-2 sm:gap-3 min-w-0 flex-1">
          {/* Toggle mobile sidebar */}
          <button
            type="button"
            onClick={() => setMobileMenuOpen(true)}
            className="lg:hidden p-1.5 sm:p-2 rounded-lg text-slate-400 hover:text-slate-100 hover:bg-slate-900 border border-slate-800 shrink-0"
            title="Abrir menú"
            aria-label="Abrir menú"
          >
            <Menu className="h-5 w-5" />
          </button>

          <div className="min-w-0 flex-1">
            <div className="flex items-center gap-1.5 sm:gap-2 min-w-0">
              <h1
                className="text-[13px] sm:text-base lg:text-lg font-bold text-slate-100 truncate min-w-0"
                title={headerInfo.title}
              >
                {headerInfo.title}
              </h1>
              <span
                className={`hidden sm:inline-flex text-[10px] px-2 py-0.5 rounded font-mono font-semibold border shrink-0 ${
                  effectiveModality === "MRI"
                    ? "bg-purple-950/80 text-purple-300 border-purple-800/80"
                    : "bg-cyan-950/80 text-cyan-300 border-cyan-800/80"
                }`}
              >
                {effectiveModality}
              </span>
            </div>
            <p
              className="text-[11px] sm:text-xs text-slate-400 truncate hidden sm:block"
              title={headerInfo.desc}
            >
              {headerInfo.desc}
            </p>
          </div>
        </div>

        {/* Columna Derecha: compacta en iPhone (<640px) y completa en escritorio */}
        <div className="flex items-center gap-1.5 sm:gap-2.5 shrink-0">
          {/* Switcher Rápido de Modalidad en el Header (solo internos con telemetry:read) */}
          {canReadTelemetry && (
            <div className="hidden md:flex items-center bg-slate-900/90 border border-slate-800 rounded-lg p-0.5 shrink-0">
              <button
                type="button"
                onClick={() => handleSwitchModality("CT")}
                className={`flex items-center gap-1.5 px-2.5 py-1 rounded-md text-xs font-semibold transition-all ${
                  effectiveModality === "CT"
                    ? "bg-cyan-600 text-white shadow-sm"
                    : "text-slate-400 hover:text-slate-200"
                }`}
                title="Cambiar a vista de Tomógrafo CT"
              >
                <Activity className="h-3.5 w-3.5" />
                <span>Tomógrafo</span>
              </button>
              <button
                type="button"
                onClick={() => handleSwitchModality("MRI")}
                className={`flex items-center gap-1.5 px-2.5 py-1 rounded-md text-xs font-semibold transition-all ${
                  effectiveModality === "MRI"
                    ? "bg-purple-600 text-white shadow-sm"
                    : "text-slate-400 hover:text-slate-200"
                }`}
                title="Cambiar a vista de Resonador Magnético MRI"
              >
                <Magnet className="h-3.5 w-3.5" />
                <span>Resonador</span>
              </button>
            </div>
          )}

          {/* Indicador de Servidor Activo: compacto (solo punto + icono) en iPhone, completo desde sm */}
          {canReadTelemetry &&
            (canManageAdmin ? (
              <Link
                href="/servers"
                className={`flex items-center gap-1.5 sm:gap-2 text-xs bg-slate-900/90 hover:bg-slate-800/90 border ${statusStyles.borderColor} px-2 sm:px-3 py-1.5 rounded-lg font-mono text-slate-300 transition-colors shadow-sm shrink-0 sm:max-w-[240px] lg:max-w-none`}
                title={`Servidor: ${displayedHost}${displayedPort}${displayedName} (${statusStyles.label}) — Clic para administrar servidores SSH`}
              >
                <span className={`h-2 w-2 rounded-full animate-pulse shrink-0 ${statusStyles.dotColor}`} />
                <span className="hidden xl:inline text-slate-400 shrink-0">Servidor:</span>
                <strong className={`hidden sm:inline ${statusStyles.textColor} font-semibold truncate`}>
                  {displayedHost}
                  {displayedPort}
                </strong>
                <span className="text-slate-400 hidden xl:inline truncate max-w-[120px]">{displayedName}</span>
                <span
                  className={`text-[10px] px-1.5 py-0.5 rounded border hidden md:inline-block font-sans font-semibold shrink-0 ${statusStyles.badgeBg}`}
                >
                  {statusStyles.badgeText}
                </span>
                <Server className="w-3.5 h-3.5 text-slate-400 shrink-0" />
              </Link>
            ) : (
              <div
                className={`hidden sm:flex items-center gap-2 text-xs bg-slate-900/90 border ${statusStyles.borderColor} px-2.5 sm:px-3 py-1.5 rounded-lg font-mono text-slate-300 shadow-sm shrink-0 max-w-[220px] lg:max-w-none`}
                title={`Equipo activo: ${displayedName || currentModalityConfig.name} (${statusStyles.label})`}
              >
                <span className={`h-2 w-2 rounded-full animate-pulse shrink-0 ${statusStyles.dotColor}`} />
                <strong className={`${statusStyles.textColor} font-semibold truncate`}>
                  {currentConfig?.name || currentModalityConfig.defaultModel}
                </strong>
                <span
                  className={`text-[10px] px-1.5 py-0.5 rounded border hidden md:inline-block font-sans font-semibold shrink-0 ${statusStyles.badgeBg}`}
                >
                  {statusStyles.badgeText}
                </span>
              </div>
            ))}

          {/* Bandeja de Notificaciones Internas (US-29) */}
          <NotificationBell />

          {/* Indicador de Sesión Individual / RBAC (US-18) */}
          {isAuthenticated && user ? (
            <div className="flex items-center gap-1 sm:gap-1.5 shrink-0">
              {canManageAdmin ? (
                <Link
                  href="/access"
                  className="flex items-center gap-1.5 text-xs bg-slate-900/90 hover:bg-slate-800/90 border border-slate-700/80 p-1.5 sm:px-2.5 sm:py-1.5 rounded-lg text-slate-200 transition-colors"
                  title={`${user.full_name} (${user.role_label}) — Administrar usuarios, RBAC y auditoría`}
                >
                  <ShieldCheck className="w-4 h-4 sm:w-3.5 sm:h-3.5 text-cyan-400 shrink-0" />
                  <span className="hidden sm:inline font-mono font-semibold max-w-[90px] truncate">
                    {user.username}
                  </span>
                  <span className="hidden xl:inline text-[10px] px-1.5 py-0.5 rounded bg-cyan-950/80 text-cyan-300 border border-cyan-800/60">
                    {user.role}
                  </span>
                </Link>
              ) : (
                <div
                  className="flex items-center gap-1.5 text-xs bg-slate-900/90 border border-slate-800 p-1.5 sm:px-2.5 sm:py-1.5 rounded-lg text-slate-200"
                  title={`${user.full_name} (${user.role_label})`}
                >
                  <ShieldCheck className="w-4 h-4 sm:w-3.5 sm:h-3.5 text-cyan-400 shrink-0" />
                  <span className="hidden sm:inline font-mono font-semibold max-w-[90px] truncate">
                    {user.username}
                  </span>
                  <span className="hidden xl:inline text-[10px] px-1.5 py-0.5 rounded bg-slate-800 text-slate-300 border border-slate-700">
                    {user.role}
                  </span>
                </div>
              )}
              <button
                type="button"
                onClick={() => void handleLogout()}
                className="p-1.5 rounded-lg text-slate-400 hover:text-rose-300 hover:bg-rose-950/50 border border-slate-800 transition-colors shrink-0"
                title="Cerrar sesión (revocar token)"
                aria-label="Cerrar sesión"
              >
                <LogOut className="w-4 h-4" />
              </button>
            </div>
          ) : (
            <Link
              href="/login"
              className="flex items-center gap-1.5 text-xs bg-cyan-600 hover:bg-cyan-500 text-white font-semibold px-2.5 sm:px-3 py-1.5 rounded-lg transition-colors shrink-0"
              title="Iniciar sesión con cuenta individual SIGNA"
            >
              <LogIn className="w-3.5 h-3.5" />
              <span className="hidden sm:inline">Ingresar</span>
            </Link>
          )}
        </div>
      </div>
    </header>
  )
}

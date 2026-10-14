"use client"

import React from "react"
import { usePathname, useRouter } from "next/navigation"
import { useApp } from "@/context/AppContext"
import { Menu, Server, Magnet, Activity } from "lucide-react"
import Link from "next/link"
import { SUPPORTED_MODALITIES } from "@/config/modalities"
import { EquipmentModality } from "@/types"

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
        title: "Visor de Logs Ermes",
        desc: "Inspección de logs y códigos de evento Ermes",
      }
    }
    if (pathname?.startsWith("/telemetry")) {
      return {
        title: "Telemetría Buses CAN & DAS",
        desc: "Trazas de jedi_can_at_error.log y das_errors.log",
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
          <div className="flex items-center gap-2">
            <h1 className="text-base sm:text-lg font-bold text-slate-100">
              {headerInfo.title}
            </h1>
            <span
              className={`text-[10px] px-2 py-0.5 rounded font-mono font-semibold border ${
                effectiveModality === "MRI"
                  ? "bg-purple-950/80 text-purple-300 border-purple-800/80"
                  : "bg-cyan-950/80 text-cyan-300 border-cyan-800/80"
              }`}
            >
              {effectiveModality}
            </span>
          </div>
          <p className="text-xs text-slate-400 hidden sm:block">
            {headerInfo.desc}
          </p>
        </div>
      </div>

      <div className="flex items-center gap-2 sm:gap-3">
        {/* Switcher Rápido de Modalidad en el Header */}
        <div className="hidden md:flex items-center bg-slate-900/90 border border-slate-800 rounded-lg p-0.5">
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
          <span className="text-slate-400 hidden lg:inline">{displayedName}</span>
          <span
            className={`text-[10px] px-1.5 py-0.5 rounded border hidden sm:inline-block font-sans font-semibold ${statusStyles.badgeBg}`}
          >
            {statusStyles.badgeText}
          </span>
          <Server className="w-3.5 h-3.5 text-slate-500 ml-1" />
        </Link>
      </div>
    </header>
  )
}

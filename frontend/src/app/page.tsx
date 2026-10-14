"use client"

import React from "react"
import { HardwareDashboard } from "@/components/HardwareDashboard"
import { MRIOverviewView } from "@/components/mri/MRIOverviewView"
import { useApp } from "@/context/AppContext"
import { Activity, Magnet } from "lucide-react"

export default function HomePage() {
  const { selectedServerId, serverList, activeServer, activeModality, setActiveModality } = useApp()

  const currentConfig = selectedServerId
    ? serverList.find((s) => s.id === selectedServerId) || activeServer
    : activeServer

  const effectiveModality = currentConfig?.modality || activeModality || "CT"

  return (
    <div className="space-y-4">
      {/* Selector Superior Rápido entre Tomógrafo y Resonador */}
      <div className="flex items-center justify-between bg-slate-900/60 p-2 rounded-xl border border-slate-800">
        <div className="flex items-center gap-2">
          <span className="text-xs text-slate-400 font-mono hidden sm:inline ml-1">
            Vista de Equipo:
          </span>
          <button
            type="button"
            onClick={() => setActiveModality("CT")}
            className={`flex items-center gap-2 px-3 py-1.5 rounded-lg text-xs font-semibold transition-all ${
              effectiveModality === "CT"
                ? "bg-cyan-600 text-white shadow-md shadow-cyan-600/20"
                : "text-slate-400 hover:text-slate-200 hover:bg-slate-800/60"
            }`}
          >
            <Activity className="h-3.5 w-3.5" />
            <span>Tomógrafo (CT99)</span>
          </button>
          <button
            type="button"
            onClick={() => setActiveModality("MRI")}
            className={`flex items-center gap-2 px-3 py-1.5 rounded-lg text-xs font-semibold transition-all ${
              effectiveModality === "MRI"
                ? "bg-purple-600 text-white shadow-md shadow-purple-600/20"
                : "text-slate-400 hover:text-slate-200 hover:bg-slate-800/60"
            }`}
          >
            <Magnet className="h-3.5 w-3.5" />
            <span>Resonador (MRI 1.5T)</span>
          </button>
        </div>

        <div className="text-xs font-mono text-slate-400 pr-2 hidden md:block">
          {effectiveModality === "MRI" ? (
            <span className="text-purple-300">GE Healthcare • MRI LX/Mx (12M5)</span>
          ) : (
            <span className="text-cyan-300">GE Healthcare • CT HiSpeed / CT99</span>
          )}
        </div>
      </div>

      {/* Renderizado condicional de la vista según el equipo activo */}
      {effectiveModality === "MRI" ? (
        <MRIOverviewView serverId={selectedServerId} />
      ) : (
        <HardwareDashboard serverId={selectedServerId} />
      )}
    </div>
  )
}

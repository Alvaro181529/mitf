"use client"

import React, { Suspense } from "react"
import { CTDiagnosticsSummary } from "@/components/CTDiagnosticsSummary"
import { useApp } from "@/context/AppContext"

export default function DiagnosticsPage() {
  const { selectedServerId } = useApp()
  return (
    <Suspense
      fallback={
        <div className="p-8 text-center text-sm font-mono text-slate-400">
          Cargando Resumen Ejecutivo CT99...
        </div>
      }
    >
      <CTDiagnosticsSummary serverId={selectedServerId} view="overview" />
    </Suspense>
  )
}

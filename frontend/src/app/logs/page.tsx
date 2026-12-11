"use client"

import React, { Suspense } from "react"
import { LogsViewer } from "@/components/LogsViewer"
import { useApp } from "@/context/AppContext"

export default function LogsPage() {
  const { selectedServerId, autoFillAndNavigateToATREC } = useApp()

  return (
    <Suspense
      fallback={
        <div className="p-8 text-center text-sm font-mono text-slate-400">
          Inicializando Visor Forense de Registros...
        </div>
      }
    >
      <LogsViewer
        serverId={selectedServerId}
        onAutoFillATREC={autoFillAndNavigateToATREC}
      />
    </Suspense>
  )
}

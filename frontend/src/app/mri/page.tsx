"use client"

import React, { Suspense } from "react"
import { MRIDashboard } from "@/components/MRIDashboard"
import { useApp } from "@/context/AppContext"
import { RefreshCw } from "lucide-react"

function MRIPageContent() {
  const { selectedServerId } = useApp()
  return <MRIDashboard serverId={selectedServerId} />
}

export default function MRIPage() {
  return (
    <Suspense
      fallback={
        <div className="flex items-center justify-center min-h-[400px]">
          <div className="flex items-center gap-3 text-purple-400 font-mono text-sm">
            <RefreshCw className="h-5 w-5 animate-spin" />
            <span>Cargando Telemetría del Resonador Magnético...</span>
          </div>
        </div>
      }
    >
      <MRIPageContent />
    </Suspense>
  )
}

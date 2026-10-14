"use client"

import React, { Suspense } from "react"
import { MRIThermalView } from "@/components/mri/MRIThermalView"
import { useApp } from "@/context/AppContext"
import { RefreshCw } from "lucide-react"

function MRIThermalPageContent() {
  const { selectedServerId } = useApp()
  return <MRIThermalView serverId={selectedServerId} />
}

export default function MRIThermalPage() {
  return (
    <Suspense
      fallback={
        <div className="flex items-center justify-center min-h-[400px]">
          <div className="flex items-center gap-3 text-purple-400 font-mono text-sm">
            <RefreshCw className="h-5 w-5 animate-spin" />
            <span>Cargando Telemetría Térmica PCFT...</span>
          </div>
        </div>
      }
    >
      <MRIThermalPageContent />
    </Suspense>
  )
}

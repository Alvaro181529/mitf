"use client"

import React, { Suspense } from "react"
import { MRIServiceView } from "@/components/mri/MRIServiceView"
import { useApp } from "@/context/AppContext"
import { RefreshCw } from "lucide-react"

function MRIServicePageContent() {
  const { selectedServerId } = useApp()
  return <MRIServiceView serverId={selectedServerId} />
}

export default function MRIServicePage() {
  return (
    <Suspense
      fallback={
        <div className="flex items-center justify-center min-h-[400px]">
          <div className="flex items-center gap-3 text-purple-400 font-mono text-sm">
            <RefreshCw className="h-5 w-5 animate-spin" />
            <span>Cargando Auditoría de Servicio Remoto...</span>
          </div>
        </div>
      }
    >
      <MRIServicePageContent />
    </Suspense>
  )
}

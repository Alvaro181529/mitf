"use client"

import React, { Suspense } from "react"
import { MRIEpicView } from "@/components/mri/MRIEpicView"
import { useApp } from "@/context/AppContext"
import { RefreshCw } from "lucide-react"

function MRIEpicPageContent() {
  const { selectedServerId } = useApp()
  return <MRIEpicView serverId={selectedServerId} />
}

export default function MRIEpicPage() {
  return (
    <Suspense
      fallback={
        <div className="flex items-center justify-center min-h-[400px]">
          <div className="flex items-center gap-3 text-purple-400 font-mono text-sm">
            <RefreshCw className="h-5 w-5 animate-spin" />
            <span>Cargando Secuencias y Errores EPIC...</span>
          </div>
        </div>
      }
    >
      <MRIEpicPageContent />
    </Suspense>
  )
}

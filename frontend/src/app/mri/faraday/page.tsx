"use client"

import React, { Suspense } from "react"
import { MRIFaradayView } from "@/components/mri/MRIFaradayView"
import { useApp } from "@/context/AppContext"
import { RefreshCw } from "lucide-react"

function MRIFaradayPageContent() {
  const { selectedServerId } = useApp()
  return <MRIFaradayView serverId={selectedServerId} />
}

export default function MRIFaradayPage() {
  return (
    <Suspense
      fallback={
        <div className="flex items-center justify-center min-h-[400px]">
          <div className="flex items-center gap-3 text-purple-400 font-mono text-sm">
            <RefreshCw className="h-5 w-5 animate-spin" />
            <span>Cargando Monitor de Ruido Faraday...</span>
          </div>
        </div>
      }
    >
      <MRIFaradayPageContent />
    </Suspense>
  )
}

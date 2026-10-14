"use client"

import React, { Suspense } from "react"
import { MRIPrescanView } from "@/components/mri/MRIPrescanView"
import { useApp } from "@/context/AppContext"
import { RefreshCw } from "lucide-react"

function MRIPrescanPageContent() {
  const { selectedServerId } = useApp()
  return <MRIPrescanView serverId={selectedServerId} />
}

export default function MRIPrescanPage() {
  return (
    <Suspense
      fallback={
        <div className="flex items-center justify-center min-h-[400px]">
          <div className="flex items-center gap-3 text-purple-400 font-mono text-sm">
            <RefreshCw className="h-5 w-5 animate-spin" />
            <span>Cargando Prescan y Shimming B0...</span>
          </div>
        </div>
      }
    >
      <MRIPrescanPageContent />
    </Suspense>
  )
}

"use client"

import React, { Suspense } from "react"
import { MRICoilsView } from "@/components/mri/MRICoilsView"
import { useApp } from "@/context/AppContext"
import { RefreshCw } from "lucide-react"

function MRICoilsPageContent() {
  const { selectedServerId } = useApp()
  return <MRICoilsView serverId={selectedServerId} />
}

export default function MRICoilsPage() {
  return (
    <Suspense
      fallback={
        <div className="flex items-center justify-center min-h-[400px]">
          <div className="flex items-center gap-3 text-purple-400 font-mono text-sm">
            <RefreshCw className="h-5 w-5 animate-spin" />
            <span>Cargando Matriz de Bobinas RF...</span>
          </div>
        </div>
      }
    >
      <MRICoilsPageContent />
    </Suspense>
  )
}

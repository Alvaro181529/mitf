"use client"

import React, { Suspense } from "react"
import { MRIAutoTableView } from "@/components/mri/MRIAutoTableView"
import { useApp } from "@/context/AppContext"
import { RefreshCw } from "lucide-react"

function MRIAutoTablePageContent() {
  const { selectedServerId } = useApp()
  return <MRIAutoTableView serverId={selectedServerId} />
}

export default function MRIAutoTablePage() {
  return (
    <Suspense
      fallback={
        <div className="flex items-center justify-center min-h-[400px]">
          <div className="flex items-center gap-3 text-purple-400 font-mono text-sm">
            <RefreshCw className="h-5 w-5 animate-spin" />
            <span>Cargando Telemetría de la Mesa AutoTable...</span>
          </div>
        </div>
      }
    >
      <MRIAutoTablePageContent />
    </Suspense>
  )
}

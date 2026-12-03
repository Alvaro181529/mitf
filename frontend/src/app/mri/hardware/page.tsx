"use client"

import React, { Suspense } from "react"
import { MRIHardwareMagnetView } from "@/components/mri/MRIHardwareMagnetView"
import { useApp } from "@/context/AppContext"
import { RefreshCw } from "lucide-react"

function MRIHardwarePageContent() {
  const { selectedServerId } = useApp()
  return <MRIHardwareMagnetView serverId={selectedServerId} />
}

export default function MRIHardwarePage() {
  return (
    <Suspense
      fallback={
        <div className="flex items-center justify-center min-h-[400px]">
          <div className="flex items-center gap-3 text-purple-400 font-mono text-sm">
            <RefreshCw className="h-5 w-5 animate-spin" />
            <span>Cargando Hardware, Imán 1.5T & Criogenia...</span>
          </div>
        </div>
      }
    >
      <MRIHardwarePageContent />
    </Suspense>
  )
}

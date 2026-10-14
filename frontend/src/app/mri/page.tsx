"use client"

import React, { Suspense } from "react"
import { MRIOverviewView } from "@/components/mri/MRIOverviewView"
import { useApp } from "@/context/AppContext"
import { RefreshCw } from "lucide-react"

function MRIOverviewPageContent() {
  const { selectedServerId } = useApp()
  return <MRIOverviewView serverId={selectedServerId} />
}

export default function MRIPage() {
  return (
    <Suspense
      fallback={
        <div className="flex items-center justify-center min-h-[400px]">
          <div className="flex items-center gap-3 text-purple-400 font-mono text-sm">
            <RefreshCw className="h-5 w-5 animate-spin" />
            <span>Cargando Visión General del Resonador...</span>
          </div>
        </div>
      }
    >
      <MRIOverviewPageContent />
    </Suspense>
  )
}

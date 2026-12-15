"use client"

import React from "react"
import { HardwareDashboard } from "@/components/HardwareDashboard"
import { MRIOverviewView } from "@/components/mri/MRIOverviewView"
import { useApp } from "@/context/AppContext"

export default function HomePage() {
  const { selectedServerId, serverList, activeServer, activeModality } = useApp()

  const currentConfig = selectedServerId
    ? serverList.find((s) => s.id === selectedServerId) || activeServer
    : activeServer

  const effectiveModality = currentConfig?.modality || activeModality || "CT"

  return effectiveModality === "MRI" ? (
    <MRIOverviewView serverId={selectedServerId} />
  ) : (
    <HardwareDashboard serverId={selectedServerId} />
  )
}

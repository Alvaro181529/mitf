"use client"

import React from "react"
import { SnapshotsViewer } from "@/components/SnapshotsViewer"
import { useApp } from "@/context/AppContext"

export default function SnapshotsPage() {
  const { selectedServerId } = useApp()
  return <SnapshotsViewer serverId={selectedServerId} />
}

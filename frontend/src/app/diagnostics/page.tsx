"use client"

import React from "react"
import { CTDiagnosticsSummary } from "@/components/CTDiagnosticsSummary"
import { useApp } from "@/context/AppContext"

export default function DiagnosticsPage() {
  const { selectedServerId } = useApp()
  return <CTDiagnosticsSummary serverId={selectedServerId} />
}

"use client"

import React from "react"
import { MRICrashesView } from "@/components/mri/MRICrashesView"
import { useApp } from "@/context/AppContext"

export default function MRICrashesPage() {
  const { selectedServerId } = useApp()
  return <MRICrashesView serverId={selectedServerId ?? undefined} />
}

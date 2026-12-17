"use client"

import React, { use } from "react"
import { TicketDetailView } from "@/components/field/TicketDetailView"

export default function TicketDetailPage({
  params,
}: {
  params: Promise<{ id: string }>
}) {
  const { id } = use(params)
  const numericId = Number(id)
  return <TicketDetailView ticketId={Number.isFinite(numericId) ? numericId : 0} />
}

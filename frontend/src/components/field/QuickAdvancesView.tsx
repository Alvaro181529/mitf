"use client"

import React, { useState, useEffect, useCallback } from "react"
import Link from "next/link"
import { useAuth } from "@/context/AuthContext"
import {
  WorkOrderRecord,
  InterventionRecord,
  fetchTickets,
  fetchRecentInterventions,
} from "@/lib/fieldServiceApi"
import { formatLocalDateTime } from "@/lib/datetime"
import { InterventionComposer } from "@/components/field/InterventionComposer"
import {
  MessageSquarePlus,
  AlertTriangle,
  Clock,
  ChevronRight,
  Paperclip,
} from "lucide-react"

export function QuickAdvancesView() {
  const { token } = useAuth()
  const [tickets, setTickets] = useState<WorkOrderRecord[]>([])
  const [recent, setRecent] = useState<InterventionRecord[]>([])
  const [selectedTicketId, setSelectedTicketId] = useState<string>("")
  const [error, setError] = useState<string | null>(null)

  const loadData = useCallback(async () => {
    if (!token) return
    try {
      const [tRes, rRes] = await Promise.all([
        fetchTickets(token),
        fetchRecentInterventions(token, 25),
      ])
      const openTickets = (tRes.data || []).filter((t) => t.status !== "cerrada")
      setTickets(openTickets)
      setRecent(rRes.data || [])

      if (typeof window !== "undefined") {
        const sp = new URLSearchParams(window.location.search)
        const qId = sp.get("ticket_id")
        if (qId && openTickets.some((t) => String(t.id) === qId)) {
          setSelectedTicketId(qId)
          return
        }
      }
      setSelectedTicketId((prev) => prev || (openTickets[0] ? String(openTickets[0].id) : ""))
    } catch (err) {
      setError(err instanceof Error ? err.message : "No se pudieron cargar los avances")
    }
  }, [token])

  useEffect(() => {
    let active = true
    const run = async () => {
      if (!active || !token) return
      await loadData()
    }
    void run()
    return () => {
      active = false
    }
  }, [token, loadData])

  const activeTicket = tickets.find((t) => String(t.id) === selectedTicketId) || null

  return (
    <div className="max-w-4xl mx-auto space-y-5">
      {/* Selector de OT activa */}
      <div className="rounded-2xl border border-slate-800 bg-slate-900/80 p-4 sm:p-5 space-y-3">
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <MessageSquarePlus className="w-5 h-5 text-cyan-400" />
            <div>
              <h2 className="text-base font-bold text-slate-100">Bitácora Rápida de Campo (&lt;2 min)</h2>
              <p className="text-xs text-slate-400">
                Selecciona la OT activa y registra tu avance con foto/log, progreso y plazo.
              </p>
            </div>
          </div>
          <span className="hidden sm:inline-flex items-center gap-1 text-[11px] font-mono px-2 py-1 rounded-lg bg-emerald-950/70 text-emerald-300 border border-emerald-800/60">
            <Clock className="w-3.5 h-3.5" /> Meta &lt; 2 min
          </span>
        </div>

        {error && (
          <div className="rounded-xl border border-rose-800/70 bg-rose-950/50 p-3 text-xs text-rose-200 flex items-center gap-2">
            <AlertTriangle className="w-4 h-4 text-rose-400 shrink-0" />
            <span>{error}</span>
          </div>
        )}

        <div>
          <label className="block text-xs font-semibold text-slate-300 mb-1">Orden de Trabajo activa *</label>
          <select
            value={selectedTicketId}
            onChange={(e) => setSelectedTicketId(e.target.value)}
            className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-3 text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
          >
            <option value="">— Selecciona una orden de trabajo —</option>
            {tickets.map((t) => (
              <option key={t.id} value={t.id}>
                {t.code} [{t.priority}] · {t.title} ({t.modality})
              </option>
            ))}
          </select>
        </div>
      </div>

      {/* Compositor reutilizable US-23 */}
      {token && activeTicket ? (
        <InterventionComposer
          token={token}
          ticketId={activeTicket.id}
          assetId={activeTicket.asset_id}
          ticketCode={activeTicket.code}
          onPublished={async () => {
            await loadData()
          }}
        />
      ) : (
        <div className="rounded-2xl border border-slate-800 bg-slate-900/60 p-6 text-center text-xs text-slate-400">
          No hay una OT activa seleccionada. Crea una nueva desde{" "}
          <Link href="/field/new" className="text-cyan-400 underline">
            Nueva OT
          </Link>{" "}
          para comenzar a registrar intervenciones.
        </div>
      )}

      {/* Feed de avances recientes con evidencias */}
      <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-4 sm:p-5 space-y-3">
        <h3 className="text-sm font-bold text-slate-100">Últimos Avances Registrados ({recent.length})</h3>
        {recent.length === 0 ? (
          <p className="text-xs text-slate-500 py-4 text-center">Sin avances publicados todavía.</p>
        ) : (
          <div className="space-y-2.5">
            {recent.map((iv) => (
              <Link
                key={iv.id}
                href={`/field/tickets/${iv.work_order_id}`}
                className="block rounded-xl border border-slate-800 bg-slate-950/60 hover:border-cyan-700/60 p-3.5 transition-colors space-y-1.5"
              >
                <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
                  <div className="flex items-center gap-2">
                    <span className="font-mono font-bold text-cyan-300">
                      {iv.work_order_code || `OT #${iv.work_order_id}`}
                    </span>
                    <span className="uppercase text-[10px] px-1.5 py-0.5 rounded bg-slate-800 text-slate-200 font-semibold">
                      {iv.type}
                    </span>
                    <span className="text-slate-400">{iv.author_name}</span>
                  </div>
                  <span className="text-[11px] font-mono text-slate-500 flex items-center gap-1">
                    {formatLocalDateTime(iv.created_at)}
                    <ChevronRight className="w-3.5 h-3.5" />
                  </span>
                </div>
                <p className="text-xs sm:text-sm text-slate-200">{iv.description}</p>
                {iv.result && (
                  <p className="text-[11px] text-slate-400">
                    <strong>Resultado:</strong> {iv.result}
                  </p>
                )}
                {iv.next_action && (
                  <p className="text-[11px] text-emerald-300">
                    <strong>Próxima acción:</strong> {iv.next_action}
                  </p>
                )}
                {iv.attachments && iv.attachments.length > 0 && (
                  <div className="flex flex-wrap gap-1.5 pt-0.5">
                    {iv.attachments.map((a) => (
                      <span
                        key={a.id}
                        className="inline-flex items-center gap-1 text-[10px] font-mono px-2 py-0.5 rounded bg-cyan-950/70 text-cyan-300 border border-cyan-800/60"
                      >
                        <Paperclip className="w-2.5 h-2.5" /> {a.original_name}
                      </span>
                    ))}
                  </div>
                )}
              </Link>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}

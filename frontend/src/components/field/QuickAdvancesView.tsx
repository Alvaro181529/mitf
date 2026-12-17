"use client"

import React, { useState, useEffect, useCallback } from "react"
import Link from "next/link"
import { useAuth } from "@/context/AuthContext"
import {
  WorkOrderRecord,
  InterventionRecord,
  InterventionType,
  fetchTickets,
  fetchRecentInterventions,
  createIntervention,
  uploadAttachment,
} from "@/lib/fieldServiceApi"
import { formatLocalDateTime } from "@/lib/datetime"
import {
  MessageSquarePlus,
  Send,
  Camera,
  Upload,
  CheckCircle2,
  AlertTriangle,
  Clock,
  ChevronRight,
  Paperclip,
  X,
} from "lucide-react"

const ADVANCE_CHIPS: { value: InterventionType; label: string }[] = [
  { value: "prueba", label: "Prueba" },
  { value: "observacion", label: "Observación" },
  { value: "accion", label: "Acción" },
  { value: "consulta", label: "Consulta" },
  { value: "conclusion", label: "Conclusión" },
]

export function QuickAdvancesView() {
  const { token } = useAuth()
  const [tickets, setTickets] = useState<WorkOrderRecord[]>([])
  const [recent, setRecent] = useState<InterventionRecord[]>([])
  const [selectedTicketId, setSelectedTicketId] = useState<string>("")
  const [ivType, setIvType] = useState<InterventionType>("prueba")
  const [description, setDescription] = useState("")
  const [result, setResult] = useState("")
  const [nextAction, setNextAction] = useState("")
  const [justification, setJustification] = useState("")
  const [file, setFile] = useState<File | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [successMsg, setSuccessMsg] = useState<string | null>(null)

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

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!token || !selectedTicketId || !description.trim()) {
      setError("Selecciona una OT y escribe la descripción del avance.")
      return
    }
    setSubmitting(true)
    setError(null)
    setSuccessMsg(null)
    try {
      const tid = Number(selectedTicketId)
      const res = await createIntervention(token, tid, {
        type: ivType,
        description: description.trim(),
        result: result.trim() || undefined,
        next_action: nextAction.trim() || undefined,
        evidence_justification: justification.trim() || undefined,
      })
      if (file) {
        await uploadAttachment(token, file, {
          work_order_id: tid,
          asset_id: res.work_order.asset_id || undefined,
        })
      }
      setDescription("")
      setResult("")
      setNextAction("")
      setJustification("")
      setFile(null)
      setSuccessMsg(`Avance publicado en ${res.work_order.code} (estado: ${res.work_order.status}).`)
      await loadData()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error registrando avance rápido")
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="max-w-4xl mx-auto space-y-5">
      {/* Formulario de flujo rápido <2 min */}
      <form
        onSubmit={handleSubmit}
        className="rounded-2xl border border-slate-800 bg-slate-900/80 p-4 sm:p-5 space-y-4"
      >
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <MessageSquarePlus className="w-5 h-5 text-cyan-400" />
            <div>
              <h2 className="text-base font-bold text-slate-100">Flujo Rápido de Avance (&lt;2 min)</h2>
              <p className="text-xs text-slate-400">
                Registra prueba, observación o próxima acción sin duplicar datos ya guardados en la OT.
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
        {successMsg && (
          <div className="rounded-xl border border-emerald-800/70 bg-emerald-950/50 p-3 text-xs text-emerald-200 flex items-center gap-2">
            <CheckCircle2 className="w-4 h-4 text-emerald-400 shrink-0" />
            <span>{successMsg}</span>
          </div>
        )}

        <div>
          <label className="block text-xs font-semibold text-slate-300 mb-1">1. Seleccionar OT activa *</label>
          <select
            required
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

        <div className="space-y-1.5">
          <label className="block text-xs font-semibold text-slate-300">2. Tipo de avance *</label>
          <div className="grid grid-cols-3 sm:grid-cols-5 gap-2">
            {ADVANCE_CHIPS.map((c) => (
              <button
                key={c.value}
                type="button"
                onClick={() => setIvType(c.value)}
                className={`py-2.5 px-2 rounded-xl text-xs font-semibold border transition-all active:scale-95 ${
                  ivType === c.value
                    ? "bg-cyan-600 text-white border-cyan-500"
                    : "bg-slate-950/60 text-slate-400 border-slate-800"
                }`}
              >
                {c.label}
              </button>
            ))}
          </div>
        </div>

        <div>
          <label className="block text-xs font-semibold text-slate-300 mb-1">3. Qué hiciste u observaste *</label>
          <textarea
            rows={3}
            required
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            placeholder="Ej. Se revisó conector canal 2 en mesa paciente; continuidad estable en pin 4..."
            className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2.5 text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
          />
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label className="block text-xs text-slate-400 mb-1">Resultado / medición</label>
            <input
              type="text"
              value={result}
              onChange={(e) => setResult(e.target.value)}
              placeholder="Ej. 24.1 VDC estable / Inconcluso"
              className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2.5 text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
            />
          </div>
          <div>
            <label className="block text-xs text-slate-400 mb-1">Próxima acción</label>
            <input
              type="text"
              value={nextAction}
              onChange={(e) => setNextAction(e.target.value)}
              placeholder="Ej. Ejecutar calibración de mesa con Walter"
              className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2.5 text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
            />
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <label className="inline-flex items-center gap-1.5 px-3.5 py-2.5 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 text-xs font-semibold text-slate-100 cursor-pointer">
            <Camera className="w-4 h-4 text-cyan-400" /> Foto directa
            <input
              type="file"
              accept="image/*"
              capture="environment"
              onChange={(e) => setFile(e.target.files?.[0] || null)}
              className="hidden"
            />
          </label>
          <label className="inline-flex items-center gap-1.5 px-3.5 py-2.5 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 text-xs font-semibold text-slate-100 cursor-pointer">
            <Upload className="w-4 h-4 text-emerald-400" /> Adjuntar log
            <input
              type="file"
              onChange={(e) => setFile(e.target.files?.[0] || null)}
              className="hidden"
            />
          </label>
          {file ? (
            <span className="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg bg-cyan-950/80 text-cyan-200 border border-cyan-700/60 text-xs">
              <Paperclip className="w-3.5 h-3.5" /> {file.name}
              <button type="button" onClick={() => setFile(null)}>
                <X className="w-3.5 h-3.5" />
              </button>
            </span>
          ) : (
            <input
              type="text"
              value={justification}
              onChange={(e) => setJustification(e.target.value)}
              placeholder="Justificación si no adjunta foto/log"
              className="flex-1 min-w-[180px] rounded-xl border border-slate-800 bg-slate-950 px-3 py-2.5 text-xs text-slate-300"
            />
          )}
        </div>

        <button
          type="submit"
          disabled={submitting || tickets.length === 0}
          className="w-full flex items-center justify-center gap-2 py-3.5 rounded-xl bg-cyan-600 hover:bg-cyan-500 text-white text-sm font-bold shadow-lg shadow-cyan-600/20 disabled:opacity-50 min-h-[48px]"
        >
          <Send className="w-4 h-4" />
          {submitting ? "Publicando avance..." : "Publicar Avance en la OT"}
        </button>
      </form>

      {/* Feed de avances recientes */}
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
                className="block rounded-xl border border-slate-800 bg-slate-950/60 hover:border-cyan-700/60 p-3.5 transition-colors"
              >
                <div className="flex items-center justify-between gap-2 text-xs">
                  <div className="flex items-center gap-2">
                    <span className="font-mono font-bold text-cyan-300">{iv.work_order_code || `OT #${iv.work_order_id}`}</span>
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
                <p className="text-xs sm:text-sm text-slate-200 mt-1">{iv.description}</p>
                {iv.next_action && (
                  <p className="text-[11px] text-emerald-300 mt-1">Próxima acción: {iv.next_action}</p>
                )}
              </Link>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}

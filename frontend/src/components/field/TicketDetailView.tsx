"use client"

import React, { useState, useEffect, useCallback } from "react"
import Link from "next/link"
import { useAuth } from "@/context/AuthContext"
import {
  WorkOrderRecord,
  InterventionRecord,
  AttachmentRecord,
  InterventionType,
  fetchTicketDetail,
  createIntervention,
  uploadAttachment,
  downloadAttachmentBlob,
} from "@/lib/fieldServiceApi"
import { formatLocalDateTime, formatUTCReference, formatFileSize } from "@/lib/datetime"
import {
  ArrowLeft,
  AlertTriangle,
  CheckCircle2,
  Clock,
  UserCheck,
  Paperclip,
  Download,
  Camera,
  Upload,
  Send,
  Radio,
  RefreshCw,
  FileText,
  X,
} from "lucide-react"

const ADVANCE_TYPES: { value: InterventionType; label: string }[] = [
  { value: "prueba", label: "Prueba" },
  { value: "observacion", label: "Observación" },
  { value: "accion", label: "Acción" },
  { value: "consulta", label: "Consulta" },
  { value: "conclusion", label: "Conclusión" },
]

export function TicketDetailView({ ticketId }: { ticketId: number }) {
  const { token, user, hasPermission } = useAuth()
  const canIntervene = user?.role === "superadmin" || hasPermission("work_orders:intervene")

  const [ticket, setTicket] = useState<WorkOrderRecord | null>(null)
  const [interventions, setInterventions] = useState<InterventionRecord[]>([])
  const [attachments, setAttachments] = useState<AttachmentRecord[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  // Formulario de avance rápido (<2 min)
  const [ivType, setIvType] = useState<InterventionType>("prueba")
  const [description, setDescription] = useState("")
  const [result, setResult] = useState("")
  const [nextAction, setNextAction] = useState("")
  const [justification, setJustification] = useState("")
  const [file, setFile] = useState<File | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [successMsg, setSuccessMsg] = useState<string | null>(null)

  const loadDetail = useCallback(async () => {
    if (!token || !ticketId) return
    setLoading(true)
    setError(null)
    try {
      const res = await fetchTicketDetail(token, ticketId)
      setTicket(res.data)
      setInterventions(res.interventions || [])
      setAttachments(res.attachments || [])
    } catch (err) {
      setError(err instanceof Error ? err.message : "No se pudo cargar la orden de trabajo")
    } finally {
      setLoading(false)
    }
  }, [token, ticketId])

  useEffect(() => {
    let active = true
    const run = async () => {
      if (!active || !token) return
      await loadDetail()
    }
    void run()
    return () => {
      active = false
    }
  }, [token, loadDetail])

  const handlePublishAdvance = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!token || !ticket || !description.trim()) return
    setSubmitting(true)
    setError(null)
    setSuccessMsg(null)
    try {
      await createIntervention(token, ticket.id, {
        type: ivType,
        description: description.trim(),
        result: result.trim() || undefined,
        next_action: nextAction.trim() || undefined,
        evidence_justification: justification.trim() || undefined,
      })
      if (file) {
        await uploadAttachment(token, file, {
          work_order_id: ticket.id,
          asset_id: ticket.asset_id || undefined,
        })
      }
      setDescription("")
      setResult("")
      setNextAction("")
      setJustification("")
      setFile(null)
      setSuccessMsg("Avance registrado y sincronizado en la línea de tiempo.")
      await loadDetail()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error publicando avance")
    } finally {
      setSubmitting(false)
    }
  }

  const handleDownload = async (att: AttachmentRecord) => {
    if (!token) return
    try {
      const { blob } = await downloadAttachmentBlob(token, att.id, false)
      const url = URL.createObjectURL(blob)
      const a = document.createElement("a")
      a.href = url
      a.download = att.original_name
      document.body.appendChild(a)
      a.click()
      a.remove()
      URL.revokeObjectURL(url)
    } catch (err) {
      setError(err instanceof Error ? err.message : "No se pudo descargar la evidencia")
    }
  }

  if (loading && !ticket) {
    return (
      <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-8 text-center text-sm text-slate-400">
        Cargando orden de trabajo...
      </div>
    )
  }

  if (error && !ticket) {
    return (
      <div className="max-w-lg mx-auto rounded-2xl border border-rose-800/70 bg-rose-950/30 p-6 text-center space-y-3">
        <AlertTriangle className="w-8 h-8 text-rose-400 mx-auto" />
        <p className="text-sm text-rose-200">{error}</p>
        <Link
          href="/field"
          className="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-slate-800 text-slate-100 text-xs font-semibold"
        >
          <ArrowLeft className="w-4 h-4" /> Volver a Inicio
        </Link>
      </div>
    )
  }

  if (!ticket) return null

  return (
    <div className="space-y-5">
      <div className="flex items-center justify-between gap-2">
        <Link
          href="/field"
          className="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-400 hover:text-cyan-300"
        >
          <ArrowLeft className="w-4 h-4" /> Volver a Inicio de Campo
        </Link>
        <button
          type="button"
          onClick={() => void loadDetail()}
          className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-xs text-slate-200 border border-slate-700"
        >
          <RefreshCw className={`w-3.5 h-3.5 ${loading ? "animate-spin" : ""}`} /> Refrescar
        </button>
      </div>

      {/* Tarjeta principal de la OT */}
      <div className="rounded-2xl border border-slate-800 bg-slate-900/80 p-4 sm:p-5 space-y-4">
        <div className="flex flex-wrap items-center gap-2">
          <span className="font-mono text-sm font-bold text-cyan-300">{ticket.code}</span>
          <span className="px-2 py-0.5 rounded text-xs font-bold bg-rose-950/70 text-rose-300 border border-rose-700/60">
            {ticket.priority}
          </span>
          <span className="px-2 py-0.5 rounded text-xs font-semibold bg-slate-800 text-slate-200 border border-slate-700">
            Estado: {ticket.status}
          </span>
          <span className="px-2 py-0.5 rounded text-xs font-mono bg-slate-950 text-slate-400 border border-slate-800">
            v{ticket.version}
          </span>
          {ticket.origin !== "manual" && (
            <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded text-xs font-semibold bg-cyan-950/80 text-cyan-300 border border-cyan-700/60">
              <Radio className="w-3 h-3" /> {ticket.origin}
            </span>
          )}
        </div>

        <h1 className="text-lg sm:text-xl font-bold text-slate-100">{ticket.title}</h1>
        {ticket.description && <p className="text-sm text-slate-300 leading-relaxed">{ticket.description}</p>}

        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3 pt-2 border-t border-slate-800/80 text-xs">
          <div className="bg-slate-950/60 rounded-xl p-3 border border-slate-800/80">
            <span className="text-[10px] uppercase text-slate-500 block">Equipo y Sitio</span>
            <p className="font-semibold text-slate-200 mt-0.5">
              {ticket.modality} · {ticket.manufacturer} {ticket.model}
            </p>
            <p className="text-slate-400">{ticket.site}</p>
            {ticket.asset_code && <p className="font-mono text-[11px] text-cyan-300 mt-0.5">{ticket.asset_code}</p>}
          </div>

          <div className="bg-slate-950/60 rounded-xl p-3 border border-slate-800/80">
            <span className="text-[10px] uppercase text-slate-500 flex items-center gap-1">
              <UserCheck className="w-3 h-3 text-cyan-400" /> Responsables
            </span>
            <p className="text-slate-200 mt-0.5">
              <strong>Titular:</strong> {ticket.primary_assignee_name || "Sin asignar"}
            </p>
            <p className="text-slate-400">
              <strong>Respaldo:</strong> {ticket.backup_assignee_name || "—"}
            </p>
          </div>

          <div className="bg-slate-950/60 rounded-xl p-3 border border-slate-800/80">
            <span className="text-[10px] uppercase text-slate-500 flex items-center gap-1">
              <Clock className="w-3 h-3 text-amber-400" /> Fechas (Local / UTC)
            </span>
            <p className="text-slate-200 mt-0.5" title={formatUTCReference(ticket.created_at)}>
              Creada: {formatLocalDateTime(ticket.created_at)}
            </p>
            {ticket.due_at && (
              <p
                className={ticket.is_overdue ? "text-rose-300 font-semibold" : "text-slate-400"}
                title={formatUTCReference(ticket.due_at)}
              >
                Plazo: {formatLocalDateTime(ticket.due_at)}
              </p>
            )}
          </div>

          <div className="bg-slate-950/60 rounded-xl p-3 border border-slate-800/80">
            <span className="text-[10px] uppercase text-slate-500 block">Próxima Acción &amp; Trazabilidad</span>
            <p className="text-emerald-300 mt-0.5">{ticket.next_action || "Definir en próximo avance"}</p>
            {ticket.fault_code && <p className="font-mono text-[11px] text-amber-300 mt-0.5">Cód: {ticket.fault_code}</p>}
            {ticket.source_file && (
              <p className="font-mono text-[10px] text-slate-400 mt-0.5 truncate">
                Origen: {ticket.source_file} {ticket.source_sha256 ? `(${ticket.source_sha256.slice(0, 10)}…)` : ""}
              </p>
            )}
          </div>
        </div>
      </div>

      {error && (
        <div className="rounded-xl border border-rose-800/70 bg-rose-950/60 p-3 text-xs text-rose-200">
          {error}
        </div>
      )}
      {successMsg && (
        <div className="rounded-xl border border-emerald-800/70 bg-emerald-950/60 p-3 text-xs text-emerald-200 flex items-center gap-2">
          <CheckCircle2 className="w-4 h-4 text-emerald-400" />
          <span>{successMsg}</span>
        </div>
      )}

      {/* Formulario integrado de Avance Rápido (<2 min) */}
      {canIntervene && (
        <form
          onSubmit={handlePublishAdvance}
          className="rounded-2xl border border-cyan-900/60 bg-slate-900/80 p-4 sm:p-5 space-y-3"
        >
          <h2 className="text-sm font-bold text-slate-100">Registrar Avance Rápido (&lt;2 min)</h2>
          <div className="flex flex-wrap gap-1.5">
            {ADVANCE_TYPES.map((t) => (
              <button
                key={t.value}
                type="button"
                onClick={() => setIvType(t.value)}
                className={`px-3 py-1.5 rounded-lg text-xs font-semibold border transition-colors ${
                  ivType === t.value
                    ? "bg-cyan-600 text-white border-cyan-500"
                    : "bg-slate-950/70 text-slate-400 border-slate-800 hover:text-slate-200"
                }`}
              >
                {t.label}
              </button>
            ))}
          </div>

          <textarea
            rows={2}
            required
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            placeholder="Describe la prueba, observación, acción o consulta realizada..."
            className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2.5 text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
          />

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
            <input
              type="text"
              value={result}
              onChange={(e) => setResult(e.target.value)}
              placeholder="Resultado obtenido (opcional)"
              className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2 text-xs sm:text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
            />
            <input
              type="text"
              value={nextAction}
              onChange={(e) => setNextAction(e.target.value)}
              placeholder="Próxima acción (actualiza la OT)"
              className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2 text-xs sm:text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
            />
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <label className="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 text-xs font-semibold text-slate-200 cursor-pointer">
              <Camera className="w-4 h-4 text-cyan-400" /> Foto
              <input
                type="file"
                accept="image/*"
                capture="environment"
                onChange={(e) => setFile(e.target.files?.[0] || null)}
                className="hidden"
              />
            </label>
            <label className="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 text-xs font-semibold text-slate-200 cursor-pointer">
              <Upload className="w-4 h-4 text-emerald-400" /> Log / Archivo
              <input
                type="file"
                onChange={(e) => setFile(e.target.files?.[0] || null)}
                className="hidden"
              />
            </label>
            {file ? (
              <span className="inline-flex items-center gap-1 text-xs bg-cyan-950/70 text-cyan-200 border border-cyan-800/60 px-2.5 py-1.5 rounded-lg">
                <Paperclip className="w-3.5 h-3.5" /> {file.name}
                <button type="button" onClick={() => setFile(null)} className="ml-1 hover:text-rose-300">
                  <X className="w-3.5 h-3.5" />
                </button>
              </span>
            ) : (
              <input
                type="text"
                value={justification}
                onChange={(e) => setJustification(e.target.value)}
                placeholder="Justificación si no adjunta evidencia (opcional)"
                className="flex-1 min-w-[180px] rounded-xl border border-slate-800 bg-slate-950 px-3 py-2 text-xs text-slate-300 focus:outline-none focus:border-cyan-500"
              />
            )}
            <button
              type="submit"
              disabled={submitting}
              className="ml-auto inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-cyan-600 hover:bg-cyan-500 text-white text-xs sm:text-sm font-bold disabled:opacity-50"
            >
              <Send className="w-4 h-4" />
              {submitting ? "Publicando..." : "Publicar Avance"}
            </button>
          </div>
        </form>
      )}

      {/* Evidencias privadas vinculadas + Línea de tiempo */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-5">
        {/* Línea de tiempo (2 cols) */}
        <div className="lg:col-span-2 rounded-2xl border border-slate-800 bg-slate-900/70 p-4 sm:p-5 space-y-3">
          <h3 className="text-sm font-bold text-slate-100">
            Línea de Tiempo e Intervenciones ({interventions.length})
          </h3>
          {interventions.length === 0 ? (
            <p className="text-xs text-slate-500 py-4 text-center">
              Aún no se registran avances en esta orden de trabajo.
            </p>
          ) : (
            <div className="space-y-3">
              {interventions.map((iv) => (
                <div key={iv.id} className="rounded-xl border border-slate-800 bg-slate-950/70 p-3.5 space-y-1.5">
                  <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
                    <div className="flex items-center gap-2">
                      <span className="uppercase font-mono text-[10px] font-bold px-2 py-0.5 rounded bg-cyan-950/80 text-cyan-300 border border-cyan-800/60">
                        {iv.type}
                      </span>
                      <strong className="text-slate-200">{iv.author_name || `Usuario #${iv.author_id}`}</strong>
                    </div>
                    <span className="font-mono text-[11px] text-slate-400" title={formatUTCReference(iv.created_at)}>
                      {formatLocalDateTime(iv.created_at)}
                    </span>
                  </div>
                  <p className="text-sm text-slate-200">{iv.description}</p>
                  {iv.result && (
                    <p className="text-xs text-slate-300">
                      <strong className="text-slate-400">Resultado:</strong> {iv.result}
                    </p>
                  )}
                  {iv.next_action && (
                    <p className="text-xs text-emerald-300">
                      <strong>Próxima acción:</strong> {iv.next_action}
                    </p>
                  )}
                  {iv.evidence_justification && (
                    <p className="text-[11px] text-amber-300/90 italic">
                      Sin evidencia: {iv.evidence_justification}
                    </p>
                  )}
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Evidencias privadas (1 col) */}
        <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-4 sm:p-5 space-y-3">
          <h3 className="text-sm font-bold text-slate-100 flex items-center gap-2">
            <Paperclip className="w-4 h-4 text-cyan-400" /> Evidencias ({attachments.length})
          </h3>
          {attachments.length === 0 ? (
            <p className="text-xs text-slate-500 py-4 text-center">Sin archivos adjuntos.</p>
          ) : (
            <div className="space-y-2">
              {attachments.map((att) => (
                <div
                  key={att.id}
                  className="rounded-xl border border-slate-800 bg-slate-950/70 p-3 flex items-center justify-between gap-2"
                >
                  <div className="min-w-0">
                    <div className="flex items-center gap-1.5 text-xs font-semibold text-slate-200 truncate">
                      <FileText className="w-3.5 h-3.5 text-cyan-400 shrink-0" />
                      <span className="truncate">{att.original_name}</span>
                    </div>
                    <p className="text-[10px] font-mono text-slate-400 mt-0.5">
                      {formatFileSize(att.size_bytes)} · SHA {att.sha256.slice(0, 10)}…
                    </p>
                  </div>
                  <button
                    type="button"
                    onClick={() => void handleDownload(att)}
                    className="p-2 rounded-lg bg-slate-800 hover:bg-slate-700 text-cyan-300 shrink-0"
                    title="Descargar evidencia autenticada"
                  >
                    <Download className="w-4 h-4" />
                  </button>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}

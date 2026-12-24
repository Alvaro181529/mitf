"use client"

import React, { useState } from "react"
import {
  AuthUser,
  AttachmentRecord,
  WorkOrderRecord,
  ConsultationRecord,
  OpinionStance,
  createConsultation,
  acknowledgeConsultation,
  submitConsultationOpinion,
  resolveConsultation,
} from "@/lib/fieldServiceApi"
import { formatLocalDateTime, formatUTCReference } from "@/lib/datetime"
import {
  MessageSquareMore,
  Eye,
  CheckCircle2,
  AlertTriangle,
  Scale,
  Plus,
  Send,
  Clock,
  ShieldAlert,
  Paperclip,
  GitBranch,
  CheckCheck,
} from "lucide-react"

interface TicketTechnicalTablePanelProps {
  token: string
  currentUser: AuthUser
  ticket: WorkOrderRecord
  attachments: AttachmentRecord[]
  consultations: ConsultationRecord[]
  internalUsers: AuthUser[]
  canPropose: boolean
  onRefresh: () => Promise<void>
}

const STANCE_OPTIONS: {
  value: OpinionStance
  label: string
  hint: string
  badgeCls: string
}[] = [
  {
    value: "conforme",
    label: "Conforme",
    hint: "Coincide con la propuesta planteada (opinión técnica, no aprobación final)",
    badgeCls: "bg-emerald-950/80 text-emerald-200 border-emerald-700/70",
  },
  {
    value: "discrepancia",
    label: "Discrepancia fundamentada",
    hint: "Requiere argumento técnico obligatorio",
    badgeCls: "bg-rose-950/80 text-rose-200 border-rose-700/70",
  },
  {
    value: "alternativa",
    label: "Propuesta alternativa",
    hint: "Plantea un curso de acción alternativo documentado",
    badgeCls: "bg-amber-950/80 text-amber-200 border-amber-700/70",
  },
  {
    value: "pendiente",
    label: "Pendiente",
    hint: "Requiere datos o pruebas adicionales antes de fijar postura",
    badgeCls: "bg-slate-800 text-slate-300 border-slate-600",
  },
]

function stanceMeta(stance: string) {
  return (
    STANCE_OPTIONS.find((s) => s.value === stance) || {
      value: "pendiente",
      label: "Pendiente",
      hint: "",
      badgeCls: "bg-slate-800 text-slate-300 border-slate-600",
    }
  )
}

export function TicketTechnicalTablePanel({
  token,
  currentUser,
  ticket,
  attachments,
  consultations,
  internalUsers,
  canPropose,
  onRefresh,
}: TicketTechnicalTablePanelProps) {
  const [showCreate, setShowCreate] = useState(false)
  const [question, setQuestion] = useState("")
  const [proposal, setProposal] = useState("")
  const [alternativesText, setAlternativesText] = useState("")
  const [rationale, setRationale] = useState("")
  const [risks, setRisks] = useState("")
  const [dueLocal, setDueLocal] = useState("")
  const [selectedParticipants, setSelectedParticipants] = useState<number[]>([])
  const [selectedEvidenceIds, setSelectedEvidenceIds] = useState<string[]>([])

  const [opinionTargetId, setOpinionTargetId] = useState<number | null>(null)
  const [stance, setStance] = useState<OpinionStance>("conforme")
  const [opinionRationale, setOpinionRationale] = useState("")
  const [alternativeProposal, setAlternativeProposal] = useState("")

  const [resolveTargetId, setResolveTargetId] = useState<number | null>(null)
  const [resolutionNotes, setResolutionNotes] = useState("")
  const [moveToPendingDecision, setMoveToPendingDecision] = useState(true)

  const [busy, setBusy] = useState(false)
  const [errorMsg, setErrorMsg] = useState<string | null>(null)
  const [successMsg, setSuccessMsg] = useState<string | null>(null)

  if (currentUser.role === "externo") {
    return null
  }

  const isClosed = ticket.status === "cerrada"
  const canResolve = canPropose && currentUser.role !== "desarrollo"

  const toggleParticipant = (uid: number) => {
    setSelectedParticipants((prev) =>
      prev.includes(uid) ? prev.filter((id) => id !== uid) : [...prev, uid]
    )
  }

  const toggleEvidence = (aid: string) => {
    setSelectedEvidenceIds((prev) =>
      prev.includes(aid) ? prev.filter((id) => id !== aid) : [...prev, aid]
    )
  }

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault()
    if (question.trim().length < 5) {
      setErrorMsg("La pregunta o problema técnico es obligatorio (mín. 5 caracteres).")
      return
    }
    setBusy(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const alternatives = alternativesText
        .split("\n")
        .map((line) => line.trim())
        .filter(Boolean)
      const dueAtISO = dueLocal ? new Date(dueLocal).toISOString() : undefined

      const res = await createConsultation(token, ticket.id, {
        question: question.trim(),
        proposal: proposal.trim() || undefined,
        alternatives: alternatives.length > 0 ? alternatives : undefined,
        rationale: rationale.trim() || undefined,
        risks: risks.trim() || undefined,
        evidence_attachment_ids: selectedEvidenceIds.length > 0 ? selectedEvidenceIds : undefined,
        participant_user_ids: selectedParticipants.length > 0 ? selectedParticipants : undefined,
        due_at: dueAtISO,
      })
      setSuccessMsg(res.message)
      setQuestion("")
      setProposal("")
      setAlternativesText("")
      setRationale("")
      setRisks("")
      setDueLocal("")
      setSelectedParticipants([])
      setSelectedEvidenceIds([])
      setShowCreate(false)
      await onRefresh()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "No se pudo abrir la consulta técnica")
    } finally {
      setBusy(false)
    }
  }

  const handleAcknowledge = async (consultId: number) => {
    setBusy(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const res = await acknowledgeConsultation(token, consultId)
      setSuccessMsg(res.message)
      await onRefresh()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Error confirmando lectura")
    } finally {
      setBusy(false)
    }
  }

  const handleSubmitOpinion = async (e: React.FormEvent, consultId: number) => {
    e.preventDefault()
    if (stance === "discrepancia" && opinionRationale.trim().length < 5) {
      setErrorMsg("Una discrepancia fundamentada exige explicar el motivo técnico (mín. 5 caracteres).")
      return
    }
    if (
      stance === "alternativa" &&
      alternativeProposal.trim().length < 5 &&
      opinionRationale.trim().length < 5
    ) {
      setErrorMsg("Indique la propuesta alternativa o su fundamento técnico (mín. 5 caracteres).")
      return
    }
    setBusy(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const res = await submitConsultationOpinion(token, consultId, {
        stance,
        rationale: opinionRationale.trim() || undefined,
        alternative_proposal: alternativeProposal.trim() || undefined,
      })
      setSuccessMsg(res.message)
      setOpinionTargetId(null)
      setOpinionRationale("")
      setAlternativeProposal("")
      setStance("conforme")
      await onRefresh()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "No se pudo registrar la opinión")
    } finally {
      setBusy(false)
    }
  }

  const handleResolve = async (e: React.FormEvent, consultId: number) => {
    e.preventDefault()
    if (resolutionNotes.trim().length < 5) {
      setErrorMsg("Debe registrar la resolución visible de la consulta/discrepancias (mín. 5 caracteres).")
      return
    }
    setBusy(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const res = await resolveConsultation(token, consultId, {
        resolution_notes: resolutionNotes.trim(),
        move_to_pending_decision: moveToPendingDecision,
      })
      setSuccessMsg(res.message)
      setResolveTargetId(null)
      setResolutionNotes("")
      await onRefresh()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "No se pudo resolver la consulta")
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="rounded-2xl border border-slate-800 bg-slate-900/75 p-4 sm:p-5 space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="text-sm font-bold text-slate-100 flex items-center gap-2">
            <Scale className="w-4 h-4 text-purple-400" />
            Mesa Técnica — Consultas y Opiniones ({consultations.length})
          </h2>
          <p className="text-xs text-slate-400 mt-0.5">
            US-27 · Confirmación de lectura estrictamente separada de opinión y aprobación (silencio ≠ aprobación).
          </p>
        </div>

        {canPropose && !isClosed && (
          <button
            type="button"
            onClick={() => setShowCreate((v) => !v)}
            className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-purple-600 hover:bg-purple-500 text-white text-xs font-bold transition-colors"
          >
            <Plus className="w-4 h-4" />
            {showCreate ? "Cancelar Consulta" : "Abrir Consulta Técnica"}
          </button>
        )}
      </div>

      {/* Regla explícita AC03 */}
      <div className="rounded-xl border border-purple-800/50 bg-purple-950/25 px-3 py-2 text-[11px] text-purple-200 flex items-center gap-2">
        <ShieldAlert className="w-4 h-4 shrink-0 text-purple-400" />
        <span>
          <strong>Regla SIGNA (AC03):</strong> Confirmar lectura únicamente registra recepción. El silencio o el
          vencimiento del plazo <strong>nunca</strong> equivalen a conformidad ni aprobación.
        </span>
      </div>

      {errorMsg && (
        <div className="rounded-xl border border-rose-800/70 bg-rose-950/60 p-3 text-xs text-rose-200 flex items-center gap-2">
          <AlertTriangle className="w-4 h-4 shrink-0 text-rose-400" />
          <span>{errorMsg}</span>
        </div>
      )}
      {successMsg && (
        <div className="rounded-xl border border-emerald-800/70 bg-emerald-950/60 p-3 text-xs text-emerald-200 flex items-center gap-2">
          <CheckCircle2 className="w-4 h-4 shrink-0 text-emerald-400" />
          <span>{successMsg}</span>
        </div>
      )}

      {/* Formulario para abrir nueva Consulta Técnica */}
      {showCreate && canPropose && (
        <form
          onSubmit={handleCreate}
          className="rounded-xl border border-purple-800/60 bg-slate-950/80 p-4 space-y-3"
        >
          <div>
            <label className="text-xs font-semibold text-slate-300 block mb-1">
              Pregunta o problema a decidir *
            </label>
            <textarea
              required
              rows={2}
              value={question}
              onChange={(e) => setQuestion(e.target.value)}
              placeholder="Ej. ¿Intervenimos el arnés del canal 2 antes de solicitar reemplazo del embrague?"
              className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100 focus:outline-none focus:border-purple-500"
            />
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="text-xs font-semibold text-slate-300 block mb-1">
                Propuesta inicial
              </label>
              <textarea
                rows={2}
                value={proposal}
                onChange={(e) => setProposal(e.target.value)}
                placeholder="Propuesta técnica recomendada..."
                className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100 focus:outline-none focus:border-purple-500"
              />
            </div>
            <div>
              <label className="text-xs font-semibold text-slate-300 block mb-1">
                Alternativas (una por línea)
              </label>
              <textarea
                rows={2}
                value={alternativesText}
                onChange={(e) => setAlternativesText(e.target.value)}
                placeholder={"Alternativa A: Medición de bobina en sitio\nAlternativa B: Reemplazo completo de conjunto"}
                className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100 focus:outline-none focus:border-purple-500"
              />
            </div>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
            <div>
              <label className="text-xs font-semibold text-slate-300 block mb-1">Fundamento técnico</label>
              <input
                type="text"
                value={rationale}
                onChange={(e) => setRationale(e.target.value)}
                placeholder="Basado en logs/mediciones..."
                className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100"
              />
            </div>
            <div>
              <label className="text-xs font-semibold text-slate-300 block mb-1">Riesgos identificados</label>
              <input
                type="text"
                value={risks}
                onChange={(e) => setRisks(e.target.value)}
                placeholder="Parada extendida, impacto clínico..."
                className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100"
              />
            </div>
            <div>
              <label className="text-xs font-semibold text-slate-300 block mb-1">Plazo de respuesta</label>
              <input
                type="datetime-local"
                value={dueLocal}
                onChange={(e) => setDueLocal(e.target.value)}
                className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100"
              />
            </div>
          </div>

          {/* Participantes consultados (por defecto Jhonathan + Walter) */}
          {internalUsers.length > 0 && (
            <div className="space-y-1.5">
              <span className="text-xs font-semibold text-slate-300 block">
                Integrantes consultados (si no marca ninguno, se consulta a Jhonathan y Walter)
              </span>
              <div className="flex flex-wrap gap-2">
                {internalUsers.map((u) => {
                  const active = selectedParticipants.includes(u.id)
                  return (
                    <button
                      key={u.id}
                      type="button"
                      onClick={() => toggleParticipant(u.id)}
                      className={`px-2.5 py-1 rounded-lg text-xs border transition-colors ${
                        active
                          ? "bg-purple-950/80 text-purple-200 border-purple-500"
                          : "bg-slate-900 text-slate-400 border-slate-800 hover:text-slate-200"
                      }`}
                    >
                      {u.full_name} ({u.role})
                    </button>
                  )
                })}
              </div>
            </div>
          )}

          {/* Evidencias opcionales */}
          {attachments.length > 0 && (
            <div className="space-y-1">
              <span className="text-xs font-semibold text-slate-300 block">
                Evidencias vinculadas (opcional — las consultas no se bloquean por falta de foto)
              </span>
              <div className="flex flex-wrap gap-1.5">
                {attachments.map((att) => {
                  const checked = selectedEvidenceIds.includes(att.id)
                  return (
                    <button
                      key={att.id}
                      type="button"
                      onClick={() => toggleEvidence(att.id)}
                      className={`inline-flex items-center gap-1 px-2 py-1 rounded-lg text-[11px] border ${
                        checked
                          ? "bg-cyan-950/80 text-cyan-200 border-cyan-600"
                          : "bg-slate-900 text-slate-400 border-slate-800"
                      }`}
                    >
                      <Paperclip className="w-3 h-3" /> {att.original_name}
                    </button>
                  )
                })}
              </div>
            </div>
          )}

          <div className="flex justify-end gap-2">
            <button
              type="button"
              onClick={() => setShowCreate(false)}
              className="px-3 py-2 rounded-xl bg-slate-800 text-slate-300 text-xs font-semibold"
            >
              Cancelar
            </button>
            <button
              type="submit"
              disabled={busy}
              className="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-purple-600 hover:bg-purple-500 text-white text-xs font-bold disabled:opacity-50"
            >
              <Send className="w-3.5 h-3.5" />
              {busy ? "Abriendo..." : "Abrir Consulta"}
            </button>
          </div>
        </form>
      )}

      {/* Listado de Consultas Técnicas */}
      {consultations.length === 0 ? (
        <p className="text-xs text-slate-500 py-2">
          Aún no existen consultas técnicas registradas en esta orden de trabajo.
        </p>
      ) : (
        <div className="space-y-4">
          {consultations.map((c) => {
            const myPart = c.participants.find((p) => p.user_id === currentUser.id)
            const isOpen = c.status === "open"

            return (
              <div
                key={c.id}
                className="rounded-xl border border-slate-800 bg-slate-950/75 p-4 space-y-3"
              >
                <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="font-mono text-[11px] font-bold text-purple-300">
                      CONSULTA #{c.id}
                    </span>
                    <span
                      className={`px-2 py-0.5 rounded text-[10px] font-bold border ${
                        isOpen
                          ? "bg-purple-950/80 text-purple-200 border-purple-700/70"
                          : "bg-emerald-950/80 text-emerald-200 border-emerald-700/70"
                      }`}
                    >
                      {isOpen ? "Abierta" : "Resuelta"}
                    </span>
                    {c.summary.is_expired && (
                      <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-rose-950/80 text-rose-200 border border-rose-700/70">
                        PLAZO VENCIDO (Silencio ≠ Aprobación)
                      </span>
                    )}
                    {c.summary.has_discrepancy && (
                      <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-amber-950/80 text-amber-200 border border-amber-700/70">
                        CON DISCREPANCIA / ALTERNATIVA
                      </span>
                    )}
                  </div>
                  <span className="text-[11px] text-slate-400" title={formatUTCReference(c.created_at)}>
                    Por <strong>{c.created_by_name}</strong> · {formatLocalDateTime(c.created_at)}
                  </span>
                </div>

                <div className="space-y-1.5 text-xs">
                  <p className="text-sm font-semibold text-slate-100">{c.question}</p>
                  {c.proposal && (
                    <p className="text-slate-300">
                      <strong className="text-purple-300">Propuesta:</strong> {c.proposal}
                    </p>
                  )}
                  {c.alternatives && c.alternatives.length > 0 && (
                    <div className="text-slate-300">
                      <strong className="text-slate-400">Alternativas:</strong>
                      <ul className="list-disc list-inside mt-0.5 space-y-0.5 text-slate-300">
                        {c.alternatives.map((alt, idx) => (
                          <li key={idx}>{alt}</li>
                        ))}
                      </ul>
                    </div>
                  )}
                  {c.rationale && (
                    <p className="text-slate-300">
                      <strong className="text-slate-400">Fundamento:</strong> {c.rationale}
                    </p>
                  )}
                  {c.risks && (
                    <p className="text-amber-200/90">
                      <strong className="text-amber-400">Riesgos:</strong> {c.risks}
                    </p>
                  )}
                  {c.due_at && (
                    <p className="text-[11px] text-slate-400 flex items-center gap-1" title={formatUTCReference(c.due_at)}>
                      <Clock className="w-3.5 h-3.5 text-amber-400" />
                      Plazo de respuesta: {formatLocalDateTime(c.due_at)}
                    </p>
                  )}
                </div>

                {/* Matriz de Participantes: Lectura SEPARADA de Opinión */}
                <div className="rounded-lg border border-slate-800 bg-slate-900/60 p-3 space-y-2">
                  <div className="flex flex-wrap items-center justify-between gap-2 text-[11px] text-slate-400">
                    <span className="font-semibold text-slate-200">
                      Estado por integrante (Lectura {c.summary.acknowledged_count}/{c.summary.total_participants} ·
                      Conformes {c.summary.conforme_count} · Discrepancias {c.summary.discrepancia_count} ·
                      Alternativas {c.summary.alternativa_count} · Pendientes {c.summary.pending_count})
                    </span>
                  </div>
                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
                    {c.participants.map((p) => {
                      const sm = stanceMeta(p.latest_stance)
                      return (
                        <div
                          key={p.id}
                          className="rounded-lg border border-slate-800 bg-slate-950/70 px-2.5 py-2 flex items-center justify-between gap-2 text-xs"
                        >
                          <div className="min-w-0">
                            <p className="font-semibold text-slate-200 truncate">
                              {p.user_name || `Usuario #${p.user_id}`}
                            </p>
                            <p className="text-[10px] text-slate-400">
                              {p.acknowledged_at
                                ? `Leído: ${formatLocalDateTime(p.acknowledged_at)}`
                                : "Sin confirmación de lectura"}
                            </p>
                          </div>
                          <span className={`px-2 py-0.5 rounded text-[10px] font-bold border shrink-0 ${sm.badgeCls}`}>
                            {sm.label}
                          </span>
                        </div>
                      )
                    })}
                  </div>
                </div>

                {/* Historial inmutable de Opiniones Individuales */}
                {c.opinions.length > 0 && (
                  <div className="space-y-1.5">
                    <span className="text-[11px] font-semibold text-slate-400 uppercase tracking-wide">
                      Opiniones registradas ({c.opinions.length})
                    </span>
                    {c.opinions.map((op) => {
                      const sm = stanceMeta(op.stance)
                      return (
                        <div
                          key={op.id}
                          className="rounded-lg border border-slate-800 bg-slate-900/70 p-2.5 text-xs space-y-1"
                        >
                          <div className="flex flex-wrap items-center justify-between gap-2">
                            <div className="flex items-center gap-2">
                              <strong className="text-slate-200">{op.author_name}</strong>
                              <span className={`px-1.5 py-0.5 rounded text-[10px] font-bold border ${sm.badgeCls}`}>
                                {sm.label}
                              </span>
                            </div>
                            <span className="text-[10px] font-mono text-slate-500">
                              {formatLocalDateTime(op.created_at)}
                            </span>
                          </div>
                          {op.rationale && <p className="text-slate-300">{op.rationale}</p>}
                          {op.alternative_proposal && (
                            <p className="text-amber-200 flex items-start gap-1">
                              <GitBranch className="w-3.5 h-3.5 shrink-0 mt-0.5 text-amber-400" />
                              <span>
                                <strong>Propuesta alternativa:</strong> {op.alternative_proposal}
                              </span>
                            </p>
                          )}
                        </div>
                      )
                    })}
                  </div>
                )}

                {/* Resolución visible */}
                {c.resolution_notes && (
                  <div className="rounded-lg border border-emerald-800/60 bg-emerald-950/30 p-3 text-xs text-emerald-100 space-y-1">
                    <div className="flex items-center justify-between text-[11px] text-emerald-300">
                      <strong className="flex items-center gap-1">
                        <CheckCheck className="w-3.5 h-3.5" /> Resolución visible — {c.resolved_by_name}
                      </strong>
                      {c.resolved_at && <span className="font-mono">{formatLocalDateTime(c.resolved_at)}</span>}
                    </div>
                    <p>{c.resolution_notes}</p>
                  </div>
                )}

                {/* Botonera de Acciones */}
                {isOpen && (
                  <div className="flex flex-wrap items-center gap-2 pt-1">
                    {(!myPart || !myPart.acknowledged_at) && (
                      <button
                        type="button"
                        disabled={busy}
                        onClick={() => void handleAcknowledge(c.id)}
                        className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 text-xs font-semibold"
                      >
                        <Eye className="w-3.5 h-3.5 text-cyan-400" /> Confirmar Lectura (sin aprobar)
                      </button>
                    )}

                    <button
                      type="button"
                      disabled={busy}
                      onClick={() => {
                        setOpinionTargetId(opinionTargetId === c.id ? null : c.id)
                        setResolveTargetId(null)
                      }}
                      className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-purple-700 hover:bg-purple-600 text-white text-xs font-bold"
                    >
                      <MessageSquareMore className="w-3.5 h-3.5" /> Emitir Opinión
                    </button>

                    {canResolve && (
                      <button
                        type="button"
                        disabled={busy}
                        onClick={() => {
                          setResolveTargetId(resolveTargetId === c.id ? null : c.id)
                          setOpinionTargetId(null)
                        }}
                        className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-emerald-900/80 hover:bg-emerald-800 text-emerald-100 border border-emerald-700/70 text-xs font-semibold"
                      >
                        <CheckCheck className="w-3.5 h-3.5" /> Resolver Discrepancias
                      </button>
                    )}
                  </div>
                )}

                {/* Formulario inline de Opinión Individual */}
                {opinionTargetId === c.id && isOpen && (
                  <form
                    onSubmit={(e) => void handleSubmitOpinion(e, c.id)}
                    className="rounded-lg border border-purple-800/60 bg-slate-900/90 p-3 space-y-2.5"
                  >
                    <div className="grid grid-cols-2 sm:grid-cols-4 gap-1.5">
                      {STANCE_OPTIONS.map((opt) => (
                        <button
                          key={opt.value}
                          type="button"
                          onClick={() => setStance(opt.value)}
                          className={`px-2 py-2 rounded-lg text-xs font-bold border transition-colors ${
                            stance === opt.value
                              ? opt.badgeCls
                              : "bg-slate-950 text-slate-400 border-slate-800 hover:text-slate-200"
                          }`}
                        >
                          {opt.label}
                        </button>
                      ))}
                    </div>

                    <textarea
                      rows={2}
                      value={opinionRationale}
                      onChange={(e) => setOpinionRationale(e.target.value)}
                      placeholder={
                        stance === "discrepancia"
                          ? "Fundamento obligatorio de tu discrepancia técnica *"
                          : "Comentario técnico o fundamento..."
                      }
                      className="w-full rounded-lg border border-slate-700 bg-slate-950 px-2.5 py-2 text-xs text-slate-100"
                    />

                    {stance === "alternativa" && (
                      <input
                        type="text"
                        value={alternativeProposal}
                        onChange={(e) => setAlternativeProposal(e.target.value)}
                        placeholder="Describe la propuesta técnica alternativa *"
                        className="w-full rounded-lg border border-amber-700/70 bg-slate-950 px-2.5 py-2 text-xs text-slate-100"
                      />
                    )}

                    <div className="flex justify-end gap-2">
                      <button
                        type="button"
                        onClick={() => setOpinionTargetId(null)}
                        className="px-2.5 py-1 rounded-lg bg-slate-800 text-slate-300 text-xs"
                      >
                        Cancelar
                      </button>
                      <button
                        type="submit"
                        disabled={busy}
                        className="px-3.5 py-1.5 rounded-lg bg-purple-600 hover:bg-purple-500 text-white text-xs font-bold"
                      >
                        Guardar Opinión
                      </button>
                    </div>
                  </form>
                )}

                {/* Formulario inline de Resolución de Discrepancias */}
                {resolveTargetId === c.id && isOpen && canResolve && (
                  <form
                    onSubmit={(e) => void handleResolve(e, c.id)}
                    className="rounded-lg border border-emerald-800/60 bg-slate-900/90 p-3 space-y-2.5"
                  >
                    <textarea
                      required
                      rows={2}
                      value={resolutionNotes}
                      onChange={(e) => setResolutionNotes(e.target.value)}
                      placeholder="Resumen de resolución visible para todos los integrantes (cómo se resolvieron discrepancias/alternativas)..."
                      className="w-full rounded-lg border border-slate-700 bg-slate-950 px-2.5 py-2 text-xs text-slate-100"
                    />
                    <label className="flex items-center gap-2 text-xs text-slate-300 cursor-pointer">
                      <input
                        type="checkbox"
                        checked={moveToPendingDecision}
                        onChange={(e) => setMoveToPendingDecision(e.target.checked)}
                        className="rounded border-slate-600 accent-emerald-500"
                      />
                      Pasar la OT a estado &quot;Pendiente de decisión&quot;
                    </label>
                    <div className="flex justify-end gap-2">
                      <button
                        type="button"
                        onClick={() => setResolveTargetId(null)}
                        className="px-2.5 py-1 rounded-lg bg-slate-800 text-slate-300 text-xs"
                      >
                        Cancelar
                      </button>
                      <button
                        type="submit"
                        disabled={busy}
                        className="px-3.5 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-bold"
                      >
                        Confirmar Resolución
                      </button>
                    </div>
                  </form>
                )}
              </div>
            )
          })}
        </div>
      )}
    </div>
  )
}

"use client"

import React, { useState } from "react"
import {
  AuthUser,
  AttachmentRecord,
  WorkOrderRecord,
  WorkOrderEscalationRecord,
  TicketSLAStatus,
  createEscalation,
  acknowledgeEscalation,
  respondEscalation,
  suspendEscalation,
} from "@/lib/fieldServiceApi"
import { formatLocalDateTime, formatFileSize } from "@/lib/datetime"
import {
  ArrowUpRight,
  Clock,
  ShieldAlert,
  CheckCircle2,
  PauseCircle,
  Send,
  Lock,
  AlertTriangle,
  Paperclip,
  MessageSquareReply,
} from "lucide-react"

interface TicketEscalationPanelProps {
  token: string
  currentUser: AuthUser
  ticket: WorkOrderRecord
  attachments: AttachmentRecord[]
  escalations: WorkOrderEscalationRecord[]
  slaStatus: TicketSLAStatus | null
  canEscalate: boolean
  onRefresh: () => Promise<void>
}

function formatDurationMinutes(mins: number): string {
  if (mins < 60) return `${mins} min`
  const h = Math.floor(mins / 60)
  const m = mins % 60
  return m > 0 ? `${h}h ${m}m` : `${h}h`
}

function escalationStatusBadge(status: string): { label: string; cls: string } {
  switch (status) {
    case "open":
      return { label: "Abierto", cls: "bg-rose-950/80 text-rose-200 border-rose-700/70" }
    case "acknowledged":
      return { label: "Recibido", cls: "bg-amber-950/80 text-amber-200 border-amber-700/70" }
    case "responded":
      return { label: "Respondido", cls: "bg-emerald-950/80 text-emerald-200 border-emerald-700/70" }
    case "suspended":
      return { label: "Temporizador Suspendido", cls: "bg-slate-800 text-slate-300 border-slate-600" }
    default:
      return { label: status, cls: "bg-slate-900 text-slate-300 border-slate-700" }
  }
}

export function TicketEscalationPanel({
  token,
  currentUser,
  ticket,
  attachments,
  escalations,
  slaStatus,
  canEscalate,
  onRefresh,
}: TicketEscalationPanelProps) {
  const [showForm, setShowForm] = useState(false)
  const [level, setLevel] = useState<"nivel2" | "externo">("nivel2")
  const [reason, setReason] = useState("")
  const [previousTests, setPreviousTests] = useState("")
  const [question, setQuestion] = useState("")
  const [selectedSharedIds, setSelectedSharedIds] = useState<string[]>([])

  const [respondingId, setRespondingId] = useState<number | null>(null)
  const [responseText, setResponseText] = useState("")
  const [recommendedNextAction, setRecommendedNextAction] = useState("")

  const [suspendingId, setSuspendingId] = useState<number | null>(null)
  const [suspensionReason, setSuspensionReason] = useState("")

  const [busy, setBusy] = useState(false)
  const [errorMsg, setErrorMsg] = useState<string | null>(null)
  const [successMsg, setSuccessMsg] = useState<string | null>(null)

  const isAdmin = currentUser.role === "superadmin" || currentUser.role === "direccion"
  const isClosed = ticket.status === "cerrada"

  const toggleSharedAttachment = (attId: string) => {
    setSelectedSharedIds((prev) =>
      prev.includes(attId) ? prev.filter((id) => id !== attId) : [...prev, attId]
    )
  }

  const handleCreateEscalation = async (e: React.FormEvent) => {
    e.preventDefault()
    if (reason.trim().length < 5) {
      setErrorMsg("Indique el motivo del escalamiento (mínimo 5 caracteres).")
      return
    }
    setBusy(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const res = await createEscalation(token, ticket.id, {
        level,
        reason: reason.trim(),
        previous_tests_summary: previousTests.trim() || undefined,
        question: question.trim() || undefined,
        shared_attachment_ids: level === "externo" ? selectedSharedIds : undefined,
      })
      setSuccessMsg(res.message)
      setReason("")
      setPreviousTests("")
      setQuestion("")
      setSelectedSharedIds([])
      setShowForm(false)
      await onRefresh()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "No se pudo crear el escalamiento")
    } finally {
      setBusy(false)
    }
  }

  const handleAcknowledge = async (escId: number) => {
    setBusy(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const res = await acknowledgeEscalation(token, ticket.id, escId)
      setSuccessMsg(res.message)
      await onRefresh()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Error confirmando recepción")
    } finally {
      setBusy(false)
    }
  }

  const handleRespond = async (e: React.FormEvent, escId: number) => {
    e.preventDefault()
    if (responseText.trim().length < 5) {
      setErrorMsg("La respuesta técnica debe tener al menos 5 caracteres.")
      return
    }
    setBusy(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const res = await respondEscalation(token, ticket.id, escId, {
        response_text: responseText.trim(),
        recommended_next_action: recommendedNextAction.trim() || undefined,
      })
      setSuccessMsg(res.message)
      setRespondingId(null)
      setResponseText("")
      setRecommendedNextAction("")
      await onRefresh()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Error enviando respuesta técnica")
    } finally {
      setBusy(false)
    }
  }

  const handleSuspend = async (e: React.FormEvent, escId: number) => {
    e.preventDefault()
    if (suspensionReason.trim().length < 5) {
      setErrorMsg("El motivo de suspensión es obligatorio (mín. 5 caracteres).")
      return
    }
    setBusy(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const res = await suspendEscalation(token, ticket.id, escId, suspensionReason.trim())
      setSuccessMsg(res.message)
      setSuspendingId(null)
      setSuspensionReason("")
      await onRefresh()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Error suspendiendo temporizador")
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="rounded-2xl border border-slate-800 bg-slate-900/75 p-4 sm:p-5 space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="text-sm font-bold text-slate-100 flex items-center gap-2">
            <ArrowUpRight className="w-4 h-4 text-orange-400" />
            Escalamiento Técnico (Nivel 2 / SERVITRONIC) y Temporizador {ticket.priority}
          </h2>
          <p className="text-xs text-slate-400 mt-0.5">
            US-26 · Metas configurables sin alertas duplicadas y compartición estricta de evidencias (AC04 / AC07).
          </p>
        </div>

        {canEscalate && !isClosed && (
          <button
            type="button"
            onClick={() => setShowForm((v) => !v)}
            className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-orange-600 hover:bg-orange-500 text-white text-xs font-bold transition-colors"
          >
            <ArrowUpRight className="w-4 h-4" />
            {showForm ? "Cancelar Escalamiento" : "Escalar Caso"}
          </button>
        )}
      </div>

      {/* Semáforo de Temporizador P1–P4 */}
      {slaStatus && (
        <div
          className={`rounded-xl border p-3 text-xs flex flex-wrap items-center justify-between gap-2 ${
            slaStatus.timer_suspended
              ? "border-slate-700 bg-slate-950/70 text-slate-300"
              : slaStatus.escalation_breached
              ? "border-rose-700/80 bg-rose-950/40 text-rose-200"
              : slaStatus.response_breached
              ? "border-amber-700/80 bg-amber-950/40 text-amber-200"
              : "border-emerald-800/60 bg-emerald-950/25 text-emerald-200"
          }`}
        >
          <div className="flex items-center gap-2">
            <Clock className="w-4 h-4 shrink-0" />
            <div>
              <span className="font-bold">
                Meta {slaStatus.priority}: Respuesta {formatDurationMinutes(slaStatus.response_target_minutes)} · Escalamiento{" "}
                {formatDurationMinutes(slaStatus.escalation_target_minutes)}
              </span>
              <span className="block text-[11px] opacity-85">
                Sin avance hace {formatDurationMinutes(slaStatus.minutes_since_last_activity)} (creada hace{" "}
                {formatDurationMinutes(slaStatus.minutes_since_created)})
              </span>
            </div>
          </div>
          <div className="flex items-center gap-2">
            {slaStatus.timer_suspended ? (
              <span className="px-2 py-0.5 rounded bg-slate-800 text-slate-200 font-semibold">
                Suspendido: {slaStatus.suspension_reason}
              </span>
            ) : slaStatus.escalation_breached ? (
              <span className="px-2 py-0.5 rounded bg-rose-900/80 text-rose-100 font-bold">
                UMBRAL SIN AVANCE SUPERADO
              </span>
            ) : slaStatus.response_breached ? (
              <span className="px-2 py-0.5 rounded bg-amber-900/80 text-amber-100 font-bold">
                RESPUESTA INICIAL VENCIDA
              </span>
            ) : (
              <span className="px-2 py-0.5 rounded bg-emerald-900/60 text-emerald-200 font-semibold">
                Dentro de meta
              </span>
            )}
          </div>
        </div>
      )}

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

      {/* Formulario de Escalamiento Manual */}
      {showForm && canEscalate && (
        <form
          onSubmit={handleCreateEscalation}
          className="rounded-xl border border-orange-800/60 bg-slate-950/80 p-4 space-y-3"
        >
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
            <button
              type="button"
              onClick={() => setLevel("nivel2")}
              className={`p-3 rounded-xl border text-left transition-colors ${
                level === "nivel2"
                  ? "border-purple-500 bg-purple-950/40 text-purple-100"
                  : "border-slate-800 bg-slate-900 text-slate-400"
              }`}
            >
              <span className="text-xs font-bold block">Nivel 2 — Daniel (GE / Philips)</span>
              <span className="text-[11px] opacity-80">Revisión técnica avanzada y recomendación en OT</span>
            </button>

            <button
              type="button"
              onClick={() => setLevel("externo")}
              className={`p-3 rounded-xl border text-left transition-colors ${
                level === "externo"
                  ? "border-rose-500 bg-rose-950/40 text-rose-100"
                  : "border-slate-800 bg-slate-900 text-slate-400"
              }`}
            >
              <span className="text-xs font-bold block">Externo — SERVITRONIC (Acceso Mínimo)</span>
              <span className="text-[11px] opacity-80">Solo ve esta OT y las evidencias marcadas abajo</span>
            </button>
          </div>

          <div>
            <label className="text-xs font-semibold text-slate-300 block mb-1">
              Motivo del escalamiento *
            </label>
            <textarea
              required
              rows={2}
              value={reason}
              onChange={(e) => setReason(e.target.value)}
              placeholder="Ej. Falla recurrente 260133189 en Filtro B tras calibración en campo..."
              className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100 focus:outline-none focus:border-orange-500"
            />
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="text-xs font-semibold text-slate-300 block mb-1">
                Pruebas previas realizadas
              </label>
              <input
                type="text"
                value={previousTests}
                onChange={(e) => setPreviousTests(e.target.value)}
                placeholder="Mediciones, logs capturados, reinicios..."
                className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100 focus:outline-none focus:border-orange-500"
              />
            </div>
            <div>
              <label className="text-xs font-semibold text-slate-300 block mb-1">
                Consulta puntual al especialista
              </label>
              <input
                type="text"
                value={question}
                onChange={(e) => setQuestion(e.target.value)}
                placeholder="¿Confirmamos cambio de tarjeta o prueba adicional?"
                className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100 focus:outline-none focus:border-orange-500"
              />
            </div>
          </div>

          {/* AC07: Selección explícita de evidencias cuando se escala a SERVITRONIC */}
          {level === "externo" && (
            <div className="rounded-xl border border-rose-800/60 bg-rose-950/20 p-3 space-y-2">
              <div className="flex items-start gap-2 text-xs text-rose-200">
                <Lock className="w-4 h-4 shrink-0 text-rose-400 mt-0.5" />
                <div>
                  <strong>Control AC07 — Evidencias autorizadas para SERVITRONIC:</strong>
                  <p className="text-[11px] text-rose-200/80">
                    Marque únicamente los archivos sin datos de pacientes. Las evidencias no marcadas seguirán
                    bloqueadas con <code>403 Forbidden</code> para cuentas externas.
                  </p>
                </div>
              </div>
              {attachments.length === 0 ? (
                <p className="text-[11px] text-slate-400 italic">
                  Esta OT aún no tiene adjuntos cargados.
                </p>
              ) : (
                <div className="space-y-1.5 max-h-40 overflow-y-auto pr-1">
                  {attachments.map((att) => {
                    const checked = selectedSharedIds.includes(att.id) || att.shared_with_external
                    return (
                      <label
                        key={att.id}
                        className="flex items-center justify-between gap-2 rounded-lg border border-slate-800 bg-slate-900/80 px-2.5 py-2 text-xs cursor-pointer hover:border-slate-700"
                      >
                        <span className="flex items-center gap-2 min-w-0">
                          <input
                            type="checkbox"
                            checked={checked}
                            disabled={att.shared_with_external}
                            onChange={() => toggleSharedAttachment(att.id)}
                            className="rounded border-slate-600 accent-rose-500"
                          />
                          <Paperclip className="w-3.5 h-3.5 text-slate-400 shrink-0" />
                          <span className="truncate text-slate-200">{att.original_name}</span>
                        </span>
                        <span className="text-[10px] font-mono text-slate-400 shrink-0">
                          {formatFileSize(att.size_bytes)}
                          {att.shared_with_external ? " · ya compartido" : ""}
                        </span>
                      </label>
                    )
                  })}
                </div>
              )}
            </div>
          )}

          <div className="flex justify-end gap-2">
            <button
              type="button"
              onClick={() => setShowForm(false)}
              className="px-3 py-2 rounded-xl bg-slate-800 text-slate-300 text-xs font-semibold"
            >
              Cancelar
            </button>
            <button
              type="submit"
              disabled={busy}
              className="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-orange-600 hover:bg-orange-500 text-white text-xs font-bold disabled:opacity-50"
            >
              <Send className="w-3.5 h-3.5" />
              {busy ? "Escalando..." : "Confirmar Escalamiento"}
            </button>
          </div>
        </form>
      )}

      {/* Lista de Escalamientos Registrados */}
      {escalations.length === 0 ? (
        <p className="text-xs text-slate-500 py-2">
          No hay escalamientos activos ni históricos para esta orden de trabajo.
        </p>
      ) : (
        <div className="space-y-3">
          {escalations.map((esc) => {
            const badge = escalationStatusBadge(esc.status)
            const isTarget = esc.target_user_id === currentUser.id
            const canReply = (isTarget || isAdmin) && esc.status !== "responded"

            return (
              <div
                key={esc.id}
                className="rounded-xl border border-slate-800 bg-slate-950/70 p-3.5 space-y-2.5"
              >
                <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="px-2 py-0.5 rounded font-mono text-[10px] font-bold uppercase bg-orange-950/80 text-orange-200 border border-orange-700/60">
                      {esc.level === "externo" ? "Externo · SERVITRONIC" : "Nivel 2 · Daniel"}
                    </span>
                    <span className={`px-2 py-0.5 rounded text-[10px] font-semibold border ${badge.cls}`}>
                      {badge.label}
                    </span>
                    {esc.trigger_type !== "manual" && (
                      <span className="px-2 py-0.5 rounded text-[10px] font-mono bg-rose-950/70 text-rose-300 border border-rose-800/60">
                        AUTO SLA
                      </span>
                    )}
                    <span className="text-slate-300 font-semibold">
                      → {esc.target_user_name || `Usuario #${esc.target_user_id}`}
                    </span>
                  </div>
                  <span className="text-[11px] font-mono text-slate-500">
                    {formatLocalDateTime(esc.created_at)}
                  </span>
                </div>

                <p className="text-xs text-slate-200">
                  <strong className="text-slate-400">Motivo:</strong> {esc.reason}
                </p>
                {esc.previous_tests_summary && (
                  <p className="text-xs text-slate-300">
                    <strong className="text-slate-400">Pruebas previas:</strong> {esc.previous_tests_summary}
                  </p>
                )}
                {esc.question && (
                  <p className="text-xs text-cyan-200">
                    <strong className="text-cyan-400">Consulta:</strong> {esc.question}
                  </p>
                )}

                {esc.shared_attachment_ids && esc.shared_attachment_ids.length > 0 && (
                  <p className="text-[11px] text-rose-300 flex items-center gap-1">
                    <ShieldAlert className="w-3.5 h-3.5" />
                    Evidencias autorizadas compartidas: {esc.shared_attachment_ids.length} archivo(s)
                  </p>
                )}

                {esc.response_text && (
                  <div className="rounded-lg border border-emerald-800/60 bg-emerald-950/30 p-2.5 text-xs text-emerald-100 space-y-1">
                    <div className="flex items-center justify-between text-[11px] text-emerald-300">
                      <strong>Respuesta de {esc.responded_by_name || "Especialista"}</strong>
                      {esc.responded_at && <span className="font-mono">{formatLocalDateTime(esc.responded_at)}</span>}
                    </div>
                    <p>{esc.response_text}</p>
                  </div>
                )}

                {esc.suspension_reason && (
                  <p className="text-[11px] text-amber-300">
                    <strong>Motivo de suspensión:</strong> {esc.suspension_reason}
                  </p>
                )}

                {/* Acciones de destinatario (Daniel / SERVITRONIC) o internos */}
                <div className="flex flex-wrap items-center gap-2 pt-1">
                  {canReply && esc.status === "open" && (
                    <button
                      type="button"
                      disabled={busy}
                      onClick={() => void handleAcknowledge(esc.id)}
                      className="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-amber-950/80 hover:bg-amber-900/70 text-amber-200 border border-amber-700/60 text-xs font-semibold"
                    >
                      <CheckCircle2 className="w-3.5 h-3.5" /> Confirmar Recepción
                    </button>
                  )}

                  {canReply && (
                    <button
                      type="button"
                      disabled={busy}
                      onClick={() => {
                        setRespondingId(respondingId === esc.id ? null : esc.id)
                        setSuspendingId(null)
                      }}
                      className="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-emerald-700 hover:bg-emerald-600 text-white text-xs font-bold"
                    >
                      <MessageSquareReply className="w-3.5 h-3.5" /> Responder en la OT
                    </button>
                  )}

                  {(canEscalate || isAdmin) && esc.status !== "responded" && esc.status !== "suspended" && (
                    <button
                      type="button"
                      disabled={busy}
                      onClick={() => {
                        setSuspendingId(suspendingId === esc.id ? null : esc.id)
                        setRespondingId(null)
                      }}
                      className="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-300 border border-slate-700 text-xs font-semibold"
                    >
                      <PauseCircle className="w-3.5 h-3.5" /> Suspender Temporizador
                    </button>
                  )}
                </div>

                {/* Formulario inline de Respuesta (AC04) */}
                {respondingId === esc.id && (
                  <form
                    onSubmit={(e) => void handleRespond(e, esc.id)}
                    className="rounded-lg border border-emerald-800/60 bg-slate-900/90 p-3 space-y-2"
                  >
                    <textarea
                      required
                      rows={2}
                      value={responseText}
                      onChange={(e) => setResponseText(e.target.value)}
                      placeholder="Recomendación técnica, pruebas solicitadas o diagnóstico Nivel 2 / Externo..."
                      className="w-full rounded-lg border border-slate-700 bg-slate-950 px-2.5 py-2 text-xs text-slate-100"
                    />
                    <input
                      type="text"
                      value={recommendedNextAction}
                      onChange={(e) => setRecommendedNextAction(e.target.value)}
                      placeholder="Próxima acción sugerida para campo (opcional)"
                      className="w-full rounded-lg border border-slate-700 bg-slate-950 px-2.5 py-1.5 text-xs text-slate-100"
                    />
                    <div className="flex justify-end gap-2">
                      <button
                        type="button"
                        onClick={() => setRespondingId(null)}
                        className="px-2.5 py-1 rounded-lg bg-slate-800 text-slate-300 text-xs"
                      >
                        Cancelar
                      </button>
                      <button
                        type="submit"
                        disabled={busy}
                        className="px-3 py-1 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-bold"
                      >
                        Publicar Respuesta en OT
                      </button>
                    </div>
                  </form>
                )}

                {/* Formulario inline de Suspensión con Motivo Obligatorio */}
                {suspendingId === esc.id && (
                  <form
                    onSubmit={(e) => void handleSuspend(e, esc.id)}
                    className="rounded-lg border border-amber-800/60 bg-slate-900/90 p-3 space-y-2"
                  >
                    <input
                      required
                      type="text"
                      value={suspensionReason}
                      onChange={(e) => setSuspensionReason(e.target.value)}
                      placeholder="Motivo obligatorio de suspensión (ej. En espera de repuesto o autorización de cliente)..."
                      className="w-full rounded-lg border border-slate-700 bg-slate-950 px-2.5 py-1.5 text-xs text-slate-100"
                    />
                    <div className="flex justify-end gap-2">
                      <button
                        type="button"
                        onClick={() => setSuspendingId(null)}
                        className="px-2.5 py-1 rounded-lg bg-slate-800 text-slate-300 text-xs"
                      >
                        Cancelar
                      </button>
                      <button
                        type="submit"
                        disabled={busy}
                        className="px-3 py-1 rounded-lg bg-amber-600 hover:bg-amber-500 text-white text-xs font-bold"
                      >
                        Confirmar Suspensión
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

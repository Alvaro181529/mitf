"use client"

import React, { useState } from "react"
import {
  AuthUser,
  WorkOrderRecord,
  DecisionRecord,
  DecisionScope,
  DelegationSettingsRecord,
  createDecision,
  editDecisionProposal,
  submitDecisionApproval,
} from "@/lib/fieldServiceApi"
import { formatLocalDateTime } from "@/lib/datetime"
import {
  Gavel,
  ShieldCheck,
  AlertTriangle,
  CheckCircle2,
  XCircle,
  Edit3,
  Plus,
  Send,
  Lock,
  Users,
} from "lucide-react"

interface TicketDecisionsPanelProps {
  token: string
  currentUser: AuthUser
  ticket: WorkOrderRecord
  decisions: DecisionRecord[]
  delegation: DelegationSettingsRecord | null
  internalUsers: AuthUser[]
  canPropose: boolean
  onRefresh: () => Promise<void>
}

function statusBadge(status: string): { label: string; cls: string } {
  switch (status) {
    case "approved":
      return { label: "Aprobada (Ejecución habilitada)", cls: "bg-emerald-950/80 text-emerald-200 border-emerald-700/70" }
    case "rejected":
      return { label: "Rechazada", cls: "bg-rose-950/80 text-rose-200 border-rose-700/70" }
    case "escalated_disagreement":
      return { label: "Desacuerdo Escalado a Dirección", cls: "bg-amber-950/80 text-amber-200 border-amber-700/70" }
    default:
      return { label: "Pendiente de Aprobación", cls: "bg-cyan-950/80 text-cyan-200 border-cyan-700/70" }
  }
}

export function TicketDecisionsPanel({
  token,
  currentUser,
  ticket,
  decisions,
  delegation,
  internalUsers,
  canPropose,
  onRefresh,
}: TicketDecisionsPanelProps) {
  const [showCreate, setShowCreate] = useState(false)
  const [proposal, setProposal] = useState("")
  const [scope, setScope] = useState<DecisionScope>("tecnica")
  const [conditions, setConditions] = useState("")
  const [verificationCriteria, setVerificationCriteria] = useState("")
  const [executorId, setExecutorId] = useState<string>("")
  const [dueLocal, setDueLocal] = useState("")

  const [editingId, setEditingId] = useState<number | null>(null)
  const [editProposal, setEditProposal] = useState("")
  const [editConditions, setEditConditions] = useState("")
  const [editScope, setEditScope] = useState<DecisionScope>("tecnica")

  const [commentByDec, setCommentByDec] = useState<Record<number, string>>({})
  const [busy, setBusy] = useState(false)
  const [errorMsg, setErrorMsg] = useState<string | null>(null)
  const [successMsg, setSuccessMsg] = useState<string | null>(null)

  if (currentUser.role === "externo") {
    return null
  }

  const isDirection = currentUser.role === "superadmin" || currentUser.role === "direccion"
  const isDelegatedPeer = currentUser.role === "campo" || currentUser.role === "continuidad"
  const isClosed = ticket.status === "cerrada"

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault()
    if (proposal.trim().length < 5) {
      setErrorMsg("La propuesta de decisión es obligatoria (mín. 5 caracteres).")
      return
    }
    setBusy(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const res = await createDecision(token, ticket.id, {
        proposal: proposal.trim(),
        scope,
        conditions: conditions.trim() || undefined,
        verification_criteria: verificationCriteria.trim() || undefined,
        executor_user_id: executorId ? Number(executorId) : undefined,
        execution_due_at: dueLocal ? new Date(dueLocal).toISOString() : undefined,
        requires_financial_auth: scope !== "tecnica",
      })
      setSuccessMsg(res.message)
      setProposal("")
      setConditions("")
      setVerificationCriteria("")
      setExecutorId("")
      setDueLocal("")
      setShowCreate(false)
      await onRefresh()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Error creando propuesta de decisión")
    } finally {
      setBusy(false)
    }
  }

  const handleEdit = async (e: React.FormEvent, d: DecisionRecord) => {
    e.preventDefault()
    if (editProposal.trim().length < 5) {
      setErrorMsg("La nueva propuesta debe tener al menos 5 caracteres.")
      return
    }
    setBusy(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const res = await editDecisionProposal(token, d.id, {
        expected_version: d.version,
        proposal: editProposal.trim(),
        scope: editScope,
        conditions: editConditions.trim() || undefined,
        requires_financial_auth: editScope !== "tecnica",
      })
      setSuccessMsg(res.message)
      setEditingId(null)
      await onRefresh()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Error actualizando propuesta")
    } finally {
      setBusy(false)
    }
  }

  const handleVote = async (d: DecisionRecord, resolution: "approved" | "rejected") => {
    const comment = (commentByDec[d.id] || "").trim()
    if (resolution === "rejected" && comment.length < 5) {
      setErrorMsg("El rechazo o desacuerdo requiere un motivo documentado (mín. 5 caracteres).")
      return
    }
    setBusy(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const res = await submitDecisionApproval(token, d.id, {
        version: d.version,
        resolution,
        comment: comment || undefined,
      })
      setSuccessMsg(res.message)
      setCommentByDec((prev) => ({ ...prev, [d.id]: "" }))
      await onRefresh()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Error registrando pronunciamiento")
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="rounded-2xl border border-slate-800 bg-slate-900/75 p-4 sm:p-5 space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="text-sm font-bold text-slate-100 flex items-center gap-2">
            <Gavel className="w-4 h-4 text-amber-400" />
            Decisiones Versionadas y Autoridad Delegada ({decisions.length})
          </h2>
          <p className="text-xs text-slate-400 mt-0.5">
            US-28 · Editar invalida aprobaciones previas. Con delegación activa se exigen 2 aprobaciones en la misma versión (Jhonathan + Walter).
          </p>
        </div>

        {canPropose && !isClosed && (
          <button
            type="button"
            onClick={() => setShowCreate((v) => !v)}
            className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-amber-600 hover:bg-amber-500 text-white text-xs font-bold transition-colors"
          >
            <Plus className="w-4 h-4" />
            {showCreate ? "Cancelar" : "Proponer Decisión"}
          </button>
        )}
      </div>

      {/* Estado vigente de Autoridad Delegada */}
      <div
        className={`rounded-xl border px-3 py-2.5 text-xs flex flex-wrap items-center justify-between gap-2 ${
          delegation?.active
            ? "border-emerald-800/60 bg-emerald-950/25 text-emerald-200"
            : "border-amber-800/60 bg-amber-950/25 text-amber-200"
        }`}
      >
        <div className="flex items-center gap-2">
          {delegation?.active ? (
            <Users className="w-4 h-4 text-emerald-400 shrink-0" />
          ) : (
            <Lock className="w-4 h-4 text-amber-400 shrink-0" />
          )}
          <span>
            {delegation?.active ? (
              <>
                <strong>Autoridad Delegada ACTIVA:</strong> Decisiones técnicas requieren{" "}
                <strong>2 aprobaciones explícitas</strong> sobre la misma versión (Jhonathan + Walter). Compras o
                desacuerdos escalan a Dirección.
              </>
            ) : (
              <>
                <strong>Dirección Disponible (Delegación inactiva):</strong> Las decisiones técnicas y económicas
                requieren aprobación directa de Dirección (Manuel).
              </>
            )}
          </span>
        </div>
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

      {/* Formulario de Nueva Decisión Versionada */}
      {showCreate && canPropose && (
        <form
          onSubmit={handleCreate}
          className="rounded-xl border border-amber-800/60 bg-slate-950/80 p-4 space-y-3"
        >
          <div>
            <label className="text-xs font-semibold text-slate-300 block mb-1">
              Propuesta de decisión (v1) *
            </label>
            <textarea
              required
              rows={2}
              value={proposal}
              onChange={(e) => setProposal(e.target.value)}
              placeholder="Ej. Reajustar pines del arnés canal 2 y correr verificación térmica por 20 minutos..."
              className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100"
            />
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
            <div>
              <label className="text-xs font-semibold text-slate-300 block mb-1">Alcance</label>
              <select
                value={scope}
                onChange={(e) => setScope(e.target.value as DecisionScope)}
                className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100"
              >
                <option value="tecnica">Técnica (delegable con consenso 2/2)</option>
                <option value="economica">Económica / Compra (solo Dirección)</option>
                <option value="excepcion">Excepción / Riesgo (solo Dirección)</option>
              </select>
            </div>
            <div>
              <label className="text-xs font-semibold text-slate-300 block mb-1">Ejecutor asignado</label>
              <select
                value={executorId}
                onChange={(e) => setExecutorId(e.target.value)}
                className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100"
              >
                <option value="">Sin especificar</option>
                {internalUsers.map((u) => (
                  <option key={u.id} value={u.id}>
                    {u.full_name} ({u.role})
                  </option>
                ))}
              </select>
            </div>
            <div>
              <label className="text-xs font-semibold text-slate-300 block mb-1">Plazo de ejecución</label>
              <input
                type="datetime-local"
                value={dueLocal}
                onChange={(e) => setDueLocal(e.target.value)}
                className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100"
              />
            </div>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="text-xs font-semibold text-slate-300 block mb-1">Condiciones</label>
              <input
                type="text"
                value={conditions}
                onChange={(e) => setConditions(e.target.value)}
                placeholder="Ventana sin pacientes, respaldo disponible..."
                className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100"
              />
            </div>
            <div>
              <label className="text-xs font-semibold text-slate-300 block mb-1">Criterio de verificación</label>
              <input
                type="text"
                value={verificationCriteria}
                onChange={(e) => setVerificationCriteria(e.target.value)}
                placeholder="Ej. 3 escaneos consecutivos sin alarma"
                className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100"
              />
            </div>
          </div>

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
              className="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-amber-600 hover:bg-amber-500 text-white text-xs font-bold disabled:opacity-50"
            >
              <Send className="w-3.5 h-3.5" />
              {busy ? "Creando..." : "Crear Decisión v1"}
            </button>
          </div>
        </form>
      )}

      {/* Listado de Decisiones Versionadas */}
      {decisions.length === 0 ? (
        <p className="text-xs text-slate-500 py-2">
          Aún no hay decisiones formales propuestas en esta orden de trabajo.
        </p>
      ) : (
        <div className="space-y-4">
          {decisions.map((d) => {
            const st = statusBadge(d.status)
            const canApproveThis =
              d.status !== "approved" &&
              d.status !== "rejected" &&
              (isDirection ||
                (isDelegatedPeer &&
                  d.summary.delegation_active &&
                  !d.summary.requires_direction_only &&
                  d.status !== "escalated_disagreement"))

            return (
              <div
                key={d.id}
                className="rounded-xl border border-slate-800 bg-slate-950/75 p-4 space-y-3"
              >
                <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="font-mono font-bold text-amber-300">
                      DECISIÓN #{d.id} · v{d.version}
                    </span>
                    <span className={`px-2 py-0.5 rounded text-[10px] font-bold border ${st.cls}`}>
                      {st.label}
                    </span>
                    <span className="px-2 py-0.5 rounded text-[10px] font-mono uppercase bg-slate-800 text-slate-300 border border-slate-700">
                      {d.scope}
                    </span>
                    {d.summary.requires_direction_only ? (
                      <span className="px-2 py-0.5 rounded text-[10px] font-semibold bg-amber-950/70 text-amber-200 border border-amber-800/60">
                        Solo Dirección
                      </span>
                    ) : (
                      <span className="px-2 py-0.5 rounded text-[10px] font-semibold bg-emerald-950/70 text-emerald-200 border border-emerald-800/60">
                        Quórum delegado: {d.summary.valid_approval_count}/{d.summary.required_approvals} en v{d.version}
                      </span>
                    )}
                  </div>
                  <span className="text-[11px] text-slate-400">
                    Por <strong>{d.created_by_name}</strong> · {formatLocalDateTime(d.created_at)}
                  </span>
                </div>

                <p className="text-sm font-semibold text-slate-100">{d.proposal}</p>

                <div className="grid grid-cols-1 sm:grid-cols-3 gap-2 text-xs text-slate-300">
                  {d.conditions && (
                    <p>
                      <strong className="text-slate-400">Condiciones:</strong> {d.conditions}
                    </p>
                  )}
                  {d.verification_criteria && (
                    <p>
                      <strong className="text-slate-400">Verificación:</strong> {d.verification_criteria}
                    </p>
                  )}
                  {d.executor_user_name && (
                    <p>
                      <strong className="text-slate-400">Ejecutor:</strong> {d.executor_user_name}
                      {d.execution_due_at ? ` (${formatLocalDateTime(d.execution_due_at)})` : ""}
                    </p>
                  )}
                </div>

                {/* Historial de Aprobaciones (Válidas e Invalidadas) */}
                {d.approvals.length > 0 && (
                  <div className="space-y-1.5">
                    <span className="text-[10px] font-semibold uppercase text-slate-400">
                      Registro de aprobaciones ({d.approvals.length})
                      {d.summary.invalidated_count > 0 && ` · ${d.summary.invalidated_count} invalidada(s)`}
                    </span>
                    {d.approvals.map((app) => (
                      <div
                        key={app.id}
                        className={`rounded-lg border px-3 py-2 text-xs flex flex-wrap items-center justify-between gap-2 ${
                          app.invalidated
                            ? "border-slate-800 bg-slate-900/40 text-slate-500 line-through"
                            : app.resolution === "approved"
                            ? "border-emerald-800/60 bg-emerald-950/25 text-emerald-100"
                            : "border-rose-800/60 bg-rose-950/25 text-rose-100"
                        }`}
                      >
                        <div className="space-y-0.5">
                          <div className="flex items-center gap-2">
                            <span className="font-mono text-[10px] px-1.5 py-0.5 rounded bg-slate-900 text-slate-300">
                              v{app.decision_version}
                            </span>
                            <strong>{app.approver_name}</strong>
                            <span className="text-[10px] opacity-80">({app.approver_role})</span>
                            <span className="uppercase text-[10px] font-bold">
                              {app.resolution === "approved" ? "APROBADO" : "RECHAZADO"}
                            </span>
                            {app.delegated && (
                              <span className="text-[10px] px-1.5 py-0.5 rounded bg-cyan-950/70 text-cyan-300">
                                Delegado
                              </span>
                            )}
                          </div>
                          {app.comment && <p className="text-[11px] opacity-90 no-underline">{app.comment}</p>}
                          {app.invalidated && app.invalidated_reason && (
                            <p className="text-[10px] text-amber-400 no-underline">
                              Invalidada: {app.invalidated_reason}
                            </p>
                          )}
                        </div>
                        <span className="text-[10px] font-mono opacity-75">
                          {formatLocalDateTime(app.created_at)}
                        </span>
                      </div>
                    ))}
                  </div>
                )}

                {/* Controles de Aprobación / Rechazo / Edición */}
                <div className="space-y-2 pt-1">
                  {canApproveThis && (
                    <div className="flex flex-col sm:flex-row gap-2">
                      <input
                        type="text"
                        value={commentByDec[d.id] || ""}
                        onChange={(e) =>
                          setCommentByDec((prev) => ({ ...prev, [d.id]: e.target.value }))
                        }
                        placeholder="Comentario de aprobación o motivo obligatorio de rechazo/desacuerdo..."
                        className="flex-1 rounded-lg border border-slate-700 bg-slate-900 px-2.5 py-1.5 text-xs text-slate-100"
                      />
                      <button
                        type="button"
                        disabled={busy}
                        onClick={() => void handleVote(d, "approved")}
                        className="inline-flex items-center justify-center gap-1 px-3 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-bold disabled:opacity-50"
                      >
                        <ShieldCheck className="w-3.5 h-3.5" /> Aprobar v{d.version}
                      </button>
                      <button
                        type="button"
                        disabled={busy}
                        onClick={() => void handleVote(d, "rejected")}
                        className="inline-flex items-center justify-center gap-1 px-3 py-1.5 rounded-lg bg-rose-700 hover:bg-rose-600 text-white text-xs font-bold disabled:opacity-50"
                      >
                        <XCircle className="w-3.5 h-3.5" /> Rechazar
                      </button>
                    </div>
                  )}

                  {canPropose && !isClosed && (
                    <button
                      type="button"
                      onClick={() => {
                        if (editingId === d.id) {
                          setEditingId(null)
                        } else {
                          setEditingId(d.id)
                          setEditProposal(d.proposal)
                          setEditConditions(d.conditions || "")
                          setEditScope((d.scope as DecisionScope) || "tecnica")
                        }
                      }}
                      className="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-300 border border-slate-700 text-xs font-semibold"
                    >
                      <Edit3 className="w-3.5 h-3.5 text-amber-400" />
                      {editingId === d.id
                        ? "Cancelar edición"
                        : `Editar propuesta (subirá a v${d.version + 1} e invalidará aprobaciones)`}
                    </button>
                  )}
                </div>

                {/* Formulario inline de edición que incrementa versión e invalida aprobaciones */}
                {editingId === d.id && (
                  <form
                    onSubmit={(e) => void handleEdit(e, d)}
                    className="rounded-lg border border-amber-700/70 bg-slate-900/90 p-3 space-y-2"
                  >
                    <p className="text-[11px] text-amber-300 font-semibold">
                      Atención: Al guardar la nueva versión v{d.version + 1}, todas las aprobaciones previas quedarán invalidadas automáticamente.
                    </p>
                    <textarea
                      required
                      rows={2}
                      value={editProposal}
                      onChange={(e) => setEditProposal(e.target.value)}
                      className="w-full rounded-lg border border-slate-700 bg-slate-950 px-2.5 py-2 text-xs text-slate-100"
                    />
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
                      <select
                        value={editScope}
                        onChange={(e) => setEditScope(e.target.value as DecisionScope)}
                        className="rounded-lg border border-slate-700 bg-slate-950 px-2.5 py-1.5 text-xs text-slate-100"
                      >
                        <option value="tecnica">Técnica</option>
                        <option value="economica">Económica / Compra</option>
                        <option value="excepcion">Excepción</option>
                      </select>
                      <input
                        type="text"
                        value={editConditions}
                        onChange={(e) => setEditConditions(e.target.value)}
                        placeholder="Condiciones actualizadas..."
                        className="rounded-lg border border-slate-700 bg-slate-950 px-2.5 py-1.5 text-xs text-slate-100"
                      />
                    </div>
                    <div className="flex justify-end gap-2">
                      <button
                        type="button"
                        onClick={() => setEditingId(null)}
                        className="px-2.5 py-1 rounded-lg bg-slate-800 text-slate-300 text-xs"
                      >
                        Cancelar
                      </button>
                      <button
                        type="submit"
                        disabled={busy}
                        className="px-3 py-1 rounded-lg bg-amber-600 hover:bg-amber-500 text-white text-xs font-bold"
                      >
                        Publicar Versión v{d.version + 1}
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

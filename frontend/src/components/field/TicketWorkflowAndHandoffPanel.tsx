"use client"

import React, { useState } from "react"
import {
  WorkOrderRecord,
  WorkOrderAssignmentRecord,
  AuthUser,
  transitionTicket,
  submitAssignmentAction,
} from "@/lib/fieldServiceApi"
import { formatLocalDateTime, formatUTCReference } from "@/lib/datetime"
import {
  GitBranch,
  ArrowRightLeft,
  CheckCircle2,
  XCircle,
  AlertTriangle,
  ShieldAlert,
  Wrench,
  Clock,
  UserCheck,
  Send,
  RefreshCw,
} from "lucide-react"

const ALL_STATES: { id: string; label: string }[] = [
  { id: "recibida", label: "Recibida" },
  { id: "asignada", label: "Asignada" },
  { id: "en_diagnostico", label: "En diagnóstico" },
  { id: "en_revision", label: "En revisión" },
  { id: "escalada", label: "Escalada" },
  { id: "pendiente_decision", label: "Pend. decisión" },
  { id: "en_ejecucion", label: "En ejecución" },
  { id: "en_verificacion", label: "En verificación" },
  { id: "cerrada", label: "Cerrada" },
  { id: "reabierta", label: "Reabierta" },
]

function statusLabel(id: string): string {
  return ALL_STATES.find((s) => s.id === id)?.label || id
}

interface Props {
  token: string
  currentUser: AuthUser
  ticket: WorkOrderRecord
  allowedTransitions: string[]
  hasVerification: boolean
  hasGuideOrDraft?: boolean
  assignments: WorkOrderAssignmentRecord[]
  pendingHandoff: WorkOrderAssignmentRecord | null
  internalUsers: AuthUser[]
  canTransition: boolean
  canAssignOrHandoff: boolean
  onRefresh: () => Promise<void>
}

export function TicketWorkflowAndHandoffPanel({
  token,
  currentUser,
  ticket,
  allowedTransitions,
  hasVerification,
  hasGuideOrDraft = false,
  assignments,
  pendingHandoff,
  internalUsers,
  canTransition,
  canAssignOrHandoff,
  onRefresh,
}: Props) {
  const [selectedNextStatus, setSelectedNextStatus] = useState<string>("")
  const [transitionReason, setTransitionReason] = useState<string>("")
  const [createPendingDraftOnClose, setCreatePendingDraftOnClose] = useState<boolean>(false)
  const [busyTransition, setBusyTransition] = useState(false)

  // Relevo / Asignación
  const [showHandoffForm, setShowHandoffForm] = useState(false)
  const [toPrimaryId, setToPrimaryId] = useState("")
  const [backupId, setBackupId] = useState("")
  const [equipmentConditions, setEquipmentConditions] = useState("")
  const [pendingTools, setPendingTools] = useState("")
  const [safetyRestrictions, setSafetyRestrictions] = useState("")
  const [handoffNotes, setHandoffNotes] = useState("")
  const [responseNotes, setResponseNotes] = useState("")
  const [busyHandoff, setBusyHandoff] = useState(false)

  const [errorMsg, setErrorMsg] = useState<string | null>(null)
  const [conflictDetected, setConflictDetected] = useState(false)
  const [successMsg, setSuccessMsg] = useState<string | null>(null)

  const isExterno = currentUser.role === "externo"
  const isAdmin = currentUser.role === "superadmin" || currentUser.role === "direccion"
  const canAcceptPending =
    Boolean(pendingHandoff) &&
    (pendingHandoff?.to_primary_id === currentUser.id || isAdmin)
  const canCancelPending =
    Boolean(pendingHandoff) &&
    (pendingHandoff?.requested_by === currentUser.id || isAdmin)

  const handleRunTransition = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!selectedNextStatus) return
    setBusyTransition(true)
    setErrorMsg(null)
    setConflictDetected(false)
    setSuccessMsg(null)
    try {
      const res = await transitionTicket(token, ticket.id, {
        to_status: selectedNextStatus,
        version: ticket.version,
        reason: transitionReason.trim() || undefined,
        create_pending_draft:
          selectedNextStatus === "cerrada" && !hasGuideOrDraft ? createPendingDraftOnClose : undefined,
      })
      setSuccessMsg(res.message)
      setSelectedNextStatus("")
      setTransitionReason("")
      setCreatePendingDraftOnClose(false)
      await onRefresh()
    } catch (err: unknown) {
      const eObj = err as Error & { status?: number }
      if (eObj.status === 409) {
        setConflictDetected(true)
      }
      setErrorMsg(eObj.message || "No se pudo ejecutar la transición de estado")
    } finally {
      setBusyTransition(false)
    }
  }

  const handleSubmitAssignOrHandoff = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!toPrimaryId) {
      setErrorMsg("Selecciona el ingeniero responsable.")
      return
    }
    if (backupId && backupId === toPrimaryId) {
      setErrorMsg("El titular y el respaldo deben ser personas distintas.")
      return
    }
    setBusyHandoff(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const isInitialAssign = !ticket.primary_assignee_id
      const res = await submitAssignmentAction(token, ticket.id, {
        action: isInitialAssign ? "assign" : "handoff",
        version: ticket.version,
        to_primary_id: Number(toPrimaryId),
        backup_assignee_id: backupId ? Number(backupId) : null,
        equipment_conditions: equipmentConditions.trim() || undefined,
        pending_tools: pendingTools.trim() || undefined,
        safety_restrictions: safetyRestrictions.trim() || undefined,
        handoff_notes: handoffNotes.trim() || undefined,
      })
      setSuccessMsg(res.message)
      setShowHandoffForm(false)
      setToPrimaryId("")
      setBackupId("")
      setEquipmentConditions("")
      setPendingTools("")
      setSafetyRestrictions("")
      setHandoffNotes("")
      await onRefresh()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Error registrando asignación/relevo")
    } finally {
      setBusyHandoff(false)
    }
  }

  const handleRespondHandoff = async (action: "accept" | "reject" | "cancel") => {
    if (!pendingHandoff) return
    if (action === "reject" && responseNotes.trim().length < 5) {
      setErrorMsg("Para rechazar el relevo debes indicar un motivo (mín. 5 caracteres).")
      return
    }
    setBusyHandoff(true)
    setErrorMsg(null)
    setConflictDetected(false)
    setSuccessMsg(null)
    try {
      const res = await submitAssignmentAction(token, ticket.id, {
        action,
        assignment_id: pendingHandoff.id,
        version: ticket.version,
        response_notes: responseNotes.trim() || undefined,
      })
      setSuccessMsg(res.message)
      setResponseNotes("")
      await onRefresh()
    } catch (err: unknown) {
      const eObj = err as Error & { status?: number }
      if (eObj.status === 409) {
        setConflictDetected(true)
      }
      setErrorMsg(eObj.message || "Error procesando el relevo")
    } finally {
      setBusyHandoff(false)
    }
  }

  return (
    <div className="space-y-4">
      {errorMsg && (
        <div className="rounded-xl border border-rose-800/70 bg-rose-950/60 p-3 text-xs text-rose-200 flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-start gap-2">
            <AlertTriangle className="w-4 h-4 text-rose-400 shrink-0 mt-0.5" />
            <span>{errorMsg}</span>
          </div>
          {conflictDetected && (
            <button
              type="button"
              onClick={() => void onRefresh()}
              className="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-rose-900 hover:bg-rose-800 text-rose-100 text-[11px] font-semibold"
            >
              <RefreshCw className="w-3 h-3" /> Recargar última versión
            </button>
          )}
        </div>
      )}
      {successMsg && (
        <div className="rounded-xl border border-emerald-800/70 bg-emerald-950/60 p-3 text-xs text-emerald-200 flex items-center gap-2">
          <CheckCircle2 className="w-4 h-4 text-emerald-400 shrink-0" />
          <span>{successMsg}</span>
        </div>
      )}

      {/* ================================================================ */}
      {/* US-24: Máquina de 10 Estados con Transiciones Validadas y vLock */}
      {/* ================================================================ */}
      <div className="rounded-2xl border border-slate-800 bg-slate-900/75 p-4 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <GitBranch className="w-4 h-4 text-cyan-400" />
            <h2 className="text-xs sm:text-sm font-bold text-slate-100">
              Ciclo de Vida (Máquina de 10 Estados · v{ticket.version})
            </h2>
          </div>
          <span
            className={`text-[11px] font-semibold px-2 py-0.5 rounded-md border ${
              hasVerification
                ? "bg-emerald-950/70 text-emerald-300 border-emerald-800/60"
                : "bg-amber-950/60 text-amber-300 border-amber-800/60"
            }`}
          >
            {hasVerification ? "Verificación AC06 registrada ✓" : "Sin verificación de cierre (AC06)"}
          </span>
        </div>

        {/* Barra visual de los 10 estados */}
        <div className="flex flex-wrap gap-1.5">
          {ALL_STATES.map((st) => {
            const isCurrent = ticket.status === st.id
            const isAllowed = allowedTransitions.includes(st.id)
            return (
              <span
                key={st.id}
                className={`px-2 py-1 rounded-lg text-[11px] font-semibold border ${
                  isCurrent
                    ? "bg-cyan-600 text-white border-cyan-400 shadow-sm"
                    : isAllowed
                    ? "bg-slate-800/90 text-cyan-300 border-cyan-800/60"
                    : "bg-slate-950/60 text-slate-500 border-slate-800/80"
                }`}
              >
                {st.label}
              </span>
            )
          })}
        </div>

        {/* Controles de transición permitida por el servidor */}
        {canTransition && allowedTransitions.length > 0 && (
          <form onSubmit={handleRunTransition} className="pt-2 border-t border-slate-800/80 space-y-2.5">
            <div className="flex flex-wrap items-center gap-1.5">
              <span className="text-[11px] text-slate-400 mr-1">Transiciones válidas ahora:</span>
              {allowedTransitions.map((nextSt) => {
                const active = selectedNextStatus === nextSt
                return (
                  <button
                    key={nextSt}
                    type="button"
                    onClick={() => setSelectedNextStatus(active ? "" : nextSt)}
                    className={`px-3 py-1.5 rounded-xl text-xs font-semibold border transition-all active:scale-95 ${
                      active
                        ? "bg-cyan-600 text-white border-cyan-400"
                        : "bg-slate-800 hover:bg-slate-700 text-slate-200 border-slate-700"
                    }`}
                  >
                    → {statusLabel(nextSt)}
                  </button>
                )
              })}
            </div>

            {selectedNextStatus && (
              <div className="rounded-xl bg-slate-950/70 border border-slate-800 p-3 space-y-2">
                {selectedNextStatus === "cerrada" && !hasVerification && (
                  <div className="text-xs text-amber-300 flex items-start gap-1.5">
                    <ShieldAlert className="w-4 h-4 shrink-0 mt-0.5 text-amber-400" />
                    <span>
                      <strong>Regla AC06:</strong> el servidor bloqueará el cierre si no registras antes una intervención de tipo <strong>Verificación</strong> en la bitácora inferior.
                    </span>
                  </div>
                )}
                {selectedNextStatus === "cerrada" && !hasGuideOrDraft && (
                  <label className="flex items-start gap-2 text-xs text-cyan-200 bg-cyan-950/30 border border-cyan-800/50 rounded-lg p-2 cursor-pointer">
                    <input
                      type="checkbox"
                      checked={createPendingDraftOnClose}
                      onChange={(e) => setCreatePendingDraftOnClose(e.target.checked)}
                      className="mt-0.5 accent-cyan-500"
                    />
                    <span>
                      <strong>Regla AC06 / US-30:</strong> Esta OT aún no tiene guía vinculada. Marcar para{" "}
                      <strong>crear y asignar automáticamente un borrador de guía pendiente</strong> al cerrar.
                    </span>
                  </label>
                )}
                <div className="flex flex-col sm:flex-row gap-2">
                  <input
                    type="text"
                    required={selectedNextStatus === "reabierta"}
                    minLength={selectedNextStatus === "reabierta" ? 5 : undefined}
                    value={transitionReason}
                    onChange={(e) => setTransitionReason(e.target.value)}
                    placeholder={
                      selectedNextStatus === "reabierta"
                        ? "Motivo obligatorio de reapertura (mín. 5 caracteres) *"
                        : `Nota o motivo para pasar a "${statusLabel(selectedNextStatus)}" (opcional)`
                    }
                    className="flex-1 rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100 focus:outline-none focus:border-cyan-500"
                  />
                  <button
                    type="submit"
                    disabled={busyTransition}
                    className="inline-flex items-center justify-center gap-1.5 px-4 py-2 rounded-xl bg-cyan-600 hover:bg-cyan-500 text-white text-xs font-bold disabled:opacity-50"
                  >
                    <Send className="w-3.5 h-3.5" />
                    {busyTransition ? "Validando..." : `Confirmar → ${statusLabel(selectedNextStatus)}`}
                  </button>
                </div>
              </div>
            )}
          </form>
        )}
      </div>

      {/* ================================================================ */}
      {/* US-25: Asignación Inicial y Relevo Formal con Aceptación (AC02)  */}
      {/* ================================================================ */}
      {!isExterno && (
        <div className="rounded-2xl border border-slate-800 bg-slate-900/75 p-4 space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              <ArrowRightLeft className="w-4 h-4 text-purple-400" />
              <h2 className="text-xs sm:text-sm font-bold text-slate-100">
                Continuidad y Relevo Formal entre Ingenieros (US-25)
              </h2>
            </div>
            {canAssignOrHandoff && !pendingHandoff && (
              <button
                type="button"
                onClick={() => setShowHandoffForm((v) => !v)}
                className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-purple-600 hover:bg-purple-500 text-white text-xs font-semibold transition-colors"
              >
                <ArrowRightLeft className="w-3.5 h-3.5" />
                {showHandoffForm
                  ? "Cerrar formulario"
                  : ticket.primary_assignee_id
                  ? "Solicitar Relevo Formal"
                  : "Asignar Titular y Respaldo"}
              </button>
            )}
          </div>

          {/* Tarjeta destacada si existe un relevo pendiente de aceptación */}
          {pendingHandoff && (
            <div className="rounded-xl border border-amber-600/70 bg-amber-950/25 p-3.5 space-y-2.5">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2 text-xs font-bold text-amber-200">
                  <Clock className="w-4 h-4 text-amber-400" />
                  <span>
                    Relevo pendiente: {pendingHandoff.from_primary_name || "Sin titular"} →{" "}
                    <strong className="text-white">{pendingHandoff.to_primary_name}</strong>
                  </span>
                </div>
                <span className="text-[10px] font-mono px-2 py-0.5 rounded bg-amber-900/70 text-amber-200 border border-amber-700">
                  PENDIENTE DE ACEPTACIÓN EXPLÍCITA
                </span>
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-2 text-xs">
                {pendingHandoff.equipment_conditions && (
                  <div className="rounded-lg bg-slate-950/70 border border-slate-800 p-2.5">
                    <span className="text-[10px] uppercase text-slate-400 block">Condiciones del equipo</span>
                    <p className="text-slate-200 mt-0.5">{pendingHandoff.equipment_conditions}</p>
                  </div>
                )}
                {pendingHandoff.pending_tools && (
                  <div className="rounded-lg bg-slate-950/70 border border-slate-800 p-2.5">
                    <span className="text-[10px] uppercase text-slate-400 flex items-center gap-1">
                      <Wrench className="w-3 h-3 text-cyan-400" /> Herramientas / repuestos pendientes
                    </span>
                    <p className="text-slate-200 mt-0.5">{pendingHandoff.pending_tools}</p>
                  </div>
                )}
                {pendingHandoff.safety_restrictions && (
                  <div className="rounded-lg bg-rose-950/30 border border-rose-900/60 p-2.5 sm:col-span-2">
                    <span className="text-[10px] uppercase text-rose-300 flex items-center gap-1">
                      <ShieldAlert className="w-3 h-3 text-rose-400" /> Restricciones de seguridad
                    </span>
                    <p className="text-rose-200 mt-0.5">{pendingHandoff.safety_restrictions}</p>
                  </div>
                )}
                {pendingHandoff.handoff_notes && (
                  <div className="rounded-lg bg-slate-950/70 border border-slate-800 p-2.5 sm:col-span-2">
                    <span className="text-[10px] uppercase text-slate-400 block">Notas de entrega</span>
                    <p className="text-slate-200 mt-0.5">{pendingHandoff.handoff_notes}</p>
                  </div>
                )}
              </div>

              {(canAcceptPending || canCancelPending) && (
                <div className="space-y-2 pt-1">
                  <input
                    type="text"
                    value={responseNotes}
                    onChange={(e) => setResponseNotes(e.target.value)}
                    placeholder="Observaciones de aceptación o motivo de rechazo (obligatorio si rechaza)..."
                    className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2 text-xs text-slate-100 focus:outline-none focus:border-cyan-500"
                  />
                  <div className="flex flex-wrap gap-2">
                    {canAcceptPending && (
                      <>
                        <button
                          type="button"
                          disabled={busyHandoff}
                          onClick={() => void handleRespondHandoff("accept")}
                          className="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-bold disabled:opacity-50"
                        >
                          <CheckCircle2 className="w-4 h-4" /> Aceptar Relevo y Asumir Titularidad
                        </button>
                        <button
                          type="button"
                          disabled={busyHandoff}
                          onClick={() => void handleRespondHandoff("reject")}
                          className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-rose-950/80 hover:bg-rose-900 text-rose-200 border border-rose-800 text-xs font-semibold disabled:opacity-50"
                        >
                          <XCircle className="w-4 h-4" /> Rechazar Relevo
                        </button>
                      </>
                    )}
                    {canCancelPending && (
                      <button
                        type="button"
                        disabled={busyHandoff}
                        onClick={() => void handleRespondHandoff("cancel")}
                        className="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-300 border border-slate-700 text-xs font-semibold disabled:opacity-50"
                      >
                        Cancelar solicitud
                      </button>
                    )}
                  </div>
                </div>
              )}
            </div>
          )}

          {/* Formulario para asignar o solicitar relevo */}
          {showHandoffForm && !pendingHandoff && (
            <form
              onSubmit={handleSubmitAssignOrHandoff}
              className="rounded-xl border border-purple-800/60 bg-slate-950/70 p-3.5 space-y-3"
            >
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div>
                  <label className="block text-xs text-slate-300 mb-1">
                    {ticket.primary_assignee_id ? "Nuevo Titular propuesto *" : "Responsable Titular *"}
                  </label>
                  <select
                    required
                    value={toPrimaryId}
                    onChange={(e) => setToPrimaryId(e.target.value)}
                    className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100"
                  >
                    <option value="">— Seleccionar ingeniero —</option>
                    {internalUsers
                      .filter((u) => !ticket.primary_assignee_id || u.id !== ticket.primary_assignee_id)
                      .map((u) => (
                        <option key={u.id} value={u.id}>
                          {u.full_name} ({u.role_label})
                        </option>
                      ))}
                  </select>
                </div>
                <div>
                  <label className="block text-xs text-slate-300 mb-1">Respaldo (debe ser ≠ titular)</label>
                  <select
                    value={backupId}
                    onChange={(e) => setBackupId(e.target.value)}
                    className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100"
                  >
                    <option value="">— Mantener / asignar titular anterior como respaldo —</option>
                    {internalUsers.map((u) => (
                      <option key={u.id} value={u.id}>
                        {u.full_name} ({u.role_label})
                      </option>
                    ))}
                  </select>
                </div>
              </div>

              {ticket.primary_assignee_id && (
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                  <div>
                    <label className="block text-xs text-slate-300 mb-1">Condiciones actuales del equipo *</label>
                    <input
                      type="text"
                      required
                      minLength={5}
                      value={equipmentConditions}
                      onChange={(e) => setEquipmentConditions(e.target.value)}
                      placeholder="Ej. Equipo en modo servicio, tapa lateral abierta y asegurada"
                      className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100"
                    />
                  </div>
                  <div>
                    <label className="block text-xs text-slate-300 mb-1">Herramientas / repuestos pendientes</label>
                    <input
                      type="text"
                      value={pendingTools}
                      onChange={(e) => setPendingTools(e.target.value)}
                      placeholder="Ej. Llave Torx T10, multímetro y conector de repuesto"
                      className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100"
                    />
                  </div>
                  <div>
                    <label className="block text-xs text-slate-300 mb-1">Restricciones de seguridad</label>
                    <input
                      type="text"
                      value={safetyRestrictions}
                      onChange={(e) => setSafetyRestrictions(e.target.value)}
                      placeholder="Ej. Mantener bloqueo LOTO en PDU antes de manipular HV"
                      className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100"
                    />
                  </div>
                  <div>
                    <label className="block text-xs text-slate-300 mb-1">Notas de entrega</label>
                    <input
                      type="text"
                      value={handoffNotes}
                      onChange={(e) => setHandoffNotes(e.target.value)}
                      placeholder="Resumen de lo ya probado para evitar repetir pruebas"
                      className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100"
                    />
                  </div>
                </div>
              )}

              <div className="flex justify-end">
                <button
                  type="submit"
                  disabled={busyHandoff}
                  className="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-purple-600 hover:bg-purple-500 text-white text-xs font-bold disabled:opacity-50"
                >
                  <Send className="w-3.5 h-3.5" />
                  {busyHandoff
                    ? "Enviando..."
                    : ticket.primary_assignee_id
                    ? "Enviar Solicitud de Relevo (Requiere Aceptación)"
                    : "Confirmar Asignación Inicial"}
                </button>
              </div>
            </form>
          )}

          {/* Historial de relevos y asignaciones */}
          {assignments.length > 0 && (
            <div className="pt-2 border-t border-slate-800/80 space-y-1.5">
              <p className="text-[11px] font-semibold text-slate-400">
                Historial de Asignaciones y Relevos ({assignments.length})
              </p>
              <div className="space-y-1.5">
                {assignments.map((a) => (
                  <div
                    key={a.id}
                    className="rounded-lg bg-slate-950/60 border border-slate-800 px-3 py-2 text-xs flex flex-wrap items-center justify-between gap-2"
                  >
                    <div className="flex flex-wrap items-center gap-1.5 text-slate-300">
                      <UserCheck className="w-3.5 h-3.5 text-purple-400 shrink-0" />
                      <span className="font-mono uppercase text-[10px] px-1.5 py-0.5 rounded bg-slate-800 text-slate-200">
                        {a.action_type} · {a.status}
                      </span>
                      <span>
                        {a.from_primary_name ? `${a.from_primary_name} → ` : "Asignado a "}
                        <strong className="text-slate-100">{a.to_primary_name}</strong>
                      </span>
                      {a.response_notes && (
                        <span className="text-slate-400 italic">“{a.response_notes}”</span>
                      )}
                    </div>
                    <span className="font-mono text-[10px] text-slate-500" title={formatUTCReference(a.created_at)}>
                      {formatLocalDateTime(a.responded_at || a.created_at)}
                    </span>
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  )
}

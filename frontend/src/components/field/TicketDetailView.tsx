"use client"

import React, { useState, useEffect, useCallback } from "react"
import Link from "next/link"
import { useAuth } from "@/context/AuthContext"
import {
  WorkOrderRecord,
  WorkOrderAssignmentRecord,
  WorkOrderEscalationRecord,
  TicketSLAStatus,
  ConsultationRecord,
  DecisionRecord,
  DelegationSettingsRecord,
  TicketGuideLinkRecord,
  InterventionRecord,
  AttachmentRecord,
  AuthUser,
  fetchTicketDetail,
  fetchUsers,
  downloadAttachmentBlob,
} from "@/lib/fieldServiceApi"
import { formatLocalDateTime, formatUTCReference, formatFileSize } from "@/lib/datetime"
import { InterventionComposer } from "@/components/field/InterventionComposer"
import { TicketWorkflowAndHandoffPanel } from "@/components/field/TicketWorkflowAndHandoffPanel"
import { TicketEscalationPanel } from "@/components/field/TicketEscalationPanel"
import { TicketTechnicalTablePanel } from "@/components/field/TicketTechnicalTablePanel"
import { TicketDecisionsPanel } from "@/components/field/TicketDecisionsPanel"
import { TicketGuidesPanel } from "@/components/field/TicketGuidesPanel"
import { OfflineSyncBar } from "@/components/field/OfflineSyncBar"
import {
  ArrowLeft,
  AlertTriangle,
  Clock,
  UserCheck,
  Paperclip,
  Download,
  Eye,
  Radio,
  RefreshCw,
  FileText,
  X,
} from "lucide-react"

export function TicketDetailView({ ticketId }: { ticketId: number }) {
  const { token, user, hasPermission } = useAuth()
  const canIntervene = user?.role === "superadmin" || hasPermission("work_orders:intervene")
  const canTransition =
    user?.role === "superadmin" ||
    hasPermission("work_orders:assign") ||
    hasPermission("work_orders:intervene")
  const canAssignOrHandoff =
    user?.role === "superadmin" ||
    hasPermission("work_orders:assign") ||
    hasPermission("work_orders:intervene")
  const canEscalate = user?.role === "superadmin" || hasPermission("work_orders:escalate")
  const canProposeConsultation = user?.role === "superadmin" || hasPermission("decisions:propose")

  const [ticket, setTicket] = useState<WorkOrderRecord | null>(null)
  const [interventions, setInterventions] = useState<InterventionRecord[]>([])
  const [attachments, setAttachments] = useState<AttachmentRecord[]>([])
  const [allowedTransitions, setAllowedTransitions] = useState<string[]>([])
  const [hasVerification, setHasVerification] = useState(false)
  const [hasGuideOrDraft, setHasGuideOrDraft] = useState(false)
  const [linkedGuides, setLinkedGuides] = useState<TicketGuideLinkRecord[]>([])
  const [assignments, setAssignments] = useState<WorkOrderAssignmentRecord[]>([])
  const [pendingHandoff, setPendingHandoff] = useState<WorkOrderAssignmentRecord | null>(null)
  const [escalations, setEscalations] = useState<WorkOrderEscalationRecord[]>([])
  const [slaStatus, setSlaStatus] = useState<TicketSLAStatus | null>(null)
  const [consultations, setConsultations] = useState<ConsultationRecord[]>([])
  const [decisions, setDecisions] = useState<DecisionRecord[]>([])
  const [delegation, setDelegation] = useState<DelegationSettingsRecord | null>(null)
  const [internalUsers, setInternalUsers] = useState<AuthUser[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const [previewModal, setPreviewModal] = useState<{
    name: string
    sha256: string
    blobUrl: string
  } | null>(null)

  const closePreview = () => {
    if (previewModal?.blobUrl) {
      URL.revokeObjectURL(previewModal.blobUrl)
    }
    setPreviewModal(null)
  }

  const loadDetail = useCallback(async () => {
    if (!token || !ticketId) return
    setLoading(true)
    setError(null)
    try {
      const canReadUsers = user?.role === "superadmin" || hasPermission("users:read")
      const [res, usersRes] = await Promise.all([
        fetchTicketDetail(token, ticketId),
        canReadUsers ? fetchUsers(token).catch(() => ({ total: 0, data: [] })) : Promise.resolve({ total: 0, data: [] }),
      ])
      setTicket(res.data)
      setInterventions(res.interventions || [])
      setAttachments(res.attachments || [])
      setAllowedTransitions(res.allowed_transitions || [])
      setHasVerification(Boolean(res.has_verification))
      setHasGuideOrDraft(Boolean(res.has_guide_or_draft))
      setLinkedGuides(res.linked_guides || [])
      setAssignments(res.assignments || [])
      setPendingHandoff(res.pending_handoff || null)
      setEscalations(res.escalations || [])
      setSlaStatus(res.sla_status || null)
      setConsultations(res.consultations || [])
      setDecisions(res.decisions || [])
      setDelegation(res.delegation || null)
      if (usersRes.data.length > 0) {
        setInternalUsers(usersRes.data.filter((u) => u.is_active && u.role !== "externo"))
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "No se pudo cargar la orden de trabajo")
    } finally {
      setLoading(false)
    }
  }, [token, ticketId, user, hasPermission])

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

  const handlePreviewImage = async (att: AttachmentRecord) => {
    if (!token) return
    try {
      const { blob } = await downloadAttachmentBlob(token, att.id, true)
      const blobUrl = URL.createObjectURL(blob)
      setPreviewModal({
        name: att.original_name,
        sha256: att.sha256,
        blobUrl,
      })
    } catch (err) {
      setError(err instanceof Error ? err.message : "No se pudo previsualizar la imagen")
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
            <p className="text-slate-400">
              {ticket.client_name ? `${ticket.client_name} · ` : ""}
              {ticket.site}
            </p>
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

      {/* US-31: Cola de sincronización IndexedDB */}
      <OfflineSyncBar onSynced={loadDetail} />

      {/* US-24 + US-25: Máquina de 10 Estados y Relevo Formal con Aceptación Explícita */}
      {token && user && (
        <TicketWorkflowAndHandoffPanel
          token={token}
          currentUser={user}
          ticket={ticket}
          allowedTransitions={allowedTransitions}
          hasVerification={hasVerification}
          hasGuideOrDraft={hasGuideOrDraft}
          assignments={assignments}
          pendingHandoff={pendingHandoff}
          internalUsers={internalUsers}
          canTransition={canTransition}
          canAssignOrHandoff={canAssignOrHandoff}
          onRefresh={loadDetail}
        />
      )}

      {/* US-30: Biblioteca de Procedimientos Versionados vinculados a la OT y Regla AC06 */}
      {token && user && (
        <TicketGuidesPanel
          token={token}
          currentUser={user}
          ticket={ticket}
          linkedGuides={linkedGuides}
          hasVerification={hasVerification}
          hasGuideOrDraft={hasGuideOrDraft}
          canIntervene={canIntervene}
          onRefresh={loadDetail}
        />
      )}

      {/* US-26: Escalamiento Técnico (Daniel Nivel 2 / SERVITRONIC Externo) y Temporizador P1–P4 */}
      {token && user && (
        <TicketEscalationPanel
          token={token}
          currentUser={user}
          ticket={ticket}
          attachments={attachments}
          escalations={escalations}
          slaStatus={slaStatus}
          canEscalate={canEscalate}
          onRefresh={loadDetail}
        />
      )}

      {/* US-27: Mesa Técnica (Consultas y Opiniones — Lectura separada de aprobación) */}
      {token && user && (
        <TicketTechnicalTablePanel
          token={token}
          currentUser={user}
          ticket={ticket}
          attachments={attachments}
          consultations={consultations}
          internalUsers={internalUsers}
          canPropose={canProposeConsultation}
          onRefresh={loadDetail}
        />
      )}

      {/* US-28: Decisiones Versionadas y Autoridad Delegada (AC03) */}
      {token && user && (
        <TicketDecisionsPanel
          token={token}
          currentUser={user}
          ticket={ticket}
          decisions={decisions}
          delegation={delegation}
          internalUsers={internalUsers}
          canPropose={canProposeConsultation}
          onRefresh={loadDetail}
        />
      )}

      {/* Compositor US-23: Cámara/Galería/Logs + Previsualización + Progreso + Reintento + Verificación AC06 */}
      {canIntervene && token && (
        <InterventionComposer
          token={token}
          ticketId={ticket.id}
          assetId={ticket.asset_id}
          ticketCode={ticket.code}
          onPublished={async () => {
            await loadDetail()
          }}
        />
      )}

      {/* Evidencias privadas vinculadas + Línea de tiempo */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-5">
        <div className="lg:col-span-2 rounded-2xl border border-slate-800 bg-slate-900/70 p-4 sm:p-5 space-y-3">
          <h3 className="text-sm font-bold text-slate-100">
            Bitácora e Intervenciones ({interventions.length})
          </h3>
          {interventions.length === 0 ? (
            <p className="text-xs text-slate-500 py-4 text-center">
              Aún no se registran avances en esta orden de trabajo.
            </p>
          ) : (
            <div className="space-y-3">
              {interventions.map((iv) => (
                <div key={iv.id} className="rounded-xl border border-slate-800 bg-slate-950/70 p-3.5 space-y-2">
                  <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
                    <div className="flex items-center gap-2">
                      <span className="uppercase font-mono text-[10px] font-bold px-2 py-0.5 rounded bg-cyan-950/80 text-cyan-300 border border-cyan-800/60">
                        {iv.type}
                      </span>
                      <strong className="text-slate-200">{iv.author_name || `Usuario #${iv.author_id}`}</strong>
                      {iv.author_role && (
                        <span className="text-[10px] font-mono text-slate-500">({iv.author_role})</span>
                      )}
                    </div>
                    <span className="font-mono text-[11px] text-slate-400" title={formatUTCReference(iv.created_at)}>
                      {formatLocalDateTime(iv.created_at)}
                    </span>
                  </div>

                  <p className="text-sm text-slate-200 whitespace-pre-wrap">{iv.description}</p>

                  {iv.result && (
                    <p className="text-xs text-slate-300">
                      <strong className="text-slate-400">Resultado:</strong> {iv.result}
                    </p>
                  )}

                  {(iv.next_action || iv.next_due_at) && (
                    <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs bg-emerald-950/25 border border-emerald-900/40 rounded-lg px-2.5 py-1.5">
                      {iv.next_action && (
                        <span className="text-emerald-300">
                          <strong>Próxima acción:</strong> {iv.next_action}
                        </span>
                      )}
                      {iv.next_due_at && (
                        <span
                          className="font-mono text-[11px] text-amber-300"
                          title={formatUTCReference(iv.next_due_at)}
                        >
                          Plazo: {formatLocalDateTime(iv.next_due_at)}
                        </span>
                      )}
                    </div>
                  )}

                  {iv.attachments && iv.attachments.length > 0 && (
                    <div className="flex flex-wrap gap-2 pt-1">
                      {iv.attachments.map((att) => {
                        const isImg = att.mime_type.startsWith("image/")
                        return (
                          <div
                            key={att.id}
                            className="inline-flex items-center gap-1.5 rounded-lg border border-slate-700 bg-slate-900 px-2.5 py-1.5 text-[11px]"
                          >
                            <Paperclip className="w-3.5 h-3.5 text-cyan-400 shrink-0" />
                            <span className="text-slate-200 max-w-[170px] truncate" title={att.original_name}>
                              {att.original_name}
                            </span>
                            <span className="text-[10px] font-mono text-slate-500">
                              {formatFileSize(att.size_bytes)}
                            </span>
                            {isImg && (
                              <button
                                type="button"
                                onClick={() => void handlePreviewImage(att)}
                                className="p-1 rounded bg-slate-800 hover:bg-slate-700 text-cyan-300"
                                title="Ver fotografía autenticada"
                              >
                                <Eye className="w-3 h-3" />
                              </button>
                            )}
                            <button
                              type="button"
                              onClick={() => void handleDownload(att)}
                              className="p-1 rounded bg-slate-800 hover:bg-slate-700 text-emerald-300"
                              title={`Descargar (SHA-256: ${att.sha256})`}
                            >
                              <Download className="w-3 h-3" />
                            </button>
                          </div>
                        )
                      })}
                    </div>
                  )}

                  {iv.evidence_justification && (
                    <p className="text-[11px] text-amber-300/90 bg-amber-950/25 border border-amber-900/40 rounded-lg px-2.5 py-1.5">
                      <strong>Justificación sin evidencia:</strong> {iv.evidence_justification}
                    </p>
                  )}
                </div>
              ))}
            </div>
          )}
        </div>

        <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-4 sm:p-5 space-y-3">
          <h3 className="text-sm font-bold text-slate-100 flex items-center gap-2">
            <Paperclip className="w-4 h-4 text-cyan-400" /> Evidencias de la OT ({attachments.length})
          </h3>
          {attachments.length === 0 ? (
            <p className="text-xs text-slate-500 py-4 text-center">Sin archivos adjuntos.</p>
          ) : (
            <div className="space-y-2">
              {attachments.map((att) => {
                const isImg = att.mime_type.startsWith("image/")
                return (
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
                    <div className="flex items-center gap-1 shrink-0">
                      {isImg && (
                        <button
                          type="button"
                          onClick={() => void handlePreviewImage(att)}
                          className="p-2 rounded-lg bg-slate-800 hover:bg-slate-700 text-cyan-300"
                          title="Previsualizar imagen"
                        >
                          <Eye className="w-4 h-4" />
                        </button>
                      )}
                      <button
                        type="button"
                        onClick={() => void handleDownload(att)}
                        className="p-2 rounded-lg bg-slate-800 hover:bg-slate-700 text-emerald-300"
                        title="Descargar evidencia autenticada"
                      >
                        <Download className="w-4 h-4" />
                      </button>
                    </div>
                  </div>
                )
              })}
            </div>
          )}
        </div>
      </div>

      {previewModal && (
        <div
          className="fixed inset-0 z-50 bg-black/80 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={closePreview}
        >
          <div
            className="max-w-3xl w-full rounded-2xl border border-slate-700 bg-slate-950 p-4 space-y-3 shadow-2xl"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between gap-2">
              <div className="min-w-0">
                <p className="text-sm font-bold text-slate-100 truncate">{previewModal.name}</p>
                <p className="text-[11px] font-mono text-slate-400 truncate">
                  SHA-256: {previewModal.sha256}
                </p>
              </div>
              <button
                type="button"
                onClick={closePreview}
                className="p-2 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200"
              >
                <X className="w-4 h-4" />
              </button>
            </div>
            <div className="rounded-xl bg-slate-900 border border-slate-800 p-2 flex items-center justify-center max-h-[70vh] overflow-auto">
              {/* eslint-disable-next-line @next/next/no-img-element */}
              <img
                src={previewModal.blobUrl}
                alt={previewModal.name}
                className="max-h-[65vh] w-auto object-contain rounded-lg"
              />
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

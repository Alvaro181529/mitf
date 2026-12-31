"use client"

import React, { useState, useEffect, useMemo } from "react"
import Link from "next/link"
import {
  AuthUser,
  WorkOrderRecord,
  TechnicalGuideRecord,
  TicketGuideLinkRecord,
  GuideStepOutcome,
  fetchGuides,
  linkGuideToTicket,
  recordTicketGuideStep,
  createGuide,
} from "@/lib/fieldServiceApi"
import { MobileFriendlySelect, MobileSelectOption } from "@/components/field/MobileFriendlySelect"
import { formatLocalDateTime } from "@/lib/datetime"
import {
  BookOpen,
  Link2,
  CheckCircle2,
  AlertTriangle,
  Plus,
  ExternalLink,
  ShieldCheck,
} from "lucide-react"

interface TicketGuidesPanelProps {
  token: string
  currentUser: AuthUser
  ticket: WorkOrderRecord
  linkedGuides: TicketGuideLinkRecord[]
  hasVerification: boolean
  hasGuideOrDraft: boolean
  canIntervene: boolean
  onRefresh: () => Promise<void>
}

const OUTCOME_OPTIONS: {
  value: Exclude<GuideStepOutcome, "pendiente">
  label: string
  cls: string
}[] = [
  { value: "confirmado", label: "Confirmado", cls: "bg-emerald-950/80 text-emerald-200 border-emerald-700/70" },
  { value: "no_conforme", label: "No conforme", cls: "bg-rose-950/80 text-rose-200 border-rose-700/70" },
  { value: "inconcluso", label: "Inconcluso", cls: "bg-amber-950/80 text-amber-200 border-amber-700/70" },
  { value: "no_aplicable", label: "N/A", cls: "bg-slate-800 text-slate-300 border-slate-600" },
]

export function TicketGuidesPanel({
  token,
  currentUser,
  ticket,
  linkedGuides,
  hasVerification,
  hasGuideOrDraft,
  canIntervene,
  onRefresh,
}: TicketGuidesPanelProps) {
  const [availableGuides, setAvailableGuides] = useState<TechnicalGuideRecord[]>([])
  const [selectedVerId, setSelectedVerId] = useState("")
  const [notesByStep, setNotesByStep] = useState<Record<string, string>>({})
  const [busy, setBusy] = useState(false)
  const [errorMsg, setErrorMsg] = useState<string | null>(null)
  const [successMsg, setSuccessMsg] = useState<string | null>(null)

  const isExterno = currentUser.role === "externo"

  useEffect(() => {
    if (isExterno || !token) return
    let active = true
    const run = async () => {
      try {
        const res = await fetchGuides(token)
        if (active) setAvailableGuides(res.data || [])
      } catch {
        // ignore
      }
    }
    void run()
    return () => {
      active = false
    }
  }, [token, isExterno])

  const guideOptions: MobileSelectOption[] = useMemo(() => {
    const opts: MobileSelectOption[] = []
    for (const g of availableGuides) {
      const ver = g.current_version
      if (!ver || ver.status === "archivado") continue
      opts.push({
        value: String(ver.id),
        label: `${g.reference_code} (rev.${ver.revision}) · ${g.subsystem}`,
        description: `${g.manufacturer} ${g.model} — ${g.symptom}`,
        badge: ver.status.toUpperCase(),
      })
    }
    return opts
  }, [availableGuides])

  if (isExterno) return null

  const handleLinkGuide = async () => {
    if (!selectedVerId) return
    setBusy(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const res = await linkGuideToTicket(token, ticket.id, Number(selectedVerId))
      setSuccessMsg(res.message)
      setSelectedVerId("")
      await onRefresh()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "No se pudo vincular la guía")
    } finally {
      setBusy(false)
    }
  }

  const handleCreateDraftFromTicket = async () => {
    setBusy(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const res = await createGuide(token, {
        reference_code: `DRAFT-${ticket.code}`,
        manufacturer: ticket.manufacturer || "SIGNA",
        model: ticket.model || ticket.modality || "Equipo",
        modality: ticket.modality || "CT",
        subsystem: ticket.title,
        fault_codes: ticket.fault_code ? [ticket.fault_code] : [],
        symptom: ticket.title,
        scope: `Borrador técnico generado desde ${ticket.code}`,
        source_work_order_id: ticket.id,
        steps: [
          {
            title: "Verificación y solución aplicada en campo",
            instruction: ticket.next_action || "Documentar pasos realizados y resultados confirmados",
            expected_result: "Equipo operativo sin recurrencia de alarma",
          },
        ],
      })
      setSuccessMsg(res.message + " y vinculada a esta OT.")
      await onRefresh()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Error creando borrador desde la OT")
    } finally {
      setBusy(false)
    }
  }

  const handleStepOutcome = async (
    verId: number,
    stepNum: number,
    outcome: Exclude<GuideStepOutcome, "pendiente">
  ) => {
    const key = `${verId}:${stepNum}`
    const notes = (notesByStep[key] || "").trim()
    if ((outcome === "no_conforme" || outcome === "no_aplicable") && notes.length < 3) {
      setErrorMsg(
        `Para marcar el paso ${stepNum} como '${outcome}', ingresa una breve justificación en notas.`
      )
      return
    }
    setBusy(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const res = await recordTicketGuideStep(token, ticket.id, verId, stepNum, {
        outcome,
        notes: notes || undefined,
      })
      setSuccessMsg(res.message)
      await onRefresh()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "No se pudo guardar el resultado del paso")
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="rounded-2xl border border-slate-800 bg-slate-900/75 p-4 sm:p-5 space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h2 className="text-sm font-bold text-slate-100 flex items-center gap-2">
            <BookOpen className="w-4 h-4 text-cyan-400" />
            Procedimientos Vinculados &amp; Requisitos de Cierre AC06 ({linkedGuides.length})
          </h2>
          <p className="text-xs text-slate-400 mt-0.5">
            US-30 · Vinculación inmutable por versión exacta. Cierre exige verificación + guía vinculada o borrador pendiente.
          </p>
        </div>
        <Link
          href="/field/guides"
          className="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-cyan-300 text-xs font-semibold border border-slate-700"
        >
          Biblioteca <ExternalLink className="w-3.5 h-3.5" />
        </Link>
      </div>

      {/* Checklist AC06 */}
      <div className="grid grid-cols-1 sm:grid-cols-2 gap-2 text-xs">
        <div
          className={`rounded-xl border px-3 py-2 flex items-center gap-2 ${
            hasVerification
              ? "border-emerald-800/60 bg-emerald-950/25 text-emerald-200"
              : "border-amber-800/60 bg-amber-950/25 text-amber-200"
          }`}
        >
          <ShieldCheck className="w-4 h-4 shrink-0" />
          <span>
            1. Verificación documentada: <strong>{hasVerification ? "CUMPLIDO" : "Pendiente"}</strong>
          </span>
        </div>
        <div
          className={`rounded-xl border px-3 py-2 flex items-center gap-2 ${
            hasGuideOrDraft
              ? "border-emerald-800/60 bg-emerald-950/25 text-emerald-200"
              : "border-amber-800/60 bg-amber-950/25 text-amber-200"
          }`}
        >
          <BookOpen className="w-4 h-4 shrink-0" />
          <span>
            2. Guía vinculada o borrador: <strong>{hasGuideOrDraft ? "CUMPLIDO" : "Pendiente (AC06)"}</strong>
          </span>
        </div>
      </div>

      {errorMsg && (
        <div className="rounded-xl border border-rose-800/70 bg-rose-950/60 p-3 text-xs text-rose-200 flex items-center gap-2">
          <AlertTriangle className="w-4 h-4 text-rose-400 shrink-0" />
          <span>{errorMsg}</span>
        </div>
      )}
      {successMsg && (
        <div className="rounded-xl border border-emerald-800/70 bg-emerald-950/60 p-3 text-xs text-emerald-200 flex items-center gap-2">
          <CheckCircle2 className="w-4 h-4 text-emerald-400 shrink-0" />
          <span>{successMsg}</span>
        </div>
      )}

      {/* Vincular guía existente o crear borrador */}
      {canIntervene && ticket.status !== "cerrada" && (
        <div className="flex flex-col sm:flex-row gap-2">
          <div className="flex-1">
            <MobileFriendlySelect
              value={selectedVerId}
              onChange={setSelectedVerId}
              options={guideOptions}
              placeholder="Seleccionar procedimiento versionado para vincular..."
              modalTitle="Vincular Guía Técnica a la OT"
              searchable
            />
          </div>
          <button
            type="button"
            disabled={!selectedVerId || busy}
            onClick={() => void handleLinkGuide()}
            className="inline-flex items-center justify-center gap-1.5 px-3.5 py-2.5 rounded-xl bg-cyan-600 hover:bg-cyan-500 text-white text-xs font-bold disabled:opacity-50"
          >
            <Link2 className="w-4 h-4" /> Vincular
          </button>
          <button
            type="button"
            disabled={busy}
            onClick={() => void handleCreateDraftFromTicket()}
            className="inline-flex items-center justify-center gap-1.5 px-3.5 py-2.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-100 border border-slate-700 text-xs font-semibold disabled:opacity-50"
          >
            <Plus className="w-4 h-4 text-cyan-400" /> Crear Borrador
          </button>
        </div>
      )}

      {/* Guías vinculadas con registro de pasos */}
      {linkedGuides.length === 0 ? (
        <p className="text-xs text-slate-500">
          Sin procedimientos vinculados todavía. Vincula una guía validada o crea un borrador pendiente antes de cerrar.
        </p>
      ) : (
        <div className="space-y-4">
          {linkedGuides.map((lg) => (
            <div
              key={lg.id}
              className="rounded-xl border border-slate-800 bg-slate-950/75 p-4 space-y-3"
            >
              <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="font-mono font-bold text-cyan-300">
                    {lg.reference_code} · rev.{lg.revision}
                  </span>
                  <span className="px-2 py-0.5 rounded text-[10px] font-bold uppercase bg-emerald-950/70 text-emerald-200 border border-emerald-800/60">
                    {lg.guide_status}
                  </span>
                  <span className="text-slate-300 font-semibold">{lg.subsystem}</span>
                </div>
                <span className="text-[11px] text-slate-500">
                  Vinculada por {lg.linked_by_name} · {formatLocalDateTime(lg.linked_at)}
                </span>
              </div>

              <div className="space-y-2.5">
                {lg.steps.map((step) => {
                  const key = `${lg.guide_version_id}:${step.step_number}`
                  return (
                    <div
                      key={key}
                      className="rounded-lg border border-slate-800 bg-slate-900/70 p-3 space-y-2 text-xs"
                    >
                      <div className="flex flex-wrap items-start justify-between gap-2">
                        <div>
                          <p className="font-semibold text-slate-100">
                            Paso {step.step_number}: {step.step_title}
                          </p>
                          <p className="text-slate-300 mt-0.5">{step.step_instruction}</p>
                          {step.expected_result && (
                            <p className="text-[11px] text-emerald-300/85 mt-0.5">
                              Esperado: {step.expected_result}
                            </p>
                          )}
                        </div>
                        <span className="px-2 py-0.5 rounded text-[10px] font-mono uppercase font-bold bg-slate-800 text-cyan-300 border border-slate-700 shrink-0">
                          {step.outcome}
                        </span>
                      </div>

                      {step.notes && (
                        <p className="text-[11px] text-slate-300 bg-slate-950/60 rounded px-2 py-1">
                          <strong>Nota ({step.recorded_by_name}):</strong> {step.notes}
                        </p>
                      )}

                      {canIntervene && ticket.status !== "cerrada" && (
                        <div className="flex flex-col sm:flex-row gap-2 pt-1">
                          <input
                            type="text"
                            value={notesByStep[key] ?? step.notes ?? ""}
                            onChange={(e) =>
                              setNotesByStep((prev) => ({ ...prev, [key]: e.target.value }))
                            }
                            placeholder="Nota / medición / justificación del paso..."
                            className="flex-1 rounded-lg border border-slate-700 bg-slate-950 px-2.5 py-1.5 text-xs text-slate-100"
                          />
                          <div className="flex flex-wrap gap-1">
                            {OUTCOME_OPTIONS.map((opt) => (
                              <button
                                key={opt.value}
                                type="button"
                                disabled={busy}
                                onClick={() =>
                                  void handleStepOutcome(lg.guide_version_id, step.step_number, opt.value)
                                }
                                className={`px-2 py-1 rounded-lg text-[11px] font-semibold border transition-colors ${
                                  step.outcome === opt.value
                                    ? opt.cls
                                    : "bg-slate-950 text-slate-400 border-slate-800 hover:text-slate-200"
                                }`}
                              >
                                {opt.label}
                              </button>
                            ))}
                          </div>
                        </div>
                      )}
                    </div>
                  )
                })}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

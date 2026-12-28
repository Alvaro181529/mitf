"use client"

import React, { useState, useEffect, useCallback } from "react"
import Link from "next/link"
import { useAuth } from "@/context/AuthContext"
import {
  ManagementDashboardRecord,
  fetchManagementDashboard,
  updateDelegationSettings,
  evaluateEscalationTimers,
} from "@/lib/fieldServiceApi"
import { formatLocalDateTime } from "@/lib/datetime"
import {
  Briefcase,
  AlertTriangle,
  Clock,
  Gavel,
  ArrowUpRight,
  RefreshCw,
  CheckCircle2,
  Users,
  Lock,
  Activity,
  ChevronRight,
  FileWarning,
} from "lucide-react"

export function ManagementDashboardView() {
  const { token, user } = useAuth()
  const [dash, setDash] = useState<ManagementDashboardRecord | null>(null)
  const [loading, setLoading] = useState(true)
  const [errorMsg, setErrorMsg] = useState<string | null>(null)
  const [successMsg, setSuccessMsg] = useState<string | null>(null)

  const [delegReason, setDelegReason] = useState("")
  const [savingDeleg, setSavingDeleg] = useState(false)
  const [evaluating, setEvaluating] = useState(false)

  const loadDashboard = useCallback(async () => {
    if (!token) return
    setLoading(true)
    setErrorMsg(null)
    try {
      const res = await fetchManagementDashboard(token)
      setDash(res.data)
      setDelegReason(res.data.delegation?.reason || "")
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Error cargando Panel Gerencial de Dirección")
    } finally {
      setLoading(false)
    }
  }, [token])

  useEffect(() => {
    let active = true
    const run = async () => {
      if (!active || !token) return
      await loadDashboard()
    }
    void run()
    return () => {
      active = false
    }
  }, [token, loadDashboard])

  const handleToggleDelegation = async (nextActive: boolean) => {
    if (!token) return
    setSavingDeleg(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const res = await updateDelegationSettings(token, {
        active: nextActive,
        reason:
          delegReason.trim() ||
          (nextActive
            ? "Delegación activada por Dirección (consenso dual Jhonathan + Walter)"
            : "Dirección disponible — delegación desactivada"),
      })
      setSuccessMsg(res.message)
      await loadDashboard()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "No se pudo actualizar la autoridad delegada")
    } finally {
      setSavingDeleg(false)
    }
  }

  const handleEvaluateSLA = async () => {
    if (!token) return
    setEvaluating(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const res = await evaluateEscalationTimers(token)
      const d = res.data
      setSuccessMsg(
        `Evaluación SLA completada (${d.open_tickets_checked} OT): ${d.alerts_created} alertas nuevas, ${d.escalations_created} auto-escalamientos, ${d.alerts_skipped_dedup} duplicados omitidos.`
      )
      await loadDashboard()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Error evaluando SLA")
    } finally {
      setEvaluating(false)
    }
  }

  if (loading && !dash) {
    return (
      <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-8 text-center text-sm text-slate-400">
        Cargando Panel Gerencial de Dirección...
      </div>
    )
  }

  if (!dash) {
    return (
      <div className="rounded-2xl border border-rose-800/70 bg-rose-950/30 p-6 text-center text-sm text-rose-200">
        {errorMsg || "No se pudo cargar el Panel Gerencial."}
      </div>
    )
  }

  const k = dash.kpis

  return (
    <div className="space-y-6">
      {/* Cabecera Ejecutiva */}
      <div className="rounded-2xl border border-slate-800 bg-gradient-to-br from-slate-900 via-slate-900 to-amber-950/25 p-5 flex flex-col lg:flex-row lg:items-center justify-between gap-4">
        <div className="space-y-1">
          <div className="flex items-center gap-2">
            <span className="inline-flex items-center gap-1 text-[11px] font-mono px-2.5 py-0.5 rounded-full bg-amber-950/80 text-amber-300 border border-amber-700/60">
              <Briefcase className="w-3.5 h-3.5" /> Dirección SIGNA · US-28 &amp; US-29
            </span>
            <span className="text-[11px] text-slate-400">
              Actualizado: {formatLocalDateTime(dash.generated_at)}
            </span>
          </div>
          <h1 className="text-xl font-bold text-slate-100">
            Panel Gerencial de Seguimiento y Decisiones
          </h1>
          <p className="text-xs sm:text-sm text-slate-400">
            Visión global para {user?.full_name}: OT activas, críticas, vencidas, sin seguimiento, decisiones pendientes, escalaciones y tiempos de respuesta.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            disabled={evaluating}
            onClick={() => void handleEvaluateSLA()}
            className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-orange-950/70 hover:bg-orange-900/70 text-orange-200 border border-orange-700/60 text-xs font-semibold disabled:opacity-50"
          >
            <Clock className={`w-3.5 h-3.5 ${evaluating ? "animate-spin" : ""}`} />
            Evaluar SLA P1–P4
          </button>
          <button
            type="button"
            disabled={loading}
            onClick={() => void loadDashboard()}
            className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 text-xs font-semibold disabled:opacity-50"
          >
            <RefreshCw className={`w-3.5 h-3.5 ${loading ? "animate-spin text-cyan-400" : ""}`} />
            Actualizar
          </button>
        </div>
      </div>

      {errorMsg && (
        <div className="rounded-xl border border-rose-800/70 bg-rose-950/60 px-4 py-3 text-xs text-rose-200 flex items-center gap-2">
          <AlertTriangle className="w-4 h-4 shrink-0 text-rose-400" />
          <span>{errorMsg}</span>
        </div>
      )}
      {successMsg && (
        <div className="rounded-xl border border-emerald-800/70 bg-emerald-950/60 px-4 py-3 text-xs text-emerald-200 flex items-center gap-2">
          <CheckCircle2 className="w-4 h-4 shrink-0 text-emerald-400" />
          <span>{successMsg}</span>
        </div>
      )}

      {/* Control de Autoridad Delegada (US-28 / AC03) */}
      <div className="rounded-2xl border border-slate-800 bg-slate-900/80 p-4 sm:p-5 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2.5">
            {dash.delegation.active ? (
              <Users className="w-5 h-5 text-emerald-400" />
            ) : (
              <Lock className="w-5 h-5 text-amber-400" />
            )}
            <div>
              <h2 className="text-sm font-bold text-slate-100">
                Autoridad Delegada (Jhonathan + Walter — Consenso Dual 2/2)
              </h2>
              <p className="text-xs text-slate-400">
                {dash.delegation.active
                  ? "ACTIVA: Jhonathan y Walter pueden aprobar conjuntamente decisiones técnicas dentro de límites (2 aprobaciones en misma versión)."
                  : "INACTIVA: Dirección disponible — solo Manuel aprueba decisiones técnicas y económicas."}
              </p>
            </div>
          </div>
          <span
            className={`px-3 py-1 rounded-full text-xs font-bold border ${
              dash.delegation.active
                ? "bg-emerald-950/80 text-emerald-200 border-emerald-700/70"
                : "bg-slate-800 text-slate-300 border-slate-700"
            }`}
          >
            {dash.delegation.active ? "DELEGACIÓN ACTIVA" : "DIRECCIÓN DIRECTA"}
          </span>
        </div>

        <div className="flex flex-col sm:flex-row gap-2">
          <input
            type="text"
            value={delegReason}
            onChange={(e) => setDelegReason(e.target.value)}
            placeholder="Motivo o vigencia de delegación (ej. Viaje técnico Dirección 28–30 dic)..."
            className="flex-1 rounded-xl border border-slate-700 bg-slate-950 px-3 py-2 text-xs text-slate-100"
          />
          {dash.delegation.active ? (
            <button
              type="button"
              disabled={savingDeleg}
              onClick={() => void handleToggleDelegation(false)}
              className="px-4 py-2 rounded-xl bg-amber-600 hover:bg-amber-500 text-white text-xs font-bold disabled:opacity-50"
            >
              Desactivar Delegación
            </button>
          ) : (
            <button
              type="button"
              disabled={savingDeleg}
              onClick={() => void handleToggleDelegation(true)}
              className="px-4 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-bold disabled:opacity-50"
            >
              Activar Delegación Dual
            </button>
          )}
        </div>
      </div>

      {/* 8 Tarjetas KPI Ejecutivas */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-3">
        {[
          { label: "OT Activas", val: k.active_tickets, sub: `${k.total_tickets} totales`, cls: "text-cyan-300" },
          { label: "Críticas P1", val: k.critical_p1_tickets, sub: "Máxima prioridad", cls: "text-rose-400" },
          { label: "Vencidas", val: k.overdue_tickets, sub: `${k.sla_breached_count} SLA superado`, cls: "text-amber-400" },
          { label: "Sin Seguimiento", val: k.no_followup_tickets, sub: "Sin avance o próx. acción", cls: "text-orange-400" },
          {
            label: "Decisiones Pend.",
            val: k.pending_decisions_count,
            sub: `${k.escalated_disagreements} desacuerdos escalados`,
            cls: "text-purple-400",
          },
          { label: "Escalaciones Abiertas", val: k.open_escalations_count, sub: "Daniel / SERVITRONIC", cls: "text-rose-300" },
          {
            label: "1ra Respuesta Prom.",
            val: `${k.avg_first_response_minutes} min`,
            sub: "Creación → 1er avance",
            cls: "text-emerald-300",
          },
          {
            label: "Resolución Prom.",
            val: `${k.avg_resolution_hours} h`,
            sub: `${k.open_consultations_count} consultas abiertas`,
            cls: "text-sky-300",
          },
        ].map((card) => (
          <div
            key={card.label}
            className="rounded-2xl border border-slate-800 bg-slate-900/75 p-4 space-y-1"
          >
            <span className="text-xs font-semibold text-slate-400 block">{card.label}</span>
            <p className={`text-2xl font-bold font-mono ${card.cls}`}>{card.val}</p>
            <p className="text-[11px] text-slate-500">{card.sub}</p>
          </div>
        ))}
      </div>

      {/* 2 Columnas: Decisiones Pendientes + Escalaciones Abiertas */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-5">
        <div className="rounded-2xl border border-slate-800 bg-slate-900/75 p-4 space-y-3">
          <h3 className="text-sm font-bold text-slate-100 flex items-center gap-2">
            <Gavel className="w-4 h-4 text-amber-400" />
            Decisiones Pendientes y Desacuerdos ({dash.pending_decisions.length})
          </h3>
          {dash.pending_decisions.length === 0 ? (
            <p className="text-xs text-slate-500 py-4 text-center">
              Sin decisiones pendientes de aprobación.
            </p>
          ) : (
            <div className="space-y-2.5">
              {dash.pending_decisions.map((d) => (
                <Link
                  key={d.id}
                  href={`/field/tickets/${d.work_order_id}`}
                  className="block rounded-xl border border-slate-800 hover:border-amber-600/60 bg-slate-950/70 p-3 space-y-1 transition-colors"
                >
                  <div className="flex items-center justify-between gap-2 text-xs">
                    <span className="font-mono font-bold text-cyan-300">
                      {d.work_order_code} · Decisión #{d.id} v{d.version}
                    </span>
                    <span
                      className={`px-2 py-0.5 rounded text-[10px] font-bold ${
                        d.status === "escalated_disagreement"
                          ? "bg-rose-950/80 text-rose-200 border border-rose-700/70"
                          : "bg-amber-950/80 text-amber-200 border border-amber-700/70"
                      }`}
                    >
                      {d.status === "escalated_disagreement" ? "DESACUERDO ESCALADO" : d.scope.toUpperCase()}
                    </span>
                  </div>
                  <p className="text-xs text-slate-200 line-clamp-2">{d.proposal}</p>
                  <p className="text-[11px] text-slate-400 flex items-center justify-between">
                    <span>
                      Quórum: {d.summary.valid_approval_count}/{d.summary.required_approvals} · Por {d.created_by_name}
                    </span>
                    <ChevronRight className="w-3.5 h-3.5 text-slate-500" />
                  </p>
                </Link>
              ))}
            </div>
          )}
        </div>

        <div className="rounded-2xl border border-slate-800 bg-slate-900/75 p-4 space-y-3">
          <h3 className="text-sm font-bold text-slate-100 flex items-center gap-2">
            <ArrowUpRight className="w-4 h-4 text-orange-400" />
            Escalaciones Abiertas ({dash.open_escalations.length})
          </h3>
          {dash.open_escalations.length === 0 ? (
            <p className="text-xs text-slate-500 py-4 text-center">
              Sin escalaciones técnicas pendientes.
            </p>
          ) : (
            <div className="space-y-2.5">
              {dash.open_escalations.map((e) => (
                <Link
                  key={e.id}
                  href={`/field/tickets/${e.work_order_id}`}
                  className="block rounded-xl border border-slate-800 hover:border-orange-600/60 bg-slate-950/70 p-3 space-y-1 transition-colors"
                >
                  <div className="flex items-center justify-between gap-2 text-xs">
                    <span className="font-mono font-bold text-cyan-300">
                      {e.work_order_code} · {e.level === "externo" ? "SERVITRONIC" : "Daniel Nivel 2"}
                    </span>
                    <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-rose-950/80 text-rose-200 border border-rose-700/60">
                      {e.work_order_priority} · {e.status}
                    </span>
                  </div>
                  <p className="text-xs text-slate-200 line-clamp-2">{e.reason}</p>
                  <p className="text-[11px] text-slate-400 flex items-center justify-between">
                    <span>
                      Destinatario: {e.target_user_name} · {formatLocalDateTime(e.created_at)}
                    </span>
                    <ChevronRight className="w-3.5 h-3.5 text-slate-500" />
                  </p>
                </Link>
              ))}
            </div>
          )}
        </div>
      </div>

      {/* Tabla de OT que Requieren Atención Gerencial */}
      <div className="rounded-2xl border border-slate-800 bg-slate-900/75 p-4 space-y-3">
        <h3 className="text-sm font-bold text-slate-100 flex items-center gap-2">
          <FileWarning className="w-4 h-4 text-rose-400" />
          OT Críticas, Vencidas o Sin Seguimiento ({dash.attention_tickets.length})
        </h3>
        {dash.attention_tickets.length === 0 ? (
          <p className="text-xs text-slate-500 py-4 text-center">
            Todas las órdenes de trabajo activas están al día y dentro de metas SLA.
          </p>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-xs text-left">
              <thead className="bg-slate-950/70 text-[11px] uppercase text-slate-400 border-b border-slate-800">
                <tr>
                  <th className="px-3 py-2.5">OT / Prioridad</th>
                  <th className="px-3 py-2.5">Equipo y Falla</th>
                  <th className="px-3 py-2.5">Estado / Titular</th>
                  <th className="px-3 py-2.5">Alertas de Atención</th>
                  <th className="px-3 py-2.5 text-right">Acción</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800/70">
                {dash.attention_tickets.map((row) => (
                  <tr key={row.work_order.id} className="hover:bg-slate-800/30">
                    <td className="px-3 py-2.5 font-mono whitespace-nowrap">
                      <span className="font-bold text-cyan-300">{row.work_order.code}</span>
                      <span className="ml-2 px-1.5 py-0.5 rounded bg-rose-950/80 text-rose-200 text-[10px] font-bold">
                        {row.work_order.priority}
                      </span>
                    </td>
                    <td className="px-3 py-2.5">
                      <p className="font-semibold text-slate-200">{row.work_order.title}</p>
                      <p className="text-[11px] text-slate-400">
                        {row.work_order.manufacturer} {row.work_order.model} · {row.work_order.site}
                      </p>
                    </td>
                    <td className="px-3 py-2.5">
                      <span className="px-2 py-0.5 rounded bg-slate-800 text-slate-200 text-[10px] font-mono">
                        {row.work_order.status}
                      </span>
                      <p className="text-[11px] text-slate-400 mt-0.5">
                        {row.work_order.primary_assignee_name || "Sin titular"}
                      </p>
                    </td>
                    <td className="px-3 py-2.5">
                      <div className="flex flex-wrap gap-1">
                        {row.attention_reasons.map((reason) => (
                          <span
                            key={reason}
                            className="px-2 py-0.5 rounded bg-amber-950/70 text-amber-200 border border-amber-800/60 text-[10px]"
                          >
                            {reason}
                          </span>
                        ))}
                      </div>
                    </td>
                    <td className="px-3 py-2.5 text-right">
                      <Link
                        href={`/field/tickets/${row.work_order.id}`}
                        className="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-cyan-950/80 hover:bg-cyan-900/80 text-cyan-200 border border-cyan-700/60 text-[11px] font-semibold"
                      >
                        <Activity className="w-3 h-3" /> Abrir OT
                      </Link>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  )
}

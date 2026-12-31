"use client"

import React, { useState, useEffect, useCallback } from "react"
import Link from "next/link"
import { useAuth } from "@/context/AuthContext"
import {
  WorkOrderRecord,
  WorkOrderSummaryRecord,
  fetchTickets,
  fetchTicketsSummary,
  evaluateEscalationTimers,
} from "@/lib/fieldServiceApi"
import { formatLocalDateTime } from "@/lib/datetime"
import { OfflineSyncBar } from "@/components/field/OfflineSyncBar"
import {
  PlusCircle,
  AlertTriangle,
  Clock,
  MessageSquareMore,
  ClipboardCheck,
  Search,
  RefreshCw,
  Paperclip,
  MessageSquarePlus,
  Radio,
  Smartphone,
  ChevronRight,
  X,
  UserCheck,
} from "lucide-react"

type QuickFilter = "all" | "mine" | "critical" | "overdue" | "consultations"
type OriginFilter = "" | "manual" | "telemetry_ct" | "telemetry_mri"

const STATUS_LABELS: Record<string, string> = {
  recibida: "Recibida",
  asignada: "Asignada",
  en_diagnostico: "En diagnóstico",
  en_revision: "En revisión",
  escalada: "Escalada",
  pendiente_decision: "Pend. decisión",
  en_ejecucion: "En ejecución",
  en_verificacion: "En verificación",
  cerrada: "Cerrada",
  reabierta: "Reabierta",
}

function priorityClasses(p: string): string {
  switch (p) {
    case "P1":
      return "bg-rose-950/80 text-rose-300 border-rose-700/70"
    case "P2":
      return "bg-orange-950/80 text-orange-300 border-orange-700/70"
    case "P3":
      return "bg-amber-950/80 text-amber-300 border-amber-700/70"
    default:
      return "bg-sky-950/80 text-sky-300 border-sky-700/70"
  }
}

function originBadge(origin: string): { label: string; cls: string; isAuto: boolean } {
  if (origin === "telemetry_ct") {
    return {
      label: "Auto MITF · CT",
      cls: "bg-cyan-950/80 text-cyan-300 border-cyan-700/60",
      isAuto: true,
    }
  }
  if (origin === "telemetry_mri") {
    return {
      label: "Auto MITF · MRI",
      cls: "bg-purple-950/80 text-purple-300 border-purple-700/60",
      isAuto: true,
    }
  }
  return {
    label: "Manual Móvil",
    cls: "bg-slate-800/90 text-slate-300 border-slate-700",
    isAuto: false,
  }
}

export function FieldHomeView() {
  const { token, user, hasPermission } = useAuth()
  const canCreate = user?.role === "superadmin" || hasPermission("work_orders:create")
  const canEvaluateTimers = user?.role === "superadmin" || hasPermission("work_orders:read_all")

  const [summary, setSummary] = useState<WorkOrderSummaryRecord | null>(null)
  const [tickets, setTickets] = useState<WorkOrderRecord[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [evaluating, setEvaluating] = useState(false)
  const [evalNotice, setEvalNotice] = useState<string | null>(null)

  const [quickFilter, setQuickFilter] = useState<QuickFilter>("all")
  const [originFilter, setOriginFilter] = useState<OriginFilter>("")
  const [search, setSearch] = useState("")

  const loadData = useCallback(async () => {
    if (!token) return
    setLoading(true)
    setError(null)
    try {
      const [sumRes, listRes] = await Promise.all([
        fetchTicketsSummary(token),
        fetchTickets(token, {
          origin: originFilter || undefined,
          mine: quickFilter === "mine" ? true : undefined,
          critical: quickFilter === "critical" ? true : undefined,
          overdue: quickFilter === "overdue" ? true : undefined,
          pending_consultation: quickFilter === "consultations" ? true : undefined,
          search: search.trim() || undefined,
        }),
      ])
      setSummary(sumRes.data)
      setTickets(listRes.data || [])
    } catch (err) {
      setError(err instanceof Error ? err.message : "No se pudieron cargar las órdenes de trabajo")
    } finally {
      setLoading(false)
    }
  }, [token, quickFilter, originFilter, search])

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

  const kpiCards: {
    id: QuickFilter
    label: string
    value: number
    sub: string
    icon: React.ComponentType<{ className?: string }>
    activeBorder: string
    iconColor: string
  }[] = [
    {
      id: "mine",
      label: "Mis OT",
      value: summary?.my_tickets ?? 0,
      sub: "Titular / Respaldo",
      icon: ClipboardCheck,
      activeBorder: "border-cyan-500 bg-cyan-950/40",
      iconColor: "text-cyan-400",
    },
    {
      id: "critical",
      label: "Críticas P1",
      value: summary?.critical_p1 ?? 0,
      sub: "Meta resp. 15m / 2h",
      icon: AlertTriangle,
      activeBorder: "border-rose-500 bg-rose-950/40",
      iconColor: "text-rose-400",
    },
    {
      id: "overdue",
      label: "Vencidas",
      value: summary?.overdue ?? 0,
      sub: "Plazo superado",
      icon: Clock,
      activeBorder: "border-amber-500 bg-amber-950/40",
      iconColor: "text-amber-400",
    },
    {
      id: "consultations",
      label: "Consultas",
      value: summary?.pending_consultations ?? 0,
      sub: "Revisión / Decisión",
      icon: MessageSquareMore,
      activeBorder: "border-purple-500 bg-purple-950/40",
      iconColor: "text-purple-400",
    },
  ]

  return (
    <div className="space-y-5">
      {/* US-31 / AC05: Estado de conexión y cola offline IndexedDB */}
      <OfflineSyncBar onSynced={loadData} />

      {/* Cabecera táctil de Campo con botón grande de Nueva Falla */}
      <div className="rounded-2xl border border-slate-800 bg-gradient-to-br from-slate-900 via-slate-900 to-cyan-950/30 p-4 sm:p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div className="space-y-1">
          <div className="flex items-center gap-2">
            <span className="inline-flex items-center gap-1 text-[11px] font-mono px-2 py-0.5 rounded-full bg-cyan-950/80 text-cyan-300 border border-cyan-700/60">
              <Smartphone className="w-3 h-3" /> PWA Campo SIGNA
            </span>
            <span className="text-[11px] text-slate-400">
              {summary ? `${summary.total_open} abiertas · ${summary.total_all} total` : "Sincronizando..."}
            </span>
          </div>
          <h2 className="text-lg sm:text-xl font-bold text-slate-100">
            Hola, {user?.full_name?.split(" ")[0] || user?.username}
          </h2>
          <p className="text-xs sm:text-sm text-slate-400">
            Flujo único de órdenes de trabajo manuales desde celular y automáticas desde alertas CT / MRI.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {canCreate && (
            <Link
              href="/field/new"
              className="flex-1 sm:flex-none inline-flex items-center justify-center gap-2 px-4 py-3 rounded-xl bg-cyan-600 hover:bg-cyan-500 active:scale-[0.98] text-white text-sm font-bold shadow-lg shadow-cyan-600/25 transition-all min-h-[48px]"
            >
              <PlusCircle className="w-5 h-5" />
              Nueva Falla / OT
            </Link>
          )}
          <Link
            href="/field/advances"
            className="flex-1 sm:flex-none inline-flex items-center justify-center gap-2 px-3.5 py-3 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-100 text-xs sm:text-sm font-semibold border border-slate-700 transition-colors min-h-[48px]"
          >
            <MessageSquarePlus className="w-4 h-4 text-emerald-400" />
            Avance &lt;2 min
          </Link>
          {canEvaluateTimers && token && (
            <button
              type="button"
              disabled={evaluating}
              onClick={async () => {
                setEvaluating(true)
                setEvalNotice(null)
                try {
                  const res = await evaluateEscalationTimers(token)
                  const d = res.data
                  setEvalNotice(
                    `Temporizadores P1–P4 evaluados (${d.open_tickets_checked} OT abiertas): ${d.alerts_created} alertas nuevas, ${d.escalations_created} auto-escalamientos, ${d.alerts_skipped_dedup} duplicados omitidos.`
                  )
                  await loadData()
                } catch (err) {
                  setError(err instanceof Error ? err.message : "Error evaluando temporizadores")
                } finally {
                  setEvaluating(false)
                }
              }}
              className="flex-1 sm:flex-none inline-flex items-center justify-center gap-2 px-3.5 py-3 rounded-xl bg-orange-950/70 hover:bg-orange-900/70 text-orange-200 text-xs sm:text-sm font-semibold border border-orange-700/60 transition-colors min-h-[48px] disabled:opacity-50"
            >
              <Clock className={`w-4 h-4 text-orange-400 ${evaluating ? "animate-spin" : ""}`} />
              {evaluating ? "Evaluando SLA..." : "Evaluar SLA P1–P4"}
            </button>
          )}
        </div>
      </div>

      {evalNotice && (
        <div className="rounded-xl border border-orange-800/60 bg-orange-950/30 px-4 py-2.5 text-xs text-orange-200 flex items-center justify-between gap-2">
          <span>{evalNotice}</span>
          <button
            type="button"
            onClick={() => setEvalNotice(null)}
            className="text-orange-300 hover:text-white shrink-0"
          >
            <X className="w-4 h-4" />
          </button>
        </div>
      )}

      {/* 4 Tarjetas KPI Táctiles (US-21: Mis OT, Críticas, Vencidas, Consultas pendientes) */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-3">
        {kpiCards.map((card) => {
          const Icon = card.icon
          const active = quickFilter === card.id
          return (
            <button
              key={card.id}
              type="button"
              onClick={() => setQuickFilter(active ? "all" : card.id)}
              className={`text-left rounded-2xl border p-3.5 sm:p-4 transition-all active:scale-[0.98] ${
                active
                  ? card.activeBorder
                  : "border-slate-800 bg-slate-900/70 hover:border-slate-700"
              }`}
            >
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-slate-300">{card.label}</span>
                <Icon className={`w-4 h-4 ${card.iconColor}`} />
              </div>
              <div className="mt-2 flex items-baseline justify-between">
                <span className="text-2xl sm:text-3xl font-bold font-mono text-slate-100">
                  {card.value}
                </span>
                {active && (
                  <span className="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-slate-950/80 text-cyan-300 border border-cyan-700/60">
                    FILTRO
                  </span>
                )}
              </div>
              <p className="text-[11px] text-slate-400 mt-1">{card.sub}</p>
            </button>
          )
        })}
      </div>

      {/* Barra de Búsqueda + Filtros de Origen Unificado (Manual vs Auto CT vs Auto MRI) */}
      <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-3.5 space-y-3">
        <div className="flex flex-col sm:flex-row gap-2">
          <div className="relative flex-1">
            <Search className="w-4 h-4 text-slate-500 absolute left-3 top-3" />
            <input
              type="text"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="Buscar por código OT, equipo, falla, código Ermes o responsable..."
              className="w-full rounded-xl border border-slate-700 bg-slate-950 pl-9 pr-9 py-2.5 text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
            />
            {search && (
              <button
                type="button"
                onClick={() => setSearch("")}
                className="absolute right-3 top-3 text-slate-500 hover:text-slate-200"
                title="Limpiar búsqueda"
              >
                <X className="w-4 h-4" />
              </button>
            )}
          </div>
          <button
            type="button"
            onClick={() => void loadData()}
            disabled={loading}
            className="inline-flex items-center justify-center gap-1.5 px-3.5 py-2.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-200 text-xs font-semibold border border-slate-700 disabled:opacity-50"
          >
            <RefreshCw className={`w-4 h-4 ${loading ? "animate-spin text-cyan-400" : ""}`} />
            Actualizar
          </button>
        </div>

        <div className="flex flex-wrap items-center gap-1.5">
          {(
            [
              { id: "", label: `Todas (${summary?.total_all ?? tickets.length})` },
              { id: "manual", label: `Manual (${summary?.by_origin?.manual ?? 0})` },
              { id: "telemetry_ct", label: `Auto CT (${summary?.by_origin?.telemetry_ct ?? 0})` },
              { id: "telemetry_mri", label: `Auto MRI (${summary?.by_origin?.telemetry_mri ?? 0})` },
            ] as { id: OriginFilter; label: string }[]
          ).map((chip) => (
            <button
              key={chip.id || "all"}
              type="button"
              onClick={() => setOriginFilter(chip.id)}
              className={`px-3 py-1.5 rounded-lg text-xs font-semibold border transition-colors ${
                originFilter === chip.id
                  ? "bg-cyan-950/80 text-cyan-200 border-cyan-600/70"
                  : "bg-slate-950/60 text-slate-400 border-slate-800 hover:text-slate-200"
              }`}
            >
              {chip.label}
            </button>
          ))}

          {quickFilter !== "all" && (
            <button
              type="button"
              onClick={() => setQuickFilter("all")}
              className="ml-auto inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg text-xs font-semibold bg-slate-800 text-slate-300 hover:text-white"
            >
              <X className="w-3.5 h-3.5" /> Quitar filtro KPI
            </button>
          )}
        </div>
      </div>

      {error && (
        <div className="rounded-xl border border-rose-800/70 bg-rose-950/50 p-4 text-sm text-rose-200">
          {error}
        </div>
      )}

      {/* Listado Unificado de Órdenes de Trabajo (tarjetas táctiles móviles + desktop) */}
      <div className="space-y-3">
        {!loading && tickets.length === 0 ? (
          <div className="rounded-2xl border border-slate-800 bg-slate-900/60 p-8 text-center space-y-3">
            <ClipboardCheck className="w-10 h-10 text-slate-600 mx-auto" />
            <h3 className="text-sm font-bold text-slate-200">No hay órdenes de trabajo con este filtro</h3>
            <p className="text-xs text-slate-400 max-w-md mx-auto">
              Crea una nueva OT manual desde tu teléfono o abre una OT directamente desde las alertas de Diagnóstico CT o Resonador MRI.
            </p>
            {canCreate && (
              <Link
                href="/field/new"
                className="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-cyan-600 hover:bg-cyan-500 text-white text-xs font-semibold"
              >
                <PlusCircle className="w-4 h-4" /> Registrar primera OT
              </Link>
            )}
          </div>
        ) : (
          tickets.map((wo) => {
            const orig = originBadge(wo.origin)
            return (
              <div
                key={wo.id}
                className={`rounded-2xl border p-4 transition-all ${
                  wo.is_overdue
                    ? "border-rose-800/70 bg-rose-950/15 hover:border-rose-700"
                    : "border-slate-800 bg-slate-900/70 hover:border-slate-700"
                }`}
              >
                <div className="flex flex-col sm:flex-row sm:items-start justify-between gap-3">
                  <div className="space-y-1.5 min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-1.5">
                      <span className="font-mono text-xs font-bold text-cyan-300">{wo.code}</span>
                      <span className={`text-[10px] font-bold px-2 py-0.5 rounded border ${priorityClasses(wo.priority)}`}>
                        {wo.priority}
                      </span>
                      <span className="text-[10px] font-semibold px-2 py-0.5 rounded bg-slate-800 text-slate-200 border border-slate-700">
                        {STATUS_LABELS[wo.status] || wo.status}
                      </span>
                      <span className={`inline-flex items-center gap-1 text-[10px] font-semibold px-2 py-0.5 rounded border ${orig.cls}`}>
                        {orig.isAuto && <Radio className="w-2.5 h-2.5" />}
                        {orig.label}
                      </span>
                      {wo.is_overdue && (
                        <span className="text-[10px] font-bold px-2 py-0.5 rounded bg-rose-600/20 text-rose-300 border border-rose-600/50">
                          VENCIDA
                        </span>
                      )}
                    </div>

                    <Link
                      href={`/field/tickets/${wo.id}`}
                      className="block text-sm sm:text-base font-bold text-slate-100 hover:text-cyan-300 transition-colors"
                    >
                      {wo.title}
                    </Link>

                    <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-slate-400">
                      <span>
                        <strong className="text-slate-300">{wo.modality || "CT"}</strong> ·{" "}
                        {wo.manufacturer ? `${wo.manufacturer} ` : ""}
                        {wo.model || wo.asset_code || "Equipo"}
                      </span>
                      {wo.site && <span>· {wo.site}</span>}
                      {wo.fault_code && (
                        <span className="font-mono text-[11px] text-amber-300">Cód: {wo.fault_code}</span>
                      )}
                    </div>

                    {wo.next_action && (
                      <div className="text-xs text-emerald-300/90 bg-emerald-950/30 border border-emerald-900/50 rounded-lg px-2.5 py-1.5">
                        <strong>Próxima acción:</strong> {wo.next_action}
                      </div>
                    )}

                    <div className="flex flex-wrap items-center gap-x-4 gap-y-1 pt-1 text-[11px] text-slate-400">
                      <span className="inline-flex items-center gap-1">
                        <UserCheck className="w-3.5 h-3.5 text-cyan-400" />
                        Titular: <strong className="text-slate-200">{wo.primary_assignee_name || "Sin asignar"}</strong>
                        {wo.backup_assignee_name && (
                          <span className="text-slate-400"> · Resp: {wo.backup_assignee_name}</span>
                        )}
                      </span>
                      <span className="inline-flex items-center gap-1">
                        <MessageSquarePlus className="w-3.5 h-3.5 text-slate-500" />
                        {wo.interventions_count} avances
                      </span>
                      <span className="inline-flex items-center gap-1">
                        <Paperclip className="w-3.5 h-3.5 text-slate-500" />
                        {wo.attachments_count} adj.
                      </span>
                      {wo.due_at && (
                        <span className="font-mono">Plazo: {formatLocalDateTime(wo.due_at)}</span>
                      )}
                    </div>
                  </div>

                  <div className="flex sm:flex-col gap-2 shrink-0">
                    <Link
                      href={`/field/tickets/${wo.id}`}
                      className="flex-1 sm:flex-none inline-flex items-center justify-center gap-1.5 px-3.5 py-2 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-100 text-xs font-semibold border border-slate-700"
                    >
                      Abrir OT <ChevronRight className="w-3.5 h-3.5" />
                    </Link>
                    <Link
                      href={`/field/advances?ticket_id=${wo.id}`}
                      className="flex-1 sm:flex-none inline-flex items-center justify-center gap-1.5 px-3.5 py-2 rounded-xl bg-cyan-950/70 hover:bg-cyan-900/70 text-cyan-200 text-xs font-semibold border border-cyan-800/60"
                    >
                      <MessageSquarePlus className="w-3.5 h-3.5" /> Avance
                    </Link>
                  </div>
                </div>
              </div>
            )
          })
        )}
      </div>
    </div>
  )
}

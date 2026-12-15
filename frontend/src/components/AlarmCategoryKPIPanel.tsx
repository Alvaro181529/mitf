"use client"

import React, { useMemo, useState } from "react"
import { AlarmCategoryCounts } from "@/types"
import { Card } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import {
  AlertOctagon,
  ShieldAlert,
  AlertTriangle,
  AlertCircle,
  Info,
  Filter,
  X,
  PieChart,
  BarChart3,
  ExternalLink,
  CheckCircle2,
} from "lucide-react"

export type AlarmCategoryFilterValue =
  | ""
  | "CRITICAL"
  | "MAJOR"
  | "MINOR"
  | "WARNING"
  | "INFO"
  | "ALARMS"

interface AlarmCategoryKPIPanelProps {
  alarmSummary: AlarmCategoryCounts
  activeCategory: string
  onSelectCategory: (category: AlarmCategoryFilterValue) => void
  onOpenInLogs?: (category: string) => void
  title?: string
  subtitle?: string
  compact?: boolean
}

interface CategoryVisualConfig {
  key: "CRITICAL" | "MAJOR" | "MINOR" | "WARNING"
  label: string
  shortLabel: string
  description: string
  count: number
  // Colores US-11: Rojo (Críticas), Naranja (Mayores), Ámbar (Menores), Azul/Amarillo (Advertencias)
  strokeColor: string
  barBgClass: string
  dotBgClass: string
  textClass: string
  subTextClass: string
  activeCardClass: string
  idleCardClass: string
  badgeClass: string
  icon: React.ComponentType<{ className?: string }>
}

export function AlarmCategoryKPIPanel({
  alarmSummary,
  activeCategory,
  onSelectCategory,
  onOpenInLogs,
  title = "Indicadores y Distribución por Categoría de Alarma",
  subtitle = "Selecciona cualquier tarjeta, segmento del gráfico circular o barra para filtrar los eventos en tiempo real",
  compact = false,
}: AlarmCategoryKPIPanelProps) {
  const [includeInfoInChart, setIncludeInfoInChart] = useState(false)

  const categories: CategoryVisualConfig[] = useMemo(
    () => [
      {
        key: "CRITICAL",
        label: "Críticas",
        shortLabel: "Críticas",
        description: "Safe State · PDU KSS · JEDI HVDC · Rotor",
        count: alarmSummary.critical || 0,
        strokeColor: "#f43f5e", // rose-500 (Rojo)
        barBgClass: "bg-rose-500",
        dotBgClass: "bg-rose-500",
        textClass: "text-rose-300",
        subTextClass: "text-rose-400",
        activeCardClass:
          "bg-rose-950/60 border-rose-500 ring-2 ring-rose-500/40 shadow-lg shadow-rose-950/40",
        idleCardClass:
          "bg-slate-900/85 border-slate-800 hover:border-rose-500/60 hover:bg-rose-950/20",
        badgeClass: "bg-rose-950 text-rose-200 border-rose-500/60",
        icon: AlertOctagon,
      },
      {
        key: "MAJOR",
        label: "Mayores",
        shortLabel: "Mayores",
        description: "Filtro B · Aborto escaneo · Reserva imágenes",
        count: alarmSummary.major || 0,
        strokeColor: "#f97316", // orange-500 (Naranja)
        barBgClass: "bg-orange-500",
        dotBgClass: "bg-orange-500",
        textClass: "text-orange-300",
        subTextClass: "text-orange-400",
        activeCardClass:
          "bg-orange-950/60 border-orange-500 ring-2 ring-orange-500/40 shadow-lg shadow-orange-950/40",
        idleCardClass:
          "bg-slate-900/85 border-slate-800 hover:border-orange-500/60 hover:bg-orange-950/20",
        badgeClass: "bg-orange-950 text-orange-200 border-orange-500/60",
        icon: ShieldAlert,
      },
      {
        key: "MINOR",
        label: "Menores",
        shortLabel: "Menores",
        description: "IPC · Tolerancias Sec/Soft · Recuperables",
        count: alarmSummary.minor || 0,
        strokeColor: "#f59e0b", // amber-500 (Ámbar)
        barBgClass: "bg-amber-500",
        dotBgClass: "bg-amber-500",
        textClass: "text-amber-300",
        subTextClass: "text-amber-400",
        activeCardClass:
          "bg-amber-950/55 border-amber-500 ring-2 ring-amber-500/40 shadow-lg shadow-amber-950/40",
        idleCardClass:
          "bg-slate-900/85 border-slate-800 hover:border-amber-500/60 hover:bg-amber-950/20",
        badgeClass: "bg-amber-950 text-amber-200 border-amber-500/60",
        icon: AlertTriangle,
      },
      {
        key: "WARNING",
        label: "Advertencias",
        shortLabel: "Advertencias",
        description: "Embrague Pri/Soft · Paro operador · Avisos",
        count: alarmSummary.warning || 0,
        strokeColor: "#38bdf8", // sky-400 (Azul/Amarillo diferenciado de Ámbar)
        barBgClass: "bg-gradient-to-r from-sky-400 to-yellow-400",
        dotBgClass: "bg-sky-400",
        textClass: "text-sky-300",
        subTextClass: "text-yellow-300",
        activeCardClass:
          "bg-sky-950/55 border-sky-400 ring-2 ring-sky-400/40 shadow-lg shadow-sky-950/40",
        idleCardClass:
          "bg-slate-900/85 border-slate-800 hover:border-sky-400/60 hover:bg-sky-950/20",
        badgeClass: "bg-sky-950 text-sky-200 border-sky-400/60",
        icon: AlertCircle,
      },
    ],
    [alarmSummary]
  )

  const totalRecords = Math.max(alarmSummary.total_records || 0, 0)
  const totalAlarms = Math.max(alarmSummary.total_alarms || 0, 0)
  const infoCount = Math.max(alarmSummary.info || 0, 0)

  const chartItems = useMemo(() => {
    const base = categories.map((c) => ({
      key: c.key as AlarmCategoryFilterValue,
      label: c.label,
      count: c.count,
      strokeColor: c.strokeColor,
      barBgClass: c.barBgClass,
      dotBgClass: c.dotBgClass,
      textClass: c.textClass,
    }))
    if (includeInfoInChart) {
      base.push({
        key: "INFO",
        label: "Informativo",
        count: infoCount,
        strokeColor: "#64748b",
        barBgClass: "bg-slate-500",
        dotBgClass: "bg-slate-500",
        textClass: "text-slate-300",
      })
    }
    return base
  }, [categories, includeInfoInChart, infoCount])

  const chartDenominator = useMemo(() => {
    const sum = chartItems.reduce((acc, item) => acc + item.count, 0)
    return Math.max(sum, 1)
  }, [chartItems])

  const toggleCategory = (cat: AlarmCategoryFilterValue) => {
    if (activeCategory === cat) {
      onSelectCategory("")
    } else {
      onSelectCategory(cat)
    }
  }

  const pctText = (part: number, whole: number) => {
    if (whole <= 0) return "0.0%"
    const p = (part / whole) * 100
    if (part > 0 && p < 0.1) return "<0.1%"
    return `${p.toFixed(1)}%`
  }

  // Geometría del SVG Donut Chart
  const radius = 56
  const circumference = 2 * Math.PI * radius
  const donutSegments = useMemo(() => {
    let accumulatedPct = 0
    return chartItems
      .filter((item) => item.count > 0)
      .map((item) => {
        const rawPct = item.count / chartDenominator
        const visualPct = Math.max(rawPct, 0.012) // visibilidad mínima de categorías con pocos eventos (ej. Críticas)
        return { ...item, rawPct, visualPct }
      })
      .map((item, _, arr) => {
        const sumVisual = arr.reduce((a, b) => a + b.visualPct, 0) || 1
        const normalizedPct = item.visualPct / sumVisual
        const dashLength = normalizedPct * circumference
        const dashOffset = -accumulatedPct * circumference
        accumulatedPct += normalizedPct
        return {
          ...item,
          dashLength,
          dashOffset,
        }
      })
  }, [chartItems, chartDenominator, circumference])

  const activeItemForCenter = useMemo(() => {
    if (!activeCategory || activeCategory === "ALARMS") {
      return {
        label: includeInfoInChart ? "Total Bruto" : "Total Alarmas",
        value: (includeInfoInChart ? totalRecords : totalAlarms).toLocaleString(),
        sub: includeInfoInChart
          ? `${totalAlarms.toLocaleString()} alarmas`
          : `${pctText(totalAlarms, totalRecords)} del log`,
        colorClass: "text-slate-100",
      }
    }
    if (activeCategory === "INFO") {
      return {
        label: "Informativo",
        value: infoCount.toLocaleString(),
        sub: `${pctText(infoCount, totalRecords)} del log`,
        colorClass: "text-slate-300",
      }
    }
    const found = categories.find((c) => c.key === activeCategory)
    if (!found) {
      return {
        label: "Total Alarmas",
        value: totalAlarms.toLocaleString(),
        sub: `${pctText(totalAlarms, totalRecords)} del log`,
        colorClass: "text-slate-100",
      }
    }
    return {
      label: found.label,
      value: found.count.toLocaleString(),
      sub: `${pctText(found.count, totalAlarms)} alarmas`,
      colorClass: found.textClass,
    }
  }, [activeCategory, categories, includeInfoInChart, infoCount, totalAlarms, totalRecords])

  const activeCategoryLabel = useMemo(() => {
    switch (activeCategory) {
      case "CRITICAL":
        return "Críticas (Rojo)"
      case "MAJOR":
        return "Mayores (Naranja)"
      case "MINOR":
        return "Menores (Ámbar)"
      case "WARNING":
        return "Advertencias (Azul/Amarillo)"
      case "INFO":
        return "Informativo"
      case "ALARMS":
        return "Todas las Alarmas (sin Informativo)"
      default:
        return ""
    }
  }, [activeCategory])

  return (
    <section id="panel-indicadores-us11" className="space-y-4">
      {/* Encabezado y controles rápidos */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
        <div>
          <h3 className="text-sm font-bold text-slate-100 flex items-center gap-2">
            <PieChart className="w-4 h-4 text-cyan-400" />
            {title}
          </h3>
          <p className="text-xs text-slate-400 mt-0.5">{subtitle}</p>
        </div>

        <div className="flex flex-wrap items-center gap-2 text-[11px] font-mono">
          <button
            type="button"
            onClick={() => onSelectCategory("")}
            className={`px-2.5 py-1 rounded-lg border transition-colors ${
              activeCategory === ""
                ? "bg-cyan-950/80 text-cyan-200 border-cyan-500/70"
                : "bg-slate-900/70 text-slate-400 border-slate-800 hover:border-slate-600"
            }`}
          >
            Todas ({totalRecords.toLocaleString()})
          </button>
          <button
            type="button"
            onClick={() => toggleCategory("ALARMS")}
            className={`px-2.5 py-1 rounded-lg border transition-colors ${
              activeCategory === "ALARMS"
                ? "bg-blue-950/80 text-blue-200 border-blue-500/70"
                : "bg-slate-900/70 text-slate-300 border-slate-800 hover:border-slate-600"
            }`}
          >
            Solo Alarmas ({totalAlarms.toLocaleString()})
          </button>
          <button
            type="button"
            onClick={() => toggleCategory("INFO")}
            className={`px-2.5 py-1 rounded-lg border transition-colors inline-flex items-center gap-1 ${
              activeCategory === "INFO"
                ? "bg-slate-800 text-slate-100 border-slate-400"
                : "bg-slate-900/70 text-slate-400 border-slate-800 hover:border-slate-600"
            }`}
          >
            <Info className="w-3 h-3" />
            Info ({infoCount.toLocaleString()})
          </button>
        </div>
      </div>

      {/* 4 Tarjetas KPI Interactivas (Rojo, Naranja, Ámbar, Azul/Amarillo) */}
      <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
        {categories.map((cat) => {
          const Icon = cat.icon
          const isActive = activeCategory === cat.key
          const shareOfAlarms = totalAlarms > 0 ? (cat.count / totalAlarms) * 100 : 0
          return (
            <button
              key={cat.key}
              type="button"
              onClick={() => toggleCategory(cat.key)}
              aria-pressed={isActive}
              className={`group text-left rounded-xl p-4 border transition-all duration-150 ${
                isActive ? cat.activeCardClass : cat.idleCardClass
              }`}
            >
              <div className="flex items-center justify-between gap-2">
                <div className="flex items-center gap-2">
                  <span className={`w-2.5 h-2.5 rounded-full ${cat.dotBgClass}`} />
                  <span className={`text-xs font-bold uppercase tracking-wide ${cat.textClass}`}>
                    {cat.label}
                  </span>
                </div>
                <div className="flex items-center gap-1.5">
                  {isActive && (
                    <span className={`px-1.5 py-0.5 rounded border text-[9px] font-mono font-bold ${cat.badgeClass}`}>
                      ACTIVO
                    </span>
                  )}
                  <Icon className={`w-4 h-4 ${cat.subTextClass}`} />
                </div>
              </div>

              <div className="flex items-baseline justify-between gap-2 mt-2.5">
                <span className={`text-3xl font-bold font-mono ${cat.textClass}`}>
                  {cat.count.toLocaleString()}
                </span>
                <div className="text-right font-mono">
                  <div className={`text-xs font-bold ${cat.subTextClass}`}>
                    {pctText(cat.count, totalAlarms)}
                  </div>
                  <div className="text-[10px] text-slate-500">
                    {pctText(cat.count, totalRecords)} del log
                  </div>
                </div>
              </div>

              {/* Mini barra proporcional */}
              <div className="w-full h-1.5 rounded-full bg-slate-950/90 overflow-hidden mt-3 border border-slate-800/80">
                <div
                  className={`h-full rounded-full ${cat.barBgClass} transition-all duration-300`}
                  style={{ width: `${cat.count > 0 ? Math.max(shareOfAlarms, 2) : 0}%` }}
                />
              </div>

              <div className="flex items-center justify-between gap-2 mt-2 text-[10px] text-slate-400">
                <span className="truncate">{cat.description}</span>
                <span className="font-mono text-slate-500 group-hover:text-slate-300 shrink-0">
                  {isActive ? "Quitar" : "Filtrar"}
                </span>
              </div>
            </button>
          )
        })}
      </div>

      {/* Gráfico de Distribución Interactivo (solo en modo completo; en modo compacto se muestra en /diagnostics) */}
      {!compact && (
      <Card className="p-4 sm:p-5 bg-slate-900/80 border-slate-800 space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2">
            <BarChart3 className="w-4 h-4 text-cyan-400" />
            <span className="text-xs font-bold text-slate-200">
              Gráfico de Distribución por Categoría
            </span>
            <span className="text-[11px] font-mono text-slate-500">
              ({includeInfoInChart ? "4 categorías + Info" : "4 categorías de alarma"})
            </span>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              onClick={() => setIncludeInfoInChart((v) => !v)}
              className={`px-2.5 py-1 rounded-lg border text-[11px] font-mono transition-colors ${
                includeInfoInChart
                  ? "bg-slate-800 text-slate-100 border-slate-600"
                  : "bg-slate-950/70 text-slate-400 border-slate-800 hover:border-slate-700"
              }`}
            >
              {includeInfoInChart ? "Ocultar Info en gráfico" : "Incluir Info en gráfico"}
            </button>

            {onOpenInLogs && (
              <Button
                variant="outline"
                size="sm"
                onClick={() => onOpenInLogs(activeCategory)}
                className="h-7 px-2.5 text-[11px] font-mono gap-1.5 border-cyan-800/70 text-cyan-300 hover:bg-cyan-950/40"
              >
                <ExternalLink className="w-3 h-3" />
                {activeCategory ? `Ver ${activeCategoryLabel} en Registros` : "Abrir en Visor de Registros"}
              </Button>
            )}
          </div>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-12 gap-5 items-center">
          {/* Izquierda: Donut SVG interactivo */}
          <div className="lg:col-span-4 flex flex-col items-center justify-center">
            <div className="relative w-40 h-40">
              <svg viewBox="0 0 144 144" className="w-full h-full -rotate-90" role="img" aria-label="Gráfico circular de distribución de alarmas">
                <circle
                  cx="72"
                  cy="72"
                  r={radius}
                  fill="none"
                  stroke="#0f172a"
                  strokeWidth="18"
                />
                {donutSegments.map((seg) => {
                  const isSelected = activeCategory === seg.key
                  const isDimmed =
                    activeCategory !== "" &&
                    activeCategory !== "ALARMS" &&
                    activeCategory !== seg.key
                  return (
                    <circle
                      key={seg.key}
                      cx="72"
                      cy="72"
                      r={radius}
                      fill="none"
                      stroke={seg.strokeColor}
                      strokeWidth={isSelected ? 22 : 18}
                      strokeDasharray={`${seg.dashLength} ${circumference}`}
                      strokeDashoffset={seg.dashOffset}
                      opacity={isDimmed ? 0.3 : 1}
                      className="cursor-pointer transition-all duration-200 hover:opacity-100"
                      onClick={() => toggleCategory(seg.key)}
                    >
                      <title>{`${seg.label}: ${seg.count.toLocaleString()} (${pctText(seg.count, chartDenominator)}) — clic para filtrar`}</title>
                    </circle>
                  )
                })}
              </svg>
              <div className="absolute inset-0 flex flex-col items-center justify-center text-center pointer-events-none px-4">
                <span className="text-[10px] font-mono uppercase text-slate-400 leading-tight">
                  {activeItemForCenter.label}
                </span>
                <span className={`text-xl font-bold font-mono mt-0.5 ${activeItemForCenter.colorClass}`}>
                  {activeItemForCenter.value}
                </span>
                <span className="text-[10px] font-mono text-slate-500">
                  {activeItemForCenter.sub}
                </span>
              </div>
            </div>
          </div>

          {/* Derecha: Barras horizontales interactivas + barra apilada */}
          <div className="lg:col-span-8 space-y-3">
            {/* Barra apilada continua interactiva */}
            <div className="space-y-1">
              <div className="flex items-center justify-between text-[10px] font-mono text-slate-400">
                <span>Proporción acumulada (clic por segmento)</span>
                <span>{chartDenominator.toLocaleString()} eventos en gráfico</span>
              </div>
              <div className="w-full h-3.5 rounded-full overflow-hidden bg-slate-950 border border-slate-800 flex">
                {chartItems.map((item) => {
                  if (item.count === 0) return null
                  const pct = (item.count / chartDenominator) * 100
                  const isDimmed =
                    activeCategory !== "" &&
                    activeCategory !== "ALARMS" &&
                    activeCategory !== item.key
                  return (
                    <button
                      key={item.key}
                      type="button"
                      onClick={() => toggleCategory(item.key)}
                      style={{ width: `${Math.max(pct, 1.2)}%` }}
                      className={`${item.barBgClass} h-full transition-opacity ${
                        isDimmed ? "opacity-30 hover:opacity-80" : "opacity-100"
                      }`}
                      title={`${item.label}: ${item.count.toLocaleString()} (${pct.toFixed(2)}%)`}
                    />
                  )
                })}
              </div>
            </div>

            {/* Barras horizontales detalladas por categoría */}
            <div className="space-y-2">
              {chartItems.map((item) => {
                const pct = (item.count / chartDenominator) * 100
                const isSelected = activeCategory === item.key
                return (
                  <button
                    key={item.key}
                    type="button"
                    onClick={() => toggleCategory(item.key)}
                    className={`w-full text-left p-2 rounded-lg border transition-all ${
                      isSelected
                        ? "bg-slate-800/90 border-cyan-500/60"
                        : "bg-slate-950/60 border-slate-800/80 hover:border-slate-700"
                    }`}
                  >
                    <div className="flex items-center justify-between gap-2 text-xs font-mono mb-1">
                      <span className={`inline-flex items-center gap-2 font-semibold ${item.textClass}`}>
                        <span className={`w-2.5 h-2.5 rounded-sm ${item.dotBgClass}`} />
                        {item.label}
                        {isSelected && <CheckCircle2 className="w-3.5 h-3.5 text-cyan-400" />}
                      </span>
                      <span className="text-slate-200">
                        <strong>{item.count.toLocaleString()}</strong>{" "}
                        <span className="text-slate-500">({pctText(item.count, chartDenominator)})</span>
                      </span>
                    </div>
                    <div className="w-full h-2 rounded-full bg-slate-900 overflow-hidden">
                      <div
                        className={`h-full rounded-full ${item.barBgClass} transition-all duration-300`}
                        style={{ width: `${item.count > 0 ? Math.max(pct, 1.5) : 0}%` }}
                      />
                    </div>
                  </button>
                )
              })}
            </div>
          </div>
        </div>

        {/* Banner de filtro activo */}
        {activeCategory !== "" && (
          <div className="flex flex-wrap items-center justify-between gap-2 pt-3 border-t border-slate-800 text-xs font-mono">
            <span className="inline-flex items-center gap-2 text-cyan-300">
              <Filter className="w-3.5 h-3.5" />
              Filtro de categoría activo: <strong className="text-slate-100">{activeCategoryLabel}</strong>
            </span>
            <button
              type="button"
              onClick={() => onSelectCategory("")}
              className="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 transition-colors"
            >
              <X className="w-3.5 h-3.5" /> Limpiar filtro
            </button>
          </div>
        )}
      </Card>
      )}
    </section>
  )
}

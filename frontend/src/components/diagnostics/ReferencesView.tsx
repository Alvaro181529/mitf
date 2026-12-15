"use client"

import React, { useMemo, useState } from "react"
import { CTKnowledgeBaseMeta } from "@/types"
import { AlarmCategoryFilterValue } from "@/components/AlarmCategoryKPIPanel"
import { AlarmCategoryBadge } from "@/components/ui/AlarmCategoryBadge"
import { Card } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { BookOpen, SlidersHorizontal, Search, X } from "lucide-react"

interface ReferencesViewProps {
  knowledgeBase: CTKnowledgeBaseMeta
  onOpenCodeInLogs: (ermesCode: string) => void
}

export function ReferencesView({
  knowledgeBase,
  onOpenCodeInLogs,
}: ReferencesViewProps) {
  const [refSearch, setRefSearch] = useState("")
  const [categoryFilter, setCategoryFilter] = useState<AlarmCategoryFilterValue>("")

  const filteredThresholds = useMemo(() => {
    const q = refSearch.trim().toLowerCase()
    if (!q) return knowledgeBase.threshold_descriptors
    return knowledgeBase.threshold_descriptors.filter(
      (td) =>
        td.label.toLowerCase().includes(q) ||
        td.key.toLowerCase().includes(q) ||
        td.purpose.toLowerCase().includes(q)
    )
  }, [knowledgeBase.threshold_descriptors, refSearch])

  const filteredRefs = useMemo(() => {
    const q = refSearch.trim().toLowerCase()
    return knowledgeBase.manual_references.filter((ref) => {
      if (categoryFilter && (ref.default_alarm_category || "").toUpperCase() !== categoryFilter) {
        return false
      }
      if (!q) return true
      return (
        ref.id.toLowerCase().includes(q) ||
        ref.title.toLowerCase().includes(q) ||
        ref.section.toLowerCase().includes(q) ||
        ref.manual_document.toLowerCase().includes(q) ||
        ref.impact_summary.toLowerCase().includes(q) ||
        ref.verification_guidance.toLowerCase().includes(q) ||
        ref.ermes_codes.some((c) => c.toLowerCase().includes(q))
      )
    })
  }, [knowledgeBase.manual_references, refSearch, categoryFilter])

  return (
    <Card className="p-5 bg-slate-900/80 border-blue-900/60 space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-3 border-b border-slate-800 pb-4">
        <div>
          <div className="flex flex-wrap items-center gap-2">
            <span className="px-2 py-0.5 rounded bg-blue-950 text-blue-300 border border-blue-700/60 font-mono text-[10px] font-bold">
              CATÁLOGO DE SERVICIO VERSIONADO
            </span>
            <span className="px-2 py-0.5 rounded bg-slate-950 text-cyan-300 border border-slate-700 font-mono text-[10px]">
              MITF v{knowledgeBase.mitf_version} · Motor de reglas v{knowledgeBase.ruleset_version}
            </span>
            <span className="px-2 py-0.5 rounded bg-amber-950/70 text-amber-300 border border-amber-700/50 font-mono text-[10px]">
              {knowledgeBase.primary_manual}
            </span>
          </div>
          <h3 className="text-base font-bold text-slate-100 mt-2 flex items-center gap-2">
            <BookOpen className="w-4 h-4 text-blue-400" />
            Manual de Servicio GE y Parámetros Auditables de Correlación
          </h3>
          <p className="text-xs text-slate-400 mt-1">
            {knowledgeBase.equipment_reference} · {knowledgeBase.timezone_policy}
          </p>
        </div>
        <span className="font-mono text-xs text-slate-400 shrink-0">
          {knowledgeBase.manual_references.length} referencias ·{" "}
          {knowledgeBase.threshold_descriptors.length} parámetros activos
        </span>
      </div>

      {/* Barra de búsqueda y filtro */}
      <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-3 p-3 rounded-xl bg-slate-950/75 border border-slate-800">
        <div className="relative flex-1 max-w-md">
          <Search className="w-4 h-4 text-slate-500 absolute left-3 top-2.5" />
          <Input
            type="text"
            placeholder="Buscar referencia, código Ermes, sección del manual o parámetro..."
            value={refSearch}
            onChange={(e) => setRefSearch(e.target.value)}
            className="pl-9 pr-8 bg-slate-900 h-9 text-xs"
          />
          {refSearch && (
            <button
              type="button"
              onClick={() => setRefSearch("")}
              className="absolute right-2.5 top-2.5 text-slate-500 hover:text-slate-200"
            >
              <X className="w-4 h-4" />
            </button>
          )}
        </div>
        <div className="flex flex-wrap items-center gap-1.5 font-mono text-[11px]">
          {[
            { key: "" as AlarmCategoryFilterValue, label: "Todas" },
            { key: "CRITICAL" as AlarmCategoryFilterValue, label: "Críticas" },
            { key: "MAJOR" as AlarmCategoryFilterValue, label: "Mayores" },
            { key: "WARNING" as AlarmCategoryFilterValue, label: "Advertencias" },
          ].map((opt) => (
            <button
              key={opt.key || "all"}
              type="button"
              onClick={() => setCategoryFilter(opt.key)}
              className={`px-2.5 py-1 rounded-lg border transition-colors ${
                categoryFilter === opt.key
                  ? "bg-blue-950/80 text-blue-200 border-blue-500/70"
                  : "bg-slate-900 text-slate-400 border-slate-800 hover:border-slate-600"
              }`}
            >
              {opt.label}
            </button>
          ))}
          {(refSearch || categoryFilter) && (
            <button
              type="button"
              onClick={() => {
                setRefSearch("")
                setCategoryFilter("")
              }}
              className="text-slate-400 hover:text-white underline ml-1"
            >
              Limpiar
            </button>
          )}
        </div>
      </div>

      {/* Parámetros y Ventanas Versionadas */}
      <div className="space-y-2.5">
        <h4 className="text-xs font-bold uppercase tracking-wider text-slate-300 flex items-center gap-1.5">
          <SlidersHorizontal className="w-3.5 h-3.5 text-cyan-400" />
          Parámetros y Ventanas Temporales Registradas ({filteredThresholds.length} de{" "}
          {knowledgeBase.threshold_descriptors.length})
        </h4>
        {filteredThresholds.length > 0 ? (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-2.5">
            {filteredThresholds.map((td) => (
              <div
                key={td.key}
                className="p-3 rounded-lg bg-slate-950/80 border border-slate-800 space-y-1"
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="text-xs font-semibold text-slate-200">{td.label}</span>
                  <span className="px-2 py-0.5 rounded bg-cyan-950/80 text-cyan-300 border border-cyan-700/50 font-mono text-xs font-bold shrink-0">
                    {td.value} {td.unit}
                  </span>
                </div>
                <p className="text-[11px] text-slate-400 leading-snug">{td.purpose}</p>
              </div>
            ))}
          </div>
        ) : (
          <div className="p-3 rounded-lg bg-slate-950/60 border border-slate-800 text-xs text-slate-400 font-mono">
            Ningún parámetro coincide con &ldquo;{refSearch}&rdquo;.
          </div>
        )}
      </div>

      {/* Catálogo Oficial de Referencias Técnicas GE */}
      <div className="space-y-2.5">
        <h4 className="text-xs font-bold uppercase tracking-wider text-slate-300 flex items-center gap-1.5">
          <BookOpen className="w-3.5 h-3.5 text-blue-400" />
          Referencias Oficiales del Manual {knowledgeBase.primary_manual} ({filteredRefs.length} de{" "}
          {knowledgeBase.manual_references.length})
        </h4>
        {filteredRefs.length > 0 ? (
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-3">
            {filteredRefs.map((ref) => (
              <div
                key={ref.id}
                className="p-3.5 rounded-lg bg-slate-950/80 border border-slate-800 space-y-2"
              >
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex items-center gap-1.5">
                    <span className="px-1.5 py-0.5 rounded bg-blue-950 text-blue-300 border border-blue-800/60 font-mono text-[10px] font-bold">
                      {ref.id}
                    </span>
                    <AlarmCategoryBadge category={ref.default_alarm_category} />
                  </div>
                  {ref.confirmation_required && (
                    <span className="px-1.5 py-0.5 rounded bg-amber-950/70 text-amber-300 border border-amber-700/40 font-mono text-[10px]">
                      Requiere verificación en equipo
                    </span>
                  )}
                </div>
                <div>
                  <div className="text-xs font-bold text-slate-100">{ref.title}</div>
                  <div className="text-[11px] font-mono text-blue-300/90 mt-0.5">
                    {ref.manual_document} — {ref.section}
                  </div>
                </div>
                <div className="flex flex-wrap items-center gap-1.5 font-mono text-[10px]">
                  <span className="text-slate-500">Códigos:</span>
                  {ref.ermes_codes.map((c) => (
                    <button
                      key={c}
                      type="button"
                      onClick={() => onOpenCodeInLogs(c)}
                      title={`Filtrar código ${c} en el Visor de Registros`}
                      className="px-1.5 py-0.5 rounded bg-slate-900 text-amber-300 border border-slate-800 hover:border-amber-500/60 hover:text-amber-200 transition-colors"
                    >
                      {c}
                    </button>
                  ))}
                </div>
                <p className="text-[11px] text-slate-300 leading-relaxed">
                  <strong className="text-slate-200">Impacto operativo:</strong> {ref.impact_summary}
                </p>
                <p className="text-[11px] text-slate-400 leading-relaxed">
                  <strong className="text-cyan-300">Guía de verificación:</strong>{" "}
                  {ref.verification_guidance}
                </p>
              </div>
            ))}
          </div>
        ) : (
          <div className="p-4 rounded-lg bg-slate-950/60 border border-slate-800 text-xs text-slate-400 font-mono text-center">
            No existen referencias técnicas que coincidan con el filtro aplicado.
          </div>
        )}
      </div>

      {/* Reglas Metodológicas */}
      <div className="p-3.5 rounded-lg bg-slate-950/70 border border-slate-800 space-y-1.5">
        <div className="text-xs font-bold text-slate-200">
          Reglas Metodológicas Vigentes (v{knowledgeBase.ruleset_version})
        </div>
        <ul className="list-disc pl-4 space-y-1 text-[11px] text-slate-400 leading-relaxed">
          {knowledgeBase.methodology_rules.map((rule, idx) => (
            <li key={idx}>{rule}</li>
          ))}
        </ul>
      </div>
    </Card>
  )
}

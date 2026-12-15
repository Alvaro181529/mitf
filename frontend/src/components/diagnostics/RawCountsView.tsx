"use client"

import React, { useMemo, useState } from "react"
import { RawCountsSummary } from "@/types"
import { AlarmCategoryFilterValue } from "@/components/AlarmCategoryKPIPanel"
import { AlarmCategoryBadge } from "@/components/ui/AlarmCategoryBadge"
import { PaginationBar } from "@/components/ui/PaginationBar"
import { Card } from "@/components/ui/card"
import { Input, Select } from "@/components/ui/input"
import { Info, Search, X, ExternalLink } from "lucide-react"

interface RawCountsViewProps {
  rawCountsSummary: RawCountsSummary
  onOpenCodeInLogs: (ermesCode: string) => void
}

export function RawCountsView({
  rawCountsSummary,
  onOpenCodeInLogs,
}: RawCountsViewProps) {
  const [categoryFilter, setCategoryFilter] = useState<AlarmCategoryFilterValue>("")
  const [codeSearch, setCodeSearch] = useState("")
  const [hostFilter, setHostFilter] = useState("")
  const [sortOrder, setSortOrder] = useState<"count_desc" | "count_asc" | "code_asc">("count_desc")
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(25)

  const availableHosts = useMemo(() => {
    const hosts = new Set<string>()
    for (const c of rawCountsSummary.code_counts) {
      if (c.primary_host) hosts.add(c.primary_host)
    }
    return Array.from(hosts).sort((a, b) => a.localeCompare(b))
  }, [rawCountsSummary.code_counts])

  const filteredCodes = useMemo(() => {
    const q = codeSearch.trim().toLowerCase()
    const filtered = rawCountsSummary.code_counts.filter((c) => {
      if (categoryFilter) {
        const norm = (c.alarm_category || "").toUpperCase()
        if (categoryFilter === "ALARMS") {
          if (norm !== "CRITICAL" && norm !== "MAJOR" && norm !== "MINOR" && norm !== "WARNING") {
            return false
          }
        } else if (norm !== categoryFilter) {
          return false
        }
      }
      if (hostFilter && c.primary_host !== hostFilter) return false
      if (!q) return true
      return (
        c.ermes_code.toLowerCase().includes(q) ||
        c.primary_host.toLowerCase().includes(q) ||
        (c.sample_message || "").toLowerCase().includes(q) ||
        c.alarm_category.toLowerCase().includes(q) ||
        c.alarm_category_label.toLowerCase().includes(q)
      )
    })
    return [...filtered].sort((a, b) => {
      if (sortOrder === "count_asc") return a.count - b.count
      if (sortOrder === "code_asc") return a.ermes_code.localeCompare(b.ermes_code)
      return b.count - a.count
    })
  }, [rawCountsSummary.code_counts, categoryFilter, hostFilter, codeSearch, sortOrder])

  const pagedCodes = useMemo(() => {
    const totalPages = Math.max(1, Math.ceil(filteredCodes.length / pageSize))
    const safePage = Math.min(page, totalPages)
    const start = (safePage - 1) * pageSize
    return filteredCodes.slice(start, start + pageSize)
  }, [filteredCodes, page, pageSize])

  const hasFilters = Boolean(codeSearch || categoryFilter || hostFilter || sortOrder !== "count_desc")

  return (
    <div className="space-y-4">
      <div className="px-4 py-3 rounded-xl bg-slate-900/75 border border-cyan-900/60 text-xs text-slate-300 flex items-start gap-2.5 leading-relaxed">
        <Info className="w-4 h-4 text-cyan-400 shrink-0 mt-0.5" />
        <span>
          <strong className="text-cyan-300">Principio de Integridad Bruta:</strong>{" "}
          {rawCountsSummary.methodological_note}
        </span>
      </div>

      <Card className="border-slate-800 bg-slate-900/80 overflow-hidden">
        <div className="p-4 border-b border-slate-800 space-y-3">
          <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-3">
            <div>
              <h3 className="text-sm font-bold text-slate-100">
                Conteo Bruto Exacto por Código Ermes ({rawCountsSummary.distinct_codes} códigos únicos)
              </h3>
              <p className="text-xs text-slate-400 mt-0.5">
                Total acumulado sin deduplicar:{" "}
                <strong className="text-slate-200">
                  {rawCountsSummary.total_raw_records.toLocaleString()}
                </strong>{" "}
                registros · Coincidencias:{" "}
                <strong className="text-cyan-300">{filteredCodes.length}</strong> códigos
                {categoryFilter ? ` (categoría ${categoryFilter})` : ""}
                {hostFilter ? ` · Subsistema ${hostFilter}` : ""}
              </p>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-3 gap-2 w-full lg:w-auto">
              <div className="relative sm:w-64">
                <Search className="w-4 h-4 text-slate-500 absolute left-3 top-2.5" />
                <Input
                  type="text"
                  placeholder="Buscar código, host o mensaje..."
                  value={codeSearch}
                  onChange={(e) => {
                    setCodeSearch(e.target.value)
                    setPage(1)
                  }}
                  className="pl-9 pr-8 bg-slate-950/70 h-9 text-xs"
                />
                {codeSearch && (
                  <button
                    type="button"
                    onClick={() => {
                      setCodeSearch("")
                      setPage(1)
                    }}
                    className="absolute right-2.5 top-2.5 text-slate-500 hover:text-slate-200"
                  >
                    <X className="w-4 h-4" />
                  </button>
                )}
              </div>

              <Select
                value={hostFilter}
                onChange={(e) => {
                  setHostFilter(e.target.value)
                  setPage(1)
                }}
                aria-label="Filtrar por subsistema"
                className="bg-slate-950/70 h-9 text-xs"
              >
                <option value="">Todos los subsistemas</option>
                {availableHosts.map((h) => (
                  <option key={h} value={h}>
                    {h}
                  </option>
                ))}
              </Select>

              <Select
                value={sortOrder}
                onChange={(e) => {
                  setSortOrder(e.target.value as "count_desc" | "count_asc" | "code_asc")
                  setPage(1)
                }}
                aria-label="Ordenar tabla de códigos"
                className="bg-slate-950/70 h-9 text-xs"
              >
                <option value="count_desc">Más frecuentes primero</option>
                <option value="count_asc">Menos frecuentes primero</option>
                <option value="code_asc">Código Ermes (A–Z)</option>
              </Select>
            </div>
          </div>

          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex flex-wrap items-center gap-1.5 font-mono text-[11px]">
              {[
                { key: "" as AlarmCategoryFilterValue, label: "Todas" },
                { key: "ALARMS" as AlarmCategoryFilterValue, label: "Solo Alarmas" },
                { key: "CRITICAL" as AlarmCategoryFilterValue, label: "Críticas" },
                { key: "MAJOR" as AlarmCategoryFilterValue, label: "Mayores" },
                { key: "MINOR" as AlarmCategoryFilterValue, label: "Menores" },
                { key: "WARNING" as AlarmCategoryFilterValue, label: "Advertencias" },
                { key: "INFO" as AlarmCategoryFilterValue, label: "Informativo" },
              ].map((opt) => (
                <button
                  key={opt.key || "all"}
                  type="button"
                  onClick={() => {
                    setCategoryFilter(opt.key)
                    setPage(1)
                  }}
                  className={`px-2.5 py-1 rounded-lg border transition-colors ${
                    categoryFilter === opt.key
                      ? "bg-cyan-950/80 text-cyan-200 border-cyan-500/70"
                      : "bg-slate-950/70 text-slate-400 border-slate-800 hover:border-slate-600"
                  }`}
                >
                  {opt.label}
                </button>
              ))}
            </div>

            {hasFilters && (
              <button
                type="button"
                onClick={() => {
                  setCodeSearch("")
                  setCategoryFilter("")
                  setHostFilter("")
                  setSortOrder("count_desc")
                  setPage(1)
                }}
                className="text-[11px] font-mono text-slate-400 hover:text-white underline"
              >
                Limpiar filtros
              </button>
            )}
          </div>
        </div>

        {pagedCodes.length > 0 ? (
          <>
            <div className="overflow-x-auto">
              <table className="w-full text-left text-xs text-slate-300">
                <thead className="bg-slate-950 text-[11px] uppercase text-slate-400 border-b border-slate-800">
                  <tr>
                    <th className="px-4 py-2.5">Código Ermes</th>
                    <th className="px-4 py-2.5 text-right">Repeticiones</th>
                    <th className="px-4 py-2.5 text-right">% del Total</th>
                    <th className="px-4 py-2.5">Categoría</th>
                    <th className="px-4 py-2.5">Subsistema / Severidad GE</th>
                    <th className="px-4 py-2.5">Muestra del Mensaje</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-800/60 font-mono">
                  {pagedCodes.map((row) => (
                    <tr key={row.ermes_code} className="hover:bg-slate-800/40 transition-colors">
                      <td className="px-4 py-2 font-bold text-amber-300 whitespace-nowrap">
                        <button
                          type="button"
                          onClick={() => onOpenCodeInLogs(row.ermes_code)}
                          title={`Abrir código ${row.ermes_code} en el Visor de Registros`}
                          className="inline-flex items-center gap-1 hover:text-cyan-300 underline-offset-2 hover:underline"
                        >
                          {row.ermes_code}
                          <ExternalLink className="w-3 h-3 opacity-60" />
                        </button>
                      </td>
                      <td className="px-4 py-2 text-right font-bold text-slate-100 whitespace-nowrap">
                        {row.count.toLocaleString()}
                      </td>
                      <td className="px-4 py-2 text-right text-cyan-300 whitespace-nowrap">
                        {row.percentage.toFixed(2)}%
                      </td>
                      <td className="px-4 py-2 whitespace-nowrap">
                        <AlarmCategoryBadge
                          category={row.alarm_category}
                          label={row.alarm_category_label}
                        />
                      </td>
                      <td className="px-4 py-2 whitespace-nowrap text-slate-400">
                        <span className="text-blue-300">{row.primary_host || "—"}</span>
                        {row.original_severity ? ` · ${row.original_severity}` : ""}
                      </td>
                      <td
                        className="px-4 py-2 font-sans text-slate-300 max-w-md truncate"
                        title={row.sample_message}
                      >
                        {row.sample_message || "—"}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            <PaginationBar
              totalItems={filteredCodes.length}
              currentPage={page}
              pageSize={pageSize}
              pageSizeOptions={[15, 25, 50, 100]}
              itemLabel="códigos"
              onPageChange={setPage}
              onPageSizeChange={(sz) => {
                setPageSize(sz)
                setPage(1)
              }}
            />
          </>
        ) : (
          <div className="p-8 text-center text-xs text-slate-400 font-mono">
            No se encontraron códigos Ermes con los filtros aplicados.
          </div>
        )}
      </Card>
    </div>
  )
}

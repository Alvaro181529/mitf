"use client"

import React from "react"
import { Button } from "@/components/ui/button"
import {
  ChevronLeft,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
} from "lucide-react"

export interface PaginationBarProps {
  totalItems: number
  currentPage: number
  pageSize: number
  pageSizeOptions?: number[]
  itemLabel?: string
  compact?: boolean
  onPageChange: (page: number) => void
  onPageSizeChange?: (size: number) => void
}

export function PaginationBar({
  totalItems,
  currentPage,
  pageSize,
  pageSizeOptions = [10, 25, 50],
  itemLabel = "registros",
  compact = false,
  onPageChange,
  onPageSizeChange,
}: PaginationBarProps) {
  const totalPages = Math.max(1, Math.ceil(totalItems / pageSize))
  const safePage = Math.min(Math.max(1, currentPage), totalPages)
  const start = totalItems === 0 ? 0 : (safePage - 1) * pageSize + 1
  const end = Math.min(totalItems, safePage * pageSize)

  if (totalItems === 0) return null

  return (
    <div
      className={`flex flex-wrap items-center justify-between gap-2 font-mono text-[11px] text-slate-400 ${
        compact
          ? "pt-2 border-t border-slate-800/80"
          : "px-4 py-3 bg-slate-950/60 border-t border-slate-800"
      }`}
    >
      <div className="flex flex-wrap items-center gap-2">
        <span>
          Mostrando{" "}
          <strong className="text-slate-200">
            {start.toLocaleString()}–{end.toLocaleString()}
          </strong>{" "}
          de <strong className="text-slate-100">{totalItems.toLocaleString()}</strong> {itemLabel}
        </span>
        {onPageSizeChange && (
          <select
            value={pageSize}
            onChange={(e) => onPageSizeChange(Number(e.target.value))}
            aria-label={`Cantidad de ${itemLabel} por página`}
            className="bg-slate-900 border border-slate-700 rounded px-1.5 py-0.5 text-[11px] text-slate-200 focus:outline-none focus:border-cyan-500"
          >
            {pageSizeOptions.map((opt) => (
              <option key={opt} value={opt} className="bg-slate-900">
                {opt} / pág
              </option>
            ))}
          </select>
        )}
      </div>

      {totalPages > 1 && (
        <div className="flex items-center gap-1">
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={safePage <= 1}
            onClick={() => onPageChange(1)}
            title="Primera página"
            className="h-7 w-7 p-0"
          >
            <ChevronsLeft className="w-3.5 h-3.5" />
          </Button>
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={safePage <= 1}
            onClick={() => onPageChange(safePage - 1)}
            title="Página anterior"
            className="h-7 px-2 gap-0.5 text-[11px]"
          >
            <ChevronLeft className="w-3.5 h-3.5" />
            {!compact && <span>Ant.</span>}
          </Button>
          <span className="px-2 text-slate-300">
            <strong className="text-cyan-300">{safePage}</strong> / {totalPages}
          </span>
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={safePage >= totalPages}
            onClick={() => onPageChange(safePage + 1)}
            title="Página siguiente"
            className="h-7 px-2 gap-0.5 text-[11px]"
          >
            {!compact && <span>Sig.</span>}
            <ChevronRight className="w-3.5 h-3.5" />
          </Button>
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={safePage >= totalPages}
            onClick={() => onPageChange(totalPages)}
            title="Última página"
            className="h-7 w-7 p-0"
          >
            <ChevronsRight className="w-3.5 h-3.5" />
          </Button>
        </div>
      )}
    </div>
  )
}

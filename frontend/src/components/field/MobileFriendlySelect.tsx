"use client"

import React, { useState, useEffect, useMemo } from "react"
import { ChevronDown, Check, Search, X } from "lucide-react"

export interface MobileSelectOption {
  value: string
  label: string
  description?: string
  badge?: string
}

interface MobileFriendlySelectProps {
  value: string
  onChange: (value: string) => void
  options: MobileSelectOption[]
  placeholder?: string
  modalTitle?: string
  searchable?: boolean
  error?: boolean
  disabled?: boolean
}

/**
 * Selector táctil responsive (Bottom Sheet en móvil / Modal en escritorio).
 * Evita los congelamientos de pantalla causados por el popup nativo de <select>
 * en vista móvil (Firefox Responsive Design Mode, Android WebView y PWA iOS).
 */
export function MobileFriendlySelect({
  value,
  onChange,
  options,
  placeholder = "Seleccionar...",
  modalTitle = "Seleccionar opción",
  searchable = false,
  error = false,
  disabled = false,
}: MobileFriendlySelectProps) {
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState("")

  const selectedOption = useMemo(
    () => options.find((opt) => opt.value === value) || null,
    [options, value]
  )

  const filteredOptions = useMemo(() => {
    const q = query.trim().toLowerCase()
    if (!q) return options
    return options.filter(
      (opt) =>
        opt.label.toLowerCase().includes(q) ||
        (opt.description && opt.description.toLowerCase().includes(q)) ||
        (opt.badge && opt.badge.toLowerCase().includes(q))
    )
  }, [options, query])

  useEffect(() => {
    if (!open) return
    const onKeyDown = (ev: KeyboardEvent) => {
      if (ev.key === "Escape") {
        setOpen(false)
      }
    }
    const prevOverflow = document.body.style.overflow
    document.body.style.overflow = "hidden"
    window.addEventListener("keydown", onKeyDown)
    return () => {
      document.body.style.overflow = prevOverflow
      window.removeEventListener("keydown", onKeyDown)
    }
  }, [open])

  const handleOpen = () => {
    if (disabled) return
    setQuery("")
    setOpen(true)
  }

  const handleSelect = (val: string) => {
    onChange(val)
    setOpen(false)
  }

  return (
    <>
      <button
        type="button"
        disabled={disabled}
        onClick={handleOpen}
        aria-haspopup="listbox"
        aria-expanded={open}
        className={`w-full min-h-[44px] rounded-xl border bg-slate-950 px-3 py-2.5 text-left text-base sm:text-sm flex items-center justify-between gap-2 transition-colors focus:outline-none disabled:opacity-50 ${
          error
            ? "border-rose-500 text-slate-100"
            : open
            ? "border-cyan-500 text-slate-100"
            : "border-slate-700 hover:border-slate-600 text-slate-100"
        }`}
      >
        <span className={`truncate ${selectedOption ? "text-slate-100" : "text-slate-400"}`}>
          {selectedOption ? selectedOption.label : placeholder}
        </span>
        <ChevronDown
          className={`w-4 h-4 shrink-0 text-slate-400 transition-transform ${
            open ? "rotate-180 text-cyan-400" : ""
          }`}
        />
      </button>

      {open && (
        <div
          className="fixed inset-0 z-[70] flex items-end sm:items-center justify-center bg-black/75 backdrop-blur-xs p-0 sm:p-4"
          role="dialog"
          aria-modal="true"
          aria-label={modalTitle}
          onClick={() => setOpen(false)}
        >
          <div
            className="w-full sm:max-w-lg rounded-t-2xl sm:rounded-2xl border border-slate-700 bg-slate-950 shadow-2xl flex flex-col max-h-[82vh] overflow-hidden"
            onClick={(e) => e.stopPropagation()}
          >
            {/* Cabecera del selector */}
            <div className="px-4 py-3 border-b border-slate-800 flex items-center justify-between gap-2 shrink-0">
              <div className="min-w-0">
                <h3 className="text-sm font-bold text-slate-100 truncate">{modalTitle}</h3>
                <p className="text-[11px] text-slate-400">
                  {filteredOptions.length} opción{filteredOptions.length === 1 ? "" : "es"}
                </p>
              </div>
              <button
                type="button"
                onClick={() => setOpen(false)}
                className="p-2 rounded-xl bg-slate-900 hover:bg-slate-800 text-slate-300 hover:text-white border border-slate-800"
                aria-label="Cerrar selector"
              >
                <X className="w-4 h-4" />
              </button>
            </div>

            {/* Búsqueda rápida opcional */}
            {searchable && options.length > 3 && (
              <div className="px-4 py-2.5 border-b border-slate-800/80 shrink-0">
                <div className="relative">
                  <Search className="w-4 h-4 text-slate-500 absolute left-3 top-3" />
                  <input
                    type="text"
                    value={query}
                    onChange={(e) => setQuery(e.target.value)}
                    placeholder="Buscar por código, modelo, sede o nombre..."
                    className="w-full rounded-xl border border-slate-700 bg-slate-900 pl-9 pr-8 py-2 text-base sm:text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
                  />
                  {query && (
                    <button
                      type="button"
                      onClick={() => setQuery("")}
                      className="absolute right-2.5 top-2.5 text-slate-400 hover:text-slate-200"
                    >
                      <X className="w-4 h-4" />
                    </button>
                  )}
                </div>
              </div>
            )}

            {/* Lista táctil scrollable */}
            <div
              role="listbox"
              className="overflow-y-auto overscroll-contain divide-y divide-slate-800/60 pb-[env(safe-area-inset-bottom)]"
            >
              {filteredOptions.length === 0 ? (
                <div className="p-6 text-center text-xs text-slate-400">
                  Sin coincidencias para &quot;{query}&quot;.
                </div>
              ) : (
                filteredOptions.map((opt) => {
                  const isSelected = opt.value === value
                  return (
                    <button
                      key={opt.value || "__empty__"}
                      type="button"
                      role="option"
                      aria-selected={isSelected}
                      onClick={() => handleSelect(opt.value)}
                      className={`w-full min-h-[52px] px-4 py-3 text-left flex items-center justify-between gap-3 transition-colors active:bg-slate-800 ${
                        isSelected
                          ? "bg-cyan-950/50 text-cyan-200"
                          : "hover:bg-slate-900/90 text-slate-200"
                      }`}
                    >
                      <div className="min-w-0 flex-1 space-y-0.5">
                        <div className="flex items-center gap-2">
                          <span className="text-sm font-semibold truncate">{opt.label}</span>
                          {opt.badge && (
                            <span className="px-1.5 py-0.5 rounded text-[10px] font-mono font-bold bg-slate-800 text-cyan-300 border border-slate-700 shrink-0">
                              {opt.badge}
                            </span>
                          )}
                        </div>
                        {opt.description && (
                          <p className="text-xs text-slate-400 truncate">{opt.description}</p>
                        )}
                      </div>
                      {isSelected && <Check className="w-4 h-4 text-cyan-400 shrink-0" />}
                    </button>
                  )
                })
              )}
            </div>
          </div>
        </div>
      )}
    </>
  )
}

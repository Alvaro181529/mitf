"use client"

import React from "react"
import { AlarmCategory } from "@/types"
import {
  AlertOctagon,
  ShieldAlert,
  AlertTriangle,
  AlertCircle,
  Info,
} from "lucide-react"

interface AlarmCategoryBadgeProps {
  category?: AlarmCategory
  label?: string
  size?: "sm" | "md"
}

export function AlarmCategoryBadge({
  category,
  label,
  size = "sm",
}: AlarmCategoryBadgeProps) {
  const cat = (category || "").toUpperCase()
  const paddingClass = size === "md" ? "px-2.5 py-0.5 text-[11px]" : "px-2 py-0.5 text-[10px]"
  const iconClass = size === "md" ? "w-3.5 h-3.5" : "w-3 h-3"

  switch (cat) {
    case "CRITICAL":
      return (
        <span
          className={`inline-flex items-center gap-1 rounded-full bg-rose-950/90 text-rose-200 border border-rose-500/60 font-mono font-bold ${paddingClass}`}
        >
          <AlertOctagon className={`${iconClass} text-rose-400`} /> {label || "Crítica"}
        </span>
      )
    case "MAJOR":
      return (
        <span
          className={`inline-flex items-center gap-1 rounded-full bg-orange-950/90 text-orange-200 border border-orange-500/60 font-mono font-bold ${paddingClass}`}
        >
          <ShieldAlert className={`${iconClass} text-orange-400`} /> {label || "Mayor"}
        </span>
      )
    case "MINOR":
      return (
        <span
          className={`inline-flex items-center gap-1 rounded-full bg-amber-950/90 text-amber-200 border border-amber-500/50 font-mono font-semibold ${paddingClass}`}
        >
          <AlertTriangle className={`${iconClass} text-amber-400`} /> {label || "Menor"}
        </span>
      )
    case "WARNING":
      return (
        <span
          className={`inline-flex items-center gap-1 rounded-full bg-sky-950/85 text-sky-200 border border-sky-400/55 font-mono font-semibold ${paddingClass}`}
        >
          <AlertCircle className={`${iconClass} text-yellow-300`} /> {label || "Advertencia"}
        </span>
      )
    default:
      return (
        <span
          className={`inline-flex items-center gap-1 rounded-full bg-slate-800/90 text-slate-300 border border-slate-600/60 font-mono ${paddingClass}`}
        >
          <Info className={`${iconClass} text-slate-400`} /> {label || "Informativo"}
        </span>
      )
  }
}

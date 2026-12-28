"use client"

import React, { useEffect } from "react"
import Link from "next/link"
import { usePathname } from "next/navigation"
import { useAuth } from "@/context/AuthContext"
import { Home, PlusCircle, MessageSquarePlus, HardDrive, BookOpen } from "lucide-react"

interface MobileTab {
  href: string
  label: string
  icon: React.ComponentType<{ className?: string }>
  isActive: (pathname: string) => boolean
  requiresPerm?: string
  highlight?: boolean
}

const MOBILE_TABS: MobileTab[] = [
  {
    href: "/field",
    label: "Inicio",
    icon: Home,
    isActive: (p) => p === "/field" || p.startsWith("/field/tickets/"),
  },
  {
    href: "/field/new",
    label: "Ticket",
    icon: PlusCircle,
    isActive: (p) => p === "/field/new",
    requiresPerm: "work_orders:create",
    highlight: true,
  },
  {
    href: "/field/advances",
    label: "Avances",
    icon: MessageSquarePlus,
    isActive: (p) => p === "/field/advances",
    requiresPerm: "work_orders:intervene",
  },
  {
    href: "/assets",
    label: "Equipo",
    icon: HardDrive,
    isActive: (p) => p === "/assets" || p.startsWith("/assets/"),
  },
  {
    href: "/field/guides",
    label: "Guías",
    icon: BookOpen,
    isActive: (p) => p === "/field/guides",
    requiresPerm: "guides:read",
  },
]

export function MobileFieldNav() {
  const pathname = usePathname() || "/"
  const { user, hasPermission } = useAuth()

  // Registro seguro del Service Worker PWA (solo en navegador)
  useEffect(() => {
    if (typeof window !== "undefined" && "serviceWorker" in navigator) {
      navigator.serviceWorker.register("/sw.js").catch(() => {
        // Ignorar en entornos sin soporte SW
      })
    }
  }, [])

  const visibleTabs = MOBILE_TABS.filter((tab) => {
    if (!tab.requiresPerm) return true
    if (user?.role === "superadmin") return true
    return hasPermission(tab.requiresPerm)
  })

  if (visibleTabs.length === 0) return null

  return (
    <nav
      aria-label="Navegación móvil de campo"
      className="fixed bottom-0 left-0 right-0 z-40 lg:hidden w-full max-w-full overflow-x-hidden border-t border-slate-800/90 bg-slate-950/95 backdrop-blur-md pb-[env(safe-area-inset-bottom)] pl-[env(safe-area-inset-left)] pr-[env(safe-area-inset-right)] shadow-[0_-4px_24px_rgba(0,0,0,0.6)]"
    >
      <div
        className="grid w-full max-w-xl mx-auto px-1"
        style={{ gridTemplateColumns: `repeat(${visibleTabs.length}, minmax(0, 1fr))` }}
      >
        {visibleTabs.map((tab) => {
          const Icon = tab.icon
          const active = tab.isActive(pathname)
          return (
            <Link
              key={tab.href}
              href={tab.href}
              className={`min-w-0 w-full overflow-hidden flex flex-col items-center justify-center gap-0.5 py-2 px-0.5 min-h-[56px] font-semibold transition-colors select-none active:scale-95 ${
                active
                  ? "text-cyan-300 bg-cyan-950/40"
                  : tab.highlight
                  ? "text-cyan-400 hover:text-cyan-200"
                  : "text-slate-400 hover:text-slate-200"
              }`}
            >
              <span
                className={`p-1.5 rounded-xl transition-colors shrink-0 ${
                  active
                    ? "bg-cyan-600/25 text-cyan-300 border border-cyan-500/40"
                    : tab.highlight
                    ? "bg-cyan-600 text-white shadow-md shadow-cyan-600/30"
                    : ""
                }`}
              >
                <Icon className="w-[18px] h-[18px] sm:w-5 sm:h-5" />
              </span>
              <span className="text-[10px] sm:text-[11px] leading-tight truncate max-w-full px-0.5">
                {tab.label}
              </span>
            </Link>
          )
        })}
      </div>
    </nav>
  )
}

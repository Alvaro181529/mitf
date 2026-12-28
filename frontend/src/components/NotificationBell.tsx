"use client"

import React, { useState, useEffect, useCallback, useRef } from "react"
import { useRouter } from "next/navigation"
import { useAuth } from "@/context/AuthContext"
import {
  InternalNotificationRecord,
  fetchNotifications,
  markNotificationRead,
  markAllNotificationsRead,
} from "@/lib/fieldServiceApi"
import { formatLocalDateTime } from "@/lib/datetime"
import { Bell, CheckCheck, RefreshCw, AlertTriangle, Info } from "lucide-react"

export function NotificationBell() {
  const { token, isAuthenticated } = useAuth()
  const router = useRouter()
  const [open, setOpen] = useState(false)
  const [items, setItems] = useState<InternalNotificationRecord[]>([])
  const [unreadCount, setUnreadCount] = useState(0)
  const [loading, setLoading] = useState(false)
  const containerRef = useRef<HTMLDivElement>(null)

  const loadNotifications = useCallback(async () => {
    if (!token) return
    setLoading(true)
    try {
      const res = await fetchNotifications(token, { limit: 25 })
      setItems(res.data || [])
      setUnreadCount(res.unread_count || 0)
    } catch {
      // Fallo silencioso en polling de campana
    } finally {
      setLoading(false)
    }
  }, [token])

  useEffect(() => {
    if (!isAuthenticated || !token) return
    let active = true
    const run = async () => {
      if (!active) return
      await loadNotifications()
    }
    void run()
    const id = window.setInterval(() => {
      if (active) void loadNotifications()
    }, 30000)
    return () => {
      active = false
      window.clearInterval(id)
    }
  }, [isAuthenticated, token, loadNotifications])

  useEffect(() => {
    const onDocClick = (ev: MouseEvent) => {
      if (containerRef.current && !containerRef.current.contains(ev.target as Node)) {
        setOpen(false)
      }
    }
    document.addEventListener("mousedown", onDocClick)
    return () => document.removeEventListener("mousedown", onDocClick)
  }, [])

  if (!isAuthenticated || !token) return null

  const handleOpenItem = async (item: InternalNotificationRecord) => {
    if (!item.is_read) {
      try {
        await markNotificationRead(token, item.id)
        setItems((prev) =>
          prev.map((n) => (n.id === item.id ? { ...n, is_read: true } : n))
        )
        setUnreadCount((c) => Math.max(0, c - 1))
      } catch {
        // ignore
      }
    }
    setOpen(false)
    if (item.link_path) {
      router.push(item.link_path)
    }
  }

  const handleMarkAll = async () => {
    try {
      await markAllNotificationsRead(token)
      setItems((prev) => prev.map((n) => ({ ...n, is_read: true })))
      setUnreadCount(0)
    } catch {
      // ignore
    }
  }

  return (
    <div ref={containerRef} className="relative shrink-0">
      <button
        type="button"
        onClick={() => {
          const next = !open
          setOpen(next)
          if (next) void loadNotifications()
        }}
        className="relative p-1.5 sm:p-2 rounded-lg text-slate-300 hover:text-white bg-slate-900/90 hover:bg-slate-800 border border-slate-700/80 transition-colors"
        title="Bandeja de notificaciones internas (US-29)"
      >
        <Bell className="w-4 h-4" />
        {unreadCount > 0 && (
          <span className="absolute -top-1 -right-1 min-w-[18px] h-[18px] px-1 rounded-full bg-rose-600 text-white text-[10px] font-bold flex items-center justify-center shadow">
            {unreadCount > 99 ? "99+" : unreadCount}
          </span>
        )}
      </button>

      {open && (
        <div className="fixed inset-x-3 top-[calc(env(safe-area-inset-top)+3.75rem)] sm:absolute sm:inset-x-auto sm:right-0 sm:top-auto sm:mt-2 sm:w-96 max-w-[calc(100vw-1.5rem)] rounded-2xl border border-slate-700 bg-slate-950/95 backdrop-blur-xl shadow-2xl z-50 overflow-hidden">
          <div className="px-3.5 py-2.5 border-b border-slate-800 flex items-center justify-between gap-2">
            <div>
              <p className="text-xs font-bold text-slate-100">Notificaciones Internas</p>
              <p className="text-[10px] text-slate-400">
                {unreadCount > 0 ? `${unreadCount} sin leer` : "Al día"}
              </p>
            </div>
            <div className="flex items-center gap-1.5">
              <button
                type="button"
                onClick={() => void loadNotifications()}
                className="p-1.5 rounded-lg text-slate-400 hover:text-white hover:bg-slate-800"
                title="Actualizar notificaciones"
              >
                <RefreshCw className={`w-3.5 h-3.5 ${loading ? "animate-spin text-cyan-400" : ""}`} />
              </button>
              {unreadCount > 0 && (
                <button
                  type="button"
                  onClick={() => void handleMarkAll()}
                  className="inline-flex items-center gap-1 px-2 py-1 rounded-lg bg-slate-800 hover:bg-slate-700 text-[10px] font-semibold text-cyan-300"
                >
                  <CheckCheck className="w-3 h-3" /> Leer todas
                </button>
              )}
            </div>
          </div>

          <div className="max-h-96 overflow-y-auto divide-y divide-slate-800/80">
            {items.length === 0 ? (
              <div className="p-6 text-center text-xs text-slate-500">
                No tienes notificaciones registradas todavía.
              </div>
            ) : (
              items.map((n) => (
                <button
                  key={n.id}
                  type="button"
                  onClick={() => void handleOpenItem(n)}
                  className={`w-full text-left px-3.5 py-2.5 hover:bg-slate-900/90 transition-colors flex items-start gap-2.5 ${
                    n.is_read ? "opacity-70" : "bg-cyan-950/20"
                  }`}
                >
                  {n.severity === "critical" ? (
                    <AlertTriangle className="w-4 h-4 text-rose-400 shrink-0 mt-0.5" />
                  ) : n.severity === "warning" ? (
                    <AlertTriangle className="w-4 h-4 text-amber-400 shrink-0 mt-0.5" />
                  ) : (
                    <Info className="w-4 h-4 text-cyan-400 shrink-0 mt-0.5" />
                  )}
                  <div className="min-w-0 flex-1 space-y-0.5">
                    <div className="flex items-center justify-between gap-2">
                      <p className="text-xs font-semibold text-slate-100 truncate">{n.title}</p>
                      {!n.is_read && (
                        <span className="w-2 h-2 rounded-full bg-cyan-400 shrink-0" />
                      )}
                    </div>
                    <p className="text-[11px] text-slate-400 line-clamp-2">{n.message}</p>
                    <p className="text-[10px] font-mono text-slate-500">
                      {formatLocalDateTime(n.created_at)}
                    </p>
                  </div>
                </button>
              ))
            )}
          </div>
        </div>
      )}
    </div>
  )
}

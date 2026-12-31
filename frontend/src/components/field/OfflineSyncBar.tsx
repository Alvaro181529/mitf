"use client"

import React, { useState, useEffect, useCallback } from "react"
import Link from "next/link"
import { useAuth } from "@/context/AuthContext"
import {
  OfflineDraftRecord,
  listOfflineDrafts,
  syncOfflineQueue,
  retryOfflineDraft,
  removeOfflineDraft,
  clearSyncedDrafts,
  subscribeOfflineQueue,
} from "@/lib/offlineQueue"
import { formatLocalDateTime } from "@/lib/datetime"
import {
  Wifi,
  WifiOff,
  RefreshCw,
  CloudUpload,
  CheckCircle2,
  AlertTriangle,
  Trash2,
  ChevronDown,
  ChevronUp,
  Paperclip,
  ExternalLink,
  HardDrive,
} from "lucide-react"

interface OfflineSyncBarProps {
  onSynced?: () => void | Promise<void>
}

function statusPill(status: OfflineDraftRecord["status"]) {
  switch (status) {
    case "synced":
      return {
        label: "Confirmado en servidor",
        cls: "bg-emerald-950/80 text-emerald-200 border-emerald-700/70",
      }
    case "syncing":
      return {
        label: "Sincronizando...",
        cls: "bg-cyan-950/80 text-cyan-200 border-cyan-700/70",
      }
    case "conflict":
      return {
        label: "Conflicto 409 (requiere revisión)",
        cls: "bg-rose-950/90 text-rose-200 border-rose-600/80",
      }
    case "error":
      return {
        label: "Error — reintentar",
        cls: "bg-rose-950/80 text-rose-200 border-rose-700/70",
      }
    default:
      return {
        label: "Guardado local (Pendiente)",
        cls: "bg-amber-950/80 text-amber-200 border-amber-700/70",
      }
  }
}

export function OfflineSyncBar({ onSynced }: OfflineSyncBarProps) {
  const { token } = useAuth()
  const [isOnline, setIsOnline] = useState<boolean>(() =>
    typeof navigator !== "undefined" ? navigator.onLine : true
  )
  const [drafts, setDrafts] = useState<OfflineDraftRecord[]>([])
  const [expanded, setExpanded] = useState(false)
  const [syncing, setSyncing] = useState(false)
  const [syncNotice, setSyncNotice] = useState<string | null>(null)

  const refreshQueue = useCallback(async () => {
    const items = await listOfflineDrafts()
    setDrafts(items)
  }, [])

  const runSync = useCallback(async () => {
    if (!token) return
    setSyncing(true)
    setSyncNotice(null)
    try {
      const res = await syncOfflineQueue(token)
      await refreshQueue()
      if (res.attempted > 0) {
        setSyncNotice(
          `Sincronización completada: ${res.synced} confirmado(s), ${res.failed} pendiente/error, ${res.conflicts} conflicto(s).`
        )
        if (res.synced > 0 && onSynced) {
          await onSynced()
        }
      }
    } finally {
      setSyncing(false)
    }
  }, [token, refreshQueue, onSynced])

  useEffect(() => {
    let active = true
    const init = async () => {
      if (!active) return
      await refreshQueue()
    }
    void init()
    const unsub = subscribeOfflineQueue(() => {
      if (active) void refreshQueue()
    })
    const onOnline = () => {
      setIsOnline(true)
      if (active) {
        void runSync()
      }
    }
    const onOffline = () => {
      setIsOnline(false)
    }
    window.addEventListener("online", onOnline)
    window.addEventListener("offline", onOffline)
    return () => {
      active = false
      unsub()
      window.removeEventListener("online", onOnline)
      window.removeEventListener("offline", onOffline)
    }
  }, [refreshQueue, runSync])

  const pendingCount = drafts.filter((d) => d.status === "pending" || d.status === "syncing").length
  const errorCount = drafts.filter((d) => d.status === "error" || d.status === "conflict").length
  const syncedCount = drafts.filter((d) => d.status === "synced").length

  // Si estamos en línea y la cola está completamente vacía, mostrar una pastilla discreta de estado
  if (isOnline && drafts.length === 0) {
    return (
      <div className="rounded-xl border border-slate-800/80 bg-slate-900/50 px-3 py-2 flex items-center justify-between gap-2 text-[11px] text-slate-400">
        <span className="inline-flex items-center gap-1.5">
          <Wifi className="w-3.5 h-3.5 text-emerald-400 shrink-0" />
          <span>En línea · Cola offline IndexedDB sin pendientes</span>
        </span>
        <span className="font-mono text-[10px] text-slate-500">AC05 UUID activo</span>
      </div>
    )
  }

  return (
    <div
      className={`rounded-2xl border p-3.5 space-y-3 ${
        !isOnline
          ? "border-amber-600/80 bg-amber-950/30"
          : errorCount > 0
          ? "border-rose-700/70 bg-rose-950/25"
          : pendingCount > 0
          ? "border-cyan-700/70 bg-cyan-950/25"
          : "border-emerald-800/60 bg-emerald-950/20"
      }`}
    >
      <div className="flex flex-wrap items-center justify-between gap-2">
        <button
          type="button"
          onClick={() => setExpanded((v) => !v)}
          className="flex items-center gap-2 text-left min-w-0 flex-1"
        >
          {!isOnline ? (
            <WifiOff className="w-4 h-4 text-amber-400 shrink-0" />
          ) : (
            <HardDrive className="w-4 h-4 text-cyan-400 shrink-0" />
          )}
          <div className="min-w-0">
            <p className="text-xs font-bold text-slate-100 truncate">
              {!isOnline
                ? "Modo Sin Red (Offline) — Borradores locales en IndexedDB"
                : "Cola de Sincronización IndexedDB (US-31)"}
            </p>
            <p className="text-[11px] text-slate-300">
              {pendingCount} pendiente(s) · {syncedCount} sincronizado(s)
              {errorCount > 0 ? ` · ${errorCount} error/conflicto` : ""}
            </p>
          </div>
          {expanded ? (
            <ChevronUp className="w-4 h-4 text-slate-400 shrink-0" />
          ) : (
            <ChevronDown className="w-4 h-4 text-slate-400 shrink-0" />
          )}
        </button>

        <div className="flex items-center gap-1.5 shrink-0">
          {isOnline && (pendingCount > 0 || errorCount > 0) && token && (
            <button
              type="button"
              disabled={syncing}
              onClick={() => void runSync()}
              className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-cyan-600 hover:bg-cyan-500 text-white text-xs font-bold disabled:opacity-50"
            >
              <CloudUpload className={`w-3.5 h-3.5 ${syncing ? "animate-bounce" : ""}`} />
              {syncing ? "Sincronizando..." : "Sincronizar"}
            </button>
          )}
          {syncedCount > 0 && (
            <button
              type="button"
              onClick={async () => {
                await clearSyncedDrafts()
                await refreshQueue()
              }}
              className="px-2.5 py-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-300 text-[11px] font-semibold border border-slate-700"
            >
              Limpiar confirmados
            </button>
          )}
        </div>
      </div>

      {syncNotice && (
        <p className="text-[11px] text-cyan-200 bg-slate-950/60 border border-cyan-800/50 rounded-lg px-2.5 py-1.5">
          {syncNotice}
        </p>
      )}

      {(expanded || pendingCount > 0 || errorCount > 0) && drafts.length > 0 && (
        <div className="space-y-2 pt-1 border-t border-slate-800/70">
          {drafts.map((d) => {
            const pill = statusPill(d.status)
            return (
              <div
                key={d.operation_uuid}
                className="rounded-xl border border-slate-800 bg-slate-950/80 p-3 space-y-1.5 text-xs"
              >
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="min-w-0 flex-1">
                    <p className="font-semibold text-slate-100 truncate">{d.label}</p>
                    {d.subtitle && <p className="text-[11px] text-slate-400 truncate">{d.subtitle}</p>}
                  </div>
                  <span className={`px-2 py-0.5 rounded text-[10px] font-bold border shrink-0 ${pill.cls}`}>
                    {pill.label}
                  </span>
                </div>

                <div className="flex flex-wrap items-center justify-between gap-2 text-[10px] font-mono text-slate-400">
                  <span>
                    UUID: {d.operation_uuid.slice(0, 12)}… · Intentos: {d.attempts} ·{" "}
                    {formatLocalDateTime(d.created_at)}
                  </span>
                  {d.files.length > 0 && (
                    <span className="inline-flex items-center gap-1 text-cyan-300">
                      <Paperclip className="w-3 h-3" /> {d.files.length} adjunto(s) local(es)
                    </span>
                  )}
                </div>

                {d.last_error && (
                  <p className="text-[11px] text-rose-300 flex items-center gap-1">
                    <AlertTriangle className="w-3.5 h-3.5 shrink-0" />
                    <span>{d.last_error}</span>
                  </p>
                )}

                <div className="flex flex-wrap items-center justify-end gap-2 pt-1">
                  {d.status === "synced" && d.server_work_order_id && (
                    <Link
                      href={`/field/tickets/${d.server_work_order_id}`}
                      className="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-emerald-950/80 hover:bg-emerald-900 text-emerald-200 border border-emerald-700/60 text-[11px] font-semibold"
                    >
                      <CheckCircle2 className="w-3 h-3" /> Ver {d.server_work_order_code || `OT #${d.server_work_order_id}`}
                      <ExternalLink className="w-3 h-3" />
                    </Link>
                  )}

                  {d.status !== "synced" && isOnline && token && (
                    <button
                      type="button"
                      disabled={syncing}
                      onClick={async () => {
                        setSyncing(true)
                        try {
                          const res = await retryOfflineDraft(token, d.operation_uuid)
                          await refreshQueue()
                          if (res?.status === "synced" && onSynced) {
                            await onSynced()
                          }
                        } finally {
                          setSyncing(false)
                        }
                      }}
                      className="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-cyan-950/80 hover:bg-cyan-900 text-cyan-200 border border-cyan-700/60 text-[11px] font-semibold"
                    >
                      <RefreshCw className="w-3 h-3" /> Reintentar (mismo UUID)
                    </button>
                  )}

                  <button
                    type="button"
                    onClick={async () => {
                      await removeOfflineDraft(d.operation_uuid)
                      await refreshQueue()
                    }}
                    className="inline-flex items-center gap-1 px-2 py-1 rounded-lg bg-slate-900 hover:bg-rose-950/60 text-slate-400 hover:text-rose-300 border border-slate-800 text-[11px]"
                    title="Eliminar borrador de la cola local"
                  >
                    <Trash2 className="w-3 h-3" /> Descartar
                  </button>
                </div>
              </div>
            )
          })}
        </div>
      )}
    </div>
  )
}

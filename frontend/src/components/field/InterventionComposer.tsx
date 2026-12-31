"use client"

import React, { useState, useRef, useEffect } from "react"
import {
  InterventionType,
  AttachmentRecord,
  WorkOrderRecord,
  InterventionRecord,
  createIntervention,
  uploadAttachment,
  generateOperationUUID,
} from "@/lib/fieldServiceApi"
import { formatFileSize } from "@/lib/datetime"
import { enqueueOfflineIntervention, isNetworkFailureError } from "@/lib/offlineQueue"
import {
  Camera,
  Image as ImageIcon,
  FileUp,
  Send,
  X,
  RotateCw,
  CheckCircle2,
  AlertTriangle,
  Clock,
  FileText,
  ShieldAlert,
  Fingerprint,
} from "lucide-react"

interface PendingAttachmentItem {
  localId: string
  file: File
  previewUrl: string | null
  status: "pending" | "uploading" | "uploaded" | "error"
  progress: number
  error?: string
  uploaded?: AttachmentRecord
}

interface InterventionComposerProps {
  token: string
  ticketId: number
  assetId?: number
  ticketCode?: string
  compact?: boolean
  onPublished: (result: { intervention: InterventionRecord; workOrder: WorkOrderRecord }) => void | Promise<void>
}

const INTERVENTION_TYPES: {
  value: InterventionType
  label: string
  requiresEvidence: boolean
  hint: string
}[] = [
  { value: "prueba", label: "Prueba", requiresEvidence: true, hint: "Requiere foto/log o justificación" },
  { value: "observacion", label: "Observación", requiresEvidence: false, hint: "Evidencia opcional" },
  { value: "accion", label: "Acción", requiresEvidence: true, hint: "Requiere foto/log o justificación" },
  { value: "consulta", label: "Consulta", requiresEvidence: false, hint: "No bloquea por falta de foto" },
  { value: "conclusion", label: "Conclusión", requiresEvidence: false, hint: "Evidencia opcional" },
  { value: "verificacion", label: "Verificación", requiresEvidence: true, hint: "Obligatoria para cerrar OT (AC06)" },
]

function toLocalDateTimeInputValue(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, "0")
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function computeFutureLocalDateTime(hours: number): string {
  const d = new Date()
  d.setHours(d.getHours() + hours)
  return toLocalDateTimeInputValue(d)
}

export function InterventionComposer({
  token,
  ticketId,
  assetId,
  ticketCode,
  compact = false,
  onPublished,
}: InterventionComposerProps) {
  const [operationUUID, setOperationUUID] = useState<string>(() => generateOperationUUID())
  const [ivType, setIvType] = useState<InterventionType>("prueba")
  const [description, setDescription] = useState("")
  const [result, setResult] = useState("")
  const [nextAction, setNextAction] = useState("")
  const [nextDueLocal, setNextDueLocal] = useState("")
  const [justification, setJustification] = useState("")

  const [items, setItems] = useState<PendingAttachmentItem[]>([])
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [successMsg, setSuccessMsg] = useState<string | null>(null)

  const previewUrlsRef = useRef<string[]>([])

  useEffect(() => {
    const urls = previewUrlsRef.current
    return () => {
      urls.forEach((u) => URL.revokeObjectURL(u))
    }
  }, [])

  const selectedTypeMeta =
    INTERVENTION_TYPES.find((t) => t.value === ivType) || INTERVENTION_TYPES[0]
  const requiresEvidence = selectedTypeMeta.requiresEvidence
  const hasAnyValidAttachment = items.some((it) => it.status !== "error")
  const hasValidJustification = justification.trim().length >= 5
  const evidenceSatisfied = !requiresEvidence || hasAnyValidAttachment || hasValidJustification

  const addFiles = (fileList: FileList | null) => {
    if (!fileList || fileList.length === 0) return
    const next: PendingAttachmentItem[] = Array.from(fileList).map((f) => {
      const isImg = f.type.startsWith("image/")
      const previewUrl = isImg ? URL.createObjectURL(f) : null
      if (previewUrl) {
        previewUrlsRef.current.push(previewUrl)
      }
      return {
        localId: `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
        file: f,
        previewUrl,
        status: "pending",
        progress: 0,
      }
    })
    setItems((prev) => [...prev, ...next])
    setError(null)
  }

  const removeItem = (localId: string) => {
    setItems((prev) => {
      const found = prev.find((i) => i.localId === localId)
      if (found?.previewUrl) {
        URL.revokeObjectURL(found.previewUrl)
      }
      return prev.filter((i) => i.localId !== localId)
    })
  }

  const uploadSingleItem = async (item: PendingAttachmentItem): Promise<AttachmentRecord | null> => {
    if (item.status === "uploaded" && item.uploaded) {
      return item.uploaded
    }
    setItems((prev) =>
      prev.map((it) =>
        it.localId === item.localId ? { ...it, status: "uploading", progress: 5, error: undefined } : it
      )
    )
    try {
      const res = await uploadAttachment(token, item.file, {
        work_order_id: ticketId,
        asset_id: assetId || undefined,
        onProgress: (pct) => {
          setItems((prev) =>
            prev.map((it) => (it.localId === item.localId ? { ...it, progress: pct } : it))
          )
        },
      })
      setItems((prev) =>
        prev.map((it) =>
          it.localId === item.localId
            ? { ...it, status: "uploaded", progress: 100, uploaded: res.data, error: undefined }
            : it
        )
      )
      return res.data
    } catch (err) {
      const msg = err instanceof Error ? err.message : "Error de red al subir evidencia"
      setItems((prev) =>
        prev.map((it) =>
          it.localId === item.localId ? { ...it, status: "error", error: msg } : it
        )
      )
      return null
    }
  }

  const handleRetryItem = async (localId: string) => {
    const target = items.find((i) => i.localId === localId)
    if (!target) return
    setError(null)
    await uploadSingleItem(target)
  }

  const applyQuickDueHours = (hours: number) => {
    setNextDueLocal(computeFutureLocalDateTime(hours))
  }

  const saveAdvanceOffline = async (reason?: string) => {
    if (!ticketId || !description.trim()) {
      setError("Completa la descripción del avance antes de guardar el borrador offline.")
      return
    }
    if (!evidenceSatisfied) {
      setError(
        `Los avances de tipo "${selectedTypeMeta.label}" requieren adjuntar al menos una foto/log o escribir una justificación explícita (mín. 5 caracteres).`
      )
      return
    }
    let nextDueISO: string | undefined
    if (nextDueLocal.trim()) {
      const parsed = new Date(nextDueLocal)
      if (!Number.isNaN(parsed.getTime())) nextDueISO = parsed.toISOString()
    }
    await enqueueOfflineIntervention(
      {
        operation_uuid: operationUUID,
        ticket_id: ticketId,
        ticket_code: ticketCode,
        asset_id: assetId,
        type: ivType,
        description: description.trim(),
        result: result.trim() || undefined,
        next_action: nextAction.trim() || undefined,
        next_due_at: nextDueISO,
        evidence_justification: justification.trim() || undefined,
      },
      items.map((it) => it.file),
      reason
    )
    items.forEach((it) => {
      if (it.previewUrl) URL.revokeObjectURL(it.previewUrl)
    })
    const savedUUID = operationUUID
    setItems([])
    setDescription("")
    setResult("")
    setNextAction("")
    setNextDueLocal("")
    setJustification("")
    setOperationUUID(generateOperationUUID())
    setError(null)
    setSuccessMsg(
      `Avance guardado localmente en IndexedDB (UUID ${savedUUID.slice(0, 10)}…). Se sincronizará automáticamente al volver la red sin duplicados.`
    )
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!ticketId) {
      setError("Selecciona primero una orden de trabajo activa.")
      return
    }
    if (!description.trim()) {
      setError("La descripción del avance es obligatoria.")
      return
    }
    if (!evidenceSatisfied) {
      setError(
        `Los avances de tipo "${selectedTypeMeta.label}" requieren adjuntar al menos una foto/log o escribir una justificación explícita (mín. 5 caracteres).`
      )
      return
    }

    setSubmitting(true)
    setError(null)
    setSuccessMsg(null)

    if (typeof navigator !== "undefined" && navigator.onLine === false) {
      try {
        await saveAdvanceOffline("Sin conexión al publicar avance — guardado local en IndexedDB")
      } finally {
        setSubmitting(false)
      }
      return
    }

    try {
      // 1. Subir todos los adjuntos pendientes o fallidos (conservando los ya confirmados)
      const uploadedIds: string[] = []
      let anyUploadFailed = false

      for (const item of items) {
        if (item.status === "uploaded" && item.uploaded) {
          uploadedIds.push(item.uploaded.id)
          continue
        }
        const uploaded = await uploadSingleItem(item)
        if (uploaded) {
          uploadedIds.push(uploaded.id)
        } else {
          anyUploadFailed = true
        }
      }

      if (anyUploadFailed) {
        if (typeof navigator !== "undefined" && navigator.onLine === false) {
          await saveAdvanceOffline("Red caída durante carga de evidencias — guardado local en IndexedDB")
        } else {
          setError(
            "Uno o más archivos fallaron al subir. Usa 'Reintentar' o guarda el avance como borrador local en IndexedDB."
          )
        }
        setSubmitting(false)
        return
      }

      // 2. Convertir plazo local a ISO-8601 UTC (si el ingeniero indicó plazo)
      let nextDueISO: string | undefined
      if (nextDueLocal.trim()) {
        const parsed = new Date(nextDueLocal)
        if (!Number.isNaN(parsed.getTime())) {
          nextDueISO = parsed.toISOString()
        }
      }

      // 3. Publicar intervención vinculando atómicamente los attachment_ids confirmados
      const res = await createIntervention(token, ticketId, {
        operation_uuid: operationUUID,
        type: ivType,
        description: description.trim(),
        result: result.trim() || undefined,
        next_action: nextAction.trim() || undefined,
        next_due_at: nextDueISO,
        evidence_justification: justification.trim() || undefined,
        attachment_ids: uploadedIds,
      })

      // Limpiar previews y formulario tras confirmación del servidor
      items.forEach((it) => {
        if (it.previewUrl) URL.revokeObjectURL(it.previewUrl)
      })
      setItems([])
      setDescription("")
      setResult("")
      setNextAction("")
      setNextDueLocal("")
      setJustification("")
      setOperationUUID(generateOperationUUID())
      setSuccessMsg(
        `Avance registrado en ${ticketCode || res.work_order.code}${
          uploadedIds.length > 0 ? ` con ${uploadedIds.length} evidencia(s) verificada(s) SHA-256` : ""
        }.`
      )

      await onPublished({ intervention: res.data, workOrder: res.work_order })
    } catch (err) {
      if (isNetworkFailureError(err)) {
        await saveAdvanceOffline("Caída de red al publicar avance — guardado en cola offline IndexedDB")
      } else {
        setError(
          err instanceof Error
            ? err.message
            : "No se pudo publicar el avance. Puedes reintentar sin duplicar registros."
        )
      }
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <form
      onSubmit={handleSubmit}
      className={`rounded-2xl border border-cyan-900/60 bg-slate-900/80 ${
        compact ? "p-4" : "p-4 sm:p-5"
      } space-y-4`}
    >
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h2 className="text-sm sm:text-base font-bold text-slate-100">
            Registrar Avance en Bitácora {ticketCode ? `· ${ticketCode}` : ""}
          </h2>
          <p className="text-xs text-slate-400">
            Cámara directa, galería o logs con previsualización, progreso y reintento seguro.
          </p>
        </div>
        <span
          className="inline-flex items-center gap-1 text-[10px] font-mono text-slate-400 bg-slate-950 border border-slate-800 px-2 py-1 rounded-lg"
          title="Clave idempotente: permite reintentar sin duplicar avances"
        >
          <Fingerprint className="w-3 h-3 text-cyan-400" />
          UUID: {operationUUID.slice(0, 10)}…
        </span>
      </div>

      {error && (
        <div className="rounded-xl border border-rose-800/70 bg-rose-950/60 p-3 text-xs text-rose-200 flex items-start gap-2">
          <AlertTriangle className="w-4 h-4 text-rose-400 shrink-0 mt-0.5" />
          <span>{error}</span>
        </div>
      )}
      {successMsg && (
        <div className="rounded-xl border border-emerald-800/70 bg-emerald-950/60 p-3 text-xs text-emerald-200 flex items-center gap-2">
          <CheckCircle2 className="w-4 h-4 text-emerald-400 shrink-0" />
          <span>{successMsg}</span>
        </div>
      )}

      {/* 1. Selector de tipo de avance */}
      <div className="space-y-1.5">
        <div className="flex flex-wrap items-center justify-between gap-1">
          <label className="text-xs font-semibold text-slate-300">Tipo de intervención *</label>
          <span
            className={`text-[11px] font-semibold px-2 py-0.5 rounded-md border ${
              requiresEvidence
                ? "bg-amber-950/60 text-amber-300 border-amber-700/60"
                : "bg-slate-800 text-slate-300 border-slate-700"
            }`}
          >
            {selectedTypeMeta.hint}
          </span>
        </div>
        <div className="grid grid-cols-3 sm:grid-cols-6 gap-2">
          {INTERVENTION_TYPES.map((t) => {
            const active = ivType === t.value
            return (
              <button
                key={t.value}
                type="button"
                onClick={() => setIvType(t.value)}
                className={`py-2.5 px-2 rounded-xl text-xs font-semibold border transition-all active:scale-95 ${
                  active
                    ? "bg-cyan-600 text-white border-cyan-500 shadow-sm"
                    : "bg-slate-950/60 text-slate-400 border-slate-800 hover:text-slate-200"
                }`}
              >
                {t.label}
              </button>
            )
          })}
        </div>
      </div>

      {/* 2. Descripción y Resultado */}
      <div className="space-y-2.5">
        <div>
          <label className="block text-xs font-semibold text-slate-300 mb-1">
            Descripción de la prueba / intervención *
          </label>
          <textarea
            rows={3}
            required
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            placeholder="Describe mediciones, observaciones en sitio, comandos o acciones realizadas..."
            className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2.5 text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
          />
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label className="block text-xs text-slate-400 mb-1">Resultado obtenido</label>
            <input
              type="text"
              value={result}
              onChange={(e) => setResult(e.target.value)}
              placeholder="Ej. 24.1 VDC estable / Falla reproducida / Inconcluso"
              className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2.5 text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
            />
          </div>
          <div>
            <label className="block text-xs text-slate-400 mb-1">Próxima acción (actualiza la OT)</label>
            <input
              type="text"
              value={nextAction}
              onChange={(e) => setNextAction(e.target.value)}
              placeholder="Ej. Reemplazar conector J4 y validar con Walter"
              className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2.5 text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
            />
          </div>
        </div>
      </div>

      {/* 3. Plazo (fecha/hora local -> UTC) con atajos táctiles */}
      <div className="space-y-1.5">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <label className="text-xs text-slate-400 flex items-center gap-1.5">
            <Clock className="w-3.5 h-3.5 text-amber-400" />
            Plazo para la próxima acción (opcional, se guarda en UTC)
          </label>
          <div className="flex items-center gap-1">
            {[
              { l: "+2h", h: 2 },
              { l: "+4h", h: 4 },
              { l: "+24h", h: 24 },
            ].map((q) => (
              <button
                key={q.l}
                type="button"
                onClick={() => applyQuickDueHours(q.h)}
                className="px-2 py-0.5 rounded-md text-[11px] font-mono bg-slate-800 hover:bg-slate-700 text-slate-300 border border-slate-700"
              >
                {q.l}
              </button>
            ))}
            {nextDueLocal && (
              <button
                type="button"
                onClick={() => setNextDueLocal("")}
                className="px-2 py-0.5 rounded-md text-[11px] bg-slate-900 text-slate-400 hover:text-rose-300 border border-slate-800"
              >
                Limpiar
              </button>
            )}
          </div>
        </div>
        <input
          type="datetime-local"
          value={nextDueLocal}
          onChange={(e) => setNextDueLocal(e.target.value)}
          className="w-full sm:w-auto min-w-[240px] rounded-xl border border-slate-700 bg-slate-950 px-3 py-2 text-xs sm:text-sm font-mono text-slate-100 focus:outline-none focus:border-cyan-500"
        />
      </div>

      {/* 4. Cámara directa, Galería y Logs con Previsualización, Progreso y Reintento */}
      <div className="rounded-xl border border-slate-800 bg-slate-950/60 p-3.5 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <span className="text-xs font-semibold text-slate-200">
            Evidencias (Fotos, Capturas, Logs — máx. 50 MB c/u)
          </span>
          <span className="text-[11px] text-slate-400 font-mono">
            {items.length} adjunto(s)
          </span>
        </div>

        <div className="grid grid-cols-3 gap-2">
          <label className="flex flex-col sm:flex-row items-center justify-center gap-1.5 py-2.5 px-2 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 text-xs font-semibold text-slate-100 cursor-pointer active:scale-95 text-center">
            <Camera className="w-4 h-4 text-cyan-400 shrink-0" />
            <span>Cámara</span>
            <input
              type="file"
              accept="image/*"
              capture="environment"
              onChange={(e) => {
                addFiles(e.target.files)
                e.target.value = ""
              }}
              className="hidden"
            />
          </label>
          <label className="flex flex-col sm:flex-row items-center justify-center gap-1.5 py-2.5 px-2 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 text-xs font-semibold text-slate-100 cursor-pointer active:scale-95 text-center">
            <ImageIcon className="w-4 h-4 text-purple-400 shrink-0" />
            <span>Galería</span>
            <input
              type="file"
              accept="image/*"
              multiple
              onChange={(e) => {
                addFiles(e.target.files)
                e.target.value = ""
              }}
              className="hidden"
            />
          </label>
          <label className="flex flex-col sm:flex-row items-center justify-center gap-1.5 py-2.5 px-2 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 text-xs font-semibold text-slate-100 cursor-pointer active:scale-95 text-center">
            <FileUp className="w-4 h-4 text-emerald-400 shrink-0" />
            <span>Logs / PDF</span>
            <input
              type="file"
              multiple
              accept=".log,.txt,.pdf,.csv,.json,.zip,image/*"
              onChange={(e) => {
                addFiles(e.target.files)
                e.target.value = ""
              }}
              className="hidden"
            />
          </label>
        </div>

        {/* Previsualización y estado de cada archivo */}
        {items.length > 0 && (
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5 pt-1">
            {items.map((item) => (
              <div
                key={item.localId}
                className={`rounded-xl border p-2.5 flex items-start gap-3 ${
                  item.status === "error"
                    ? "border-rose-700/70 bg-rose-950/30"
                    : item.status === "uploaded"
                    ? "border-emerald-800/60 bg-emerald-950/20"
                    : "border-slate-800 bg-slate-900/80"
                }`}
              >
                {item.previewUrl ? (
                  // eslint-disable-next-line @next/next/no-img-element
                  <img
                    src={item.previewUrl}
                    alt={item.file.name}
                    className="w-14 h-14 rounded-lg object-cover border border-slate-700 shrink-0"
                  />
                ) : (
                  <div className="w-14 h-14 rounded-lg bg-slate-800 border border-slate-700 flex items-center justify-center text-cyan-400 shrink-0">
                    <FileText className="w-6 h-6" />
                  </div>
                )}

                <div className="min-w-0 flex-1 space-y-1">
                  <div className="flex items-start justify-between gap-1">
                    <p className="text-xs font-semibold text-slate-200 truncate" title={item.file.name}>
                      {item.file.name}
                    </p>
                    <button
                      type="button"
                      disabled={item.status === "uploading"}
                      onClick={() => removeItem(item.localId)}
                      className="text-slate-400 hover:text-rose-400 disabled:opacity-40"
                      title="Eliminar antes de enviar"
                    >
                      <X className="w-4 h-4" />
                    </button>
                  </div>

                  <p className="text-[10px] font-mono text-slate-400">
                    {formatFileSize(item.file.size)} · {item.file.type || "archivo"}
                  </p>

                  {item.status === "uploading" && (
                    <div className="space-y-0.5">
                      <div className="h-1.5 rounded-full bg-slate-800 overflow-hidden">
                        <div
                          className="h-full bg-cyan-500 transition-all"
                          style={{ width: `${item.progress}%` }}
                        />
                      </div>
                      <span className="text-[10px] font-mono text-cyan-300">Subiendo {item.progress}%</span>
                    </div>
                  )}

                  {item.status === "uploaded" && item.uploaded && (
                    <div className="flex items-center gap-1 text-[10px] font-mono text-emerald-300">
                      <CheckCircle2 className="w-3 h-3 shrink-0" />
                      <span>Confirmado · SHA {item.uploaded.sha256.slice(0, 10)}…</span>
                    </div>
                  )}

                  {item.status === "error" && (
                    <div className="space-y-1">
                      <p className="text-[10px] text-rose-300">{item.error || "Fallo al subir"}</p>
                      <button
                        type="button"
                        onClick={() => void handleRetryItem(item.localId)}
                        className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-rose-900/80 hover:bg-rose-800 text-rose-100 text-[10px] font-semibold"
                      >
                        <RotateCw className="w-3 h-3" /> Reintentar
                      </button>
                    </div>
                  )}

                  {item.status === "pending" && (
                    <span className="text-[10px] text-slate-400">Listo para subir al publicar</span>
                  )}
                </div>
              </div>
            ))}
          </div>
        )}

        {/* Justificación obligatoria cuando requiere evidencia y no hay archivos */}
        {!hasAnyValidAttachment && (
          <div
            className={`pt-1 ${
              requiresEvidence ? "space-y-1.5" : "space-y-1"
            }`}
          >
            <label className="text-xs font-medium flex items-center gap-1.5 text-slate-300">
              {requiresEvidence && <ShieldAlert className="w-3.5 h-3.5 text-amber-400" />}
              {requiresEvidence
                ? "Justificación obligatoria si no adjunta foto/log (mín. 5 caracteres) *"
                : "Justificación sin evidencia (opcional para este tipo)"}
            </label>
            <input
              type="text"
              required={requiresEvidence && !hasAnyValidAttachment}
              minLength={requiresEvidence && !hasAnyValidAttachment ? 5 : undefined}
              value={justification}
              onChange={(e) => setJustification(e.target.value)}
              placeholder={
                requiresEvidence
                  ? "Ej. Inspección visual interna sin acceso para cámara / falla no reproducible en sitio"
                  : "Opcional..."
              }
              className={`w-full rounded-xl border bg-slate-950 px-3 py-2 text-xs text-slate-100 focus:outline-none ${
                requiresEvidence && !hasValidJustification
                  ? "border-amber-600/70 focus:border-amber-400"
                  : "border-slate-800 focus:border-cyan-500"
              }`}
            />
          </div>
        )}
      </div>

      {/* Botones de envío: Borrador Offline IndexedDB o Publicar en Servidor */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-2">
        <button
          type="button"
          disabled={submitting || !ticketId}
          onClick={() => void saveAdvanceOffline("Guardado manualmente como borrador offline en IndexedDB")}
          className="sm:col-span-1 flex items-center justify-center gap-1.5 py-3 px-3 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 text-amber-200 text-xs font-bold disabled:opacity-50 min-h-[48px]"
        >
          Guardar Borrador Local
        </button>
        <button
          type="submit"
          disabled={submitting || !ticketId}
          className="sm:col-span-2 flex items-center justify-center gap-2 py-3 px-4 rounded-xl bg-cyan-600 hover:bg-cyan-500 active:scale-[0.99] text-white text-sm font-bold shadow-lg shadow-cyan-600/20 disabled:opacity-50 min-h-[48px]"
        >
          <Send className="w-4 h-4" />
          {submitting ? "Subiendo evidencias y publicando..." : "Publicar Avance en Bitácora"}
        </button>
      </div>
    </form>
  )
}

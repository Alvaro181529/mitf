"use client"

import React, { useState, useEffect, useRef, useMemo } from "react"
import { useRouter } from "next/navigation"
import Link from "next/link"
import { useAuth } from "@/context/AuthContext"
import { MobileFriendlySelect, MobileSelectOption } from "@/components/field/MobileFriendlySelect"
import { OfflineSyncBar } from "@/components/field/OfflineSyncBar"
import { enqueueOfflineTicket, isNetworkFailureError } from "@/lib/offlineQueue"
import {
  AssetRecord,
  AuthUser,
  WorkOrderOrigin,
  WorkOrderPriority,
  fetchAssets,
  fetchUsers,
  createTicket,
  uploadAttachment,
  generateOperationUUID,
} from "@/lib/fieldServiceApi"
import {
  Camera,
  AlertTriangle,
  CheckCircle2,
  Radio,
  ArrowLeft,
  Fingerprint,
  Upload,
  X,
  Users,
} from "lucide-react"

const PRIORITY_OPTIONS: { value: WorkOrderPriority; label: string; sla: string; cls: string }[] = [
  { value: "P1", label: "P1 Crítica", sla: "Resp 15m · Esc 2h", cls: "border-rose-600 bg-rose-950/60 text-rose-200" },
  { value: "P2", label: "P2 Alta", sla: "Resp 30m · Esc 4h", cls: "border-orange-600 bg-orange-950/60 text-orange-200" },
  { value: "P3", label: "P3 Media", sla: "Resp 2h · Esc 24h", cls: "border-amber-600 bg-amber-950/60 text-amber-200" },
  { value: "P4", label: "P4 Baja", sla: "Resp 24h · Esc 48h", cls: "border-sky-600 bg-sky-950/60 text-sky-200" },
]

function readInitialQueryParams(): Record<string, string> {
  if (typeof window === "undefined") return {}
  const sp = new URLSearchParams(window.location.search)
  const out: Record<string, string> = {}
  sp.forEach((v, k) => {
    out[k] = v
  })
  return out
}

export function NewTicketForm() {
  const router = useRouter()
  const { token, user } = useAuth()

  // Leer prellenado inicial desde alertas CT / MRI una sola vez sin cascading renders
  const [initialParams] = useState<Record<string, string>>(() => readInitialQueryParams())
  const initialOrigin: WorkOrderOrigin =
    initialParams.origin === "telemetry_ct" || initialParams.origin === "telemetry_mri"
      ? initialParams.origin
      : "manual"
  const initialPrio: WorkOrderPriority =
    initialParams.priority === "P1" ||
    initialParams.priority === "P2" ||
    initialParams.priority === "P3" ||
    initialParams.priority === "P4"
      ? initialParams.priority
      : "P2"

  // UUID idempotente fijo para este formulario (evita duplicados ante reintentos de red móvil)
  const [operationUUID, setOperationUUID] = useState<string>(() => generateOperationUUID())

  const [assets, setAssets] = useState<AssetRecord[]>([])
  const [users, setUsers] = useState<AuthUser[]>([])

  // Campos del ticket
  const [origin] = useState<WorkOrderOrigin>(initialOrigin)
  const [sourceIncidentId] = useState(initialParams.source_incident_id || "")
  const [sourceFile] = useState(initialParams.source_file || "")
  const [sourceSHA256] = useState(initialParams.source_sha256 || "")
  const [sourceLogRef] = useState(initialParams.source_log_ref || "")

  const [assetId, setAssetId] = useState<string>("")
  const [equipmentEntryMode, setEquipmentEntryMode] = useState<"manual" | "catalog">(
    initialOrigin !== "manual" ? "catalog" : "manual"
  )
  const [site, setSite] = useState(initialParams.site || "Sede Central SIGNA")
  const [clientName, setClientName] = useState("SIGNA Diagnóstico")
  const [modality, setModality] = useState(initialParams.modality || "CT")
  const [customModality, setCustomModality] = useState("")
  const [manufacturer, setManufacturer] = useState(initialParams.manufacturer || "")
  const [modelName, setModelName] = useState(initialParams.model || "")
  const [serialNumber, setSerialNumber] = useState("")

  const [title, setTitle] = useState(initialParams.title || "")
  const [description, setDescription] = useState(initialParams.description || "")
  const [faultCode, setFaultCode] = useState(initialParams.fault_code || "")
  const [priority, setPriority] = useState<WorkOrderPriority>(initialPrio)
  const [operationalStatus, setOperationalStatus] = useState(initialPrio === "P1" ? "DOWN" : "DEGRADED")
  const [primaryAssigneeId, setPrimaryAssigneeId] = useState<string>("")
  const [backupAssigneeId, setBackupAssigneeId] = useState<string>("")
  const [nextAction, setNextAction] = useState("")

  // Evidencias (foto directa de cámara o archivo de log con previsualización)
  const [selectedFiles, setSelectedFiles] = useState<{ file: File; previewUrl: string | null }[]>([])
  const [uploadProgress, setUploadProgress] = useState<number>(0)

  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [offlineSavedMsg, setOfflineSavedMsg] = useState<string | null>(null)
  const infoBanner =
    origin === "telemetry_ct"
      ? "Prellenado desde alerta/incidente del Tomógrafo CT — se conservará la trazabilidad forense."
      : origin === "telemetry_mri"
      ? "Prellenado desde alerta del Resonador Magnético MRI 1.5T — se conservará la trazabilidad."
      : null

  // Cargar catálogo de activos y usuarios internos una sola vez por sesión (evita loops al cambiar titular)
  const initializedAssigneeRef = useRef(false)
  useEffect(() => {
    let active = true
    const run = async () => {
      if (!token) return
      try {
        const [assetsRes, usersRes] = await Promise.all([
          fetchAssets(token).catch(() => ({ total: 0, data: [] })),
          fetchUsers(token).catch(() => ({ total: 0, data: [] })),
        ])
        if (!active) return
        setAssets(assetsRes.data || [])
        const activeUsers = (usersRes.data || []).filter((u) => u.is_active && u.role !== "externo")
        setUsers(activeUsers)

        // Preseleccionar activo coincidente con la modalidad si viene de alerta CT/MRI
        if (typeof window !== "undefined") {
          const sp = new URLSearchParams(window.location.search)
          const qMod = sp.get("modality")
          if (qMod && assetsRes.data.length > 0) {
            const match = assetsRes.data.find((a) => a.modality.toUpperCase() === qMod.toUpperCase())
            if (match) {
              setEquipmentEntryMode("catalog")
              setAssetId(String(match.id))
              setSite(match.site)
              setClientName(match.client_name)
              setManufacturer(match.manufacturer)
              setModelName(match.model)
              setSerialNumber(match.serial_number)
            }
          }
        }
        if (user && !initializedAssigneeRef.current) {
          initializedAssigneeRef.current = true
          setPrimaryAssigneeId(String(user.id))
        }
      } catch {
        // Ignorar errores secundarios
      }
    }
    void run()
    return () => {
      active = false
    }
  }, [token, user])

  const assetOptions: MobileSelectOption[] = useMemo(
    () => [
      {
        value: "",
        label: "— Ingresar equipo manualmente —",
        description: "Completar cliente, sitio, fabricante y modelo a mano",
      },
      ...assets.map((a) => ({
        value: String(a.id),
        label: `${a.asset_code} · ${a.manufacturer} ${a.model}`,
        description: `${a.client_name ? `${a.client_name} · ` : ""}${a.site}`,
        badge: a.modality,
      })),
    ],
    [assets]
  )

  const modalityOptions: MobileSelectOption[] = useMemo(
    () => [
      { value: "CT", label: "Tomógrafo (CT)", badge: "CT" },
      { value: "MRI", label: "Resonador Magnético (MRI)", badge: "MRI" },
      { value: "XR", label: "Rayos X Digital (XR)", badge: "XR" },
      { value: "ANGIO", label: "Angiógrafo / Hemodinamia (ANGIO)", badge: "ANGIO" },
      { value: "US", label: "Ecógrafo / Ultrasonido (US)", badge: "US" },
      { value: "MAMMO", label: "Mamógrafo (MAMMO)", badge: "MAMMO" },
      { value: "ARCO_C", label: "Arco en C (ARCO_C)", badge: "ARCO_C" },
      { value: "OTRO", label: "Otro Equipo Biomédico", badge: "OTRO" },
    ],
    []
  )

  const primaryUserOptions: MobileSelectOption[] = useMemo(
    () => [
      { value: "", label: "— Sin asignar (Recibida) —", description: "La OT quedará en bandeja de entrada" },
      ...users.map((u) => ({
        value: String(u.id),
        label: u.full_name,
        description: u.role_label,
        badge: u.role.toUpperCase(),
      })),
    ],
    [users]
  )

  const backupUserOptions: MobileSelectOption[] = useMemo(
    () => [
      { value: "", label: "— Opcional —", description: "Sin respaldo definido inicialmente" },
      ...users.map((u) => ({
        value: String(u.id),
        label: u.full_name,
        description: u.role_label,
        badge: u.role.toUpperCase(),
      })),
    ],
    [users]
  )

  const handleSelectAsset = (val: string) => {
    setAssetId(val)
    const found = assets.find((a) => String(a.id) === val)
    if (found) {
      setSite(found.site)
      setClientName(found.client_name)
      setModality(found.modality)
      setManufacturer(found.manufacturer)
      setModelName(found.model)
      setSerialNumber(found.serial_number)
    } else {
      setEquipmentEntryMode("manual")
    }
  }

  const handleSwitchEquipmentMode = (mode: "manual" | "catalog") => {
    setEquipmentEntryMode(mode)
    if (mode === "manual") {
      // Al pasar a ingreso manual, desvincular asset_id para usar el modelo/datos ingresados a mano
      if (assetId) {
        setAssetId("")
        setManufacturer("")
        setModelName("")
        setSerialNumber("")
      }
    }
  }

  const sameAssigneeError =
    primaryAssigneeId !== "" &&
    backupAssigneeId !== "" &&
    primaryAssigneeId === backupAssigneeId

  const handleFilePick = (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = e.target.files ? Array.from(e.target.files) : []
    if (files.length > 0) {
      setSelectedFiles((prev) => [
        ...prev,
        ...files.map((f) => ({
          file: f,
          previewUrl: f.type.startsWith("image/") ? URL.createObjectURL(f) : null,
        })),
      ])
    }
    e.target.value = ""
  }

  const removeFile = (idx: number) => {
    setSelectedFiles((prev) => {
      const target = prev[idx]
      if (target?.previewUrl) {
        URL.revokeObjectURL(target.previewUrl)
      }
      return prev.filter((_, i) => i !== idx)
    })
  }

  const buildCurrentTicketPayload = () => {
    const effectiveModality =
      modality === "OTRO" && customModality.trim()
        ? customModality.trim().toUpperCase()
        : modality
    return {
      operation_uuid: operationUUID,
      asset_id: equipmentEntryMode === "catalog" && assetId ? Number(assetId) : undefined,
      site: site.trim(),
      client_name: clientName.trim() || "SIGNA",
      modality: effectiveModality,
      manufacturer: manufacturer.trim(),
      model: modelName.trim(),
      serial_number: serialNumber.trim(),
      origin,
      source_incident_id: sourceIncidentId.trim() || undefined,
      source_file: sourceFile.trim() || undefined,
      source_sha256: sourceSHA256.trim() || undefined,
      source_log_ref: sourceLogRef.trim() || undefined,
      title: title.trim(),
      description: description.trim(),
      fault_code: faultCode.trim() || undefined,
      priority,
      operational_status: operationalStatus,
      primary_assignee_id: primaryAssigneeId ? Number(primaryAssigneeId) : null,
      backup_assignee_id: backupAssigneeId ? Number(backupAssigneeId) : null,
      next_action: nextAction.trim() || undefined,
    }
  }

  const saveDraftOffline = async (reason?: string) => {
    if (!title.trim()) {
      setError("Describe brevemente la falla antes de guardar el borrador offline.")
      return
    }
    if (sameAssigneeError) {
      setError("El responsable principal (titular) y el respaldo deben ser personas distintas.")
      return
    }
    setError(null)
    const payload = buildCurrentTicketPayload()
    await enqueueOfflineTicket(
      payload,
      selectedFiles.map((s) => s.file),
      reason
    )
    selectedFiles.forEach((s) => {
      if (s.previewUrl) URL.revokeObjectURL(s.previewUrl)
    })
    setSelectedFiles([])
    setTitle("")
    setDescription("")
    setFaultCode("")
    setNextAction("")
    setOperationUUID(generateOperationUUID())
    setOfflineSavedMsg(
      `Guardado localmente en IndexedDB (UUID ${payload.operation_uuid.slice(0, 10)}…). Se sincronizará una sola vez al recuperar señal sin duplicar la OT.`
    )
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!token) return
    if (sameAssigneeError) {
      setError("El responsable principal (titular) y el respaldo deben ser personas distintas.")
      return
    }
    if (!title.trim()) {
      setError("Describe brevemente la falla para registrar la orden de trabajo.")
      return
    }

    setSubmitting(true)
    setError(null)
    setOfflineSavedMsg(null)
    setUploadProgress(0)

    // US-31 / AC05: Si no hay conexión de red, guardar directamente en cola IndexedDB sin perder el trabajo
    if (typeof navigator !== "undefined" && navigator.onLine === false) {
      try {
        await saveDraftOffline("Sin señal al enviar — encolado automáticamente en IndexedDB")
      } finally {
        setSubmitting(false)
      }
      return
    }

    const ticketPayload = buildCurrentTicketPayload()
    try {
      const res = await createTicket(token, ticketPayload)

      // Subir fotos/logs adjuntos en bóveda privada (US-20) asociados a la nueva OT
      if (selectedFiles.length > 0) {
        for (let i = 0; i < selectedFiles.length; i++) {
          const f = selectedFiles[i].file
          await uploadAttachment(token, f, {
            work_order_id: res.data.id,
            asset_id: res.data.asset_id || undefined,
            onProgress: (pct) => {
              const overall = Math.round(((i + pct / 100) / selectedFiles.length) * 100)
              setUploadProgress(overall)
            },
          })
        }
      }

      // Regenerar UUID tras éxito y navegar al detalle de la OT
      setOperationUUID(generateOperationUUID())
      router.push(`/field/tickets/${res.data.id}`)
    } catch (err) {
      if (isNetworkFailureError(err)) {
        await saveDraftOffline("Caída de red durante el envío — guardado local en IndexedDB para reintento idempotente")
      } else {
        setError(err instanceof Error ? err.message : "Error creando la orden de trabajo")
      }
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="max-w-3xl mx-auto space-y-5">
      <div className="flex items-center justify-between gap-2">
        <Link
          href="/field"
          className="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-400 hover:text-cyan-300"
        >
          <ArrowLeft className="w-4 h-4" /> Volver a Inicio de Campo
        </Link>
        <span
          className="inline-flex items-center gap-1 text-[10px] font-mono text-slate-400 bg-slate-900 border border-slate-800 px-2 py-1 rounded-lg"
          title="Clave UUID idempotente: previene tickets duplicados si reintentas sin señal estable"
        >
          <Fingerprint className="w-3 h-3 text-cyan-400" />
          UUID: {operationUUID.slice(0, 12)}…
        </span>
      </div>

      {infoBanner && (
        <div className="rounded-xl border border-cyan-700/60 bg-cyan-950/40 p-3.5 text-xs text-cyan-200 flex items-start gap-2.5">
          <Radio className="w-4 h-4 text-cyan-400 shrink-0 mt-0.5" />
          <div className="space-y-1">
            <p className="font-semibold">{infoBanner}</p>
            {(sourceIncidentId || sourceFile) && (
              <p className="font-mono text-[11px] text-cyan-300/90">
                {sourceIncidentId ? `Incidente: ${sourceIncidentId}` : ""}
                {sourceFile ? ` · Archivo: ${sourceFile}` : ""}
                {sourceSHA256 ? ` · SHA-256: ${sourceSHA256.slice(0, 14)}…` : ""}
              </p>
            )}
          </div>
        </div>
      )}

      {error && (
        <div className="rounded-xl border border-rose-800/70 bg-rose-950/60 p-3.5 text-xs sm:text-sm text-rose-200 flex items-center gap-2">
          <AlertTriangle className="w-4 h-4 text-rose-400 shrink-0" />
          <span>{error}</span>
        </div>
      )}

      {offlineSavedMsg && (
        <div className="rounded-xl border border-amber-700/70 bg-amber-950/40 p-3.5 text-xs sm:text-sm text-amber-200 flex items-center gap-2">
          <CheckCircle2 className="w-4 h-4 text-amber-400 shrink-0" />
          <span>{offlineSavedMsg}</span>
        </div>
      )}

      {/* US-31: Cola de sincronización IndexedDB */}
      <OfflineSyncBar />

      <form onSubmit={handleSubmit} className="space-y-5">
        {/* Bloque 1: Prioridad P1–P4 (botones táctiles grandes) */}
        <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-4 space-y-3">
          <label className="text-xs font-bold uppercase tracking-wider text-slate-300 block">
            1. Prioridad y Estado Operativo *
          </label>
          <div className="grid grid-cols-2 sm:grid-cols-4 gap-2">
            {PRIORITY_OPTIONS.map((opt) => {
              const selected = priority === opt.value
              return (
                <button
                  key={opt.value}
                  type="button"
                  onClick={() => setPriority(opt.value)}
                  className={`p-3 rounded-xl border text-left transition-all active:scale-95 ${
                    selected
                      ? opt.cls
                      : "border-slate-800 bg-slate-950/60 text-slate-400 hover:border-slate-700"
                  }`}
                >
                  <div className="text-xs sm:text-sm font-bold">{opt.label}</div>
                  <div className="text-[10px] opacity-80 mt-0.5">{opt.sla}</div>
                </button>
              )
            })}
          </div>
          <div className="grid grid-cols-3 gap-2 pt-1">
            {[
              { v: "DOWN", l: "Detenido (DOWN)" },
              { v: "DEGRADED", l: "Degradado" },
              { v: "OPERATIONAL", l: "Operativo c/ aviso" },
            ].map((st) => (
              <button
                key={st.v}
                type="button"
                onClick={() => setOperationalStatus(st.v)}
                className={`py-2 px-2 rounded-lg text-xs font-semibold border transition-colors ${
                  operationalStatus === st.v
                    ? "bg-cyan-950/80 text-cyan-200 border-cyan-600/70"
                    : "bg-slate-950/50 text-slate-400 border-slate-800"
                }`}
              >
                {st.l}
              </button>
            ))}
          </div>
        </div>

        {/* Bloque 2: Equipo / Activo */}
        <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-4 space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <label className="text-xs font-bold uppercase tracking-wider text-slate-300">
              2. Equipo / Activo y Sitio *
            </label>
            <div className="inline-flex rounded-xl border border-slate-800 bg-slate-950 p-1 gap-1">
              <button
                type="button"
                onClick={() => handleSwitchEquipmentMode("manual")}
                className={`px-3 py-1.5 rounded-lg text-xs font-semibold transition-colors ${
                  equipmentEntryMode === "manual"
                    ? "bg-cyan-600 text-white shadow"
                    : "text-slate-400 hover:text-slate-200"
                }`}
              >
                Ingreso Manual
              </button>
              <button
                type="button"
                onClick={() => handleSwitchEquipmentMode("catalog")}
                className={`px-3 py-1.5 rounded-lg text-xs font-semibold transition-colors ${
                  equipmentEntryMode === "catalog"
                    ? "bg-cyan-600 text-white shadow"
                    : "text-slate-400 hover:text-slate-200"
                }`}
              >
                Del Catálogo ({assets.length})
              </button>
            </div>
          </div>

          {equipmentEntryMode === "catalog" ? (
            <div>
              <label className="block text-xs text-slate-400 mb-1">
                Seleccionar del catálogo de activos (autocompleta datos)
              </label>
              <MobileFriendlySelect
                value={assetId}
                onChange={handleSelectAsset}
                options={assetOptions}
                placeholder="— Elegir equipo registrado —"
                modalTitle="Catálogo de Activos"
                searchable
              />
            </div>
          ) : (
            <p className="text-xs text-cyan-300/90 bg-cyan-950/30 border border-cyan-800/40 rounded-xl px-3 py-2">
              Modo manual activo: ingresa directamente el fabricante, modelo y datos del equipo sin seleccionar del catálogo.
            </p>
          )}

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="block text-xs text-slate-400 mb-1">Cliente / Institución *</label>
              <input
                type="text"
                required={equipmentEntryMode === "manual" || !assetId}
                value={clientName}
                onChange={(e) => setClientName(e.target.value)}
                placeholder="Ej. Clínica Los Ángeles / SIGNA Diagnóstico"
                className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2.5 text-base sm:text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
              />
            </div>
            <div>
              <label className="block text-xs text-slate-400 mb-1">Sitio / Sede / Sala *</label>
              <input
                type="text"
                required={equipmentEntryMode === "manual" || !assetId}
                value={site}
                onChange={(e) => setSite(e.target.value)}
                placeholder="Ej. Sede Central · Sala 2"
                className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2.5 text-base sm:text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
              />
            </div>
            <div>
              <label className="block text-xs text-slate-400 mb-1">Tipo / Modalidad de Equipo</label>
              <MobileFriendlySelect
                value={modality}
                onChange={setModality}
                options={modalityOptions}
                modalTitle="Tipo / Modalidad de Equipo"
              />
              {modality === "OTRO" && (
                <input
                  type="text"
                  value={customModality}
                  onChange={(e) => setCustomModality(e.target.value)}
                  placeholder="Especifica el tipo de equipo (ej. Densitómetro, PET-CT...)"
                  className="mt-2 w-full rounded-xl border border-cyan-700/70 bg-slate-950 px-3 py-2 text-base sm:text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
                />
              )}
            </div>
            <div>
              <label className="block text-xs text-slate-400 mb-1">Fabricante *</label>
              <input
                type="text"
                required={equipmentEntryMode === "manual" || !assetId}
                value={manufacturer}
                onChange={(e) => setManufacturer(e.target.value)}
                placeholder="Ej. GE Healthcare / Philips / Siemens / Mindray..."
                className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2.5 text-base sm:text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
              />
            </div>
            <div>
              <label className="block text-xs text-slate-400 mb-1">Modelo del Equipo *</label>
              <input
                type="text"
                required={equipmentEntryMode === "manual" || !assetId}
                value={modelName}
                onChange={(e) => setModelName(e.target.value)}
                placeholder="Escribe el modelo manualmente (ej. Ingenuity 128, Optima XR...)"
                className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2.5 text-base sm:text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
              />
            </div>
            <div>
              <label className="block text-xs text-slate-400 mb-1">Número de Serie (si disponible)</label>
              <input
                type="text"
                value={serialNumber}
                onChange={(e) => setSerialNumber(e.target.value)}
                placeholder="Número de serie del equipo"
                className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2.5 text-base sm:text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
              />
            </div>
          </div>
        </div>

        {/* Bloque 3: Descripción de la Falla y Códigos */}
        <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-4 space-y-3">
          <label className="text-xs font-bold uppercase tracking-wider text-slate-300 block">
            3. Falla Reportada y Próxima Acción *
          </label>
          <div>
            <label className="block text-xs text-slate-400 mb-1">Resumen de la falla *</label>
            <input
              type="text"
              required
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="Ej. Aborto de escaneo con alarma en Filtro B / Ruido en mesa"
              className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2.5 text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
            />
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="block text-xs text-slate-400 mb-1">Código de error / Ermes (opcional)</label>
              <input
                type="text"
                value={faultCode}
                onChange={(e) => setFaultCode(e.target.value)}
                placeholder="Ej. 260134640, 260100090, PCFT-FAN-0"
                className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2.5 text-sm font-mono text-slate-100 focus:outline-none focus:border-cyan-500"
              />
            </div>
            <div>
              <label className="block text-xs text-slate-400 mb-1">Próxima acción inmediata</label>
              <input
                type="text"
                value={nextAction}
                onChange={(e) => setNextAction(e.target.value)}
                placeholder="Ej. Medir voltaje y verificar conector en sala"
                className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2.5 text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
              />
            </div>
          </div>
          <div>
            <label className="block text-xs text-slate-400 mb-1">Observaciones / contexto inicial</label>
            <textarea
              rows={3}
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="Condiciones observadas en sitio, pruebas iniciales o impacto en operación..."
              className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2.5 text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
            />
          </div>
        </div>

        {/* Bloque 4: Responsable Titular y Respaldo (distintos) */}
        <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-4 space-y-3">
          <div className="flex items-center gap-2">
            <Users className="w-4 h-4 text-cyan-400" />
            <label className="text-xs font-bold uppercase tracking-wider text-slate-300">
              4. Responsable Principal y Respaldo (Continuidad)
            </label>
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="block text-xs text-slate-400 mb-1">Titular</label>
              <MobileFriendlySelect
                value={primaryAssigneeId}
                onChange={setPrimaryAssigneeId}
                options={primaryUserOptions}
                placeholder="— Sin asignar (Recibida) —"
                modalTitle="Seleccionar Responsable Titular"
                searchable
              />
            </div>
            <div>
              <label className="block text-xs text-slate-400 mb-1">Respaldo (debe ser distinto al titular)</label>
              <MobileFriendlySelect
                value={backupAssigneeId}
                onChange={setBackupAssigneeId}
                options={backupUserOptions}
                placeholder="— Opcional —"
                modalTitle="Seleccionar Ingeniero de Respaldo"
                searchable
                error={sameAssigneeError}
              />
            </div>
          </div>
          {sameAssigneeError && (
            <p className="text-xs text-rose-300 flex items-center gap-1.5">
              <AlertTriangle className="w-3.5 h-3.5 text-rose-400" />
              Regla SIGNA: El titular y el respaldo deben ser personas diferentes.
            </p>
          )}
        </div>

        {/* Bloque 5: Cámara directa y adjuntos privados (US-20) */}
        <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-4 space-y-3">
          <label className="text-xs font-bold uppercase tracking-wider text-slate-300 block">
            5. Fotografías o Logs (opcional — almacenamiento privado SHA-256)
          </label>
          <div className="grid grid-cols-2 gap-2">
            <label className="flex items-center justify-center gap-2 py-3 px-3 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 text-xs font-semibold text-slate-100 cursor-pointer active:scale-95">
              <Camera className="w-4 h-4 text-cyan-400" />
              Tomar Foto
              <input
                type="file"
                accept="image/*"
                capture="environment"
                onChange={handleFilePick}
                className="hidden"
              />
            </label>
            <label className="flex items-center justify-center gap-2 py-3 px-3 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 text-xs font-semibold text-slate-100 cursor-pointer active:scale-95">
              <Upload className="w-4 h-4 text-emerald-400" />
              Galería / Log
              <input
                type="file"
                multiple
                onChange={handleFilePick}
                className="hidden"
              />
            </label>
          </div>
          {selectedFiles.length > 0 && (
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
              {selectedFiles.map((item, idx) => (
                <div
                  key={`${item.file.name}-${idx}`}
                  className="flex items-center justify-between gap-2 text-xs bg-slate-950/80 border border-slate-800 rounded-xl p-2"
                >
                  <div className="flex items-center gap-2 min-w-0">
                    {item.previewUrl && (
                      // eslint-disable-next-line @next/next/no-img-element
                      <img
                        src={item.previewUrl}
                        alt={item.file.name}
                        className="w-10 h-10 rounded-lg object-cover border border-slate-700 shrink-0"
                      />
                    )}
                    <span className="truncate text-slate-200">{item.file.name}</span>
                  </div>
                  <button
                    type="button"
                    onClick={() => removeFile(idx)}
                    className="text-slate-400 hover:text-rose-400 ml-1 shrink-0"
                    title="Quitar archivo"
                  >
                    <X className="w-4 h-4" />
                  </button>
                </div>
              ))}
            </div>
          )}
          {submitting && uploadProgress > 0 && (
            <div className="space-y-1">
              <div className="h-2 rounded-full bg-slate-800 overflow-hidden">
                <div
                  className="h-full bg-cyan-500 transition-all"
                  style={{ width: `${uploadProgress}%` }}
                />
              </div>
              <p className="text-[11px] text-cyan-300 font-mono">Subiendo evidencias: {uploadProgress}%</p>
            </div>
          )}
        </div>

        {/* Botones de envío: Confirmar en Servidor o Guardar Borrador Offline (US-31 / AC05) */}
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-2">
          <button
            type="button"
            disabled={submitting || sameAssigneeError}
            onClick={() => void saveDraftOffline("Guardado manualmente como borrador offline en IndexedDB")}
            className="sm:col-span-1 flex items-center justify-center gap-2 py-3.5 px-4 rounded-2xl bg-slate-800 hover:bg-slate-700 border border-slate-700 text-amber-200 text-xs sm:text-sm font-bold disabled:opacity-50 min-h-[52px]"
          >
            Guardar Borrador Local
          </button>
          <button
            type="submit"
            disabled={submitting || sameAssigneeError}
            className="sm:col-span-2 flex items-center justify-center gap-2 py-3.5 px-5 rounded-2xl bg-cyan-600 hover:bg-cyan-500 active:scale-[0.99] text-white text-sm sm:text-base font-bold shadow-lg shadow-cyan-600/25 transition-all disabled:opacity-50 min-h-[52px]"
          >
            {submitting ? (
              <>Guardando OT y evidencias...</>
            ) : (
              <>
                <CheckCircle2 className="w-5 h-5" />
                Crear Orden de Trabajo ({origin === "manual" ? "Manual" : origin === "telemetry_ct" ? "Auto CT" : "Auto MRI"})
              </>
            )}
          </button>
        </div>
      </form>
    </div>
  )
}

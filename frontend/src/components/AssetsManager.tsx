"use client"

import React, { useState, useEffect, useCallback } from "react"
import Link from "next/link"
import { useAuth } from "@/context/AuthContext"
import { useApp } from "@/context/AppContext"
import {
  AssetRecord,
  AttachmentRecord,
  fetchAssets,
  createAsset,
  updateAsset,
  fetchAttachments,
  uploadAttachment,
  downloadAttachmentBlob,
  updateAttachmentSharing,
} from "@/lib/fieldServiceApi"
import { formatLocalDateTime, formatUTCReference, formatFileSize } from "@/lib/datetime"
import { Card } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Input, Select } from "@/components/ui/input"
import { Dialog } from "@/components/ui/dialog"
import {
  HardDrive,
  Plus,
  RefreshCw,
  Search,
  Lock,
  Upload,
  Download,
  Eye,
  Copy,
  Check,
  ShieldAlert,
  Paperclip,
  Share2,
  Server,
  Edit3,
  Clock,
} from "lucide-react"

const STATUS_BADGES: Record<string, string> = {
  OPERATIONAL: "bg-emerald-950/80 text-emerald-300 border-emerald-700/60",
  DEGRADED: "bg-amber-950/80 text-amber-300 border-amber-700/60",
  DOWN: "bg-rose-950/80 text-rose-300 border-rose-700/60",
  MAINTENANCE: "bg-blue-950/80 text-blue-300 border-blue-700/60",
}

const STATUS_LABELS: Record<string, string> = {
  OPERATIONAL: "Operativo",
  DEGRADED: "Degradado",
  DOWN: "Fuera de servicio",
  MAINTENANCE: "En mantenimiento",
}

export function AssetsManager() {
  const { token, user, isAuthenticated, loading: authLoading, hasPermission } = useAuth()
  const { serverList } = useApp()

  const [assets, setAssets] = useState<AssetRecord[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  // Filtros de activos
  const [search, setSearch] = useState("")
  const [modalityFilter, setModalityFilter] = useState("")
  const [statusFilter, setStatusFilter] = useState("")

  // Modal de alta / edición de activo
  const [assetModalOpen, setAssetModalOpen] = useState(false)
  const [editingAsset, setEditingAsset] = useState<AssetRecord | null>(null)
  const [formCode, setFormCode] = useState("")
  const [formSite, setFormSite] = useState("Sede Central SIGNA")
  const [formClient, setFormClient] = useState("SIGNA Diagnóstico")
  const [formModality, setFormModality] = useState("CT")
  const [formManufacturer, setFormManufacturer] = useState("GE Healthcare")
  const [formModel, setFormModel] = useState("")
  const [formSerial, setFormSerial] = useState("")
  const [formStatus, setFormStatus] = useState("OPERATIONAL")
  const [formServerId, setFormServerId] = useState("")
  const [formLocation, setFormLocation] = useState("")
  const [formNotes, setFormNotes] = useState("")
  const [savingAsset, setSavingAsset] = useState(false)
  const [formError, setFormError] = useState<string | null>(null)

  // Bóveda de evidencias privadas (US-20)
  const [selectedAssetForVault, setSelectedAssetForVault] = useState<AssetRecord | null>(null)
  const [attachments, setAttachments] = useState<AttachmentRecord[]>([])
  const [maxBytes, setMaxBytes] = useState<number>(50 * 1024 * 1024)
  const [loadingAtts, setLoadingAtts] = useState(false)
  const [uploadFile, setUploadFile] = useState<File | null>(null)
  const [shareExternal, setShareExternal] = useState(false)
  const [uploadProgress, setUploadProgress] = useState<number>(0)
  const [uploading, setUploading] = useState(false)
  const [attError, setAttError] = useState<string | null>(null)
  const [copiedShaId, setCopiedShaId] = useState<string | null>(null)
  const [previewUrl, setPreviewUrl] = useState<string | null>(null)
  const [previewTitle, setPreviewTitle] = useState<string>("")

  const canReadAssets = hasPermission("assets:read")
  const canWriteAssets = hasPermission("assets:write")
  const canUpload = hasPermission("attachments:upload")
  const canShareExternal = hasPermission("attachments:share_external")

  const loadAssets = useCallback(async () => {
    if (!token || !canReadAssets) return
    try {
      setLoading(true)
      setError(null)
      const res = await fetchAssets(token, {
        search: search.trim() || undefined,
        modality: modalityFilter || undefined,
        status: statusFilter || undefined,
      })
      setAssets(res.data || [])
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Error cargando activos")
    } finally {
      setLoading(false)
    }
  }, [token, canReadAssets, search, modalityFilter, statusFilter])

  useEffect(() => {
    let active = true
    if (!token || !canReadAssets) return
    const run = async () => {
      try {
        const res = await fetchAssets(token, {
          search: search.trim() || undefined,
          modality: modalityFilter || undefined,
          status: statusFilter || undefined,
        })
        if (!active) return
        setAssets(res.data || [])
        setError(null)
      } catch (err: unknown) {
        if (!active) return
        setError(err instanceof Error ? err.message : "Error cargando activos")
      }
    }
    void run()
    return () => {
      active = false
    }
  }, [token, canReadAssets, search, modalityFilter, statusFilter])

  const loadAttachmentsForAsset = useCallback(
    async (assetId: number) => {
      if (!token) return
      try {
        setLoadingAtts(true)
        setAttError(null)
        const res = await fetchAttachments(token, { asset_id: assetId })
        setAttachments(res.data || [])
        if (res.max_bytes) setMaxBytes(res.max_bytes)
      } catch (err: unknown) {
        setAttError(err instanceof Error ? err.message : "Error consultando evidencias")
      } finally {
        setLoadingAtts(false)
      }
    },
    [token]
  )

  const openVault = (asset: AssetRecord) => {
    setSelectedAssetForVault(asset)
    setUploadFile(null)
    setShareExternal(false)
    setUploadProgress(0)
    setAttError(null)
    void loadAttachmentsForAsset(asset.id)
  }

  const openCreateModal = () => {
    setEditingAsset(null)
    setFormCode("")
    setFormSite("Sede Central SIGNA")
    setFormClient("SIGNA Diagnóstico")
    setFormModality("CT")
    setFormManufacturer("GE Healthcare")
    setFormModel("")
    setFormSerial("")
    setFormStatus("OPERATIONAL")
    setFormServerId("")
    setFormLocation("")
    setFormNotes("")
    setFormError(null)
    setAssetModalOpen(true)
  }

  const openEditModal = (asset: AssetRecord) => {
    setEditingAsset(asset)
    setFormCode(asset.asset_code)
    setFormSite(asset.site)
    setFormClient(asset.client_name)
    setFormModality(asset.modality)
    setFormManufacturer(asset.manufacturer)
    setFormModel(asset.model)
    setFormSerial(asset.serial_number)
    setFormStatus(asset.operational_status)
    setFormServerId(asset.server_config_id ? String(asset.server_config_id) : "")
    setFormLocation(asset.location_detail || "")
    setFormNotes(asset.notes || "")
    setFormError(null)
    setAssetModalOpen(true)
  }

  const handleSaveAsset = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!token) return
    try {
      setSavingAsset(true)
      setFormError(null)
      const parsedServer = formServerId ? Number(formServerId) : null
      const payload = {
        asset_code: formCode.trim(),
        site: formSite.trim(),
        client_name: formClient.trim(),
        modality: formModality,
        manufacturer: formManufacturer.trim(),
        model: formModel.trim(),
        serial_number: formSerial.trim(),
        operational_status: formStatus,
        server_config_id: parsedServer,
        location_detail: formLocation.trim(),
        notes: formNotes.trim(),
      }
      if (editingAsset) {
        await updateAsset(token, editingAsset.id, {
          ...payload,
          server_config_id: parsedServer ?? 0,
        })
      } else {
        await createAsset(token, payload)
      }
      setAssetModalOpen(false)
      await loadAssets()
    } catch (err: unknown) {
      setFormError(err instanceof Error ? err.message : "Error guardando activo")
    } finally {
      setSavingAsset(false)
    }
  }

  const handleUploadEvidence = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!token || !selectedAssetForVault || !uploadFile) return
    if (uploadFile.size > maxBytes) {
      setAttError(`El archivo excede el límite configurado de ${Math.round(maxBytes / (1024 * 1024))} MB.`)
      return
    }
    try {
      setUploading(true)
      setUploadProgress(0)
      setAttError(null)
      await uploadAttachment(token, uploadFile, {
        asset_id: selectedAssetForVault.id,
        shared_with_external: shareExternal,
        onProgress: setUploadProgress,
      })
      setUploadFile(null)
      setShareExternal(false)
      setUploadProgress(0)
      await loadAttachmentsForAsset(selectedAssetForVault.id)
    } catch (err: unknown) {
      setAttError(err instanceof Error ? err.message : "Error al subir la evidencia")
    } finally {
      setUploading(false)
    }
  }

  const handleDownloadEvidence = async (att: AttachmentRecord, inlinePreview = false) => {
    if (!token) return
    try {
      setAttError(null)
      const { blob } = await downloadAttachmentBlob(token, att.id, inlinePreview)
      const blobUrl = URL.createObjectURL(blob)
      if (inlinePreview && att.mime_type.startsWith("image/")) {
        if (previewUrl) URL.revokeObjectURL(previewUrl)
        setPreviewUrl(blobUrl)
        setPreviewTitle(`${att.original_name} (SHA-256: ${att.sha256.slice(0, 14)}…)`)
      } else {
        const a = document.createElement("a")
        a.href = blobUrl
        a.download = att.original_name
        document.body.appendChild(a)
        a.click()
        a.remove()
        setTimeout(() => URL.revokeObjectURL(blobUrl), 2000)
      }
    } catch (err: unknown) {
      setAttError(err instanceof Error ? err.message : "No se pudo descargar la evidencia")
    }
  }

  const handleToggleSharing = async (att: AttachmentRecord) => {
    if (!token || !selectedAssetForVault) return
    try {
      await updateAttachmentSharing(token, att.id, !att.shared_with_external)
      await loadAttachmentsForAsset(selectedAssetForVault.id)
    } catch (err: unknown) {
      setAttError(err instanceof Error ? err.message : "No se pudo actualizar el permiso externo")
    }
  }

  if (authLoading) {
    return (
      <div className="p-12 text-center text-sm font-mono text-slate-400">
        Verificando sesión autenticada...
      </div>
    )
  }

  if (!isAuthenticated) {
    return (
      <Card className="p-8 bg-slate-900/80 border-slate-800 text-center space-y-4 max-w-lg mx-auto">
        <Lock className="w-8 h-8 text-cyan-400 mx-auto" />
        <div className="space-y-1">
          <h3 className="text-base font-bold text-slate-100">
            Acceso Protegido por Autenticación y RBAC
          </h3>
          <p className="text-xs text-slate-400">
            Inicie sesión con su cuenta individual para consultar el catálogo de activos y gestionar evidencias privadas.
          </p>
        </div>
        <Link
          href="/login"
          className="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-cyan-600 hover:bg-cyan-500 text-white text-xs font-semibold transition-colors"
        >
          Iniciar Sesión
        </Link>
      </Card>
    )
  }

  if (!canReadAssets) {
    return (
      <Card className="p-8 bg-rose-950/20 border-rose-900/60 text-center space-y-3 max-w-lg mx-auto">
        <ShieldAlert className="w-8 h-8 text-rose-400 mx-auto" />
        <h3 className="text-base font-bold text-rose-200">
          Acceso Denegado al Inventario Completo (403)
        </h3>
        <p className="text-xs text-slate-300">
          Su rol (<strong>{user?.role_label}</strong>) posee acceso restringido únicamente a consultas y evidencias autorizadas.
        </p>
      </Card>
    )
  }

  return (
    <div className="space-y-5">
      {/* Encabezado */}
      <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-4 p-5 rounded-xl bg-slate-900/85 border border-slate-800">
        <div>
          <h2 className="text-xl font-bold text-slate-100 flex items-center gap-2">
            <HardDrive className="w-5 h-5 text-cyan-400" />
            Catálogo de Activos Médicos y Evidencias Privadas
          </h2>
          <p className="text-xs sm:text-sm text-slate-400 mt-1">
            Equipos físicos vinculados a servidores de telemetría CT/MRI, con bóveda privada de adjuntos validados (MIME, SHA-256, límite 50 MB) y fechas en hora local.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button variant="outline" size="sm" onClick={() => void loadAssets()} disabled={loading} className="gap-1.5">
            <RefreshCw className={`w-4 h-4 ${loading ? "animate-spin" : ""}`} />
            Actualizar
          </Button>
          {canWriteAssets && (
            <Button size="sm" onClick={openCreateModal} className="gap-1.5 bg-cyan-600 hover:bg-cyan-500 text-white">
              <Plus className="w-4 h-4" />
              Nuevo Activo
            </Button>
          )}
        </div>
      </div>

      {/* Filtros */}
      <Card className="p-4 bg-slate-900/70 border-slate-800">
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
          <div className="relative">
            <Search className="w-4 h-4 text-slate-500 absolute left-3 top-2.5" />
            <Input
              type="text"
              placeholder="Buscar por código, sede, fabricante, modelo o serie..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="pl-9 bg-slate-950/70 text-xs"
            />
          </div>
          <Select
            value={modalityFilter}
            onChange={(e) => setModalityFilter(e.target.value)}
            className="bg-slate-950/70 text-xs"
          >
            <option value="">Todas las Modalidades</option>
            <option value="CT">Tomógrafo (CT)</option>
            <option value="MRI">Resonador (MRI)</option>
            <option value="XR">Rayos X (XR)</option>
            <option value="ANGIO">Angiógrafo (ANGIO)</option>
          </Select>
          <Select
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value)}
            className="bg-slate-950/70 text-xs"
          >
            <option value="">Todos los Estados</option>
            <option value="OPERATIONAL">Operativo</option>
            <option value="DEGRADED">Degradado</option>
            <option value="MAINTENANCE">En mantenimiento</option>
            <option value="DOWN">Fuera de servicio</option>
          </Select>
        </div>
      </Card>

      {error && (
        <Card className="p-4 bg-rose-950/30 border-rose-800 text-xs text-rose-200">{error}</Card>
      )}

      {/* Tarjetas de Activos */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        {assets.map((asset) => {
          const linkedServer = serverList.find((s) => s.id === asset.server_config_id)
          return (
            <Card key={asset.id} className="p-5 bg-slate-900/85 border-slate-800 space-y-3.5">
              <div className="flex items-start justify-between gap-3">
                <div>
                  <div className="flex flex-wrap items-center gap-2 font-mono text-[10px]">
                    <span className="px-2 py-0.5 rounded bg-cyan-950 text-cyan-300 border border-cyan-700/60 font-bold">
                      {asset.asset_code}
                    </span>
                    <span className="px-2 py-0.5 rounded bg-slate-950 text-slate-300 border border-slate-700">
                      {asset.modality}
                    </span>
                    <span
                      className={`px-2 py-0.5 rounded border font-semibold ${
                        STATUS_BADGES[asset.operational_status] || "bg-slate-800 text-slate-300 border-slate-700"
                      }`}
                    >
                      {STATUS_LABELS[asset.operational_status] || asset.operational_status}
                    </span>
                  </div>
                  <h3 className="text-base font-bold text-slate-100 mt-1.5">
                    {asset.manufacturer} · {asset.model}
                  </h3>
                  <p className="text-xs text-slate-400">
                    {asset.site} ({asset.client_name})
                    {asset.location_detail ? ` · ${asset.location_detail}` : ""}
                  </p>
                </div>

                {canWriteAssets && (
                  <Button variant="ghost" size="sm" onClick={() => openEditModal(asset)} className="h-7 px-2 text-xs text-slate-300">
                    <Edit3 className="w-3.5 h-3.5 mr-1" /> Editar
                  </Button>
                )}
              </div>

              <div className="grid grid-cols-2 gap-2 text-xs font-mono bg-slate-950/70 p-3 rounded-lg border border-slate-800/80">
                <div>
                  <span className="text-[10px] text-slate-500 block">N° de Serie</span>
                  <span className="text-slate-200">{asset.serial_number || "No registrado"}</span>
                </div>
                <div>
                  <span className="text-[10px] text-slate-500 block">Vínculo Telemetría SSH</span>
                  <span className="text-cyan-300 inline-flex items-center gap-1">
                    <Server className="w-3 h-3" />
                    {linkedServer
                      ? `${linkedServer.name} (#${linkedServer.id})`
                      : asset.server_config_id
                      ? `Servidor #${asset.server_config_id}`
                      : "Sin vínculo SSH"}
                  </span>
                </div>
              </div>

              {asset.notes && <p className="text-xs text-slate-400">{asset.notes}</p>}

              <div className="flex flex-wrap items-center justify-between gap-2 pt-2.5 border-t border-slate-800/80 text-[11px] font-mono text-slate-500">
                <span className="inline-flex items-center gap-1" title={formatUTCReference(asset.updated_at)}>
                  <Clock className="w-3 h-3" />
                  Actualizado: {formatLocalDateTime(asset.updated_at)}
                </span>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => openVault(asset)}
                  className="h-7 px-2.5 text-xs gap-1.5 border-cyan-800/70 text-cyan-300 hover:bg-cyan-950/40"
                >
                  <Paperclip className="w-3.5 h-3.5" />
                  Evidencias Privadas
                </Button>
              </div>
            </Card>
          )
        })}
      </div>

      {/* Modal Alta/Edición de Activo */}
      <Dialog
        open={assetModalOpen}
        onClose={() => setAssetModalOpen(false)}
        title={editingAsset ? `Editar Activo ${editingAsset.asset_code}` : "Registrar Nuevo Activo Médico"}
        description="Catálogo relacional vinculable a servidores de telemetría CT/MRI"
        className="max-w-xl max-h-[90vh] overflow-y-auto"
      >
        <form onSubmit={handleSaveAsset} className="space-y-3 text-xs">
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="text-slate-300 block mb-1">Código de Activo *</label>
              <Input
                value={formCode}
                onChange={(e) => setFormCode(e.target.value)}
                disabled={Boolean(editingAsset)}
                placeholder="ej. CT-GE-CT99-02"
                required
              />
            </div>
            <div>
              <label className="text-slate-300 block mb-1">Modalidad *</label>
              <Select value={formModality} onChange={(e) => setFormModality(e.target.value)}>
                <option value="CT">CT (Tomógrafo)</option>
                <option value="MRI">MRI (Resonador)</option>
                <option value="XR">XR (Rayos X)</option>
                <option value="ANGIO">ANGIO (Angiógrafo)</option>
              </Select>
            </div>
            <div>
              <label className="text-slate-300 block mb-1">Fabricante *</label>
              <Input value={formManufacturer} onChange={(e) => setFormManufacturer(e.target.value)} required />
            </div>
            <div>
              <label className="text-slate-300 block mb-1">Modelo *</label>
              <Input value={formModel} onChange={(e) => setFormModel(e.target.value)} placeholder="ej. Revolution EVO" required />
            </div>
            <div>
              <label className="text-slate-300 block mb-1">Sede / Sitio *</label>
              <Input value={formSite} onChange={(e) => setFormSite(e.target.value)} required />
            </div>
            <div>
              <label className="text-slate-300 block mb-1">Cliente / Institución</label>
              <Input value={formClient} onChange={(e) => setFormClient(e.target.value)} />
            </div>
            <div>
              <label className="text-slate-300 block mb-1">Número de Serie</label>
              <Input value={formSerial} onChange={(e) => setFormSerial(e.target.value)} />
            </div>
            <div>
              <label className="text-slate-300 block mb-1">Estado Operativo</label>
              <Select value={formStatus} onChange={(e) => setFormStatus(e.target.value)}>
                <option value="OPERATIONAL">Operativo</option>
                <option value="DEGRADED">Degradado</option>
                <option value="MAINTENANCE">En mantenimiento</option>
                <option value="DOWN">Fuera de servicio</option>
              </Select>
            </div>
            <div>
              <label className="text-slate-300 block mb-1">Servidor Telemetría (server_configs)</label>
              <Select value={formServerId} onChange={(e) => setFormServerId(e.target.value)}>
                <option value="">Sin vínculo SSH</option>
                {serverList.map((s) => (
                  <option key={s.id} value={s.id}>
                    #{s.id} · {s.name} ({s.modality || "CT"})
                  </option>
                ))}
              </Select>
            </div>
            <div>
              <label className="text-slate-300 block mb-1">Ubicación / Sala</label>
              <Input value={formLocation} onChange={(e) => setFormLocation(e.target.value)} placeholder="ej. Sala CT 1" />
            </div>
          </div>

          <div>
            <label className="text-slate-300 block mb-1">Notas técnicas</label>
            <Input value={formNotes} onChange={(e) => setFormNotes(e.target.value)} />
          </div>

          {formError && <p className="text-rose-300 bg-rose-950/40 p-2 rounded border border-rose-800">{formError}</p>}

          <div className="flex justify-end gap-2 pt-3 border-t border-slate-800">
            <Button type="button" variant="outline" size="sm" onClick={() => setAssetModalOpen(false)}>
              Cancelar
            </Button>
            <Button type="submit" size="sm" disabled={savingAsset} className="bg-cyan-600 hover:bg-cyan-500 text-white">
              {savingAsset ? "Guardando..." : "Guardar Activo"}
            </Button>
          </div>
        </form>
      </Dialog>

      {/* Modal Bóveda Privada de Evidencias (US-20) */}
      <Dialog
        open={Boolean(selectedAssetForVault)}
        onClose={() => {
          setSelectedAssetForVault(null)
          if (previewUrl) {
            URL.revokeObjectURL(previewUrl)
            setPreviewUrl(null)
          }
        }}
        title={
          selectedAssetForVault
            ? `Evidencias Privadas · ${selectedAssetForVault.asset_code}`
            : "Evidencias Privadas"
        }
        description={`Almacenamiento privado con validación MIME, SHA-256 y límite de ${Math.round(
          maxBytes / (1024 * 1024)
        )} MB (acceso autenticado)`}
        className="max-w-3xl max-h-[90vh] overflow-y-auto"
      >
        {selectedAssetForVault && (
          <div className="space-y-4">
            {canUpload && (
              <form
                onSubmit={handleUploadEvidence}
                className="p-4 rounded-xl bg-slate-950/80 border border-slate-800 space-y-3"
              >
                <div className="flex flex-col sm:flex-row sm:items-center gap-3">
                  <input
                    type="file"
                    accept="image/*,.pdf,.log,.txt,.csv,.json,.gz,.zip,video/mp4,video/webm"
                    onChange={(e) => setUploadFile(e.target.files?.[0] || null)}
                    className="text-xs text-slate-300 file:mr-3 file:py-1.5 file:px-3 file:rounded-lg file:border-0 file:bg-cyan-950 file:text-cyan-200 file:font-semibold hover:file:bg-cyan-900 flex-1"
                  />
                  <Button
                    type="submit"
                    size="sm"
                    disabled={!uploadFile || uploading}
                    className="gap-1.5 bg-cyan-600 hover:bg-cyan-500 text-white shrink-0"
                  >
                    <Upload className="w-3.5 h-3.5" />
                    {uploading ? `Subiendo ${uploadProgress}%` : "Subir Evidencia"}
                  </Button>
                </div>

                {uploadFile && (
                  <div className="flex flex-wrap items-center justify-between gap-2 text-[11px] font-mono text-slate-400">
                    <span>
                      Seleccionado: <strong className="text-slate-200">{uploadFile.name}</strong> (
                      {formatFileSize(uploadFile.size)})
                    </span>
                    {canShareExternal && (
                      <label className="inline-flex items-center gap-1.5 text-amber-300 cursor-pointer">
                        <input
                          type="checkbox"
                          checked={shareExternal}
                          onChange={(e) => setShareExternal(e.target.checked)}
                        />
                        Autorizar acceso a soporte externo (SERVITRONIC)
                      </label>
                    )}
                  </div>
                )}

                {uploading && (
                  <div className="w-full h-1.5 rounded-full bg-slate-800 overflow-hidden">
                    <div
                      className="h-full bg-cyan-400 transition-all"
                      style={{ width: `${uploadProgress}%` }}
                    />
                  </div>
                )}
              </form>
            )}

            {attError && (
              <div className="p-3 rounded-lg bg-rose-950/50 border border-rose-800 text-xs text-rose-200">
                {attError}
              </div>
            )}

            {previewUrl && (
              <div className="p-3 rounded-xl bg-black/70 border border-cyan-800/60 space-y-2">
                <div className="flex items-center justify-between text-xs font-mono text-cyan-300">
                  <span>{previewTitle}</span>
                  <button
                    type="button"
                    onClick={() => {
                      URL.revokeObjectURL(previewUrl)
                      setPreviewUrl(null)
                    }}
                    className="text-slate-400 hover:text-white underline"
                  >
                    Cerrar vista previa
                  </button>
                </div>
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img src={previewUrl} alt={previewTitle} className="max-h-64 rounded mx-auto object-contain" />
              </div>
            )}

            {loadingAtts ? (
              <div className="p-6 text-center text-xs font-mono text-slate-400">
                Cargando evidencias privadas...
              </div>
            ) : attachments.length === 0 ? (
              <div className="p-6 text-center text-xs text-slate-400 font-mono bg-slate-950/50 rounded-lg border border-slate-800">
                Sin evidencias privadas registradas para este activo todavía.
              </div>
            ) : (
              <div className="space-y-2">
                {attachments.map((att) => (
                  <div
                    key={att.id}
                    className="p-3 rounded-lg bg-slate-950/80 border border-slate-800 flex flex-col sm:flex-row sm:items-center justify-between gap-2 text-xs"
                  >
                    <div className="space-y-1 min-w-0">
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="font-semibold text-slate-100 truncate">{att.original_name}</span>
                        <span className="px-1.5 py-0.5 rounded bg-slate-900 border border-slate-700 font-mono text-[10px] text-cyan-300">
                          {att.mime_type}
                        </span>
                        <span className="font-mono text-[10px] text-slate-400">
                          {formatFileSize(att.size_bytes)}
                        </span>
                        {att.shared_with_external && (
                          <span className="px-1.5 py-0.5 rounded bg-amber-950/70 text-amber-300 border border-amber-700/50 font-mono text-[10px]">
                            Compartido externo
                          </span>
                        )}
                      </div>
                      <div className="flex flex-wrap items-center gap-3 font-mono text-[10px] text-slate-500">
                        <button
                          type="button"
                          onClick={() => {
                            navigator.clipboard.writeText(att.sha256)
                            setCopiedShaId(att.id)
                            setTimeout(() => setCopiedShaId(null), 1500)
                          }}
                          className="inline-flex items-center gap-1 hover:text-cyan-300"
                          title={`Copiar SHA-256: ${att.sha256}`}
                        >
                          SHA-256: {att.sha256.slice(0, 14)}…
                          {copiedShaId === att.id ? (
                            <Check className="w-3 h-3 text-emerald-400" />
                          ) : (
                            <Copy className="w-3 h-3" />
                          )}
                        </button>
                        <span title={formatUTCReference(att.created_at)}>
                          {formatLocalDateTime(att.created_at)}
                        </span>
                        {att.uploaded_by_name && <span>Por: {att.uploaded_by_name}</span>}
                      </div>
                    </div>

                    <div className="flex items-center gap-1.5 shrink-0">
                      {att.mime_type.startsWith("image/") && (
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => void handleDownloadEvidence(att, true)}
                          className="h-7 px-2 text-xs text-cyan-300"
                        >
                          <Eye className="w-3.5 h-3.5 mr-1" /> Ver
                        </Button>
                      )}
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => void handleDownloadEvidence(att, false)}
                        className="h-7 px-2 text-xs gap-1"
                      >
                        <Download className="w-3.5 h-3.5" /> Descargar
                      </Button>
                      {canShareExternal && (
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => void handleToggleSharing(att)}
                          title={att.shared_with_external ? "Revocar acceso externo" : "Autorizar acceso externo"}
                          className={`h-7 px-2 text-xs ${
                            att.shared_with_external ? "text-amber-300" : "text-slate-400"
                          }`}
                        >
                          <Share2 className="w-3.5 h-3.5" />
                        </Button>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        )}
      </Dialog>
    </div>
  )
}

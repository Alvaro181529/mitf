"use client"

import React, { useState, useEffect, useCallback } from "react"
import Link from "next/link"
import { useAuth } from "@/context/AuthContext"
import {
  TechnicalGuideRecord,
  GuideVersionRecord,
  GuideStatus,
  fetchGuides,
  createGuide,
  createGuideRevision,
  updateDraftGuideVersion,
  transitionGuideVersion,
} from "@/lib/fieldServiceApi"
import { formatLocalDateTime } from "@/lib/datetime"
import {
  BookOpen,
  Search,
  ExternalLink,
  ShieldCheck,
  Wrench,
  X,
  Plus,
  RefreshCw,
  GitBranch,
  Send,
  Archive,
  Edit3,
  AlertTriangle,
  CheckCircle2,
  History,
} from "lucide-react"

function statusBadge(status: string): { label: string; cls: string } {
  switch (status) {
    case "validado":
      return {
        label: "Validado",
        cls: "bg-emerald-950/80 text-emerald-200 border-emerald-700/70",
      }
    case "en_revision":
      return {
        label: "En revisión",
        cls: "bg-amber-950/80 text-amber-200 border-amber-700/70",
      }
    case "archivado":
      return {
        label: "Archivado",
        cls: "bg-slate-800 text-slate-400 border-slate-700",
      }
    default:
      return {
        label: "Borrador",
        cls: "bg-cyan-950/80 text-cyan-200 border-cyan-700/70",
      }
  }
}

export function FieldGuidesView() {
  const { token, user, hasPermission } = useAuth()
  const canDraft = user?.role === "superadmin" || hasPermission("guides:draft")
  const canValidate = user?.role === "superadmin" || hasPermission("guides:validate")

  const [guides, setGuides] = useState<TechnicalGuideRecord[]>([])
  const [loading, setLoading] = useState(true)
  const [errorMsg, setErrorMsg] = useState<string | null>(null)
  const [successMsg, setSuccessMsg] = useState<string | null>(null)

  const [query, setQuery] = useState("")
  const [modality, setModality] = useState("")
  const [statusFilter, setStatusFilter] = useState("")
  const [includeArchived, setIncludeArchived] = useState(false)

  // Crear nueva guía (borrador rev. 1)
  const [showCreate, setShowCreate] = useState(false)
  const [refCode, setRefCode] = useState("")
  const [manufacturer, setManufacturer] = useState("GE Healthcare")
  const [modelName, setModelName] = useState("")
  const [newModality, setNewModality] = useState("CT")
  const [subsystem, setSubsystem] = useState("")
  const [faultCodesText, setFaultCodesText] = useState("")
  const [symptom, setSymptom] = useState("")
  const [safetyPrereq, setSafetyPrereq] = useState("")
  const [toolsReq, setToolsReq] = useState("")
  const [manualRef, setManualRef] = useState("")
  const [confirmedSol, setConfirmedSol] = useState("")
  const [stepsText, setStepsText] = useState("")

  // Editar borrador o crear nueva revisión
  const [editingVer, setEditingVer] = useState<{
    guideId: number
    ver: GuideVersionRecord
    mode: "edit_draft" | "new_revision"
  } | null>(null)
  const [editSol, setEditSol] = useState("")
  const [editManual, setEditManual] = useState("")
  const [editSafety, setEditSafety] = useState("")
  const [editStepsText, setEditStepsText] = useState("")

  const [reviewNotesByVer, setReviewNotesByVer] = useState<Record<number, string>>({})
  const [expandedHistory, setExpandedHistory] = useState<Record<number, boolean>>({})
  const [busy, setBusy] = useState(false)

  const loadGuides = useCallback(async () => {
    if (!token) return
    setLoading(true)
    setErrorMsg(null)
    try {
      const res = await fetchGuides(token, {
        q: query.trim() || undefined,
        modality: modality || undefined,
        status: statusFilter || undefined,
        include_archived: includeArchived,
      })
      setGuides(res.data || [])
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Error cargando biblioteca de procedimientos")
    } finally {
      setLoading(false)
    }
  }, [token, query, modality, statusFilter, includeArchived])

  useEffect(() => {
    let active = true
    const run = async () => {
      if (!active || !token) return
      await loadGuides()
    }
    void run()
    return () => {
      active = false
    }
  }, [token, loadGuides])

  const parseStepsLines = (raw: string) =>
    raw
      .split("\n")
      .map((line) => line.trim())
      .filter(Boolean)
      .map((line, i) => {
        const parts = line.split("|").map((p) => p.trim())
        return {
          title: parts[0] || `Paso ${i + 1}`,
          instruction: parts[1] || parts[0],
          expected_result: parts[2] || "",
        }
      })

  const handleCreateGuide = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!token) return
    const steps = parseStepsLines(stepsText)
    if (steps.length === 0) {
      setErrorMsg("Ingresa al menos un paso numerado (una línea por paso).")
      return
    }
    setBusy(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const faultCodes = faultCodesText
        .split(",")
        .map((c) => c.trim())
        .filter(Boolean)
      const res = await createGuide(token, {
        reference_code: refCode.trim() || undefined,
        manufacturer: manufacturer.trim(),
        model: modelName.trim(),
        modality: newModality,
        subsystem: subsystem.trim(),
        fault_codes: faultCodes,
        symptom: symptom.trim(),
        safety_prerequisites: safetyPrereq.trim() || undefined,
        tools_required: toolsReq.trim() || undefined,
        manual_reference: manualRef.trim() || undefined,
        confirmed_solution: confirmedSol.trim() || undefined,
        steps,
      })
      setSuccessMsg(res.message)
      setShowCreate(false)
      setRefCode("")
      setModelName("")
      setSubsystem("")
      setFaultCodesText("")
      setSymptom("")
      setSafetyPrereq("")
      setToolsReq("")
      setManualRef("")
      setConfirmedSol("")
      setStepsText("")
      await loadGuides()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Error creando guía técnica")
    } finally {
      setBusy(false)
    }
  }

  const handleTransition = async (guideId: number, verId: number, toStatus: GuideStatus) => {
    if (!token) return
    setBusy(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const res = await transitionGuideVersion(token, guideId, verId, {
        to_status: toStatus,
        review_notes: (reviewNotesByVer[verId] || "").trim() || undefined,
      })
      setSuccessMsg(res.message)
      await loadGuides()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "No se pudo cambiar el estado de la guía")
    } finally {
      setBusy(false)
    }
  }

  const openEditor = (guideId: number, ver: GuideVersionRecord, mode: "edit_draft" | "new_revision") => {
    setEditingVer({ guideId, ver, mode })
    setEditSol(ver.confirmed_solution || "")
    setEditManual(ver.manual_reference || "")
    setEditSafety(ver.safety_prerequisites || "")
    setEditStepsText(
      (ver.steps || [])
        .map((s) => `${s.title} | ${s.instruction}${s.expected_result ? ` | ${s.expected_result}` : ""}`)
        .join("\n")
    )
  }

  const handleSaveEditor = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!token || !editingVer) return
    const steps = parseStepsLines(editStepsText)
    if (steps.length === 0) {
      setErrorMsg("Debe incluir al menos un paso en el procedimiento.")
      return
    }
    setBusy(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      if (editingVer.mode === "edit_draft") {
        const res = await updateDraftGuideVersion(token, editingVer.guideId, editingVer.ver.id, {
          confirmed_solution: editSol.trim() || undefined,
          manual_reference: editManual.trim() || undefined,
          safety_prerequisites: editSafety.trim() || undefined,
          steps,
        })
        setSuccessMsg(res.message)
      } else {
        const res = await createGuideRevision(token, editingVer.guideId, {
          confirmed_solution: editSol.trim() || undefined,
          manual_reference: editManual.trim() || undefined,
          safety_prerequisites: editSafety.trim() || undefined,
          steps,
        })
        setSuccessMsg(res.message)
      }
      setEditingVer(null)
      await loadGuides()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Error guardando cambios de la guía")
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="space-y-5">
      <div className="rounded-2xl border border-slate-800 bg-slate-900/75 p-4 sm:p-5 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <BookOpen className="w-5 h-5 text-cyan-400 shrink-0" />
            <div>
              <h2 className="text-base font-bold text-slate-100">
                Biblioteca de Procedimientos Versionados (US-30)
              </h2>
              <p className="text-xs text-slate-400">
                Flujo Borrador → En revisión → Validado → Archivado. Las versiones validadas son inmutables (crear nueva revisión).
              </p>
            </div>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            {canDraft && (
              <button
                type="button"
                onClick={() => setShowCreate((v) => !v)}
                className="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl bg-cyan-600 hover:bg-cyan-500 text-white text-xs font-bold"
              >
                <Plus className="w-4 h-4" /> {showCreate ? "Cancelar" : "Nueva Guía (Borrador)"}
              </button>
            )}
            <Link
              href="/diagnostics/references"
              className="inline-flex items-center gap-1.5 text-xs font-semibold text-cyan-300 hover:text-cyan-200 px-3 py-2 rounded-xl bg-cyan-950/60 border border-cyan-800/60"
            >
              Refs GE <ExternalLink className="w-3.5 h-3.5" />
            </Link>
          </div>
        </div>

        {/* Filtros por fabricante, modelo, código, síntoma y estado */}
        <div className="flex flex-col sm:flex-row gap-2">
          <div className="relative flex-1">
            <Search className="w-4 h-4 text-slate-500 absolute left-3 top-3" />
            <input
              type="text"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Buscar fabricante, modelo, código (260134640, PCFT) o síntoma..."
              className="w-full rounded-xl border border-slate-700 bg-slate-950 pl-9 pr-9 py-2.5 text-base sm:text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
            />
            {query && (
              <button
                type="button"
                onClick={() => setQuery("")}
                className="absolute right-3 top-3 text-slate-500 hover:text-slate-200"
              >
                <X className="w-4 h-4" />
              </button>
            )}
          </div>
          <button
            type="button"
            onClick={() => void loadGuides()}
            disabled={loading}
            className="inline-flex items-center justify-center gap-1.5 px-3 py-2 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-200 text-xs font-semibold border border-slate-700"
          >
            <RefreshCw className={`w-3.5 h-3.5 ${loading ? "animate-spin text-cyan-400" : ""}`} />
            Actualizar
          </button>
        </div>

        <div className="flex flex-wrap items-center gap-1.5 text-xs">
          {(["", "CT", "MRI", "XR", "ANGIO"] as const).map((m) => (
            <button
              key={m || "all-mod"}
              type="button"
              onClick={() => setModality(m)}
              className={`px-2.5 py-1 rounded-lg font-semibold border ${
                modality === m
                  ? "bg-cyan-950/80 text-cyan-200 border-cyan-600/70"
                  : "bg-slate-950/60 text-slate-400 border-slate-800"
              }`}
            >
              {m || "Todas Modalidades"}
            </button>
          ))}
          <span className="text-slate-700 mx-1">|</span>
          {(
            [
              { id: "", label: "Todos estados" },
              { id: "validado", label: "Validado" },
              { id: "en_revision", label: "En revisión" },
              { id: "borrador", label: "Borrador" },
            ] as const
          ).map((st) => (
            <button
              key={st.id || "all-st"}
              type="button"
              onClick={() => setStatusFilter(st.id)}
              className={`px-2.5 py-1 rounded-lg font-semibold border ${
                statusFilter === st.id
                  ? "bg-emerald-950/80 text-emerald-200 border-emerald-600/70"
                  : "bg-slate-950/60 text-slate-400 border-slate-800"
              }`}
            >
              {st.label}
            </button>
          ))}
          <label className="ml-auto inline-flex items-center gap-1.5 text-slate-400 cursor-pointer">
            <input
              type="checkbox"
              checked={includeArchived}
              onChange={(e) => setIncludeArchived(e.target.checked)}
              className="accent-cyan-500"
            />
            Ver archivadas
          </label>
        </div>
      </div>

      {errorMsg && (
        <div className="rounded-xl border border-rose-800/70 bg-rose-950/60 p-3 text-xs text-rose-200 flex items-center gap-2">
          <AlertTriangle className="w-4 h-4 text-rose-400 shrink-0" />
          <span>{errorMsg}</span>
        </div>
      )}
      {successMsg && (
        <div className="rounded-xl border border-emerald-800/70 bg-emerald-950/60 p-3 text-xs text-emerald-200 flex items-center gap-2">
          <CheckCircle2 className="w-4 h-4 text-emerald-400 shrink-0" />
          <span>{successMsg}</span>
        </div>
      )}

      {/* Formulario Nueva Guía (Borrador Rev. 1) */}
      {showCreate && canDraft && (
        <form
          onSubmit={handleCreateGuide}
          className="rounded-2xl border border-cyan-800/60 bg-slate-900/90 p-4 sm:p-5 space-y-3"
        >
          <h3 className="text-sm font-bold text-cyan-200">Crear Nuevo Procedimiento Técnico (Borrador rev. 1)</h3>
          <div className="grid grid-cols-1 sm:grid-cols-4 gap-3 text-xs">
            <input
              type="text"
              value={refCode}
              onChange={(e) => setRefCode(e.target.value)}
              placeholder="Código ref. (ej. GUI-PH-COL-01)"
              className="rounded-xl border border-slate-700 bg-slate-950 px-3 py-2 text-slate-100"
            />
            <input
              required
              type="text"
              value={manufacturer}
              onChange={(e) => setManufacturer(e.target.value)}
              placeholder="Fabricante * (GE, Philips...)"
              className="rounded-xl border border-slate-700 bg-slate-950 px-3 py-2 text-slate-100"
            />
            <input
              required
              type="text"
              value={modelName}
              onChange={(e) => setModelName(e.target.value)}
              placeholder="Modelo * (CT99, Ingenuity...)"
              className="rounded-xl border border-slate-700 bg-slate-950 px-3 py-2 text-slate-100"
            />
            <select
              value={newModality}
              onChange={(e) => setNewModality(e.target.value)}
              className="rounded-xl border border-slate-700 bg-slate-950 px-3 py-2 text-slate-100"
            >
              <option value="CT">CT</option>
              <option value="MRI">MRI</option>
              <option value="XR">XR</option>
              <option value="ANGIO">ANGIO</option>
              <option value="OTRO">OTRO</option>
            </select>
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 text-xs">
            <input
              required
              type="text"
              value={subsystem}
              onChange={(e) => setSubsystem(e.target.value)}
              placeholder="Subsistema * (ej. Colimador Filtro B / Servo)"
              className="rounded-xl border border-slate-700 bg-slate-950 px-3 py-2 text-slate-100"
            />
            <input
              type="text"
              value={faultCodesText}
              onChange={(e) => setFaultCodesText(e.target.value)}
              placeholder="Códigos de falla separados por coma (ej. 260133189, 245043)"
              className="rounded-xl border border-slate-700 bg-slate-950 px-3 py-2 font-mono text-slate-100"
            />
          </div>
          <input
            required
            type="text"
            value={symptom}
            onChange={(e) => setSymptom(e.target.value)}
            placeholder="Síntoma clínico/técnico principal *"
            className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2 text-xs text-slate-100"
          />
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-3 text-xs">
            <input
              type="text"
              value={safetyPrereq}
              onChange={(e) => setSafetyPrereq(e.target.value)}
              placeholder="Prerrequisitos de seguridad"
              className="rounded-xl border border-slate-700 bg-slate-950 px-3 py-2 text-slate-100"
            />
            <input
              type="text"
              value={toolsReq}
              onChange={(e) => setToolsReq(e.target.value)}
              placeholder="Herramientas requeridas"
              className="rounded-xl border border-slate-700 bg-slate-950 px-3 py-2 text-slate-100"
            />
            <input
              type="text"
              value={manualRef}
              onChange={(e) => setManualRef(e.target.value)}
              placeholder="Referencia manual y página"
              className="rounded-xl border border-slate-700 bg-slate-950 px-3 py-2 text-slate-100"
            />
          </div>
          <textarea
            required
            rows={4}
            value={stepsText}
            onChange={(e) => setStepsText(e.target.value)}
            placeholder={
              "Pasos numerados (uno por línea; formato opcional: Título | Instrucción | Resultado esperado)\nVerificar 24V | Medir tensión en driver | 24V +/- 0.5V\nProbar recorrido | Correr homing | Sin error"
            }
            className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2 text-xs text-slate-100 font-mono"
          />
          <input
            type="text"
            value={confirmedSol}
            onChange={(e) => setConfirmedSol(e.target.value)}
            placeholder="Solución confirmada (si aplica)"
            className="w-full rounded-xl border border-slate-700 bg-slate-950 px-3 py-2 text-xs text-slate-100"
          />
          <div className="flex justify-end gap-2">
            <button
              type="button"
              onClick={() => setShowCreate(false)}
              className="px-3 py-2 rounded-xl bg-slate-800 text-slate-300 text-xs font-semibold"
            >
              Cancelar
            </button>
            <button
              type="submit"
              disabled={busy}
              className="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-cyan-600 hover:bg-cyan-500 text-white text-xs font-bold disabled:opacity-50"
            >
              <Send className="w-3.5 h-3.5" /> Guardar Borrador rev. 1
            </button>
          </div>
        </form>
      )}

      {/* Modal de Edición de Borrador o Nueva Revisión */}
      {editingVer && (
        <div className="fixed inset-0 z-[70] bg-black/75 flex items-center justify-center p-4">
          <form
            onSubmit={handleSaveEditor}
            className="w-full max-w-2xl rounded-2xl border border-slate-700 bg-slate-950 p-5 space-y-3 max-h-[90vh] overflow-y-auto"
          >
            <div className="flex items-center justify-between">
              <h3 className="text-sm font-bold text-slate-100">
                {editingVer.mode === "edit_draft"
                  ? `Editar Borrador — ${editingVer.ver.reference_code} rev.${editingVer.ver.revision}`
                  : `Nueva Revisión (rev.${editingVer.ver.revision + 1}) — ${editingVer.ver.reference_code}`}
              </h3>
              <button
                type="button"
                onClick={() => setEditingVer(null)}
                className="p-1.5 rounded-lg bg-slate-900 text-slate-400 hover:text-white"
              >
                <X className="w-4 h-4" />
              </button>
            </div>
            {editingVer.mode === "new_revision" && (
              <p className="text-xs text-amber-300 bg-amber-950/30 border border-amber-800/60 rounded-xl px-3 py-2">
                La revisión anterior (rev.{editingVer.ver.revision}) se conservará inmutable. Esta nueva revisión nacerá en estado Borrador.
              </p>
            )}
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-2 text-xs">
              <input
                type="text"
                value={editSafety}
                onChange={(e) => setEditSafety(e.target.value)}
                placeholder="Prerrequisitos de seguridad"
                className="rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-slate-100"
              />
              <input
                type="text"
                value={editManual}
                onChange={(e) => setEditManual(e.target.value)}
                placeholder="Referencia manual y página"
                className="rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-slate-100"
              />
            </div>
            <textarea
              required
              rows={5}
              value={editStepsText}
              onChange={(e) => setEditStepsText(e.target.value)}
              className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100 font-mono"
            />
            <input
              type="text"
              value={editSol}
              onChange={(e) => setEditSol(e.target.value)}
              placeholder="Solución confirmada"
              className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2 text-xs text-slate-100"
            />
            <div className="flex justify-end gap-2">
              <button
                type="button"
                onClick={() => setEditingVer(null)}
                className="px-3 py-2 rounded-xl bg-slate-800 text-slate-300 text-xs font-semibold"
              >
                Cancelar
              </button>
              <button
                type="submit"
                disabled={busy}
                className="px-4 py-2 rounded-xl bg-cyan-600 hover:bg-cyan-500 text-white text-xs font-bold disabled:opacity-50"
              >
                {editingVer.mode === "edit_draft" ? "Guardar Borrador" : "Crear Nueva Revisión"}
              </button>
            </div>
          </form>
        </div>
      )}

      {/* Tarjetas de Guías Versionadas */}
      {loading && guides.length === 0 ? (
        <div className="rounded-2xl border border-slate-800 bg-slate-900/60 p-8 text-center text-sm text-slate-400">
          Cargando procedimientos versionados...
        </div>
      ) : guides.length === 0 ? (
        <div className="rounded-2xl border border-slate-800 bg-slate-900/60 p-8 text-center text-sm text-slate-400">
          No se encontraron procedimientos para los filtros seleccionados.
        </div>
      ) : (
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
          {guides.map((g) => {
            const ver = g.current_version
            const badge = statusBadge(g.latest_status)
            const showHist = Boolean(expandedHistory[g.id])
            return (
              <div
                key={g.id}
                className="rounded-2xl border border-slate-800 bg-slate-900/70 p-4 space-y-3"
              >
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex flex-wrap items-center gap-1.5">
                    <span className="font-mono text-xs font-bold text-cyan-300">{g.reference_code}</span>
                    <span className="font-mono text-[10px] px-1.5 py-0.5 rounded bg-slate-800 text-slate-200 border border-slate-700">
                      rev.{g.latest_revision}
                    </span>
                    <span
                      className={`text-[10px] font-bold px-2 py-0.5 rounded border ${
                        g.modality === "MRI"
                          ? "bg-purple-950/80 text-purple-300 border-purple-700/60"
                          : "bg-cyan-950/80 text-cyan-300 border-cyan-700/60"
                      }`}
                    >
                      {g.modality}
                    </span>
                  </div>
                  <span className={`inline-flex items-center gap-1 text-[10px] font-bold px-2 py-0.5 rounded border ${badge.cls}`}>
                    <ShieldCheck className="w-3 h-3" /> {badge.label}
                  </span>
                </div>

                <div>
                  <h3 className="text-sm font-bold text-slate-100">{g.subsystem}</h3>
                  <p className="text-xs text-slate-400">
                    {g.manufacturer} · {g.model}
                  </p>
                  <p className="text-xs text-slate-300 mt-1">{g.symptom}</p>
                </div>

                {g.fault_codes.length > 0 && (
                  <div className="flex flex-wrap gap-1">
                    {g.fault_codes.map((c) => (
                      <span
                        key={c}
                        className="font-mono text-[10px] px-1.5 py-0.5 rounded bg-slate-950 text-amber-300 border border-slate-800"
                      >
                        {c}
                      </span>
                    ))}
                  </div>
                )}

                {ver && (
                  <>
                    {ver.safety_prerequisites && (
                      <p className="text-[11px] text-amber-200 bg-amber-950/25 border border-amber-800/50 rounded-lg px-2.5 py-1.5">
                        <strong>Seguridad:</strong> {ver.safety_prerequisites}
                      </p>
                    )}

                    <ol className="space-y-1.5 pt-2 border-t border-slate-800/80">
                      {ver.steps.map((step) => (
                        <li key={step.step_number} className="text-xs text-slate-300 flex items-start gap-2">
                          <span className="w-4 h-4 rounded-full bg-slate-800 text-cyan-300 font-mono text-[10px] flex items-center justify-center shrink-0 mt-0.5">
                            {step.step_number}
                          </span>
                          <div>
                            <strong className="text-slate-200">{step.title}:</strong> {step.instruction}
                            {step.expected_result && (
                              <span className="block text-[11px] text-emerald-300/90">
                                Esperado: {step.expected_result}
                              </span>
                            )}
                          </div>
                        </li>
                      ))}
                    </ol>

                    <div className="pt-2 border-t border-slate-800/80 space-y-2 text-[11px] text-slate-400">
                      <div className="flex flex-wrap items-center justify-between gap-2">
                        {ver.manual_reference && (
                          <span className="inline-flex items-center gap-1 font-mono">
                            <Wrench className="w-3 h-3 text-slate-500" /> {ver.manual_reference}
                          </span>
                        )}
                        <span>
                          Autor: <strong className="text-slate-300">{ver.author_name || "—"}</strong>
                          {ver.reviewer_name ? ` · Revisor: ${ver.reviewer_name}` : ""}
                        </span>
                      </div>

                      {/* Acciones de ciclo de vida y versionado */}
                      <div className="flex flex-wrap items-center gap-1.5 pt-1">
                        {canDraft && ver.status === "borrador" && (
                          <>
                            <button
                              type="button"
                              onClick={() => openEditor(g.id, ver, "edit_draft")}
                              className="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 text-[11px] font-semibold"
                            >
                              <Edit3 className="w-3 h-3" /> Editar Borrador
                            </button>
                            <button
                              type="button"
                              disabled={busy}
                              onClick={() => void handleTransition(g.id, ver.id, "en_revision")}
                              className="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-amber-950/80 hover:bg-amber-900 text-amber-200 border border-amber-700/60 text-[11px] font-semibold"
                            >
                              <Send className="w-3 h-3" /> Enviar a Revisión
                            </button>
                          </>
                        )}

                        {canValidate && ver.status === "en_revision" && (
                          <>
                            <input
                              type="text"
                              value={reviewNotesByVer[ver.id] || ""}
                              onChange={(e) =>
                                setReviewNotesByVer((prev) => ({ ...prev, [ver.id]: e.target.value }))
                              }
                              placeholder="Nota de revisión..."
                              className="rounded-lg border border-slate-700 bg-slate-950 px-2 py-1 text-[11px] text-slate-100"
                            />
                            <button
                              type="button"
                              disabled={busy}
                              onClick={() => void handleTransition(g.id, ver.id, "validado")}
                              className="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-emerald-700 hover:bg-emerald-600 text-white text-[11px] font-bold"
                            >
                              <CheckCircle2 className="w-3 h-3" /> Validar
                            </button>
                            <button
                              type="button"
                              disabled={busy}
                              onClick={() => void handleTransition(g.id, ver.id, "borrador")}
                              className="px-2.5 py-1 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-300 text-[11px]"
                            >
                              Devolver
                            </button>
                          </>
                        )}

                        {canDraft && ver.status !== "borrador" && (
                          <button
                            type="button"
                            onClick={() => openEditor(g.id, ver, "new_revision")}
                            className="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-cyan-950/80 hover:bg-cyan-900 text-cyan-200 border border-cyan-700/60 text-[11px] font-semibold"
                          >
                            <GitBranch className="w-3 h-3" /> Nueva Revisión (rev.{ver.revision + 1})
                          </button>
                        )}

                        {canValidate && ver.status !== "archivado" && (
                          <button
                            type="button"
                            disabled={busy}
                            onClick={() => void handleTransition(g.id, ver.id, "archivado")}
                            className="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-slate-900 hover:bg-rose-950/60 text-slate-400 hover:text-rose-300 border border-slate-800 text-[11px]"
                          >
                            <Archive className="w-3 h-3" /> Archivar
                          </button>
                        )}

                        {g.versions && g.versions.length > 1 && (
                          <button
                            type="button"
                            onClick={() =>
                              setExpandedHistory((prev) => ({ ...prev, [g.id]: !prev[g.id] }))
                            }
                            className="ml-auto inline-flex items-center gap-1 text-[11px] text-cyan-300 hover:text-cyan-200"
                          >
                            <History className="w-3 h-3" /> {g.versions.length} rev.
                          </button>
                        )}
                      </div>

                      {showHist && g.versions && (
                        <div className="mt-2 rounded-xl border border-slate-800 bg-slate-950/70 p-2.5 space-y-1.5">
                          {g.versions.map((hv) => (
                            <div
                              key={hv.id}
                              className="flex items-center justify-between text-[11px] border-b border-slate-800/60 pb-1 last:border-0 last:pb-0"
                            >
                              <span>
                                <strong className="font-mono text-cyan-300">rev.{hv.revision}</strong> ·{" "}
                                {statusBadge(hv.status).label} · {hv.author_name}
                              </span>
                              <span className="font-mono text-slate-500">
                                {formatLocalDateTime(hv.created_at)}
                              </span>
                            </div>
                          ))}
                        </div>
                      )}
                    </div>
                  </>
                )}
              </div>
            )
          })}
        </div>
      )}
    </div>
  )
}

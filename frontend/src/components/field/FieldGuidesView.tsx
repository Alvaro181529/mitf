"use client"

import React, { useState, useMemo } from "react"
import Link from "next/link"
import { BookOpen, Search, ExternalLink, ShieldCheck, Wrench, X } from "lucide-react"

interface FieldGuideItem {
  id: string
  manufacturer: string
  model: string
  modality: "CT" | "MRI"
  subsystem: string
  codes: string[]
  symptom: string
  manualRef: string
  status: "Validado" | "Borrador"
  steps: string[]
}

const TECHNICAL_GUIDES: FieldGuideItem[] = [
  {
    id: "GUI-CT-PDU-01",
    manufacturer: "GE Healthcare",
    model: "CT99 / Revolution EVO",
    modality: "CT",
    subsystem: "PDU / JEDI HVDC / Rotor",
    codes: ["260100090", "260118236", "260118238", "260118276", "260100192"],
    symptom: "Cascada eléctrica PDU KSS con caída HVDC JEDI y detención de rotor",
    manualRef: "GE 5866660-8EN Rev. 30 · Sec. PDU / JEDI",
    status: "Validado",
    steps: [
      "Verificar estado de Safe State y alimentación de entrada en PDU.",
      "Inspeccionar cadena de interlocks KSS y LEDs de bus DC en gabinete JEDI.",
      "Documentar mediciones de voltaje antes de restablecer alimentación y probar rotación.",
    ],
  },
  {
    id: "GUI-CT-CLUTCH-02",
    manufacturer: "GE Healthcare",
    model: "CT99 / Revolution EVO",
    modality: "CT",
    subsystem: "Mesa Paciente / Embrague Canal 2",
    codes: ["260134640", "260134642"],
    symptom: "Avisos recurrentes en canal 2 de embrague de mesa paciente",
    manualRef: "GE 5866660-8EN Rev. 30 · Sec. Table / Clutch",
    status: "Validado",
    steps: [
      "Medir alimentación y consumo eléctrico del solenoide/embrague en canal 2.",
      "Revisar arnés, conectores y holgura mecánica antes de declarar falla de tarjeta.",
      "Registrar fotos y voltaje en la OT para continuidad entre ingenieros.",
    ],
  },
  {
    id: "GUI-CT-FILTB-03",
    manufacturer: "GE Healthcare",
    model: "CT99 / Revolution EVO",
    modality: "CT",
    subsystem: "Colimador Filtro B / Aborto Escaneo",
    codes: ["260133189", "260101023", "245043", "245213"],
    symptom: "Desfase motor/encoder en Filtro B correlacionado con cancelación de estudio",
    manualRef: "GE 5866660-8EN Rev. 30 · Sec. Collimator",
    status: "Validado",
    steps: [
      "Ejecutar prueba de recorrido del colimador y comparar lectura motor vs encoder.",
      "Verificar mecánicamente obstrucciones o suciedad en sensor óptico de Filtro B.",
      "No asumir orden causal cuando los eventos comparten el mismo segundo sin prueba física.",
    ],
  },
  {
    id: "GUI-CT-IMG-04",
    manufacturer: "GE Healthcare",
    model: "CT99 / Revolution EVO",
    modality: "CT",
    subsystem: "Reserva de Imágenes / DMS",
    codes: ["210000441", "200502003", "200109012"],
    symptom: "Falla en asignación de espacio para reconstrucción de imágenes",
    manualRef: "GE 5866660-8EN Rev. 30 · Sec. Image Storage",
    status: "Validado",
    steps: [
      "Comprobar espacio libre en partición de imágenes y estado del servicio DMS.",
      "Validar si existen estudios bloqueados pendientes de archivado PACS.",
      "Registrar capacidad disponible antes y después de depuración autorizada.",
    ],
  },
  {
    id: "GUI-MRI-PCFT-05",
    manufacturer: "GE Healthcare",
    model: "Signa LX/Mx 1.5T",
    modality: "MRI",
    subsystem: "Gabinete Térmico PCFT & Ventilador",
    codes: ["PCFT-FAN-0", "PCFT-OVERHEAT"],
    symptom: "Paro de ventilador de gabinete electrónico o temperatura >= 29°C",
    manualRef: "GE Signa 1.5T Service Manual · Sec. PCFT Thermal",
    status: "Validado",
    steps: [
      "Confirmar flujo de aire y estado físico del ventilador en gabinete PCFT.",
      "Revisar temperatura de sala técnica, filtros de aire y sensores en pcft.log.",
      "Si el equipo alcanza umbral de apagado térmico, detener agenda clínica y abrir OT P1.",
    ],
  },
]

export function FieldGuidesView() {
  const [query, setQuery] = useState("")
  const [modality, setModality] = useState<"" | "CT" | "MRI">("")

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return TECHNICAL_GUIDES.filter((g) => {
      if (modality && g.modality !== modality) return false
      if (!q) return true
      const hay = `${g.id} ${g.manufacturer} ${g.model} ${g.subsystem} ${g.symptom} ${g.codes.join(" ")} ${g.manualRef}`.toLowerCase()
      return hay.includes(q)
    })
  }, [query, modality])

  return (
    <div className="space-y-5">
      <div className="rounded-2xl border border-slate-800 bg-slate-900/75 p-4 sm:p-5 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <BookOpen className="w-5 h-5 text-cyan-400" />
            <div>
              <h2 className="text-base font-bold text-slate-100">Biblioteca de Guías Técnicas (Campo)</h2>
              <p className="text-xs text-slate-400">
                Busca por fabricante, modelo, código Ermes o síntoma. Vinculado con Referencias Técnicas GE.
              </p>
            </div>
          </div>
          <Link
            href="/diagnostics/references"
            className="inline-flex items-center gap-1.5 text-xs font-semibold text-cyan-300 hover:text-cyan-200 px-3 py-1.5 rounded-lg bg-cyan-950/60 border border-cyan-800/60"
          >
            Referencias GE <ExternalLink className="w-3.5 h-3.5" />
          </Link>
        </div>

        <div className="flex flex-col sm:flex-row gap-2">
          <div className="relative flex-1">
            <Search className="w-4 h-4 text-slate-500 absolute left-3 top-3" />
            <input
              type="text"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Buscar código (ej. 260134640, PCFT), subsistema o síntoma..."
              className="w-full rounded-xl border border-slate-700 bg-slate-950 pl-9 pr-9 py-2.5 text-sm text-slate-100 focus:outline-none focus:border-cyan-500"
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
          <div className="flex gap-1.5">
            {(["", "CT", "MRI"] as const).map((m) => (
              <button
                key={m || "all"}
                type="button"
                onClick={() => setModality(m)}
                className={`px-3.5 py-2 rounded-xl text-xs font-semibold border ${
                  modality === m
                    ? "bg-cyan-950/80 text-cyan-200 border-cyan-600/70"
                    : "bg-slate-950/60 text-slate-400 border-slate-800"
                }`}
              >
                {m || "Todas"}
              </button>
            ))}
          </div>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        {filtered.map((g) => (
          <div key={g.id} className="rounded-2xl border border-slate-800 bg-slate-900/70 p-4 space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="flex items-center gap-2">
                <span className="font-mono text-xs font-bold text-cyan-300">{g.id}</span>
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
              <span className="inline-flex items-center gap-1 text-[10px] font-semibold px-2 py-0.5 rounded bg-emerald-950/70 text-emerald-300 border border-emerald-800/60">
                <ShieldCheck className="w-3 h-3" /> {g.status}
              </span>
            </div>

            <div>
              <h3 className="text-sm font-bold text-slate-100">{g.subsystem}</h3>
              <p className="text-xs text-slate-400">
                {g.manufacturer} · {g.model}
              </p>
              <p className="text-xs text-slate-300 mt-1">{g.symptom}</p>
            </div>

            <div className="flex flex-wrap gap-1">
              {g.codes.map((c) => (
                <span
                  key={c}
                  className="font-mono text-[10px] px-1.5 py-0.5 rounded bg-slate-950 text-amber-300 border border-slate-800"
                >
                  {c}
                </span>
              ))}
            </div>

            <ol className="space-y-1.5 pt-2 border-t border-slate-800/80">
              {g.steps.map((step, i) => (
                <li key={i} className="text-xs text-slate-300 flex items-start gap-2">
                  <span className="w-4 h-4 rounded-full bg-slate-800 text-cyan-300 font-mono text-[10px] flex items-center justify-center shrink-0 mt-0.5">
                    {i + 1}
                  </span>
                  <span>{step}</span>
                </li>
              ))}
            </ol>

            <div className="pt-1 flex items-center justify-between text-[11px] text-slate-400">
              <span className="inline-flex items-center gap-1 font-mono">
                <Wrench className="w-3 h-3 text-slate-500" /> {g.manualRef}
              </span>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}

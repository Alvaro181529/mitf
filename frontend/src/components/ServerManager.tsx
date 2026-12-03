"use client"

import React, { useState, useEffect } from "react"
import Link from "next/link"
import { ServerConfig, SSHTestResponse, EquipmentModality } from "@/types"
import { useApp } from "@/context/AppContext"
import {
  fetchServerConfigs,
  createServerConfig,
  activateServerConfig,
  testSSH,
} from "@/lib/api"
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Dialog } from "@/components/ui/dialog"
import { formatDate } from "@/lib/utils"
import {
  Server,
  PlusCircle,
  CheckCircle2,
  Zap,
  Terminal,
  RefreshCw,
  HardDrive,
  Key,
  Layers,
  Activity,
  Radio,
  ExternalLink,
  Lightbulb,
} from "lucide-react"

// Definición extensible de modalidades de equipos médicos soportados
export interface ModalityOption {
  id: EquipmentModality
  name: string
  shortLabel: string
  iconName: string
  defaultPath: string
  defaultSshMode: "standard" | "legacy"
  badgeColor: string
  description: string
}

export const SUPPORTED_MODALITIES: ModalityOption[] = [
  {
    id: "CT",
    name: "Tomógrafo Computarizado (CT)",
    shortLabel: "Tomógrafo",
    iconName: "Activity",
    defaultPath: "/home/server/log",
    defaultSshMode: "standard",
    badgeColor: "bg-cyan-950/80 text-cyan-300 border-cyan-800",
    description: "GE CT99, HiSpeed, BrightSpeed, Revolution",
  },
  {
    id: "MRI",
    name: "Resonador Magnético (MRI)",
    shortLabel: "Resonador",
    iconName: "Radio",
    defaultPath: "/home/server/resonador",
    defaultSshMode: "legacy",
    badgeColor: "bg-purple-950/80 text-purple-300 border-purple-800",
    description: "GE Signa 1.5T LX/Mx, 12M5/LX26, Excite",
  },
  {
    id: "XR",
    name: "Rayos X Digital (XR)",
    shortLabel: "Rayos X",
    iconName: "Layers",
    defaultPath: "/home/server/xray/log",
    defaultSshMode: "standard",
    badgeColor: "bg-amber-950/80 text-amber-300 border-amber-800",
    description: "Sistemas de Radiografía Digital y Arco en C",
  },
  {
    id: "ANGIO",
    name: "Angiógrafo / Hemodinamia",
    shortLabel: "Angiógrafo",
    iconName: "Activity",
    defaultPath: "/home/server/angio/log",
    defaultSshMode: "standard",
    badgeColor: "bg-rose-950/80 text-rose-300 border-rose-800",
    description: "Salas de cateterismo y angiografía digital",
  },
]

interface ServerManagerProps {
  currentServerId?: number
  onServerSelected: (id?: number) => void
}

export function ServerManager({ currentServerId, onServerSelected }: ServerManagerProps) {
  const { setServerStatus } = useApp()
  const [servers, setServers] = useState<ServerConfig[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [modalOpen, setModalOpen] = useState(false)
  const [submitting, setSubmitting] = useState(false)

  // Filtro por modalidad en la lista
  const [selectedModalityFilter, setSelectedModalityFilter] = useState<string>("ALL")

  // Test SSH
  const [testOutput, setTestOutput] = useState<string | null>(null)
  const [testingSSH, setTestingSSH] = useState(false)

  // Formulario nuevo servidor
  const [modality, setModality] = useState<EquipmentModality>("CT")
  const [name, setName] = useState("")
  const [host, setHost] = useState("")
  const [port, setPort] = useState(22)
  const [user, setUser] = useState("server")
  const [password, setPassword] = useState("")
  const [remoteLogPath, setRemoteLogPath] = useState("/home/server/log")
  const [sshMode, setSshMode] = useState<"standard" | "legacy">("standard")

  const loadServers = async () => {
    try {
      setLoading(true)
      setError(null)
      const res = await fetchServerConfigs()
      setServers(res.data || [])
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : "Error cargando servidores"
      setError(msg)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadServers()
  }, [])

  const handleSelectModality = (modId: EquipmentModality) => {
    setModality(modId)
    const opt = SUPPORTED_MODALITIES.find((m) => m.id === modId)
    if (opt) {
      setRemoteLogPath(opt.defaultPath)
      setSshMode(opt.defaultSshMode)
      if (!name || name.startsWith("Tomógrafo") || name.startsWith("Resonador") || name.startsWith("Equipo")) {
        setName(`${opt.shortLabel} GE`)
      }
    }
  }

  const handleCreateServer = async (e: React.FormEvent) => {
    e.preventDefault()
    try {
      setSubmitting(true)
      await createServerConfig({
        name,
        ssh_host: host,
        ssh_port: port,
        ssh_user: user,
        ssh_password: password,
        remote_log_path: remoteLogPath,
        ssh_mode: sshMode,
        modality: modality,
      })
      setServerStatus("saved_db")
      setModalOpen(false)
      setName("")
      setHost("")
      setPassword("")
      setModality("CT")
      setRemoteLogPath("/home/server/log")
      setSshMode("standard")
      loadServers()
    } catch (err: unknown) {
      alert(err instanceof Error ? err.message : "Error guardando servidor")
    } finally {
      setSubmitting(false)
    }
  }

  const handleActivate = async (id: number) => {
    try {
      await activateServerConfig(id)
      onServerSelected(id)
      setServerStatus("saved_db")
      loadServers()
    } catch (err: unknown) {
      alert(err instanceof Error ? err.message : "Error activando servidor")
    }
  }

  const handleTestSSH = async (id?: number) => {
    try {
      setTestingSSH(true)
      setTestOutput(null)
      const res: SSHTestResponse = await testSSH(id)

      if (res.success) {
        setServerStatus("connected")
      } else {
        setServerStatus("disconnected")
      }

      const serverUser = res.data?.ssh_user || "server"
      const serverHost = res.data?.ssh_host || "192.168.122.79"
      const serverPort = res.data?.ssh_port || 22
      const serverMode = res.data?.ssh_mode || "standard"
      const unameOutput = res.data?.server_info || res.raw_output

      const banner = `[OK] Conexión SSH exitosa [Capa: ${serverMode.toUpperCase()}] con ${serverUser}@${serverHost}:${serverPort}`
      const detail = unameOutput ? `

[Diagnóstico de Linux Remoto / Uname]
${unameOutput}` : ""

      setTestOutput(res.message ? `${res.message}${detail}` : `${banner}${detail}`)
    } catch (err: unknown) {
      setServerStatus("disconnected")
      setTestOutput(err instanceof Error ? err.message : "Fallo en conexión SSH")
    } finally {
      setTestingSSH(false)
    }
  }

  // Filtrado de servidores
  const filteredServers = servers.filter((s) => {
    if (selectedModalityFilter === "ALL") return true
    if (selectedModalityFilter === "CT") return !s.modality || s.modality === "CT"
    if (selectedModalityFilter === "MRI") return s.modality === "MRI"
    return s.modality === selectedModalityFilter
  })

  const getModalityBadge = (m?: string) => {
    const mod = m ? m.toUpperCase() : "CT"
    if (mod === "MRI") {
      return (
        <span className="inline-flex items-center gap-1 text-[10px] font-semibold text-purple-300 bg-purple-950/80 border border-purple-800 px-2 py-0.5 rounded">
          <Radio className="w-3 h-3 text-purple-400" />
          RESONADOR (MRI)
        </span>
      )
    }
    if (mod === "XR") {
      return (
        <span className="inline-flex items-center gap-1 text-[10px] font-semibold text-amber-300 bg-amber-950/80 border border-amber-800 px-2 py-0.5 rounded">
          <Layers className="w-3 h-3 text-amber-400" />
          RAYOS X (XR)
        </span>
      )
    }
    if (mod === "ANGIO") {
      return (
        <span className="inline-flex items-center gap-1 text-[10px] font-semibold text-rose-300 bg-rose-950/80 border border-rose-800 px-2 py-0.5 rounded">
          <Activity className="w-3 h-3 text-rose-400" />
          ANGIÓGRAFO
        </span>
      )
    }
    // Default CT
    return (
      <span className="inline-flex items-center gap-1 text-[10px] font-semibold text-cyan-300 bg-cyan-950/80 border border-cyan-800 px-2 py-0.5 rounded">
        <Activity className="w-3 h-3 text-cyan-400" />
        TOMÓGRAFO (CT)
      </span>
    )
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 bg-slate-900/80 p-5 rounded-xl border border-slate-800">
        <div>
          <h2 className="text-xl font-bold tracking-tight text-slate-100 flex items-center gap-2">
            <Server className="h-5 w-5 text-blue-400" />
            Gestión Multi-Equipo: Tomógrafos & Resonadores
          </h2>
          <p className="text-sm text-slate-400 mt-1">
            Conecte y administre múltiples equipos médicos (CT GE CT99, Resonador MRI 1.5T LX/Mx, etc.) con rutas de logs y protocolos dedicados
          </p>
        </div>
        <div className="flex items-center gap-3">
          <Button onClick={() => setModalOpen(true)} className="gap-1.5 bg-blue-600 hover:bg-blue-500">
            <PlusCircle className="w-4 h-4" /> Agregar Equipo
          </Button>
          <Button variant="outline" size="sm" onClick={loadServers} disabled={loading} className="gap-1.5">
            <RefreshCw className={`h-4 w-4 ${loading ? "animate-spin" : ""}`} />
            Actualizar
          </Button>
        </div>
      </div>

      {/* Barra de Filtro de Modalidades */}
      <div className="flex items-center gap-2 overflow-x-auto pb-1">
        <span className="text-xs text-slate-400 font-medium mr-1">Filtrar por tipo:</span>
        <button
          onClick={() => setSelectedModalityFilter("ALL")}
          className={`px-3 py-1.5 rounded-lg text-xs font-medium transition-all ${
            selectedModalityFilter === "ALL"
              ? "bg-slate-800 text-slate-100 border border-slate-700 shadow-sm"
              : "text-slate-400 hover:text-slate-200 hover:bg-slate-900 border border-transparent"
          }`}
        >
          Todos ({servers.length})
        </button>
        <button
          onClick={() => setSelectedModalityFilter("CT")}
          className={`px-3 py-1.5 rounded-lg text-xs font-medium transition-all flex items-center gap-1.5 ${
            selectedModalityFilter === "CT"
              ? "bg-cyan-950/90 text-cyan-200 border border-cyan-800 shadow-sm"
              : "text-slate-400 hover:text-cyan-300 hover:bg-slate-900 border border-transparent"
          }`}
        >
          <Activity className="w-3.5 h-3.5 text-cyan-400" />
          Tomógrafos CT ({servers.filter((s) => !s.modality || s.modality === "CT").length})
        </button>
        <button
          onClick={() => setSelectedModalityFilter("MRI")}
          className={`px-3 py-1.5 rounded-lg text-xs font-medium transition-all flex items-center gap-1.5 ${
            selectedModalityFilter === "MRI"
              ? "bg-purple-950/90 text-purple-200 border border-purple-800 shadow-sm"
              : "text-slate-400 hover:text-purple-300 hover:bg-slate-900 border border-transparent"
          }`}
        >
          <Radio className="w-3.5 h-3.5 text-purple-400" />
          Resonadores MRI ({servers.filter((s) => s.modality === "MRI").length})
        </button>
      </div>

      {/* Consola de Diagnóstico SSH */}
      {testOutput && (
        <Card className="border-blue-900/60 bg-blue-950/30 p-4">
          <div className="flex items-center justify-between mb-2">
            <span className="text-xs font-semibold text-blue-300 flex items-center gap-1.5">
              <Terminal className="w-4 h-4 text-blue-400" /> Diagnóstico de Conexión SSH
            </span>
            <button
              onClick={() => setTestOutput(null)}
              className="text-xs text-slate-400 hover:text-slate-200"
            >
              Cerrar
            </button>
          </div>
          <pre className="text-xs font-mono text-slate-200 bg-slate-950/80 p-3 rounded overflow-x-auto whitespace-pre-wrap">
            {testOutput}
          </pre>
        </Card>
      )}

      {/* Lista de Servidores Registrados */}
      {loading ? (
        <div className="flex justify-center p-12 text-slate-400">
          <RefreshCw className="h-6 w-6 animate-spin mr-2 text-blue-500" />
          <span>Cargando configuraciones de servidores...</span>
        </div>
      ) : error ? (
        <Card className="border-rose-900 bg-rose-950/20 p-6 text-center text-rose-300">
          {error}
        </Card>
      ) : filteredServers.length === 0 ? (
        <Card className="border-slate-800 bg-slate-900/40 p-8 text-center text-slate-400">
          No hay equipos registrados que coincidan con el filtro seleccionado.
        </Card>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {filteredServers.map((s) => {
            const isCurrentlySelected = currentServerId === s.id
            const isActiveInDB = s.is_active
            const isLegacy = s.ssh_mode === "legacy"
            const isMRI = s.modality === "MRI" || s.remote_log_path.includes("resonador")

            return (
              <Card
                key={s.id}
                className={`border-slate-800 bg-slate-900/80 transition-all ${
                  isActiveInDB
                    ? "border-emerald-500/50 shadow-md shadow-emerald-950/20"
                    : isCurrentlySelected
                    ? "border-blue-500/50"
                    : ""
                }`}
              >
                <CardHeader className="pb-3">
                  <div className="flex items-center justify-between">
                    <CardTitle className="text-base text-slate-100 flex items-center gap-2">
                      <HardDrive className={`h-4 w-4 ${isMRI ? "text-purple-400" : "text-cyan-400"}`} />
                      {s.name}
                    </CardTitle>
                    {isActiveInDB ? (
                      <Badge variant="success" className="gap-1">
                        <CheckCircle2 className="w-3 h-3" /> ACTIVO GLOBAL
                      </Badge>
                    ) : isCurrentlySelected ? (
                      <Badge variant="default" className="gap-1 bg-blue-600">
                        AUDITANDO
                      </Badge>
                    ) : (
                      <Badge variant="outline" className="text-slate-400">
                        ID #{s.id}
                      </Badge>
                    )}
                  </div>
                  <CardDescription className="text-xs font-mono text-slate-400 flex items-center gap-2 mt-1">
                    <span>{s.ssh_user}@{s.ssh_host}:{s.ssh_port}</span>
                  </CardDescription>
                </CardHeader>

                <CardContent className="space-y-3">
                  <div className="text-xs space-y-1.5 text-slate-400 bg-slate-950/60 p-2.5 rounded-lg border border-slate-800/60">
                    <div className="flex justify-between items-center">
                      <span className="text-slate-400">Tipo de Equipo:</span>
                      {getModalityBadge(s.modality)}
                    </div>
                    <div className="flex justify-between items-center">
                      <span className="text-slate-400">Capa SSH:</span>
                      {isLegacy ? (
                        <span className="inline-flex items-center gap-1 text-[10px] font-semibold text-amber-300 bg-amber-950/70 border border-amber-800/80 px-1.5 py-0.5 rounded">
                          <span className="w-1.5 h-1.5 rounded-full bg-amber-400 animate-pulse" />
                          LEGACY ({isMRI ? "MRI LX/Mx" : "CT99"})
                        </span>
                      ) : (
                        <span className="text-[10px] font-mono text-slate-400 bg-slate-900 px-1.5 py-0.5 rounded border border-slate-800">
                          STANDARD
                        </span>
                      )}
                    </div>
                    <div className="flex justify-between">
                      <span className="text-slate-400">Ruta Remota:</span>
                      <span className="font-mono text-slate-300 truncate max-w-[170px]" title={s.remote_log_path}>
                        {s.remote_log_path}
                      </span>
                    </div>
                    <div className="flex justify-between">
                      <span className="text-slate-400">Autenticación:</span>
                      <span className="flex items-center gap-1 text-slate-300">
                        {s.ssh_password ? <Key className="w-3 h-3 text-amber-400" /> : null}
                        {s.ssh_password ? "Password" : "SSH Key"}
                      </span>
                    </div>
                    <div className="flex justify-between">
                      <span className="text-slate-400">Registrado en BD:</span>
                      <span className="text-slate-400">{formatDate(s.created_at)}</span>
                    </div>
                  </div>

                  <div className="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-slate-800">
                    <div className="flex items-center gap-1.5">
                      <Button
                        size="sm"
                        variant="outline"
                        onClick={() => handleTestSSH(s.id)}
                        disabled={testingSSH}
                        className="text-xs px-2.5 gap-1 hover:text-emerald-400 hover:border-emerald-800"
                      >
                        <Zap className={`w-3.5 h-3.5 ${testingSSH ? "animate-spin" : ""}`} />
                        Probar
                      </Button>

                      {!isActiveInDB && (
                        <Button
                          size="sm"
                          onClick={() => handleActivate(s.id)}
                          className="text-xs px-2.5 gap-1 bg-emerald-600 hover:bg-emerald-500 text-white"
                        >
                          Activar
                        </Button>
                      )}

                      {!isActiveInDB && !isCurrentlySelected && (
                        <Button
                          size="sm"
                          variant="ghost"
                          onClick={() => {
                            onServerSelected(s.id)
                            setServerStatus("saved_db")
                          }}
                          className="text-xs px-2 text-blue-400 hover:text-blue-300"
                        >
                          Auditar
                        </Button>
                      )}
                    </div>

                    {/* Enlace directo a la vista especializada según modalidad */}
                    {isMRI ? (
                      <Link
                        href="/mri"
                        className="inline-flex items-center gap-1 text-[11px] text-purple-400 hover:text-purple-300 bg-purple-950/40 hover:bg-purple-900/50 border border-purple-900/60 px-2 py-1 rounded transition-colors"
                        title="Abrir Dashboard especializado de Resonador"
                      >
                        <Radio className="w-3 h-3" />
                        Ver Resonador
                        <ExternalLink className="w-2.5 h-2.5 ml-0.5" />
                      </Link>
                    ) : (
                      <Link
                        href="/"
                        className="inline-flex items-center gap-1 text-[11px] text-cyan-400 hover:text-cyan-300 bg-cyan-950/40 hover:bg-cyan-900/50 border border-cyan-900/60 px-2 py-1 rounded transition-colors"
                        title="Abrir Dashboard especializado de Tomógrafo"
                      >
                        <Activity className="w-3 h-3" />
                        Ver Tomógrafo
                        <ExternalLink className="w-2.5 h-2.5 ml-0.5" />
                      </Link>
                    )}
                  </div>
                </CardContent>
              </Card>
            )
          })}
        </div>
      )}

      {/* Modal: Agregar Servidor con Soporte Multi-Equipo */}
      <Dialog
        open={modalOpen}
        onClose={() => setModalOpen(false)}
        title="Registrar Nuevo Equipo Médico / Host SSH"
        description="Seleccione la modalidad clínica y configure los parámetros de conexión SSH"
      >
        <form onSubmit={handleCreateServer} className="space-y-4">
          {/* Selector de Modalidad Clínica */}
          <div className="space-y-1.5">
            <label className="text-xs font-semibold text-slate-300 block">
              Tipo de Equipo Médico (Modalidad) *
            </label>
            <div className="grid grid-cols-2 gap-2">
              {SUPPORTED_MODALITIES.map((opt) => {
                const isSelected = modality === opt.id
                return (
                  <button
                    key={opt.id}
                    type="button"
                    onClick={() => handleSelectModality(opt.id)}
                    className={`p-2.5 rounded-lg border text-left transition-all ${
                      isSelected
                        ? opt.id === "MRI"
                          ? "border-purple-500 bg-purple-950/50 text-purple-100 shadow-sm"
                          : "border-cyan-500 bg-cyan-950/50 text-cyan-100 shadow-sm"
                        : "border-slate-800 bg-slate-900/50 text-slate-400 hover:border-slate-700"
                    }`}
                  >
                    <div className="text-xs font-semibold flex items-center justify-between">
                      <span>{opt.name}</span>
                      {isSelected && <span className="w-2 h-2 rounded-full bg-emerald-400" />}
                    </div>
                    <div className="text-[10px] text-slate-400 mt-1 line-clamp-1">
                      {opt.description}
                    </div>
                  </button>
                )
              })}
            </div>
          </div>

          <div>
            <label className="text-xs text-slate-400 mb-1 block">Nombre / Alias del Equipo *</label>
            <Input
              required
              placeholder="Ej: Resonador GE 1.5T Sala 1"
              value={name}
              onChange={(e) => setName(e.target.value)}
            />
          </div>

          <div className="grid grid-cols-3 gap-3">
            <div className="col-span-2">
              <label className="text-xs text-slate-400 mb-1 block">Dirección IP o Host SSH *</label>
              <Input
                required
                placeholder="192.168.122.79"
                value={host}
                onChange={(e) => setHost(e.target.value)}
              />
            </div>
            <div>
              <label className="text-xs text-slate-400 mb-1 block">Puerto SSH *</label>
              <Input
                type="number"
                required
                value={port}
                onChange={(e) => setPort(Number(e.target.value))}
              />
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="text-xs text-slate-400 mb-1 block">Usuario SSH *</label>
              <Input
                required
                placeholder="server"
                value={user}
                onChange={(e) => setUser(e.target.value)}
              />
            </div>
            <div>
              <label className="text-xs text-slate-400 mb-1 block">Contraseña SSH</label>
              <Input
                type="password"
                placeholder="••••••••"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
              />
            </div>
          </div>

          {/* Selector de Capa SSH */}
          <div className="rounded-lg border border-slate-800 bg-slate-950/70 p-3 space-y-2">
            <label className="text-xs font-semibold text-slate-300 block">
              Capa de Protocolos SSH
            </label>
            <div className="grid grid-cols-2 gap-2">
              <button
                type="button"
                onClick={() => setSshMode("standard")}
                className={`p-2 rounded-lg border text-left transition-all ${
                  sshMode === "standard"
                    ? "border-blue-500 bg-blue-950/40 text-blue-200"
                    : "border-slate-800 bg-slate-900/50 text-slate-400 hover:border-slate-700"
                }`}
              >
                <div className="text-xs font-medium">Estándar (Moderno)</div>
                <div className="text-[10px] text-slate-400 mt-0.5">
                  OpenSSH (Ed25519, AES-GCM)
                </div>
              </button>

              <button
                type="button"
                onClick={() => setSshMode("legacy")}
                className={`p-2 rounded-lg border text-left transition-all ${
                  sshMode === "legacy"
                    ? "border-amber-500 bg-amber-950/40 text-amber-200"
                    : "border-slate-800 bg-slate-900/50 text-slate-400 hover:border-slate-700"
                }`}
              >
                <div className="text-xs font-medium flex items-center gap-1.5">
                  <span className="w-1.5 h-1.5 rounded-full bg-amber-400 animate-pulse" />
                  Legacy ({modality === "MRI" ? "GE MRI" : "GE CT99"})
                </div>
                <div className="text-[10px] text-slate-400 mt-0.5">
                  ssh-rsa, DH group1/14, 3DES, CBC
                </div>
              </button>
            </div>
          </div>

          <div>
            <label className="text-xs text-slate-400 mb-1 block">Ruta Remota de Logs *</label>
            <Input
              required
              placeholder={modality === "MRI" ? "/home/server/resonador" : "/home/server/log"}
              value={remoteLogPath}
              onChange={(e) => setRemoteLogPath(e.target.value)}
            />
            <span className="text-[10px] text-slate-400 mt-1 flex items-center gap-1.5">
              <Lightbulb className="w-3.5 h-3.5 text-amber-400 shrink-0" />
              <span>
                {modality === "MRI"
                  ? "Recomendado para Resonador MRI: /home/server/resonador"
                  : "Recomendado para Tomógrafo CT: /home/server/log"}
              </span>
            </span>
          </div>

          <div className="flex justify-end gap-2 pt-2 border-t border-slate-800">
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => setModalOpen(false)}
            >
              Cancelar
            </Button>
            <Button type="submit" size="sm" disabled={submitting} className="bg-blue-600 hover:bg-blue-500">
              {submitting ? "Guardando..." : "Guardar Equipo"}
            </Button>
          </div>
        </form>
      </Dialog>
    </div>
  )
}

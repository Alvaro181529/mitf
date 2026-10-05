"use client"

import React, { useState, useEffect } from "react"
import { ServerConfig, SSHTestResponse } from "@/types"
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
  ShieldAlert,
} from "lucide-react"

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

  // Test SSH
  const [testOutput, setTestOutput] = useState<string | null>(null)
  const [testingSSH, setTestingSSH] = useState(false)

  // Formulario nuevo servidor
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
      })
      setServerStatus("saved_db")
      setModalOpen(false)
      setName("")
      setHost("")
      setPassword("")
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

      const banner = `✓ Conexión SSH exitosa [Capa: ${serverMode.toUpperCase()}] con ${serverUser}@${serverHost}:${serverPort}`
      const detail = unameOutput ? `\n\n[Diagnóstico de Linux Remoto / Uname]\n${unameOutput}` : ""

      setTestOutput(res.message ? `${res.message}${detail}` : `${banner}${detail}`)
    } catch (err: unknown) {
      setServerStatus("disconnected")
      setTestOutput(err instanceof Error ? err.message : "Fallo en conexión SSH")
    } finally {
      setTestingSSH(false)
    }
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 bg-slate-900/80 p-5 rounded-xl border border-slate-800">
        <div>
          <h2 className="text-xl font-bold tracking-tight text-slate-100 flex items-center gap-2">
            <Server className="h-5 w-5 text-blue-400" />
            Administrador de Servidores SSH y Tomógrafos
          </h2>
          <p className="text-sm text-slate-400 mt-1">
            Gestión dinámica multi-host con soporte de protocolos SSH modernos y legacy (GE CT99)
          </p>
        </div>
        <div className="flex items-center gap-3">
          <Button onClick={() => setModalOpen(true)} className="gap-1.5">
            <PlusCircle className="w-4 h-4" /> Agregar Servidor
          </Button>
          <Button variant="outline" size="sm" onClick={loadServers} disabled={loading} className="gap-1.5">
            <RefreshCw className={`h-4 w-4 ${loading ? "animate-spin" : ""}`} />
            Actualizar
          </Button>
        </div>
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
      ) : servers.length === 0 ? (
        <Card className="border-slate-800 bg-slate-900/40 p-8 text-center text-slate-400">
          No hay servidores SSH registrados en la base de datos.
        </Card>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {servers.map((s) => {
            const isCurrentlySelected = currentServerId === s.id
            const isActiveInDB = s.is_active
            const isLegacy = s.ssh_mode === "legacy"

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
                      <HardDrive className="h-4 w-4 text-blue-400" />
                      {s.name}
                    </CardTitle>
                    {isActiveInDB ? (
                      <Badge variant="success" className="gap-1">
                        <CheckCircle2 className="w-3 h-3" /> ACTIVO GLOBAL
                      </Badge>
                    ) : isCurrentlySelected ? (
                      <Badge variant="default" className="gap-1 bg-blue-600">
                        SELECCIONADO
                      </Badge>
                    ) : (
                      <Badge variant="outline" className="text-slate-400">
                        ID #{s.id}
                      </Badge>
                    )}
                  </div>
                  <CardDescription className="text-xs font-mono text-slate-400">
                    {s.ssh_user}@{s.ssh_host}:{s.ssh_port}
                  </CardDescription>
                </CardHeader>

                <CardContent className="space-y-3">
                  <div className="text-xs space-y-1.5 text-slate-400 bg-slate-950/60 p-2.5 rounded-lg border border-slate-800/60">
                    <div className="flex justify-between items-center">
                      <span className="text-slate-400">Capa SSH:</span>
                      {isLegacy ? (
                        <span className="inline-flex items-center gap-1 text-[10px] font-semibold text-amber-300 bg-amber-950/70 border border-amber-800/80 px-1.5 py-0.5 rounded">
                          <span className="w-1.5 h-1.5 rounded-full bg-amber-400 animate-pulse" />
                          LEGACY (CT99)
                        </span>
                      ) : (
                        <span className="text-[10px] font-mono text-slate-400 bg-slate-900 px-1.5 py-0.5 rounded border border-slate-800">
                          STANDARD
                        </span>
                      )}
                    </div>
                    <div className="flex justify-between">
                      <span className="text-slate-400">Ruta de Logs:</span>
                      <span className="font-mono text-slate-300 truncate max-w-[180px]" title={s.remote_log_path}>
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

                  <div className="flex items-center justify-between gap-2 pt-2 border-t border-slate-800">
                    <Button
                      size="sm"
                      variant="outline"
                      onClick={() => handleTestSSH(s.id)}
                      disabled={testingSSH}
                      className="text-xs px-2.5 gap-1 hover:text-emerald-400 hover:border-emerald-800"
                    >
                      <Zap className={`w-3.5 h-3.5 ${testingSSH ? "animate-spin" : ""}`} />
                      Probar SSH
                    </Button>

                    {!isActiveInDB && (
                      <Button
                        size="sm"
                        onClick={() => handleActivate(s.id)}
                        className="text-xs px-2.5 gap-1 bg-emerald-600 hover:bg-emerald-500 text-white"
                      >
                        Activar Global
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
                </CardContent>
              </Card>
            )
          })}
        </div>
      )}

      {/* Modal: Agregar Servidor */}
      <Dialog
        open={modalOpen}
        onClose={() => setModalOpen(false)}
        title="Registrar Nuevo Servidor SSH / Tomógrafo"
        description="Agregue los parámetros de conexión SSH para explorar sus logs y telemetría"
      >
        <form onSubmit={handleCreateServer} className="space-y-4">
          <div>
            <label className="text-xs text-slate-400 mb-1 block">Nombre / Alias del Equipo *</label>
            <Input
              required
              placeholder="Ej: Tomógrafo GE Sala 2 (Urgencias)"
              value={name}
              onChange={(e) => setName(e.target.value)}
            />
          </div>

          <div className="grid grid-cols-3 gap-3">
            <div className="col-span-2">
              <label className="text-xs text-slate-400 mb-1 block">Dirección IP o Host SSH *</label>
              <Input
                required
                placeholder="192.168.122.80"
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

          {/* Selector de Capa SSH: Standard vs Legacy CT99 */}
          <div className="rounded-lg border border-slate-800 bg-slate-950/70 p-3 space-y-2">
            <label className="text-xs font-semibold text-slate-300 block">
              Capa de Protocolos SSH
            </label>
            <div className="grid grid-cols-2 gap-2">
              <button
                type="button"
                onClick={() => setSshMode("standard")}
                className={`p-2.5 rounded-lg border text-left transition-all ${
                  sshMode === "standard"
                    ? "border-blue-500 bg-blue-950/40 text-blue-200"
                    : "border-slate-800 bg-slate-900/50 text-slate-400 hover:border-slate-700"
                }`}
              >
                <div className="text-xs font-medium">Estándar (Moderno)</div>
                <div className="text-[10px] text-slate-400 mt-0.5">
                  OpenSSH actual (Ed25519, ECDSA, ChaCha20, AES-GCM)
                </div>
              </button>

              <button
                type="button"
                onClick={() => setSshMode("legacy")}
                className={`p-2.5 rounded-lg border text-left transition-all ${
                  sshMode === "legacy"
                    ? "border-amber-500 bg-amber-950/40 text-amber-200"
                    : "border-slate-800 bg-slate-900/50 text-slate-400 hover:border-slate-700"
                }`}
              >
                <div className="text-xs font-medium flex items-center gap-1.5">
                  <span className="w-1.5 h-1.5 rounded-full bg-amber-400 animate-pulse" />
                  Legacy (GE CT99)
                </div>
                <div className="text-[10px] text-slate-400 mt-0.5">
                  ssh-rsa, DH group1/14, 3DES, Blowfish, AES-CBC, HMAC-SHA1
                </div>
              </button>
            </div>
            {sshMode === "legacy" && (
              <p className="text-[10px] text-amber-400/90 bg-amber-950/30 p-2 rounded border border-amber-900/40">
                ⚠️ <strong>Capa Legacy activada:</strong> Se habilita compatibilidad con cifrados e intercambio de llaves antiguos para tomógrafos GE CT99 (diffie-hellman-group1/14-sha1, aes128-cbc, 3des-cbc, blowfish-cbc, hmac-sha1, hmac-md5, etc.).
              </p>
            )}
          </div>

          <div>
            <label className="text-xs text-slate-400 mb-1 block">Ruta Remota de Logs *</label>
            <Input
              required
              placeholder="/home/server/log"
              value={remoteLogPath}
              onChange={(e) => setRemoteLogPath(e.target.value)}
            />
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
            <Button type="submit" size="sm" disabled={submitting}>
              {submitting ? "Guardando..." : "Guardar Servidor"}
            </Button>
          </div>
        </form>
      </Dialog>
    </div>
  )
}

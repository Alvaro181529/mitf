"use client"

import React, { useState, useEffect, useCallback } from "react"
import Link from "next/link"
import { useAuth } from "@/context/AuthContext"
import {
  AuthUser,
  RoleDescriptor,
  AuditEventRecord,
  EscalationPolicyRecord,
  UserRole,
  fetchUsers,
  createUser,
  updateUser,
  fetchRBACMatrix,
  fetchAuditEvents,
  fetchEscalationPolicies,
  updateEscalationPolicy,
} from "@/lib/fieldServiceApi"
import { formatLocalDateTime, formatUTCReference } from "@/lib/datetime"
import {
  ShieldCheck,
  Users,
  History,
  LogIn,
  LogOut,
  Plus,
  RefreshCw,
  CheckCircle2,
  XCircle,
  Lock,
  AlertTriangle,
  KeyRound,
  UserCheck,
  UserX,
  Clock,
  FileSearch,
} from "lucide-react"

type TabId = "rbac" | "users" | "audit" | "policies"

const ROLE_OPTIONS: { value: UserRole; label: string }[] = [
  { value: "superadmin", label: "Super Administrador (Acceso Total)" },
  { value: "direccion", label: "Dirección (Manuel)" },
  { value: "campo", label: "Ingeniería de Campo (Jhonathan)" },
  { value: "continuidad", label: "Continuidad Técnica (Walter)" },
  { value: "nivel2", label: "Soporte Nivel 2 (Daniel)" },
  { value: "desarrollo", label: "Desarrollo / TI (Álvaro)" },
  { value: "externo", label: "Soporte Externo (SERVITRONIC)" },
]

function roleBadgeClass(role: string): string {
  switch (role) {
    case "superadmin":
      return "bg-indigo-950/80 text-indigo-300 border-indigo-600/70"
    case "direccion":
      return "bg-amber-950/80 text-amber-300 border-amber-700/60"
    case "campo":
      return "bg-cyan-950/80 text-cyan-300 border-cyan-700/60"
    case "continuidad":
      return "bg-sky-950/80 text-sky-300 border-sky-700/60"
    case "nivel2":
      return "bg-purple-950/80 text-purple-300 border-purple-700/60"
    case "desarrollo":
      return "bg-emerald-950/80 text-emerald-300 border-emerald-700/60"
    case "externo":
      return "bg-rose-950/80 text-rose-300 border-rose-700/60"
    default:
      return "bg-slate-900 text-slate-300 border-slate-700"
  }
}

export function AccessControlPanel() {
  const {
    token,
    user,
    session,
    sessions,
    permissions,
    loading: authLoading,
    isAuthenticated,
    hasPermission,
    logoutAll,
    refreshAuth,
  } = useAuth()

  const [activeTab, setActiveTab] = useState<TabId>("rbac")
  const [roles, setRoles] = useState<RoleDescriptor[]>([])
  const [users, setUsers] = useState<AuthUser[]>([])
  const [auditEvents, setAuditEvents] = useState<AuditEventRecord[]>([])
  const [policies, setPolicies] = useState<EscalationPolicyRecord[]>([])
  const [savingPolicy, setSavingPolicy] = useState<string | null>(null)
  const [auditEntityFilter, setAuditEntityFilter] = useState<string>("")
  const [loadingData, setLoadingData] = useState<boolean>(false)
  const [errorMsg, setErrorMsg] = useState<string | null>(null)
  const [successMsg, setSuccessMsg] = useState<string | null>(null)

  // Modal / formulario de creación de usuario
  const [showCreateForm, setShowCreateForm] = useState<boolean>(false)
  const [creating, setCreating] = useState<boolean>(false)
  const [newUsername, setNewUsername] = useState("")
  const [newEmail, setNewEmail] = useState("")
  const [newFullName, setNewFullName] = useState("")
  const [newRole, setNewRole] = useState<UserRole>("campo")
  const [newOrg, setNewOrg] = useState("SIGNA")
  const [newPassword, setNewPassword] = useState("")
  const [togglingId, setTogglingId] = useState<number | null>(null)
  const [revokingAll, setRevokingAll] = useState<boolean>(false)

  const canManageUsers = hasPermission("users:manage")
  const canReadUsers = hasPermission("users:read") || canManageUsers
  const canReadAudit = hasPermission("audit:read")

  const loadData = useCallback(async () => {
    if (!token) return
    setLoadingData(true)
    setErrorMsg(null)
    try {
      const rbacRes = await fetchRBACMatrix(token)
      setRoles(rbacRes.roles || [])

      try {
        const polRes = await fetchEscalationPolicies(token)
        setPolicies(polRes.data || [])
      } catch {
        setPolicies([])
      }

      if (canReadUsers) {
        try {
          const usersRes = await fetchUsers(token)
          setUsers(usersRes.data || [])
        } catch {
          setUsers([])
        }
      } else {
        setUsers([])
      }

      if (canReadAudit) {
        try {
          const auditRes = await fetchAuditEvents(token, {
            entity_type: auditEntityFilter || undefined,
            limit: 100,
          })
          setAuditEvents(auditRes.data || [])
        } catch {
          setAuditEvents([])
        }
      } else {
        setAuditEvents([])
      }
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Error cargando panel de seguridad RBAC")
    } finally {
      setLoadingData(false)
    }
  }, [token, canReadUsers, canReadAudit, auditEntityFilter])

  useEffect(() => {
    let active = true
    const run = async () => {
      if (!active || !token) return
      await loadData()
    }
    void run()
    return () => {
      active = false
    }
  }, [token, loadData])

  const handleCreateUser = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!token) return
    setCreating(true)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const res = await createUser(token, {
        username: newUsername.trim(),
        email: newEmail.trim(),
        full_name: newFullName.trim(),
        role: newRole,
        organization: newOrg.trim() || "SIGNA",
        password: newPassword,
      })
      setSuccessMsg(`Usuario ${res.data.username} (${res.data.role_label}) creado con contraseña cifrada bcrypt.`)
      setNewUsername("")
      setNewEmail("")
      setNewFullName("")
      setNewRole("campo")
      setNewOrg("SIGNA")
      setNewPassword("")
      setShowCreateForm(false)
      await loadData()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "No se pudo crear el usuario")
    } finally {
      setCreating(false)
    }
  }

  const handleToggleActive = async (target: AuthUser) => {
    if (!token || !canManageUsers) return
    setTogglingId(target.id)
    setErrorMsg(null)
    setSuccessMsg(null)
    try {
      const nextState = !target.is_active
      await updateUser(token, target.id, { is_active: nextState })
      setSuccessMsg(
        nextState
          ? `Cuenta ${target.username} reactivada.`
          : `Cuenta ${target.username} desactivada y sus sesiones activas fueron revocadas.`
      )
      await loadData()
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Error actualizando estado de la cuenta")
    } finally {
      setTogglingId(null)
    }
  }

  const handleRevokeAllMySessions = async () => {
    setRevokingAll(true)
    try {
      await logoutAll()
    } finally {
      setRevokingAll(false)
    }
  }

  if (authLoading) {
    return (
      <div className="rounded-2xl border border-slate-800 bg-slate-900/60 p-8 text-center text-sm text-slate-400">
        Verificando sesión activa con el servidor...
      </div>
    )
  }

  if (!isAuthenticated || !user) {
    return (
      <div className="max-w-xl mx-auto rounded-2xl border border-slate-800 bg-slate-900/70 p-6 sm:p-8 text-center space-y-4">
        <div className="mx-auto w-12 h-12 rounded-xl bg-cyan-950/80 border border-cyan-800/60 flex items-center justify-center text-cyan-400">
          <Lock className="w-6 h-6" />
        </div>
        <h2 className="text-lg font-bold text-slate-100">Autenticación Requerida (US-18)</h2>
        <p className="text-sm text-slate-400">
          Inicia sesión con tu cuenta individual para consultar tu rol, la matriz de permisos RBAC de 6 roles, las cuentas y la bitácora de auditoría inmutable.
        </p>
        <Link
          href="/login"
          className="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-cyan-600 hover:bg-cyan-500 text-white text-sm font-semibold transition-colors"
        >
          <LogIn className="w-4 h-4" />
          Ir al inicio de sesión
        </Link>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      {/* Cabecera de sesión actual */}
      <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-4 sm:p-5 flex flex-col lg:flex-row lg:items-center justify-between gap-4">
        <div className="space-y-1.5">
          <div className="flex flex-wrap items-center gap-2">
            <ShieldCheck className="w-5 h-5 text-cyan-400" />
            <h2 className="text-base sm:text-lg font-bold text-slate-100">
              Seguridad, RBAC (6 Roles) y Auditoría Inmutable
            </h2>
            <span className={`text-[11px] font-semibold px-2 py-0.5 rounded-md border ${roleBadgeClass(user.role)}`}>
              {user.role_label}
            </span>
          </div>
          <p className="text-xs sm:text-sm text-slate-400">
            Sesión autenticada como <strong className="text-slate-200">{user.full_name}</strong> (
            <span className="font-mono text-cyan-300">{user.username}</span> · {user.organization}) ·{" "}
            <span className="text-slate-300">{permissions.length} permisos activos</span>
            {session?.expires_at && (
              <>
                {" · "}Expira:{" "}
                <span className="font-mono text-slate-300" title={formatUTCReference(session.expires_at)}>
                  {formatLocalDateTime(session.expires_at)}
                </span>
              </>
            )}
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={() => {
              void refreshAuth()
              void loadData()
            }}
            disabled={loadingData}
            className="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg text-xs font-semibold bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 transition-colors disabled:opacity-50"
          >
            <RefreshCw className={`w-3.5 h-3.5 ${loadingData ? "animate-spin" : ""}`} />
            Actualizar
          </button>
          <button
            type="button"
            onClick={handleRevokeAllMySessions}
            disabled={revokingAll}
            className="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg text-xs font-semibold bg-rose-950/70 hover:bg-rose-900/70 text-rose-200 border border-rose-800/70 transition-colors disabled:opacity-50"
            title="Revoca inmediatamente todos los tokens emitidos para tu usuario en todos los dispositivos"
          >
            <LogOut className="w-3.5 h-3.5" />
            {revokingAll ? "Revocando..." : `Revocar todas mis sesiones (${sessions.length || 1})`}
          </button>
        </div>
      </div>

      {/* Alertas */}
      {errorMsg && (
        <div className="rounded-xl border border-rose-800/70 bg-rose-950/60 px-4 py-3 text-sm text-rose-200 flex items-center gap-2">
          <AlertTriangle className="w-4 h-4 shrink-0 text-rose-400" />
          <span>{errorMsg}</span>
        </div>
      )}
      {successMsg && (
        <div className="rounded-xl border border-emerald-800/70 bg-emerald-950/60 px-4 py-3 text-sm text-emerald-200 flex items-center gap-2">
          <CheckCircle2 className="w-4 h-4 shrink-0 text-emerald-400" />
          <span>{successMsg}</span>
        </div>
      )}

      {/* Pestañas */}
      <div className="flex flex-wrap items-center gap-2 border-b border-slate-800 pb-3">
        <button
          type="button"
          onClick={() => setActiveTab("rbac")}
          className={`inline-flex items-center gap-2 px-3.5 py-2 rounded-xl text-xs sm:text-sm font-semibold border transition-colors ${
            activeTab === "rbac"
              ? "bg-cyan-950/80 text-cyan-200 border-cyan-700/70"
              : "bg-slate-900/60 text-slate-400 border-slate-800 hover:text-slate-200"
          }`}
        >
          <KeyRound className="w-4 h-4" />
          Matriz RBAC ({roles.length || 7} Roles)
        </button>

        <button
          type="button"
          onClick={() => setActiveTab("users")}
          className={`inline-flex items-center gap-2 px-3.5 py-2 rounded-xl text-xs sm:text-sm font-semibold border transition-colors ${
            activeTab === "users"
              ? "bg-cyan-950/80 text-cyan-200 border-cyan-700/70"
              : "bg-slate-900/60 text-slate-400 border-slate-800 hover:text-slate-200"
          }`}
        >
          <Users className="w-4 h-4" />
          Cuentas Individuales ({users.length})
        </button>

        <button
          type="button"
          onClick={() => setActiveTab("audit")}
          className={`inline-flex items-center gap-2 px-3.5 py-2 rounded-xl text-xs sm:text-sm font-semibold border transition-colors ${
            activeTab === "audit"
              ? "bg-cyan-950/80 text-cyan-200 border-cyan-700/70"
              : "bg-slate-900/60 text-slate-400 border-slate-800 hover:text-slate-200"
          }`}
        >
          <History className="w-4 h-4" />
          Auditoría Inmutable ({auditEvents.length})
        </button>

        <button
          type="button"
          onClick={() => setActiveTab("policies")}
          className={`inline-flex items-center gap-2 px-3.5 py-2 rounded-xl text-xs sm:text-sm font-semibold border transition-colors ${
            activeTab === "policies"
              ? "bg-orange-950/80 text-orange-200 border-orange-700/70"
              : "bg-slate-900/60 text-slate-400 border-slate-800 hover:text-slate-200"
          }`}
        >
          <Clock className="w-4 h-4" />
          Temporizadores P1–P4 ({policies.length || 4})
        </button>
      </div>

      {/* TAB 1: Matriz RBAC (6 Roles) */}
      {activeTab === "rbac" && (
        <div className="space-y-4">
          <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
            {roles.map((r) => {
              const isMine = r.role === user.role
              return (
                <div
                  key={r.role}
                  className={`rounded-2xl border p-4 space-y-3 transition-colors ${
                    isMine
                      ? "border-cyan-600/70 bg-cyan-950/20"
                      : "border-slate-800 bg-slate-900/60"
                  }`}
                >
                  <div className="flex items-start justify-between gap-2">
                    <div>
                      <div className="flex items-center gap-2">
                        <span className={`text-[11px] font-semibold px-2 py-0.5 rounded border ${roleBadgeClass(r.role)}`}>
                          {r.role}
                        </span>
                        {isMine && (
                          <span className="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-cyan-500/20 text-cyan-300 border border-cyan-600/40">
                            Tu rol actual
                          </span>
                        )}
                      </div>
                      <h3 className="text-sm font-bold text-slate-100 mt-1.5">{r.display_name}</h3>
                      <p className="text-xs text-slate-400">Referencia SIGNA: {r.reference_owner}</p>
                    </div>
                    <span className="text-[11px] font-mono text-slate-400 bg-slate-950/70 px-2 py-1 rounded-lg border border-slate-800">
                      {r.permissions.length} perm.
                    </span>
                  </div>

                  <p className="text-xs text-slate-300 leading-relaxed">{r.summary}</p>

                  {r.restrictions && r.restrictions.length > 0 && (
                    <div className="rounded-xl bg-rose-950/30 border border-rose-900/50 p-2.5 space-y-1">
                      <p className="text-[11px] font-semibold text-rose-300">Restricciones en servidor:</p>
                      <ul className="space-y-0.5">
                        {r.restrictions.map((res, idx) => (
                          <li key={idx} className="text-[11px] text-rose-200/90 flex items-start gap-1.5">
                            <XCircle className="w-3.5 h-3.5 text-rose-400 shrink-0 mt-0.5" />
                            <span>{res}</span>
                          </li>
                        ))}
                      </ul>
                    </div>
                  )}

                  <div className="space-y-1">
                    <p className="text-[11px] font-semibold text-slate-400">Permisos autorizados:</p>
                    <div className="flex flex-wrap gap-1">
                      {r.permissions.map((perm) => (
                        <span
                          key={perm}
                          className="text-[10px] font-mono px-1.5 py-0.5 rounded bg-slate-950/80 text-slate-300 border border-slate-800"
                        >
                          {perm}
                        </span>
                      ))}
                    </div>
                  </div>
                </div>
              )
            })}
          </div>

          {/* Sesiones activas del usuario actual */}
          <div className="rounded-2xl border border-slate-800 bg-slate-900/60 p-4 space-y-3">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <Clock className="w-4 h-4 text-cyan-400" />
                <h3 className="text-sm font-bold text-slate-100">Mis Sesiones Activas</h3>
              </div>
              <span className="text-xs text-slate-400">Tokens opacos almacenados con hash SHA-256 en servidor</span>
            </div>
            <div className="overflow-x-auto">
              <table className="w-full text-xs text-left">
                <thead className="text-[11px] uppercase text-slate-400 border-b border-slate-800">
                  <tr>
                    <th className="py-2 pr-3">ID Sesión</th>
                    <th className="py-2 pr-3">IP Origen</th>
                    <th className="py-2 pr-3">Creada (Hora Local)</th>
                    <th className="py-2 pr-3">Expira (Hora Local)</th>
                    <th className="py-2">Estado</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-800/70">
                  {sessions.map((s) => (
                    <tr key={s.id} className="text-slate-300">
                      <td className="py-2 pr-3 font-mono text-[11px]">{s.id.slice(0, 14)}…</td>
                      <td className="py-2 pr-3 font-mono">{s.ip_address || "—"}</td>
                      <td className="py-2 pr-3" title={formatUTCReference(s.created_at)}>
                        {formatLocalDateTime(s.created_at)}
                      </td>
                      <td className="py-2 pr-3" title={formatUTCReference(s.expires_at)}>
                        {formatLocalDateTime(s.expires_at)}
                      </td>
                      <td className="py-2">
                        {s.id === session?.id ? (
                          <span className="px-2 py-0.5 rounded bg-emerald-950/80 text-emerald-300 border border-emerald-800/60 text-[10px] font-semibold">
                            Sesión actual
                          </span>
                        ) : (
                          <span className="px-2 py-0.5 rounded bg-slate-800 text-slate-300 text-[10px]">Activa</span>
                        )}
                      </td>
                    </tr>
                  ))}
                  {sessions.length === 0 && (
                    <tr>
                      <td colSpan={5} className="py-4 text-center text-slate-500">
                        Sin sesiones adicionales registradas.
                      </td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      )}

      {/* TAB 2: Usuarios */}
      {activeTab === "users" && (
        <div className="space-y-4">
          {!canReadUsers ? (
            <div className="rounded-2xl border border-amber-800/60 bg-amber-950/30 p-6 text-sm text-amber-200 flex items-center gap-3">
              <Lock className="w-5 h-5 text-amber-400 shrink-0" />
              <span>
                Tu rol ({user.role_label}) no posee el permiso <code className="font-mono">users:read</code>. El servidor bloquea el listado de cuentas para cuentas externas.
              </span>
            </div>
          ) : (
            <>
              <div className="flex flex-wrap items-center justify-between gap-2">
                <p className="text-xs sm:text-sm text-slate-400">
                  Cuentas individuales con contraseñas cifradas (<code className="font-mono text-slate-300">bcrypt</code>). Sin selector de usuario simulado.
                </p>
                {canManageUsers && (
                  <button
                    type="button"
                    onClick={() => setShowCreateForm((v) => !v)}
                    className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-cyan-600 hover:bg-cyan-500 text-white text-xs font-semibold transition-colors"
                  >
                    <Plus className="w-4 h-4" />
                    {showCreateForm ? "Cancelar" : "Nuevo Usuario"}
                  </button>
                )}
              </div>

              {showCreateForm && canManageUsers && (
                <form
                  onSubmit={handleCreateUser}
                  className="rounded-2xl border border-cyan-800/60 bg-slate-900/80 p-4 sm:p-5 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3"
                >
                  <div>
                    <label className="block text-xs font-medium text-slate-300 mb-1">Usuario *</label>
                    <input
                      type="text"
                      required
                      value={newUsername}
                      onChange={(e) => setNewUsername(e.target.value)}
                      placeholder="ej. carlos.campo"
                      className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-xs text-slate-100 focus:outline-none focus:border-cyan-500"
                    />
                  </div>
                  <div>
                    <label className="block text-xs font-medium text-slate-300 mb-1">Correo electrónico *</label>
                    <input
                      type="email"
                      required
                      value={newEmail}
                      onChange={(e) => setNewEmail(e.target.value)}
                      placeholder="carlos@signa.local"
                      className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-xs text-slate-100 focus:outline-none focus:border-cyan-500"
                    />
                  </div>
                  <div>
                    <label className="block text-xs font-medium text-slate-300 mb-1">Nombre completo *</label>
                    <input
                      type="text"
                      required
                      value={newFullName}
                      onChange={(e) => setNewFullName(e.target.value)}
                      placeholder="Carlos Mendoza"
                      className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-xs text-slate-100 focus:outline-none focus:border-cyan-500"
                    />
                  </div>
                  <div>
                    <label className="block text-xs font-medium text-slate-300 mb-1">Rol RBAC *</label>
                    <select
                      value={newRole}
                      onChange={(e) => setNewRole(e.target.value as UserRole)}
                      className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-xs text-slate-100 focus:outline-none focus:border-cyan-500"
                    >
                      {ROLE_OPTIONS.map((opt) => (
                        <option key={opt.value} value={opt.value}>
                          {opt.label}
                        </option>
                      ))}
                    </select>
                  </div>
                  <div>
                    <label className="block text-xs font-medium text-slate-300 mb-1">Organización</label>
                    <input
                      type="text"
                      value={newOrg}
                      onChange={(e) => setNewOrg(e.target.value)}
                      placeholder="SIGNA / SERVITRONIC"
                      className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-xs text-slate-100 focus:outline-none focus:border-cyan-500"
                    />
                  </div>
                  <div>
                    <label className="block text-xs font-medium text-slate-300 mb-1">
                      Contraseña inicial (mín. 8 caracteres) *
                    </label>
                    <input
                      type="password"
                      required
                      minLength={8}
                      value={newPassword}
                      onChange={(e) => setNewPassword(e.target.value)}
                      placeholder="••••••••"
                      className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-xs text-slate-100 focus:outline-none focus:border-cyan-500"
                    />
                  </div>
                  <div className="sm:col-span-2 lg:col-span-3 flex justify-end pt-1">
                    <button
                      type="submit"
                      disabled={creating}
                      className="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-cyan-600 hover:bg-cyan-500 text-white text-xs font-semibold disabled:opacity-50"
                    >
                      <Plus className="w-3.5 h-3.5" />
                      {creating ? "Creando usuario..." : "Crear cuenta cifrada"}
                    </button>
                  </div>
                </form>
              )}

              <div className="rounded-2xl border border-slate-800 bg-slate-900/60 overflow-hidden">
                <div className="overflow-x-auto">
                  <table className="w-full text-xs text-left">
                    <thead className="bg-slate-950/70 text-[11px] uppercase text-slate-400 border-b border-slate-800">
                      <tr>
                        <th className="px-4 py-3">Usuario</th>
                        <th className="px-4 py-3">Nombre</th>
                        <th className="px-4 py-3">Rol RBAC</th>
                        <th className="px-4 py-3">Organización</th>
                        <th className="px-4 py-3">Creado (Hora Local)</th>
                        <th className="px-4 py-3">Estado</th>
                        {canManageUsers && <th className="px-4 py-3 text-right">Acción</th>}
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-800/70">
                      {users.map((u) => (
                        <tr key={u.id} className="hover:bg-slate-800/30">
                          <td className="px-4 py-3">
                            <div className="font-mono font-semibold text-slate-100">{u.username}</div>
                            <div className="text-[11px] text-slate-400">{u.email}</div>
                          </td>
                          <td className="px-4 py-3 text-slate-200">{u.full_name}</td>
                          <td className="px-4 py-3">
                            <span className={`text-[11px] font-semibold px-2 py-0.5 rounded border ${roleBadgeClass(u.role)}`}>
                              {u.role_label}
                            </span>
                          </td>
                          <td className="px-4 py-3 text-slate-300">{u.organization}</td>
                          <td className="px-4 py-3 text-slate-400" title={formatUTCReference(u.created_at)}>
                            {formatLocalDateTime(u.created_at)}
                          </td>
                          <td className="px-4 py-3">
                            {u.is_active ? (
                              <span className="inline-flex items-center gap-1 text-[11px] text-emerald-300 bg-emerald-950/70 border border-emerald-800/60 px-2 py-0.5 rounded">
                                <UserCheck className="w-3 h-3" /> Activa
                              </span>
                            ) : (
                              <span className="inline-flex items-center gap-1 text-[11px] text-rose-300 bg-rose-950/70 border border-rose-800/60 px-2 py-0.5 rounded">
                                <UserX className="w-3 h-3" /> Inactiva
                              </span>
                            )}
                          </td>
                          {canManageUsers && (
                            <td className="px-4 py-3 text-right">
                              {u.id !== user.id ? (
                                <button
                                  type="button"
                                  disabled={togglingId === u.id}
                                  onClick={() => handleToggleActive(u)}
                                  className={`px-2.5 py-1 rounded-lg text-[11px] font-semibold border transition-colors disabled:opacity-50 ${
                                    u.is_active
                                      ? "bg-rose-950/60 hover:bg-rose-900/70 text-rose-200 border-rose-800/60"
                                      : "bg-emerald-950/60 hover:bg-emerald-900/70 text-emerald-200 border-emerald-800/60"
                                  }`}
                                >
                                  {togglingId === u.id
                                    ? "..."
                                    : u.is_active
                                    ? "Desactivar & Revocar"
                                    : "Reactivar"}
                                </button>
                              ) : (
                                <span className="text-[11px] text-slate-500">Tu cuenta</span>
                              )}
                            </td>
                          )}
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            </>
          )}
        </div>
      )}

      {/* TAB 3: Auditoría inmutable */}
      {activeTab === "audit" && (
        <div className="space-y-4">
          {!canReadAudit ? (
            <div className="rounded-2xl border border-amber-800/60 bg-amber-950/30 p-6 text-sm text-amber-200 flex items-center gap-3">
              <Lock className="w-5 h-5 text-amber-400 shrink-0" />
              <span>
                Tu rol ({user.role_label}) no posee el permiso <code className="font-mono">audit:read</code>.
              </span>
            </div>
          ) : (
            <>
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex items-center gap-2 text-xs text-slate-400">
                  <FileSearch className="w-4 h-4 text-cyan-400" />
                  <span>
                    Registro append-only (<code className="font-mono text-slate-300">audit_events</code>): las fechas se persisten en UTC y se visualizan en hora local.
                  </span>
                </div>
                <select
                  value={auditEntityFilter}
                  onChange={(e) => setAuditEntityFilter(e.target.value)}
                  className="rounded-lg border border-slate-700 bg-slate-900 px-3 py-1.5 text-xs text-slate-200 focus:outline-none focus:border-cyan-500"
                >
                  <option value="">Todas las entidades</option>
                  <option value="session">Sesiones (session)</option>
                  <option value="user">Usuarios (user)</option>
                  <option value="asset">Activos (asset)</option>
                  <option value="attachment">Evidencias (attachment)</option>
                </select>
              </div>

              <div className="rounded-2xl border border-slate-800 bg-slate-900/60 overflow-hidden">
                <div className="overflow-x-auto">
                  <table className="w-full text-xs text-left">
                    <thead className="bg-slate-950/70 text-[11px] uppercase text-slate-400 border-b border-slate-800">
                      <tr>
                        <th className="px-4 py-3">Fecha Local (UTC en tooltip)</th>
                        <th className="px-4 py-3">Actor</th>
                        <th className="px-4 py-3">Entidad</th>
                        <th className="px-4 py-3">Acción</th>
                        <th className="px-4 py-3">Detalle</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-800/70">
                      {auditEvents.map((ev) => (
                        <tr key={ev.id} className="hover:bg-slate-800/30">
                          <td
                            className="px-4 py-2.5 font-mono text-[11px] text-slate-300 whitespace-nowrap"
                            title={formatUTCReference(ev.created_at)}
                          >
                            {formatLocalDateTime(ev.created_at)}
                          </td>
                          <td className="px-4 py-2.5">
                            <span className="font-mono text-slate-200">{ev.actor_username || "sistema"}</span>
                            {ev.actor_role && (
                              <span className="ml-1.5 text-[10px] text-slate-400">({ev.actor_role})</span>
                            )}
                          </td>
                          <td className="px-4 py-2.5 font-mono text-[11px] text-cyan-300">
                            {ev.entity_type}#{ev.entity_id}
                          </td>
                          <td className="px-4 py-2.5">
                            <span className="px-2 py-0.5 rounded bg-slate-800 text-slate-200 font-mono text-[11px]">
                              {ev.action}
                            </span>
                          </td>
                          <td className="px-4 py-2.5 font-mono text-[11px] text-slate-400 max-w-md truncate">
                            {ev.changes ? JSON.stringify(ev.changes) : "—"}
                          </td>
                        </tr>
                      ))}
                      {auditEvents.length === 0 && (
                        <tr>
                          <td colSpan={5} className="px-4 py-6 text-center text-slate-500">
                            No hay eventos de auditoría registrados para el filtro seleccionado.
                          </td>
                        </tr>
                      )}
                    </tbody>
                  </table>
                </div>
              </div>
            </>
          )}
        </div>
      )}

      {/* TAB 4: Temporizadores Configurables P1–P4 (US-26) */}
      {activeTab === "policies" && (
        <div className="space-y-4">
          <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-4 text-xs text-slate-300">
            <strong className="text-orange-300">US-26 · Metas de Respuesta y Escalamiento Sin Avance (P1–P4):</strong>{" "}
            Valores configurables en servidor (por defecto P1: 15m/2h, P2: 30m/4h, P3: 2h/24h, P4: 24h/48h). Las alertas
            usan clave única de deduplicación para evitar avisos repetidos.
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            {policies.map((pol) => (
              <div
                key={pol.priority}
                className="rounded-2xl border border-slate-800 bg-slate-900/70 p-4 space-y-3"
              >
                <div className="flex items-center justify-between">
                  <span className="text-sm font-bold text-slate-100 font-mono">
                    Prioridad {pol.priority}
                  </span>
                  <span className="text-[11px] font-mono text-slate-400">
                    Resp: {pol.response_minutes}m · Esc: {pol.escalation_minutes}m
                  </span>
                </div>

                <div className="grid grid-cols-2 gap-3 text-xs">
                  <div>
                    <label className="text-slate-400 block mb-1">Meta Respuesta (min)</label>
                    <input
                      type="number"
                      min={1}
                      value={pol.response_minutes}
                      onChange={(e) => {
                        const val = Number(e.target.value)
                        setPolicies((prev) =>
                          prev.map((p) =>
                            p.priority === pol.priority ? { ...p, response_minutes: val } : p
                          )
                        )
                      }}
                      className="w-full rounded-lg border border-slate-700 bg-slate-950 px-2.5 py-1.5 text-slate-100"
                    />
                  </div>
                  <div>
                    <label className="text-slate-400 block mb-1">Escalamiento sin avance (min)</label>
                    <input
                      type="number"
                      min={1}
                      value={pol.escalation_minutes}
                      onChange={(e) => {
                        const val = Number(e.target.value)
                        setPolicies((prev) =>
                          prev.map((p) =>
                            p.priority === pol.priority ? { ...p, escalation_minutes: val } : p
                          )
                        )
                      }}
                      className="w-full rounded-lg border border-slate-700 bg-slate-950 px-2.5 py-1.5 text-slate-100"
                    />
                  </div>
                </div>

                <label className="flex items-center gap-2 text-xs text-slate-300 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={pol.auto_escalate_ge_philips}
                    onChange={(e) => {
                      const checked = e.target.checked
                      setPolicies((prev) =>
                        prev.map((p) =>
                          p.priority === pol.priority
                            ? { ...p, auto_escalate_ge_philips: checked }
                            : p
                        )
                      )
                    }}
                    className="rounded border-slate-600 accent-orange-500"
                  />
                  Auto-escalar casos GE / Philips a Daniel (Nivel 2) al vencer umbral
                </label>

                {canManageUsers && (
                  <button
                    type="button"
                    disabled={savingPolicy === pol.priority}
                    onClick={async () => {
                      if (!token) return
                      setSavingPolicy(pol.priority)
                      setErrorMsg(null)
                      setSuccessMsg(null)
                      try {
                        await updateEscalationPolicy(token, {
                          priority: pol.priority,
                          response_minutes: pol.response_minutes,
                          escalation_minutes: pol.escalation_minutes,
                          auto_escalate_ge_philips: pol.auto_escalate_ge_philips,
                        })
                        setSuccessMsg(`Política ${pol.priority} guardada correctamente.`)
                        await loadData()
                      } catch (err) {
                        setErrorMsg(
                          err instanceof Error ? err.message : "Error guardando política SLA"
                        )
                      } finally {
                        setSavingPolicy(null)
                      }
                    }}
                    className="w-full py-2 rounded-xl bg-orange-600 hover:bg-orange-500 text-white text-xs font-bold disabled:opacity-50"
                  >
                    {savingPolicy === pol.priority ? "Guardando..." : `Guardar Política ${pol.priority}`}
                  </button>
                )}
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  )
}

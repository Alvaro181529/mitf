"use client"

import React, { useState } from "react"
import { useRouter } from "next/navigation"
import { useAuth } from "@/context/AuthContext"
import { getDefaultRouteForRole, sanitizeNextPath } from "@/lib/routeAccess"
import { Card } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Lock, User, ShieldCheck, AlertCircle, LogIn, HeartPulse } from "lucide-react"

export default function LoginPage() {
  const router = useRouter()
  const { login, isAuthenticated, user, logout } = useAuth()

  const [identifier, setIdentifier] = useState("")
  const [password, setPassword] = useState("")
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const resolveDestination = (role?: typeof user extends null ? never : NonNullable<typeof user>["role"]) => {
    if (typeof window !== "undefined") {
      const params = new URLSearchParams(window.location.search)
      const next = sanitizeNextPath(params.get("next"))
      if (next && role !== "externo") {
        return next
      }
      if (next && role === "externo" && (next.startsWith("/field") || next.startsWith("/assets")) && next !== "/field/new" && next !== "/field/guides") {
        return next
      }
    }
    return getDefaultRouteForRole(role)
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!identifier.trim() || !password) {
      setError("Ingrese su usuario o correo electrónico y contraseña.")
      return
    }
    try {
      setSubmitting(true)
      setError(null)
      const loggedUser = await login(identifier.trim(), password)
      router.replace(resolveDestination(loggedUser.role))
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "No se pudo iniciar sesión")
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="w-full space-y-5">
      <div className="flex items-center justify-center gap-3">
        <div className="p-2.5 rounded-2xl bg-gradient-to-br from-cyan-600 to-blue-700 text-white shadow-lg shadow-cyan-500/20">
          <HeartPulse className="w-6 h-6" />
        </div>
        <div>
          <h1 className="text-lg font-bold text-slate-100 tracking-tight">
            MITFV2 <span className="text-cyan-400 font-mono text-sm">SIGNA</span>
          </h1>
          <p className="text-[11px] text-slate-400">
            Telemetría Biomédica CT/MRI &amp; Gestión de Campo
          </p>
        </div>
      </div>

      <Card className="p-6 sm:p-7 bg-slate-900/90 border-slate-800 space-y-5 shadow-2xl shadow-slate-950/80">
        <div className="space-y-1.5 text-center">
          <div className="w-12 h-12 rounded-2xl bg-cyan-950/80 border border-cyan-700/60 flex items-center justify-center mx-auto">
            <ShieldCheck className="w-6 h-6 text-cyan-400" />
          </div>
          <h2 className="text-xl font-bold text-slate-100">
            Acceso Protegido MITF
          </h2>
          <p className="text-xs text-slate-400">
            Todas las vistas del sistema requieren autenticación individual o cuenta maestra cifrada (<span className="font-mono">bcrypt</span>) con permisos RBAC en servidor.
          </p>
        </div>

        {isAuthenticated && user ? (
          <div className="p-4 rounded-xl bg-emerald-950/30 border border-emerald-800/60 space-y-3 text-center">
            <p className="text-xs text-emerald-200">
              Sesión activa como <strong>{user.full_name}</strong> ({user.role_label})
            </p>
            <div className="flex items-center justify-center gap-2">
              <Button size="sm" onClick={() => router.replace(getDefaultRouteForRole(user.role))}>
                Entrar al Panel
              </Button>
              <Button size="sm" variant="outline" onClick={() => void logout()}>
                Cerrar sesión
              </Button>
            </div>
          </div>
        ) : (
          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="space-y-1.5">
              <label className="text-xs font-medium text-slate-300 block">
                Usuario o correo corporativo
              </label>
              <div className="relative">
                <User className="w-4 h-4 text-slate-500 absolute left-3 top-2.5" />
                <Input
                  type="text"
                  autoComplete="username"
                  placeholder="ej. admin, manuel, jhonathan..."
                  value={identifier}
                  onChange={(e) => setIdentifier(e.target.value)}
                  className="pl-9 bg-slate-950/80"
                  required
                />
              </div>
            </div>

            <div className="space-y-1.5">
              <label className="text-xs font-medium text-slate-300 block">
                Contraseña
              </label>
              <div className="relative">
                <Lock className="w-4 h-4 text-slate-500 absolute left-3 top-2.5" />
                <Input
                  type="password"
                  autoComplete="current-password"
                  placeholder="Ingrese su contraseña"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  className="pl-9 bg-slate-950/80"
                  required
                />
              </div>
            </div>

            {error && (
              <div className="p-3 rounded-lg bg-rose-950/50 border border-rose-800/70 text-xs text-rose-200 flex items-center gap-2">
                <AlertCircle className="w-4 h-4 text-rose-400 shrink-0" />
                <span>{error}</span>
              </div>
            )}

            <Button
              type="submit"
              disabled={submitting}
              className="w-full gap-2 bg-cyan-600 hover:bg-cyan-500 text-white"
            >
              <LogIn className="w-4 h-4" />
              {submitting ? "Verificando credenciales..." : "Iniciar Sesión"}
            </Button>
          </form>
        )}

        <div className="pt-3 border-t border-slate-800 text-[11px] text-slate-500 space-y-1">
          <p className="font-mono text-slate-400">Control de acceso por rol (RBAC):</p>
          <p>
            Cuenta Maestra / Dirección · Campo · Continuidad · Nivel 2 (GE/Philips) · Desarrollo · Externo (acceso limitado a evidencias autorizadas).
          </p>
        </div>
      </Card>
    </div>
  )
}

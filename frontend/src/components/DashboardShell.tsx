"use client"

import React, { useEffect } from "react"
import Link from "next/link"
import { usePathname, useRouter } from "next/navigation"
import { useApp } from "@/context/AppContext"
import { useAuth } from "@/context/AuthContext"
import { Sidebar } from "@/components/Sidebar"
import { TopNavbar } from "@/components/TopNavbar"
import { MobileFieldNav } from "@/components/MobileFieldNav"
import { canAccessRoute, getDefaultRouteForRole, isPublicRoute } from "@/lib/routeAccess"
import { Lock, ShieldAlert, Loader2, LogIn, ArrowLeft } from "lucide-react"

export function DashboardShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname()
  const router = useRouter()
  const { sidebarCollapsed } = useApp()
  const { isAuthenticated, loading: authLoading, user, permissions } = useAuth()

  const isPublic = isPublicRoute(pathname)

  useEffect(() => {
    if (!authLoading && !isAuthenticated && !isPublic) {
      const nextParam = pathname && pathname !== "/" ? `?next=${encodeURIComponent(pathname)}` : ""
      router.replace(`/login${nextParam}`)
    }
  }, [authLoading, isAuthenticated, isPublic, pathname, router])

  // Ruta pública (/login): pantalla limpia sin Sidebar ni TopNavbar para no exponer menús ni IPs SSH
  if (isPublic) {
    return (
      <div className="min-h-screen bg-[#090d16] text-slate-100 flex flex-col justify-center px-4 py-8">
        <main className="w-full max-w-lg mx-auto">{children}</main>
      </div>
    )
  }

  // Mientras se valida el token contra el servidor, no montar vistas protegidas
  if (authLoading) {
    return (
      <div className="min-h-screen bg-[#090d16] text-slate-100 flex items-center justify-center p-6">
        <div className="max-w-sm w-full rounded-2xl border border-slate-800 bg-slate-900/80 p-8 text-center space-y-3 shadow-xl">
          <Loader2 className="w-8 h-8 text-cyan-400 animate-spin mx-auto" />
          <h2 className="text-sm font-bold text-slate-100">Verificando sesión MITF / SIGNA</h2>
          <p className="text-xs text-slate-400">
            Validando credenciales y matriz de permisos RBAC con el servidor...
          </p>
        </div>
      </div>
    )
  }

  // Bloqueo total sin sesión activa: jamás renderizar Sidebar, TopNavbar ni vistas internas
  if (!isAuthenticated || !user) {
    const nextParam = pathname && pathname !== "/" ? `?next=${encodeURIComponent(pathname)}` : ""
    return (
      <div className="min-h-screen bg-[#090d16] text-slate-100 flex items-center justify-center p-6">
        <div className="max-w-md w-full rounded-2xl border border-slate-800 bg-slate-900/90 p-8 text-center space-y-4 shadow-2xl">
          <div className="w-14 h-14 rounded-2xl bg-cyan-950/80 border border-cyan-700/60 flex items-center justify-center mx-auto text-cyan-400">
            <Lock className="w-7 h-7" />
          </div>
          <h1 className="text-lg font-bold text-slate-100">Acceso Bloqueado · Autenticación Requerida</h1>
          <p className="text-xs sm:text-sm text-slate-400 leading-relaxed">
            Las vistas de telemetría, diagnóstico CT/MRI, activos y evidencias están protegidas. Inicia sesión con la cuenta maestra o tu cuenta individual SIGNA para continuar.
          </p>
          <Link
            href={`/login${nextParam}`}
            className="inline-flex items-center justify-center gap-2 w-full px-4 py-2.5 rounded-xl bg-cyan-600 hover:bg-cyan-500 text-white text-sm font-semibold transition-colors"
          >
            <LogIn className="w-4 h-4" />
            Ir al inicio de sesión
          </Link>
        </div>
      </div>
    )
  }

  // Verificación de acceso por rol RBAC sobre la ruta actual
  const routeAccess = canAccessRoute(pathname, permissions, user.role)
  const fallbackRoute = getDefaultRouteForRole(user.role)

  return (
    <div className="min-h-screen w-full max-w-full overflow-x-clip bg-[#090d16] text-slate-100 flex flex-col">
      {/* Sidebar Fija filtrada por permisos */}
      <Sidebar />

      {/* Contenedor Principal adaptable a la barra lateral */}
      <div
        className={`flex-1 min-w-0 w-full max-w-full flex flex-col transition-all duration-300 ease-in-out ${
          sidebarCollapsed ? "lg:pl-20" : "lg:pl-64"
        }`}
      >
        <TopNavbar />

        <main className="flex-1 min-w-0 w-full max-w-7xl mx-auto px-3 sm:px-6 lg:px-8 py-4 sm:py-6 pb-[calc(5.25rem+env(safe-area-inset-bottom))] lg:pb-6">
          {routeAccess.allowed ? (
            children
          ) : (
            <div className="max-w-lg mx-auto mt-10 rounded-2xl border border-rose-800/60 bg-rose-950/20 p-6 sm:p-8 text-center space-y-4">
              <div className="w-12 h-12 rounded-xl bg-rose-950/80 border border-rose-700/60 flex items-center justify-center mx-auto text-rose-400">
                <ShieldAlert className="w-6 h-6" />
              </div>
              <div className="space-y-1">
                <h2 className="text-lg font-bold text-slate-100">
                  Acceso Restringido por Rol (403)
                </h2>
                <p className="text-xs font-mono text-rose-300">
                  Rol activo: {user.role_label} ({user.role})
                  {routeAccess.requiredPermission ? ` · Requiere: ${routeAccess.requiredPermission}` : ""}
                </p>
              </div>
              <p className="text-sm text-slate-300">{routeAccess.reason}</p>
              <div className="pt-2 flex flex-wrap justify-center gap-2">
                <Link
                  href={fallbackRoute}
                  className="inline-flex items-center gap-2 px-4 py-2 rounded-xl bg-cyan-600 hover:bg-cyan-500 text-white text-xs font-semibold transition-colors"
                >
                  <ArrowLeft className="w-4 h-4" />
                  Ir a mi vista autorizada
                </Link>
                {(user.role === "superadmin" || permissions.includes("users:manage")) && (
                  <Link
                    href="/access"
                    className="inline-flex items-center gap-2 px-4 py-2 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-200 text-xs font-semibold border border-slate-700 transition-colors"
                  >
                    Ver matriz RBAC
                  </Link>
                )}
              </div>
            </div>
          )}
        </main>
      </div>

      {/* Barra inferior táctil PWA para dispositivos móviles (US-21) */}
      <MobileFieldNav />
    </div>
  )
}

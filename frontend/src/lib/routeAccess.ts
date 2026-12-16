import { UserRole } from "@/lib/fieldServiceApi"

export const PUBLIC_ROUTES = ["/login"]

export function isPublicRoute(pathname: string | null | undefined): boolean {
  if (!pathname) return false
  return PUBLIC_ROUTES.some((route) => pathname === route || pathname.startsWith(`${route}/`))
}

export function getDefaultRouteForRole(role?: UserRole): string {
  if (role === "externo") {
    return "/assets"
  }
  return "/"
}

export function sanitizeNextPath(raw: string | null | undefined): string | null {
  if (!raw) return null
  const trimmed = raw.trim()
  if (!trimmed.startsWith("/") || trimmed.startsWith("//") || isPublicRoute(trimmed)) {
    return null
  }
  return trimmed
}

export interface RouteAccessResult {
  allowed: boolean
  reason?: string
  requiredPermission?: string
}

/**
 * Evalúa si el rol autenticado tiene permiso para acceder a una ruta del frontend.
 * Refleja la matriz RBAC aplicada en el servidor (US-18).
 */
export function canAccessRoute(
  pathname: string | null | undefined,
  permissions: string[],
  role?: UserRole
): RouteAccessResult {
  if (!pathname || isPublicRoute(pathname)) {
    return { allowed: true }
  }

  // Super Administrador ve absolutamente todas las vistas sin restricciones
  if (role === "superadmin") {
    return { allowed: true }
  }

  const has = (perm: string) => permissions.includes(perm)

  // Perfil de sesión, matriz RBAC y auditoría (las pestañas internas se filtran por permiso)
  if (pathname === "/access" || pathname.startsWith("/access/")) {
    return { allowed: true }
  }

  // Catálogo de activos y bóveda de evidencias (externo accede únicamente a evidencias compartidas)
  if (pathname === "/assets" || pathname.startsWith("/assets/")) {
    if (has("assets:read") || has("attachments:read_all") || has("attachments:upload")) {
      return { allowed: true }
    }
    return {
      allowed: false,
      requiredPermission: "assets:read",
      reason: "Tu rol no cuenta con permisos para consultar activos ni evidencias.",
    }
  }

  // Gestión de servidores SSH e infraestructura remota
  if (pathname === "/servers" || pathname.startsWith("/servers/")) {
    if (has("assets:write") || has("users:manage")) {
      return { allowed: true }
    }
    return {
      allowed: false,
      requiredPermission: "assets:write",
      reason:
        "La administración de servidores SSH y equipos remotos está restringida a personal técnico interno autorizado.",
    }
  }

  // Todas las vistas de telemetría CT/MRI, diagnósticos, logs, ATREC, mapa y snapshots
  if (has("telemetry:read")) {
    return { allowed: true }
  }

  return {
    allowed: false,
    requiredPermission: "telemetry:read",
    reason:
      role === "externo"
        ? "Las cuentas externas (SERVITRONIC) no tienen acceso al inventario completo ni a la telemetría interna de equipos."
        : "Tu rol actual no tiene permiso para visualizar módulos de telemetría y diagnóstico.",
  }
}

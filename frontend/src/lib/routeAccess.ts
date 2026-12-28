import { UserRole } from "@/lib/fieldServiceApi"

export const PUBLIC_ROUTES = ["/login"]

export function isPublicRoute(pathname: string | null | undefined): boolean {
  if (!pathname) return false
  return PUBLIC_ROUTES.some((route) => pathname === route || pathname.startsWith(`${route}/`))
}

export function getDefaultRouteForRole(role?: UserRole): string {
  if (role === "externo") {
    return "/field"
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

  // Administración de Usuarios, Matriz RBAC y Auditoría: SOLO roles con users:manage (superadmin, direccion, desarrollo)
  if (pathname === "/access" || pathname.startsWith("/access/")) {
    if (has("users:manage")) {
      return { allowed: true }
    }
    return {
      allowed: false,
      requiredPermission: "users:manage",
      reason:
        "La gestión de usuarios, matriz RBAC y auditoría de seguridad está restringida a Super Administrador, Dirección y Desarrollo/TI.",
    }
  }

  // Panel Gerencial de Dirección y Autoridad Delegada (US-28 / US-29): SOLO Dirección (Manuel) y Super Administrador
  if (pathname === "/management" || pathname.startsWith("/management/")) {
    if (has("decisions:delegate")) {
      return { allowed: true }
    }
    return {
      allowed: false,
      requiredPermission: "decisions:delegate",
      reason:
        "El Panel Gerencial de Dirección y control de autoridad delegada está restringido a Dirección (Manuel) y Super Administrador.",
    }
  }

  // Operación de Campo PWA (US-21 / US-22): Inicio, Tickets, Avances y Guías
  if (pathname === "/field/new") {
    if (has("work_orders:create")) {
      return { allowed: true }
    }
    return {
      allowed: false,
      requiredPermission: "work_orders:create",
      reason: "Tu rol no tiene autorización para crear nuevas órdenes de trabajo.",
    }
  }
  if (pathname === "/field/advances") {
    if (has("work_orders:intervene")) {
      return { allowed: true }
    }
    return {
      allowed: false,
      requiredPermission: "work_orders:intervene",
      reason: "Tu rol no tiene autorización para registrar avances en órdenes de trabajo.",
    }
  }
  if (pathname === "/field/guides") {
    if (has("guides:read")) {
      return { allowed: true }
    }
    return {
      allowed: false,
      requiredPermission: "guides:read",
      reason: "La biblioteca técnica de guías está restringida a personal técnico autorizado.",
    }
  }
  if (pathname === "/field" || pathname.startsWith("/field/")) {
    if (has("work_orders:read_all") || has("work_orders:read_assigned")) {
      return { allowed: true }
    }
    return {
      allowed: false,
      requiredPermission: "work_orders:read_assigned",
      reason: "Tu rol no tiene permisos para acceder al módulo de órdenes de trabajo.",
    }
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

  // Gestión de servidores SSH e infraestructura remota: SOLO administración de plataforma (users:manage)
  if (pathname === "/servers" || pathname.startsWith("/servers/")) {
    if (has("users:manage")) {
      return { allowed: true }
    }
    return {
      allowed: false,
      requiredPermission: "users:manage",
      reason:
        "La administración de servidores SSH y credenciales remotas está restringida a Super Administrador, Dirección y Desarrollo/TI.",
    }
  }

  // Snapshots & sincronización de base de datos: SOLO administración de plataforma (users:manage)
  if (pathname === "/snapshots" || pathname.startsWith("/snapshots/")) {
    if (has("users:manage")) {
      return { allowed: true }
    }
    return {
      allowed: false,
      requiredPermission: "users:manage",
      reason:
        "La gestión de snapshots y sincronización de PostgreSQL está restringida a Super Administrador, Dirección y Desarrollo/TI.",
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

import { 
  Activity, 
  Flame, 
  MapPin, 
  ClipboardList, 
  FileText, 
  Radio, 
  Server, 
  History, 
  Magnet, 
  Thermometer, 
  Sliders, 
  Disc, 
  AlertTriangle, 
  ShieldCheck, 
  Wrench,
  BedDouble,
  Cpu,
  Bug,
  Stethoscope,
  LucideIcon 
} from "lucide-react"
import { EquipmentModality } from "@/types"

export interface NavItemConfig {
  href: string
  label: string
  shortLabel: string
  icon: LucideIcon
  description: string
}

export interface ModalityDefinition {
  id: EquipmentModality
  name: string
  shortName: string
  defaultModel: string
  badgeText: string
  badgeColor: string
  accentColor: string
  borderColor: string
  bgLightColor: string
  gradientFrom: string
  gradientTo: string
  basePath: string
  isAvailable: boolean
  description: string
  navItems: NavItemConfig[]
}

export const SUPPORTED_MODALITIES: ModalityDefinition[] = [
  {
    id: "CT",
    name: "Tomógrafo Computarizado",
    shortName: "Tomógrafo (CT)",
    defaultModel: "GE CT99",
    badgeText: "CT",
    badgeColor: "text-cyan-400 bg-cyan-950/80 border-cyan-800/80",
    accentColor: "text-cyan-400",
    borderColor: "border-cyan-500/40",
    bgLightColor: "bg-cyan-950/30",
    gradientFrom: "from-cyan-600",
    gradientTo: "to-blue-700",
    basePath: "/",
    isAvailable: true,
    description: "Monitoreo en tiempo real de Tubo RX, Gantry, TSM y subsistemas DAS/CAN",
    navItems: [
      {
        href: "/",
        label: "Hardware & Telemetría",
        shortLabel: "Hardware",
        icon: Activity,
        description: "KPIs Tubo RX, Gantry y Subsistemas",
      },
      {
        href: "/warmup",
        label: "Calentamiento Tubo",
        shortLabel: "Warm-up",
        icon: Flame,
        description: "Rutinas térmicas y omisiones",
      },
      {
        href: "/map",
        label: "Mapa Interactivo",
        shortLabel: "Mapa TSM",
        icon: MapPin,
        description: "Topología visual y estado de nodos",
      },
      {
        href: "/atrec",
        label: "Bitácora ATREC",
        shortLabel: "ATREC",
        icon: ClipboardList,
        description: "Mantenimiento y Calibración QA",
      },
      {
        href: "/diagnostics",
        label: "Resumen Ejecutivo CT",
        shortLabel: "Resumen CT",
        icon: Stethoscope,
        description: "Hoja Ejecutiva, KPIs US-11, 5 casos y refs GE (US-04..US-12)",
      },
      {
        href: "/logs",
        label: "Visor de Logs & Trazabilidad",
        shortLabel: "Logs Ermes",
        icon: FileText,
        description: "Filtros por categoría, estudio y código Ermes + trazabilidad SR..EN (US-13/US-14)",
      },
      {
        href: "/telemetry",
        label: "Buses CAN / DAS",
        shortLabel: "Telemetría",
        icon: Radio,
        description: "jedi_can.log y das_errors.log",
      },
    ],
  },
  {
    id: "MRI",
    name: "Resonador Magnético 1.5T",
    shortName: "Resonador (MRI)",
    defaultModel: "GE LX/Mx 12M5",
    badgeText: "MRI",
    badgeColor: "text-purple-400 bg-purple-950/80 border-purple-800/80",
    accentColor: "text-purple-400",
    borderColor: "border-purple-500/40",
    bgLightColor: "bg-purple-950/30",
    gradientFrom: "from-purple-600",
    gradientTo: "to-indigo-700",
    basePath: "/mri",
    isAvailable: true,
    description: "Telemetría de Criogenia, Gabinete PCFT, Prescan 1.5T, Bobinas RF y Secuencias EPIC",
    navItems: [
      {
        href: "/mri",
        label: "Panel General MRI 1.5T",
        shortLabel: "Resumen 360°",
        icon: Magnet,
        description: "Campo B0, Larmor 63.88MHz, Criogenia y Estado Global",
      },
      {
        href: "/mri/hardware",
        label: "Imán, UTNS & Hardware",
        shortLabel: "Imán & HW",
        icon: Cpu,
        description: "Campo 15,000G (1.5T), placa UTNS, gradientes Type 2 y MRconfig.cfg",
      },
      {
        href: "/mri/autotable",
        label: "Mesa Paciente (AutoTable)",
        shortLabel: "Mesa Paciente",
        icon: BedDouble,
        description: "Monitoreo de estado de camilla, ciclos de encendido e interlocks",
      },
      {
        href: "/mri/thermal",
        label: "Gabinete Térmico & Fan",
        shortLabel: "Térmica PCFT",
        icon: Thermometer,
        description: "Monitoreo pcft.log, ventilador y alertas de paro",
      },
      {
        href: "/mri/prescan",
        label: "Prescan & Shimming",
        shortLabel: "Prescan",
        icon: Sliders,
        description: "Frecuencia Larmor, Ganancia TG y Homogeneidad B0",
      },
      {
        href: "/mri/coils",
        label: "Matriz de Bobinas RF",
        shortLabel: "Bobinas RF",
        icon: Disc,
        description: "Identificación de bobinas y validación de puertos",
      },
      {
        href: "/mri/epic",
        label: "Secuencias & EPIC",
        shortLabel: "Errores EPIC",
        icon: AlertTriangle,
        description: "Control Variables psd_syserr.log e impacto clínico",
      },
      {
        href: "/mri/faraday",
        label: "Ruido & Jaula Faraday",
        shortLabel: "Ruido TNS",
        icon: ShieldCheck,
        description: "Monitoreo continuo de apantallamiento RF tns.log",
      },
      {
        href: "/logs",
        label: "Visor de Logs MRI",
        shortLabel: "Logs Ermes MRI",
        icon: FileText,
        description: "gesys_lx-mr.log: Multicoil Bias, Prescan y contadores",
      },
      {
        href: "/mri/crashes",
        label: "Crashes & Stack Traces",
        shortLabel: "Crashes SCP",
        icon: Bug,
        description: "traceSCexception*, vxExLg-* y volcados core.dbwserver.*",
      },
      {
        href: "/mri/service",
        label: "Auditoría de Servicio",
        shortLabel: "Servicio Remoto",
        icon: Wrench,
        description: "Logs de acceso remoto, herramientas QA y VxWorks",
      },
    ],
  },
  {
    id: "XR",
    name: "Rayos X Digital",
    shortName: "Rayos X (XR)",
    defaultModel: "GE Optima XR",
    badgeText: "XR",
    badgeColor: "text-amber-400 bg-amber-950/80 border-amber-800/80",
    accentColor: "text-amber-400",
    borderColor: "border-amber-500/40",
    bgLightColor: "bg-amber-950/30",
    gradientFrom: "from-amber-600",
    gradientTo: "to-orange-700",
    basePath: "#",
    isAvailable: false,
    description: "Soporte extensible preparado para generadores y detectores planos",
    navItems: [],
  },
  {
    id: "ANGIO",
    name: "Angiógrafo Cardiovascular",
    shortName: "Angiógrafo (ANGIO)",
    defaultModel: "GE Innova IGS",
    badgeText: "ANGIO",
    badgeColor: "text-rose-400 bg-rose-950/80 border-rose-800/80",
    accentColor: "text-rose-400",
    borderColor: "border-rose-500/40",
    bgLightColor: "bg-rose-950/30",
    gradientFrom: "from-rose-600",
    gradientTo: "to-red-700",
    basePath: "#",
    isAvailable: false,
    description: "Soporte extensible preparado para salas de hemodinamia y arcos en C",
    navItems: [],
  },
]

export const COMMON_NAV_ITEMS: NavItemConfig[] = [
  {
    href: "/snapshots",
    label: "Snapshots & BD Sync",
    shortLabel: "Snapshots",
    icon: History,
    description: "Auditoría de sincronización y momentos guardados en PostgreSQL",
  },
  {
    href: "/servers",
    label: "Servidores & Equipos",
    shortLabel: "Equipos SSH",
    icon: Server,
    description: "Gestión de conexiones SSH y configuración por modalidad",
  },
]

"use client"

import React, { createContext, useContext, useState, useEffect, useCallback } from "react"
import { useRouter } from "next/navigation"
import { ATRECInitialData, ServerConfig, EquipmentModality } from "@/types"
import { fetchActiveServerConfig, fetchServerConfigs, testSSH } from "@/lib/api"
import { useAuth } from "@/context/AuthContext"

export type ServerConnectionStatus = "connected" | "disconnected" | "saved_db"

interface AppContextType {
  selectedServerId: number | undefined
  setSelectedServerId: (id?: number) => void
  serverList: ServerConfig[]
  activeServer: ServerConfig | null
  serverStatus: ServerConnectionStatus
  setServerStatus: (status: ServerConnectionStatus) => void
  checkServerConnection: (serverId?: number) => Promise<ServerConnectionStatus>
  isCheckingConnection: boolean
  loadServerInfo: () => Promise<void>
  pendingATRECData: ATRECInitialData | null
  setPendingATRECData: (data: ATRECInitialData | null) => void
  autoFillAndNavigateToATREC: (data: ATRECInitialData) => void
  sidebarCollapsed: boolean
  setSidebarCollapsed: React.Dispatch<React.SetStateAction<boolean>>
  mobileMenuOpen: boolean
  setMobileMenuOpen: React.Dispatch<React.SetStateAction<boolean>>
  activeModality: EquipmentModality
  setActiveModality: (modality: EquipmentModality) => void
}

const AppContext = createContext<AppContextType | undefined>(undefined)

export function AppProvider({ children }: { children: React.ReactNode }) {
  const router = useRouter()
  const { isAuthenticated, hasPermission } = useAuth()
  const canReadTelemetry = isAuthenticated && hasPermission("telemetry:read")
  const [selectedServerId, setSelectedServerId] = useState<number | undefined>(undefined)
  const [serverList, setServerList] = useState<ServerConfig[]>([])
  const [activeServer, setActiveServer] = useState<ServerConfig | null>(null)
  const [serverStatus, setServerStatus] = useState<ServerConnectionStatus>("saved_db")
  const [isCheckingConnection, setIsCheckingConnection] = useState(false)
  const [pendingATRECData, setPendingATRECData] = useState<ATRECInitialData | null>(null)
  const [sidebarCollapsed, setSidebarCollapsed] = useState(false)
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false)
  const [activeModality, setActiveModalityState] = useState<EquipmentModality>("CT")

  const loadServerInfo = useCallback(async () => {
    if (!canReadTelemetry) return
    try {
      const [activeRes, listRes] = await Promise.all([
        fetchActiveServerConfig().catch(() => null),
        fetchServerConfigs().catch(() => null),
      ])
      if (activeRes?.data) {
        setActiveServer(activeRes.data)
        if (activeRes.data.id) {
          setServerStatus("saved_db")
        }
        if (activeRes.data.modality) {
          setActiveModalityState(activeRes.data.modality)
        }
      }
      if (listRes?.data) {
        setServerList(listRes.data)
      }
    } catch {
      // Ignorar fallback temporal
    }
  }, [canReadTelemetry])

  const checkServerConnection = async (serverId?: number): Promise<ServerConnectionStatus> => {
    setIsCheckingConnection(true)
    try {
      const res = await testSSH(serverId)
      if (res && res.success) {
        setServerStatus("connected")
        return "connected"
      } else {
        setServerStatus("disconnected")
        return "disconnected"
      }
    } catch {
      setServerStatus("disconnected")
      return "disconnected"
    } finally {
      setIsCheckingConnection(false)
    }
  }

  const handleSetSelectedServerId = (id?: number) => {
    setSelectedServerId(id)
    const found = id ? serverList.find((s) => s.id === id) : activeServer
    if (found?.id) {
      setServerStatus("saved_db")
      if (found.modality) {
        setActiveModalityState(found.modality)
      }
    }
  }

  const setActiveModality = (modality: EquipmentModality) => {
    setActiveModalityState(modality)
    // Si hay un servidor en la lista que corresponda a esta modalidad, seleccionarlo
    const matchingServer = serverList.find((s) => (s.modality || "CT") === modality)
    if (matchingServer) {
      setSelectedServerId(matchingServer.id)
    }
  }

  useEffect(() => {
    let active = true
    const run = async () => {
      if (!canReadTelemetry) {
        if (active) {
          setServerList([])
          setActiveServer(null)
          setSelectedServerId(undefined)
        }
        return
      }
      await loadServerInfo()
    }
    void run()
    return () => {
      active = false
    }
  }, [canReadTelemetry, loadServerInfo])

  const autoFillAndNavigateToATREC = (data: ATRECInitialData) => {
    setPendingATRECData(data)
    router.push("/atrec")
  }

  return (
    <AppContext.Provider
      value={{
        selectedServerId,
        setSelectedServerId: handleSetSelectedServerId,
        serverList,
        activeServer,
        serverStatus,
        setServerStatus,
        checkServerConnection,
        isCheckingConnection,
        loadServerInfo,
        pendingATRECData,
        setPendingATRECData,
        autoFillAndNavigateToATREC,
        sidebarCollapsed,
        setSidebarCollapsed,
        mobileMenuOpen,
        setMobileMenuOpen,
        activeModality,
        setActiveModality,
      }}
    >
      {children}
    </AppContext.Provider>
  )
}

export function useApp() {
  const context = useContext(AppContext)
  if (!context) {
    throw new Error("useApp must be used within an AppProvider")
  }
  return context
}

"use client"

import React, { createContext, useContext, useState, useEffect, useCallback } from "react"
import {
  AuthUser,
  UserSessionInfo,
  loginUser,
  logoutUser,
  logoutAllSessions,
  fetchCurrentAuth,
} from "@/lib/fieldServiceApi"

const STORAGE_KEY = "mitfv2_auth_token"

interface AuthContextType {
  token: string | null
  user: AuthUser | null
  session: UserSessionInfo | null
  sessions: UserSessionInfo[]
  permissions: string[]
  loading: boolean
  isAuthenticated: boolean
  login: (identifier: string, password: string) => Promise<AuthUser>
  logout: () => Promise<void>
  logoutAll: () => Promise<void>
  refreshAuth: () => Promise<void>
  hasPermission: (perm: string) => boolean
}

const AuthContext = createContext<AuthContextType | undefined>(undefined)

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [token, setToken] = useState<string | null>(null)
  const [user, setUser] = useState<AuthUser | null>(null)
  const [session, setSession] = useState<UserSessionInfo | null>(null)
  const [sessions, setSessions] = useState<UserSessionInfo[]>([])
  const [permissions, setPermissions] = useState<string[]>([])
  const [loading, setLoading] = useState<boolean>(true)

  const clearLocalSession = useCallback(() => {
    if (typeof window !== "undefined") {
      window.localStorage.removeItem(STORAGE_KEY)
    }
    setToken(null)
    setUser(null)
    setSession(null)
    setSessions([])
    setPermissions([])
  }, [])

  const validateToken = useCallback(
    async (candidateToken: string) => {
      try {
        const res = await fetchCurrentAuth(candidateToken)
        setToken(candidateToken)
        setUser(res.user)
        setSession(res.session)
        setSessions(res.sessions || [])
        setPermissions(res.permissions || [])
      } catch {
        clearLocalSession()
      } finally {
        setLoading(false)
      }
    },
    [clearLocalSession]
  )

  useEffect(() => {
    let active = true
    const run = async () => {
      if (typeof window === "undefined") {
        if (active) setLoading(false)
        return
      }
      const saved = window.localStorage.getItem(STORAGE_KEY)
      if (!saved) {
        if (active) setLoading(false)
        return
      }
      await validateToken(saved)
    }
    void run()
    return () => {
      active = false
    }
  }, [validateToken])

  const login = useCallback(async (identifier: string, password: string): Promise<AuthUser> => {
    const res = await loginUser(identifier, password)
    if (typeof window !== "undefined") {
      window.localStorage.setItem(STORAGE_KEY, res.token)
    }
    setToken(res.token)
    setUser(res.user)
    setPermissions(res.permissions || [])
    try {
      const full = await fetchCurrentAuth(res.token)
      setSession(full.session)
      setSessions(full.sessions || [])
    } catch {
      // ignore optional refresh
    }
    return res.user
  }, [])

  const logout = useCallback(async () => {
    if (token) {
      await logoutUser(token)
    }
    clearLocalSession()
  }, [token, clearLocalSession])

  const logoutAll = useCallback(async () => {
    if (token) {
      await logoutAllSessions(token)
    }
    clearLocalSession()
  }, [token, clearLocalSession])

  const refreshAuth = useCallback(async () => {
    if (!token) return
    await validateToken(token)
  }, [token, validateToken])

  const hasPermission = useCallback(
    (perm: string) => permissions.includes(perm),
    [permissions]
  )

  return (
    <AuthContext.Provider
      value={{
        token,
        user,
        session,
        sessions,
        permissions,
        loading,
        isAuthenticated: Boolean(token && user),
        login,
        logout,
        logoutAll,
        refreshAuth,
        hasPermission,
      }}
    >
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) {
    throw new Error("useAuth debe utilizarse dentro de AuthProvider")
  }
  return ctx
}

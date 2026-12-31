/**
 * US-31 / AC05: Borradores Offline y Cola de Sincronización en IndexedDB.
 *
 * Garantías SIGNA:
 * 1. Persiste borradores de OT y de avances (con sus adjuntos binarios Blob) en IndexedDB.
 * 2. Cada operación conserva un `operation_uuid` fijo para reintentos idempotentes sin duplicados.
 * 3. Diferencia explícitamente estado local (`pending`, `syncing`, `error`, `conflict`) vs
 *    confirmado por servidor (`synced`).
 * 4. Jamás sobrescribe conflictos (`409 Conflict`) silenciosamente ni borra un borrador antes de
 *    confirmar persistencia en el servidor.
 */

import {
  CreateTicketPayload,
  InterventionType,
  createTicket,
  createIntervention,
  uploadAttachment,
} from "@/lib/fieldServiceApi"

export type OfflineDraftKind = "create_ticket" | "create_intervention"
export type OfflineDraftStatus = "pending" | "syncing" | "synced" | "error" | "conflict"

export interface OfflineStoredFile {
  name: string
  type: string
  size: number
  blob: Blob
}

export interface OfflineInterventionDraftPayload {
  operation_uuid: string
  ticket_id: number
  ticket_code?: string
  asset_id?: number
  type: InterventionType
  description: string
  result?: string
  next_action?: string
  next_due_at?: string
  evidence_justification?: string
  new_status?: string
}

export interface OfflineDraftRecord {
  operation_uuid: string
  kind: OfflineDraftKind
  status: OfflineDraftStatus
  label: string
  subtitle?: string
  ticket_payload?: CreateTicketPayload
  intervention_payload?: OfflineInterventionDraftPayload
  files: OfflineStoredFile[]
  attempts: number
  last_error?: string
  server_work_order_id?: number
  server_work_order_code?: string
  idempotent_replay?: boolean
  created_at: string
  updated_at: string
  synced_at?: string
}

const DB_NAME = "mitf_offline_db_v1"
const DB_VERSION = 1
const STORE_NAME = "sync_queue"
const QUEUE_EVENT = "mitf:offline-queue-changed"

let syncInFlight = false

function emitQueueChanged() {
  if (typeof window !== "undefined") {
    window.dispatchEvent(new CustomEvent(QUEUE_EVENT))
  }
}

export function subscribeOfflineQueue(handler: () => void): () => void {
  if (typeof window === "undefined") return () => {}
  window.addEventListener(QUEUE_EVENT, handler)
  return () => window.removeEventListener(QUEUE_EVENT, handler)
}

export function isNetworkFailureError(err: unknown): boolean {
  if (typeof navigator !== "undefined" && navigator.onLine === false) {
    return true
  }
  if (!(err instanceof Error)) return false
  const msg = err.message.toLowerCase()
  return (
    err.name === "TypeError" ||
    msg.includes("failed to fetch") ||
    msg.includes("networkerror") ||
    msg.includes("network request failed") ||
    msg.includes("error de red") ||
    msg.includes("load failed")
  )
}

function openOfflineDB(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    if (typeof window === "undefined" || !("indexedDB" in window)) {
      reject(new Error("IndexedDB no está disponible en este navegador"))
      return
    }
    const req = window.indexedDB.open(DB_NAME, DB_VERSION)
    req.onupgradeneeded = () => {
      const db = req.result
      if (!db.objectStoreNames.contains(STORE_NAME)) {
        const store = db.createObjectStore(STORE_NAME, { keyPath: "operation_uuid" })
        store.createIndex("status", "status", { unique: false })
        store.createIndex("created_at", "created_at", { unique: false })
      }
    }
    req.onsuccess = () => resolve(req.result)
    req.onerror = () => reject(req.error || new Error("Error abriendo IndexedDB"))
  })
}

async function putRecord(rec: OfflineDraftRecord): Promise<OfflineDraftRecord> {
  const db = await openOfflineDB()
  return new Promise((resolve, reject) => {
    const tx = db.transaction(STORE_NAME, "readwrite")
    const store = tx.objectStore(STORE_NAME)
    store.put(rec)
    tx.oncomplete = () => {
      db.close()
      emitQueueChanged()
      resolve(rec)
    }
    tx.onerror = () => {
      db.close()
      reject(tx.error || new Error("Error guardando borrador offline"))
    }
  })
}

export async function listOfflineDrafts(): Promise<OfflineDraftRecord[]> {
  try {
    const db = await openOfflineDB()
    return await new Promise((resolve, reject) => {
      const tx = db.transaction(STORE_NAME, "readonly")
      const store = tx.objectStore(STORE_NAME)
      const req = store.getAll()
      req.onsuccess = () => {
        const items = (req.result as OfflineDraftRecord[]) || []
        items.sort((a, b) => (a.created_at < b.created_at ? 1 : -1))
        db.close()
        resolve(items)
      }
      req.onerror = () => {
        db.close()
        reject(req.error || new Error("Error leyendo cola offline"))
      }
    })
  } catch {
    return []
  }
}

export async function getOfflineDraft(operationUUID: string): Promise<OfflineDraftRecord | null> {
  try {
    const db = await openOfflineDB()
    return await new Promise((resolve, reject) => {
      const tx = db.transaction(STORE_NAME, "readonly")
      const req = tx.objectStore(STORE_NAME).get(operationUUID)
      req.onsuccess = () => {
        db.close()
        resolve((req.result as OfflineDraftRecord) || null)
      }
      req.onerror = () => {
        db.close()
        reject(req.error)
      }
    })
  } catch {
    return null
  }
}

export async function removeOfflineDraft(operationUUID: string): Promise<void> {
  const db = await openOfflineDB()
  return new Promise((resolve, reject) => {
    const tx = db.transaction(STORE_NAME, "readwrite")
    tx.objectStore(STORE_NAME).delete(operationUUID)
    tx.oncomplete = () => {
      db.close()
      emitQueueChanged()
      resolve()
    }
    tx.onerror = () => {
      db.close()
      reject(tx.error)
    }
  })
}

export async function clearSyncedDrafts(): Promise<number> {
  const all = await listOfflineDrafts()
  const synced = all.filter((d) => d.status === "synced")
  for (const item of synced) {
    await removeOfflineDraft(item.operation_uuid)
  }
  return synced.length
}

function filesToStoredBlobs(files: File[]): OfflineStoredFile[] {
  return files.map((f) => ({
    name: f.name,
    type: f.type || "application/octet-stream",
    size: f.size,
    blob: f,
  }))
}

export async function enqueueOfflineTicket(
  payload: CreateTicketPayload,
  files: File[],
  reason?: string
): Promise<OfflineDraftRecord> {
  const now = new Date().toISOString()
  const rec: OfflineDraftRecord = {
    operation_uuid: payload.operation_uuid,
    kind: "create_ticket",
    status: "pending",
    label: `Nueva OT (${payload.priority || "P2"}): ${payload.title}`,
    subtitle: `${payload.manufacturer || ""} ${payload.model || ""} · ${payload.site || ""}`.trim(),
    ticket_payload: payload,
    files: filesToStoredBlobs(files),
    attempts: 0,
    last_error: reason,
    created_at: now,
    updated_at: now,
  }
  return putRecord(rec)
}

export async function enqueueOfflineIntervention(
  payload: OfflineInterventionDraftPayload,
  files: File[],
  reason?: string
): Promise<OfflineDraftRecord> {
  const now = new Date().toISOString()
  const rec: OfflineDraftRecord = {
    operation_uuid: payload.operation_uuid,
    kind: "create_intervention",
    status: "pending",
    label: `Avance (${payload.type}) en ${payload.ticket_code || `OT #${payload.ticket_id}`}`,
    subtitle: payload.description.slice(0, 90),
    intervention_payload: payload,
    files: filesToStoredBlobs(files),
    attempts: 0,
    last_error: reason,
    created_at: now,
    updated_at: now,
  }
  return putRecord(rec)
}

async function syncSingleRecord(
  token: string,
  rec: OfflineDraftRecord
): Promise<OfflineDraftRecord> {
  const now = new Date().toISOString()
  const syncingRec: OfflineDraftRecord = {
    ...rec,
    status: "syncing",
    attempts: (rec.attempts || 0) + 1,
    updated_at: now,
  }
  await putRecord(syncingRec)

  try {
    if (rec.kind === "create_ticket" && rec.ticket_payload) {
      const res = await createTicket(token, rec.ticket_payload)
      // Subir archivos binarios guardados en IndexedDB solo si no fue replay con archivos ya cargados
      if (rec.files.length > 0 && !res.idempotent_replay) {
        for (const sf of rec.files) {
          const fileObj = new File([sf.blob], sf.name, { type: sf.type })
          await uploadAttachment(token, fileObj, {
            work_order_id: res.data.id,
            asset_id: res.data.asset_id || undefined,
          })
        }
      }
      const done: OfflineDraftRecord = {
        ...syncingRec,
        status: "synced",
        last_error: undefined,
        server_work_order_id: res.data.id,
        server_work_order_code: res.data.code,
        idempotent_replay: res.idempotent_replay,
        updated_at: new Date().toISOString(),
        synced_at: new Date().toISOString(),
      }
      return putRecord(done)
    }

    if (rec.kind === "create_intervention" && rec.intervention_payload) {
      const ivp = rec.intervention_payload
      const uploadedIds: string[] = []
      if (rec.files.length > 0) {
        for (const sf of rec.files) {
          const fileObj = new File([sf.blob], sf.name, { type: sf.type })
          const up = await uploadAttachment(token, fileObj, {
            work_order_id: ivp.ticket_id,
            asset_id: ivp.asset_id || undefined,
          })
          uploadedIds.push(up.data.id)
        }
      }
      const res = await createIntervention(token, ivp.ticket_id, {
        operation_uuid: ivp.operation_uuid,
        type: ivp.type,
        description: ivp.description,
        result: ivp.result,
        next_action: ivp.next_action,
        next_due_at: ivp.next_due_at,
        evidence_justification: ivp.evidence_justification,
        attachment_ids: uploadedIds.length > 0 ? uploadedIds : undefined,
        new_status: ivp.new_status,
      })
      const done: OfflineDraftRecord = {
        ...syncingRec,
        status: "synced",
        last_error: undefined,
        server_work_order_id: res.work_order.id,
        server_work_order_code: res.work_order.code,
        idempotent_replay: Boolean(res.idempotent_replay),
        updated_at: new Date().toISOString(),
        synced_at: new Date().toISOString(),
      }
      return putRecord(done)
    }

    throw new Error("Tipo de borrador offline no soportado")
  } catch (err: unknown) {
    const eObj = err as Error & { status?: number }
    const isConflict = eObj?.status === 409
    const isOfflineErr = isNetworkFailureError(err)
    const failed: OfflineDraftRecord = {
      ...syncingRec,
      status: isConflict ? "conflict" : isOfflineErr ? "pending" : "error",
      last_error:
        eObj?.message ||
        (isOfflineErr ? "Sin conexión; permanecerá en cola local" : "Error sincronizando con servidor"),
      updated_at: new Date().toISOString(),
    }
    return putRecord(failed)
  }
}

export async function retryOfflineDraft(
  token: string,
  operationUUID: string
): Promise<OfflineDraftRecord | null> {
  const rec = await getOfflineDraft(operationUUID)
  if (!rec || rec.status === "synced") return rec
  return syncSingleRecord(token, rec)
}

export async function syncOfflineQueue(
  token: string
): Promise<{ attempted: number; synced: number; failed: number; conflicts: number }> {
  if (syncInFlight) {
    return { attempted: 0, synced: 0, failed: 0, conflicts: 0 }
  }
  if (typeof navigator !== "undefined" && navigator.onLine === false) {
    return { attempted: 0, synced: 0, failed: 0, conflicts: 0 }
  }
  syncInFlight = true
  let attempted = 0
  let synced = 0
  let failed = 0
  let conflicts = 0
  try {
    const all = await listOfflineDrafts()
    const targets = all.filter((d) => d.status === "pending" || d.status === "error")
    // Sincronizar en orden cronológico (más antiguo primero)
    targets.sort((a, b) => (a.created_at > b.created_at ? 1 : -1))
    for (const item of targets) {
      attempted++
      const res = await syncSingleRecord(token, item)
      if (res.status === "synced") synced++
      else if (res.status === "conflict") conflicts++
      else failed++
    }
  } finally {
    syncInFlight = false
  }
  return { attempted, synced, failed, conflicts }
}

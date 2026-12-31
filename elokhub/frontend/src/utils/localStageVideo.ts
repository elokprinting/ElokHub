// Origin-scoped IndexedDB store for instant, zero-lag local stage videos.
// Both /operator and /stage?screen=1 on the same laptop share this storage,
// playing large videos (160MB+) directly from SSD with zero Wi-Fi/server lag.

const DB_NAME = 'elokhub_local_stage_videos_v1'
const STORE_NAME = 'videos'
const DB_VERSION = 1

export interface LocalStageVideoMeta {
  localId: string
  url: string // "local-video://<localId>"
  title: string
  originalName: string
  mimeType: string
  fileSize: number
  durationSec: number
  createdAt: number
}

interface StoredLocalVideoRecord extends LocalStageVideoMeta {
  blob: Blob
}

function openDB(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    if (typeof indexedDB === 'undefined') {
      reject(new Error('Browser tidak mendukung penyimpanan lokal IndexedDB'))
      return
    }
    const req = indexedDB.open(DB_NAME, DB_VERSION)
    req.onupgradeneeded = () => {
      const db = req.result
      if (!db.objectStoreNames.contains(STORE_NAME)) {
        db.createObjectStore(STORE_NAME, { keyPath: 'localId' })
      }
    }
    req.onsuccess = () => resolve(req.result)
    req.onerror = () => reject(req.error || new Error('Gagal membuka database video lokal'))
  })
}

export function isLocalVideoUrl(url?: string | null): boolean {
  return Boolean(url && url.startsWith('local-video://'))
}

export function extractLocalVideoId(url: string): string {
  return url.replace(/^local-video:\/\//, '').trim()
}

export async function saveLocalStageVideo(
  file: File,
  title: string,
  durationSec: number
): Promise<LocalStageVideoMeta> {
  const db = await openDB()
  const localId = `${Date.now()}_${Math.random().toString(36).slice(2, 8)}`
  const record: StoredLocalVideoRecord = {
    localId,
    url: `local-video://${localId}`,
    title: title.trim() || file.name.replace(/\.[^.]+$/, ''),
    originalName: file.name,
    mimeType: file.type || 'video/mp4',
    fileSize: file.size,
    durationSec: Number.isFinite(durationSec) && durationSec > 0 ? durationSec : 0,
    createdAt: Date.now(),
    blob: file,
  }
  await new Promise<void>((resolve, reject) => {
    const tx = db.transaction(STORE_NAME, 'readwrite')
    tx.objectStore(STORE_NAME).put(record)
    tx.oncomplete = () => resolve()
    tx.onerror = () => reject(tx.error || new Error('Gagal menyimpan video lokal'))
  })
  db.close()
  const { blob: _ignored, ...meta } = record
  return meta
}

export async function listLocalStageVideos(): Promise<LocalStageVideoMeta[]> {
  try {
    const db = await openDB()
    const items = await new Promise<LocalStageVideoMeta[]>((resolve, reject) => {
      const tx = db.transaction(STORE_NAME, 'readonly')
      const req = tx.objectStore(STORE_NAME).getAll()
      req.onsuccess = () => {
        const raw = (req.result || []) as StoredLocalVideoRecord[]
        const metas: LocalStageVideoMeta[] = raw
          .map(({ blob: _b, ...meta }) => meta)
          .sort((a, b) => b.createdAt - a.createdAt)
        resolve(metas)
      }
      req.onerror = () => reject(req.error)
    })
    db.close()
    return items
  } catch {
    return []
  }
}

export async function getLocalStageVideoBlob(urlOrId: string): Promise<Blob | null> {
  try {
    const localId = isLocalVideoUrl(urlOrId) ? extractLocalVideoId(urlOrId) : urlOrId
    if (!localId) return null
    const db = await openDB()
    const blob = await new Promise<Blob | null>((resolve, reject) => {
      const tx = db.transaction(STORE_NAME, 'readonly')
      const req = tx.objectStore(STORE_NAME).get(localId)
      req.onsuccess = () => {
        const rec = req.result as StoredLocalVideoRecord | undefined
        resolve(rec?.blob || null)
      }
      req.onerror = () => reject(req.error)
    })
    db.close()
    return blob
  } catch {
    return null
  }
}

export async function deleteLocalStageVideo(localId: string): Promise<void> {
  const db = await openDB()
  await new Promise<void>((resolve, reject) => {
    const tx = db.transaction(STORE_NAME, 'readwrite')
    tx.objectStore(STORE_NAME).delete(localId)
    tx.oncomplete = () => resolve()
    tx.onerror = () => reject(tx.error || new Error('Gagal menghapus video lokal'))
  })
  db.close()
}

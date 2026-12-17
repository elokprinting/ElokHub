import type { APIResponse } from '../types/elok'

/** Error thrown by apiRequest; `status` is the HTTP status (0 = network failure). */
export class ApiError extends Error {
  status: number
  constructor(message: string, status: number) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

export async function apiRequest<T>(
  url: string,
  options: RequestInit = {},
  adminToken?: string
): Promise<APIResponse<T>> {
  const headers = new Headers(options.headers || {})
  if (!(options.body instanceof FormData) && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }
  if (adminToken) {
    headers.set('Authorization', `Bearer ${adminToken}`)
  }

  let resp: Response
  try {
    resp = await fetch(url, {
      cache: 'no-store',
      ...options,
      headers,
      credentials: 'include',
    })
  } catch {
    throw new ApiError('Koneksi terputus. Periksa jaringan lalu coba lagi.', 0)
  }

  const data = (await resp.json().catch(() => ({
    success: false,
    message: `HTTP ${resp.status}`,
    data: null,
  }))) as APIResponse<T>

  if (resp.status === 401 && adminToken && typeof window !== 'undefined') {
    window.dispatchEvent(new CustomEvent('elokhub:unauthorized', { detail: data.message }))
  }

  if (!resp.ok || !data.success) {
    throw new ApiError(data.message || `Request failed (${resp.status})`, resp.status)
  }
  return data
}

import type { APIResponse } from '../types/elok'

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

  const resp = await fetch(url, {
    cache: 'no-store',
    ...options,
    headers,
    credentials: 'include',
  })

  const data = (await resp.json().catch(() => ({
    success: false,
    message: `HTTP ${resp.status}`,
    data: null,
  }))) as APIResponse<T>

  if (resp.status === 401 && adminToken && typeof window !== 'undefined') {
    window.dispatchEvent(new CustomEvent('elokhub:unauthorized', { detail: data.message }))
  }

  if (!resp.ok || !data.success) {
    throw new Error(data.message || `Request failed (${resp.status})`)
  }
  return data
}

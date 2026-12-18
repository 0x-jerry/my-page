import type { Bookmark, BookmarkFile, BookmarkInput, BookmarksResponse, ConfigResponse } from './types'

export class ApiError extends Error {
  status: number
  code?: string

  constructor(status: number, message: string, code?: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) return error.message
  if (error instanceof Error) return error.message
  return 'Unexpected error'
}

type AuthHooks = {
  getToken: () => string | null
  onUnauthorized: () => void
}

let hooks: AuthHooks = {
  getToken: () => null,
  onUnauthorized: () => {},
}

export function configureAuth(next: AuthHooks) {
  hooks = next
}

async function errorBody(res: Response): Promise<{ message: string; code?: string }> {
  let message = `HTTP ${res.status}`
  let code: string | undefined
  try {
    const data: unknown = await res.json()
    if (data && typeof data === 'object') {
      const body = data as { error?: unknown; code?: unknown }
      if (typeof body.error === 'string') message = body.error
      if (typeof body.code === 'string') code = body.code
    }
  } catch {
    // Fall back to the status text when the body is not JSON.
  }
  return { message, code }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = {}
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  const token = hooks.getToken()
  if (token) headers.Authorization = `Bearer ${token}`

  const res = await fetch(path, {
    method,
    headers,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  })

  if (res.status === 401) {
    hooks.onUnauthorized()
    throw new ApiError(401, 'unauthorized', 'unauthorized')
  }

  if (!res.ok) {
    const detail = await errorBody(res)
    throw new ApiError(res.status, detail.message, detail.code)
  }

  if (res.status === 204) return undefined as T
  return (await res.json()) as T
}

export function getConfig() {
  return request<ConfigResponse>('GET', '/api/config')
}

export function checkAuth() {
  return request<void>('GET', '/api/auth/check')
}

export function listBookmarks() {
  return request<BookmarksResponse>('GET', '/api/bookmarks')
}

export function createBookmark(input: BookmarkInput) {
  return request<Bookmark>('POST', '/api/bookmarks', input)
}

export function updateBookmark(id: string, input: BookmarkInput) {
  return request<Bookmark>('PUT', `/api/bookmarks/${encodeURIComponent(id)}`, input)
}

export function deleteBookmark(id: string) {
  return request<void>('DELETE', `/api/bookmarks/${encodeURIComponent(id)}`)
}

export function swapBookmarkOrder(sourceId: string, targetId: string) {
  return request<void>('PUT', '/api/bookmarks/order', { source_id: sourceId, target_id: targetId })
}

export function importBookmarks(file: BookmarkFile) {
  return request<BookmarksResponse>('POST', '/api/bookmarks/import', file)
}

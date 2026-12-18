import { afterEach, describe, expect, it, vi } from 'vitest'
import {
  ApiError,
  checkAuth,
  configureAuth,
  createBookmark,
  deleteBookmark,
  getConfig,
  listBookmarks,
  updateBookmark,
} from '../src/api'
import type { Bookmark } from '../src/types'

const bookmark: Bookmark = {
  id: 'abc',
  title: 'Example',
  url: 'https://example.com/',
  description: '',
  group: 'Reading',
  order: 1,
  created_at: '2025-01-01T00:00:00Z',
  updated_at: '2025-01-01T00:00:00Z',
}

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

afterEach(() => {
  vi.unstubAllGlobals()
  configureAuth({ getToken: () => null, onUnauthorized: () => {} })
})

describe('api client', () => {
  it('lists bookmarks with the configured token', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ bookmarks: [bookmark] }))
    vi.stubGlobal('fetch', fetchMock)
    configureAuth({ getToken: () => 'secret', onUnauthorized: () => {} })

    const result = await listBookmarks()

    expect(result.bookmarks).toEqual([bookmark])
    expect(fetchMock).toHaveBeenCalledWith('/api/bookmarks', {
      method: 'GET',
      headers: { Authorization: 'Bearer secret' },
      body: undefined,
    })
  })

  it('creates a bookmark as JSON', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(bookmark, 201))
    vi.stubGlobal('fetch', fetchMock)
    configureAuth({ getToken: () => 'secret', onUnauthorized: () => {} })

    const input = { title: 'Example', url: 'https://example.com/', description: '', group: 'Reading' }
    const result = await createBookmark(input)

    expect(result).toEqual(bookmark)
    expect(fetchMock).toHaveBeenCalledWith('/api/bookmarks', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: 'Bearer secret' },
      body: JSON.stringify(input),
    })
  })

  it('updates and deletes bookmarks', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(jsonResponse(bookmark))
      .mockResolvedValueOnce(new Response(null, { status: 204 }))
    vi.stubGlobal('fetch', fetchMock)
    configureAuth({ getToken: () => 'secret', onUnauthorized: () => {} })

    const input = { title: 'Updated', url: 'https://example.com/', description: '', group: '' }
    await updateBookmark('abc', input)
    await deleteBookmark('abc')

    expect(fetchMock).toHaveBeenNthCalledWith(1, '/api/bookmarks/abc', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json', Authorization: 'Bearer secret' },
      body: JSON.stringify(input),
    })
    expect(fetchMock).toHaveBeenNthCalledWith(2, '/api/bookmarks/abc', {
      method: 'DELETE',
      headers: { Authorization: 'Bearer secret' },
      body: undefined,
    })
  })

  it('maps error responses to ApiError', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(jsonResponse({ error: 'url: must use http or https', code: 'validation_failed' }, 400)),
    )

    await expect(createBookmark({ title: 'A', url: 'javascript:1', description: '', group: '' })).rejects.toMatchObject({
      status: 400,
      code: 'validation_failed',
      message: 'url: must use http or https',
    })
  })

  it('calls onUnauthorized on 401', async () => {
    const onUnauthorized = vi.fn()
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({ error: 'unauthorized', code: 'unauthorized' }, 401)))
    configureAuth({ getToken: () => 'bad', onUnauthorized })

    const error = await checkAuth().catch((err: unknown) => err)
    expect(error).toBeInstanceOf(ApiError)
    expect((error as ApiError).status).toBe(401)
    expect(onUnauthorized).toHaveBeenCalledOnce()
  })

  it('handles config and no-content auth check', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(jsonResponse({ auth_required: true }))
      .mockResolvedValueOnce(new Response(null, { status: 204 }))
    vi.stubGlobal('fetch', fetchMock)

    expect(await getConfig()).toEqual({ auth_required: true })
    expect(await checkAuth()).toBeUndefined()
  })
})

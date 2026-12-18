import { onScopeDispose, reactive } from 'vue'
import {
  checkAuth,
  configureAuth,
  createBookmark,
  deleteBookmark,
  errorMessage,
  getConfig,
  importBookmarks as apiImportBookmarks,
  listBookmarks,
  swapBookmarkOrder,
  updateBookmark,
} from '../api'
import { swapBookmarkOrders } from '../helpers/bookmarks'
import type { Bookmark, BookmarkFile, BookmarkInput } from '../types'

const TOKEN_KEY = 'my-page-token'

function readToken(): string | null {
  try {
    return typeof sessionStorage === 'undefined' ? null : sessionStorage.getItem(TOKEN_KEY)
  } catch {
    return null
  }
}

function writeToken(token: string) {
  try {
    sessionStorage.setItem(TOKEN_KEY, token)
  } catch {
    return
  }
}

function clearToken() {
  try {
    sessionStorage.removeItem(TOKEN_KEY)
  } catch {
    return
  }
}

export function useBookmarks() {
  const state = reactive({
    bookmarks: [] as Bookmark[],
    authRequired: true,
    loading: true,
    loadError: '',
    unlocked: false,
    authNotice: '',
  })

  configureAuth({
    getToken: readToken,
    onUnauthorized: () => {
      const wasUnlocked = state.unlocked
      clearToken()
      state.unlocked = false
      if (wasUnlocked) state.authNotice = 'Session expired. Unlock to edit again.'
    },
  })

  onScopeDispose(() => {
    configureAuth({ getToken: () => null, onUnauthorized: () => {} })
  })

  async function load() {
    state.loading = true
    state.loadError = ''
    try {
      const [config, data] = await Promise.all([getConfig(), listBookmarks()])
      state.authRequired = config.auth_required
      state.bookmarks = data.bookmarks
      if (!config.auth_required) {
        clearToken()
        state.unlocked = true
        state.authNotice = ''
        return
      }
      if (readToken()) {
        try {
          await checkAuth()
          state.unlocked = true
          state.authNotice = ''
        } catch {
          state.unlocked = false
        }
      } else {
        state.unlocked = false
      }
    } catch (error) {
      state.loadError = errorMessage(error)
    } finally {
      state.loading = false
    }
  }

  async function unlock(token: string) {
    const value = token.trim()
    if (!value) throw new Error('Token is required.')
    writeToken(value)
    try {
      await checkAuth()
      state.unlocked = true
      state.authNotice = ''
    } catch (error) {
      clearToken()
      state.unlocked = false
      throw error
    }
  }

  function lock() {
    clearToken()
    state.unlocked = false
    state.authNotice = ''
  }

  async function create(input: BookmarkInput) {
    const created = await createBookmark(input)
    state.bookmarks = [...state.bookmarks, created]
    return created
  }

  async function update(id: string, input: BookmarkInput) {
    const updated = await updateBookmark(id, input)
    state.bookmarks = state.bookmarks.map((bookmark) => (bookmark.id === updated.id ? updated : bookmark))
    return updated
  }

  async function remove(id: string) {
    await deleteBookmark(id)
    state.bookmarks = state.bookmarks.filter((bookmark) => bookmark.id !== id)
  }

  async function swapOrder(sourceId: string, targetId: string) {
    const previous = state.bookmarks
    state.bookmarks = swapBookmarkOrders(previous, sourceId, targetId)
    try {
      await swapBookmarkOrder(sourceId, targetId)
    } catch (error) {
      state.bookmarks = previous
      throw error
    }
  }

  async function importFile(file: BookmarkFile) {
    const data = await apiImportBookmarks(file)
    state.bookmarks = data.bookmarks
  }

  return { state, load, unlock, lock, create, update, remove, swapOrder, importFile }
}

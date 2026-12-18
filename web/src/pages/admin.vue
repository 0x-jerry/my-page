<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { ApiError, errorMessage } from '../api'
import BookmarkCard from '../components/BookmarkCard.vue'
import BookmarkFormModal from '../components/BookmarkFormModal.vue'
import ConfirmDialog from '../components/ConfirmDialog.vue'
import SearchBar from '../components/SearchBar.vue'
import ThemeToggle from '../components/ThemeToggle.vue'
import ToastStack from '../components/ToastStack.vue'
import { useBookmarks } from '../composables/useBookmarks'
import { useToast } from '../composables/useToast'
import {
  activeGroupFilterKey,
  filterBookmarks,
  filterByGroup,
  groupChips,
  parseBookmarkFile,
  serializeBookmarkFile,
} from '../helpers/bookmarks'
import type { GroupFilter } from '../helpers/bookmarks'
import type { Bookmark, BookmarkFile, BookmarkInput } from '../types'

const bookmarks = useBookmarks()
const state = bookmarks.state
const toast = useToast()
const importInput = ref<HTMLInputElement | null>(null)

const ui = reactive({
  query: '',
  filter: { type: 'all' } as GroupFilter,
  token: '',
  showToken: false,
  loginBusy: false,
  loginError: '',
  formOpen: false,
  editing: null as Bookmark | null,
  formSaving: false,
  formError: '',
  deleteTarget: null as Bookmark | null,
  deleteBusy: false,
  deleteError: '',
  dragId: null as string | null,
  dragOverId: null as string | null,
  reorderBusy: false,
  importData: null as BookmarkFile | null,
  importBusy: false,
  importError: '',
})

const filtered = computed(() =>
  filterByGroup(filterBookmarks(state.bookmarks, ui.query), ui.filter),
)
const chips = computed(() => groupChips(state.bookmarks))
const activeChipKey = computed(() => activeGroupFilterKey(ui.filter))
const total = computed(() => state.bookmarks.length)
const canEdit = computed(() => state.editable && state.unlocked)
const isEmpty = computed(() => canEdit.value && total.value === 0)
const noMatches = computed(
  () => canEdit.value && total.value > 0 && filtered.value.length === 0,
)
const hasActiveFilter = computed(
  () => ui.query.trim() !== '' || ui.filter.type !== 'all',
)
const groupNames = computed(() =>
  [...new Set(state.bookmarks.map((bookmark) => bookmark.group.trim()).filter(Boolean))].sort(
    (a, b) => a.localeCompare(b, undefined, { sensitivity: 'base' }),
  ),
)
const deleteMessage = computed(() =>
  ui.deleteTarget
    ? `Remove “${ui.deleteTarget.title}” from the page? This cannot be undone.`
    : '',
)
const importMessage = computed(() => {
  if (!ui.importData) return ''
  const current = total.value
  const incoming = ui.importData.bookmarks.length
  return `Replace all ${current} ${current === 1 ? 'bookmark' : 'bookmarks'} with ${incoming} imported ${incoming === 1 ? 'bookmark' : 'bookmarks'}?`
})
const subtitle = computed(() => {
  if (state.loading || state.loadError) return 'Manage your bookmarks'
  if (!canEdit.value) return `${total.value} ${total.value === 1 ? 'bookmark' : 'bookmarks'}`
  return `${total.value} ${total.value === 1 ? 'bookmark' : 'bookmarks'} · unlocked`
})

function authErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 401) return 'Invalid token.'
    if (error.status === 403) return 'Editing is disabled on this server.'
  }
  return errorMessage(error)
}

async function submitLogin() {
  const value = ui.token.trim()
  if (!value) {
    ui.loginError = 'Token is required.'
    return
  }
  ui.loginBusy = true
  ui.loginError = ''
  try {
    await bookmarks.unlock(value)
    ui.token = ''
    ui.showToken = false
    toast.push('Editing unlocked', 'info')
  } catch (error) {
    ui.loginError = authErrorMessage(error)
  } finally {
    ui.loginBusy = false
  }
}

function lock() {
  bookmarks.lock()
  ui.token = ''
  ui.loginError = ''
  toast.push('Editing locked', 'info')
}

function openAdd() {
  ui.editing = null
  ui.formError = ''
  ui.formOpen = true
}

function openEdit(bookmark: Bookmark) {
  ui.editing = bookmark
  ui.formError = ''
  ui.formOpen = true
}

function closeForm() {
  if (!ui.formSaving) ui.formOpen = false
}

async function submitForm(input: BookmarkInput) {
  const editing = ui.editing
  ui.formSaving = true
  ui.formError = ''
  try {
    if (editing) {
      await bookmarks.update(editing.id, input)
      toast.push('Bookmark updated')
    } else {
      await bookmarks.create(input)
      toast.push('Bookmark added')
    }
    ui.formOpen = false
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      ui.formOpen = false
    } else {
      ui.formError = errorMessage(error)
    }
  } finally {
    ui.formSaving = false
  }
}

function openDelete(bookmark: Bookmark) {
  ui.deleteTarget = bookmark
  ui.deleteError = ''
}

function closeDelete() {
  if (!ui.deleteBusy) ui.deleteTarget = null
}

async function confirmDelete() {
  const target = ui.deleteTarget
  if (!target) return
  ui.deleteBusy = true
  ui.deleteError = ''
  try {
    await bookmarks.remove(target.id)
    ui.deleteTarget = null
    toast.push('Bookmark removed', 'info')
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      ui.deleteTarget = null
    } else {
      ui.deleteError = errorMessage(error)
    }
  } finally {
    ui.deleteBusy = false
  }
}

function canDropOn(bookmark: Bookmark): boolean {
  const draggedId = ui.dragId
  if (!draggedId || draggedId === bookmark.id) return false
  return state.bookmarks.some((item) => item.id === draggedId)
}

function onDragStart(event: DragEvent, bookmark: Bookmark) {
  if (ui.reorderBusy) {
    event.preventDefault()
    return
  }
  ui.dragId = bookmark.id
  ui.dragOverId = null
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = 'move'
    event.dataTransfer.setData('text/plain', bookmark.id)
  }
}

function onDragOver(event: DragEvent, bookmark: Bookmark) {
  if (!canDropOn(bookmark)) return
  event.preventDefault()
  if (event.dataTransfer) event.dataTransfer.dropEffect = 'move'
  ui.dragOverId = bookmark.id
}

function onDragLeave(event: DragEvent, bookmark: Bookmark) {
  const next = event.relatedTarget
  if (next instanceof Node && (event.currentTarget as HTMLElement | null)?.contains(next)) return
  if (ui.dragOverId === bookmark.id) ui.dragOverId = null
}

async function onDrop(event: DragEvent, target: Bookmark) {
  event.preventDefault()
  const draggedId = ui.dragId
  ui.dragId = null
  ui.dragOverId = null
  if (!draggedId || draggedId === target.id || ui.reorderBusy) return
  if (!state.bookmarks.some((bookmark) => bookmark.id === draggedId)) return
  ui.reorderBusy = true
  try {
    await bookmarks.swapOrder(draggedId, target.id)
    toast.push('Order updated', 'info')
  } catch (error) {
    if (!(error instanceof ApiError && error.status === 401)) {
      toast.push(errorMessage(error), 'error')
    }
  } finally {
    ui.reorderBusy = false
  }
}

function onDragEnd() {
  ui.dragId = null
  ui.dragOverId = null
}

function exportBookmarks() {
  const blob = new Blob([serializeBookmarkFile(state.bookmarks)], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = 'bookmarks.json'
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}

function pickImport() {
  if (!ui.importBusy) importInput.value?.click()
}

async function onImportFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  try {
    ui.importData = parseBookmarkFile(await file.text())
    ui.importError = ''
  } catch (error) {
    toast.push(errorMessage(error), 'error')
  }
}

function closeImport() {
  if (ui.importBusy) return
  ui.importData = null
  ui.importError = ''
}

async function confirmImport() {
  const data = ui.importData
  if (!data) return
  ui.importBusy = true
  ui.importError = ''
  try {
    await bookmarks.importFile(data)
    ui.importData = null
    toast.push(`Imported ${data.bookmarks.length} ${data.bookmarks.length === 1 ? 'bookmark' : 'bookmarks'}`)
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      ui.importData = null
    } else {
      ui.importError = errorMessage(error)
    }
  } finally {
    ui.importBusy = false
  }
}

function selectChip(filter: GroupFilter) {
  ui.filter = filter
}

function clearSearch() {
  ui.query = ''
}

function clearFilters() {
  ui.query = ''
  ui.filter = { type: 'all' }
}

onMounted(() => {
  void bookmarks.load()
})
</script>

<template>
  <main class="page">
    <header class="topbar">
      <RouterLink class="brand" to="/" aria-label="Back to My Page">
        <img src="/favicon.svg" alt="" width="34" height="34" />
        <span class="brand-name">My Page</span>
      </RouterLink>
      <div class="topbar-actions">
        <ThemeToggle />
        <RouterLink class="btn btn-ghost btn-small" to="/">View page</RouterLink>
        <template v-if="canEdit">
          <button type="button" class="btn btn-small" @click="exportBookmarks">Export</button>
          <button type="button" class="btn btn-small" :disabled="ui.importBusy" @click="pickImport">Import</button>
          <button type="button" class="btn btn-primary btn-small" @click="openAdd">
            <svg viewBox="0 0 24 24" width="15" height="15" aria-hidden="true">
              <path d="M12 5v14M5 12h14" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
            </svg>
            Add bookmark
          </button>
          <button type="button" class="btn btn-small" @click="lock">Lock</button>
        </template>
      </div>
    </header>

    <section class="page-head">
      <h1>Manage bookmarks</h1>
      <p class="subtitle">{{ subtitle }}</p>
    </section>

    <p v-if="state.authNotice" class="banner banner-warning" role="status">{{ state.authNotice }}</p>

    <div v-if="state.loading" class="bookmark-grid" aria-label="Loading bookmarks" aria-busy="true">
      <div v-for="n in 6" :key="n" class="bookmark-card skeleton-card">
        <div class="skeleton skeleton-tile"></div>
        <div class="skeleton-lines">
          <div class="skeleton skeleton-line skeleton-line-lg"></div>
          <div class="skeleton skeleton-line skeleton-line-sm"></div>
        </div>
      </div>
    </div>

    <div v-else-if="state.loadError" class="banner banner-error" role="alert">
      <span>{{ state.loadError }}</span>
      <button type="button" class="btn btn-small" @click="bookmarks.load()">Retry</button>
    </div>

    <div v-else-if="!state.editable" class="empty-state">
      <span class="empty-icon" aria-hidden="true">
        <svg viewBox="0 0 24 24" width="24" height="24">
          <rect x="5" y="10.5" width="14" height="9.5" rx="2" fill="none" stroke="currentColor" stroke-width="1.7" />
          <path d="M8.5 10.5V8a3.5 3.5 0 0 1 7 0v2.5" fill="none" stroke="currentColor" stroke-width="1.7" />
        </svg>
      </span>
      <p class="empty-title">Editing is disabled</p>
      <p class="empty-text">Set MY_PAGE_TOKEN on the server to enable the admin page.</p>
      <RouterLink class="btn" to="/">View page</RouterLink>
    </div>

    <section v-else-if="!state.unlocked" class="login-panel" aria-labelledby="admin-login-title">
      <span class="login-icon" aria-hidden="true">
        <svg viewBox="0 0 24 24" width="22" height="22">
          <rect x="5" y="10.5" width="14" height="9.5" rx="2" fill="none" stroke="currentColor" stroke-width="1.7" />
          <path d="M8.5 10.5V8a3.5 3.5 0 0 1 7 0v2.5" fill="none" stroke="currentColor" stroke-width="1.7" />
          <circle cx="12" cy="15.2" r="1.2" fill="currentColor" />
        </svg>
      </span>
      <h2 id="admin-login-title" class="dialog-title">Unlock editing</h2>
      <p class="dialog-text">Enter the edit token to manage bookmarks. It stays in this tab only.</p>
      <form class="login-form" @submit.prevent="submitLogin">
        <label class="field">
          <span>Token</span>
          <div class="input-group">
            <input
              v-model="ui.token"
              :type="ui.showToken ? 'text' : 'password'"
              autocomplete="current-password"
              autofocus
              placeholder="Edit token"
              :disabled="ui.loginBusy"
            />
            <button
              type="button"
              class="input-group-btn"
              :aria-label="ui.showToken ? 'Hide token' : 'Show token'"
              @click="ui.showToken = !ui.showToken"
            >
              {{ ui.showToken ? 'Hide' : 'Show' }}
            </button>
          </div>
        </label>
        <p v-if="ui.loginError" class="form-error" role="alert">{{ ui.loginError }}</p>
        <button type="submit" class="btn btn-primary btn-block" :disabled="ui.loginBusy">
          {{ ui.loginBusy ? 'Checking…' : 'Unlock' }}
        </button>
      </form>
    </section>

    <template v-else>
      <section class="toolbar" aria-label="Search">
        <SearchBar v-model="ui.query" placeholder="Search bookmarks…" @clear="clearSearch" />
        <p v-if="hasActiveFilter" class="search-summary">
          {{ filtered.length }} of {{ total }} {{ total === 1 ? 'bookmark' : 'bookmarks' }}
        </p>
      </section>

      <nav v-if="chips.length > 0" class="chip-row" aria-label="Groups">
        <button
          v-for="chip in chips"
          :key="chip.key"
          type="button"
          class="chip"
          :class="{ 'is-active': activeChipKey === chip.key }"
          :aria-pressed="activeChipKey === chip.key"
          @click="selectChip(chip.filter)"
        >
          {{ chip.label }}
          <span class="chip-count">{{ chip.count }}</span>
        </button>
      </nav>

      <div v-if="isEmpty" class="empty-state">
        <span class="empty-icon" aria-hidden="true">
          <svg viewBox="0 0 24 24" width="24" height="24">
            <path d="M12 5v14M5 12h14" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
          </svg>
        </span>
        <p class="empty-title">No bookmarks yet</p>
        <p class="empty-text">Add the first link to the page.</p>
        <button type="button" class="btn btn-primary" @click="openAdd">Add bookmark</button>
      </div>

      <div v-else-if="noMatches" class="empty-state">
        <span class="empty-icon" aria-hidden="true">
          <svg viewBox="0 0 24 24" width="24" height="24">
            <circle cx="11" cy="11" r="6.5" fill="none" stroke="currentColor" stroke-width="1.7" />
            <path d="m16 16 4.2 4.2" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" />
          </svg>
        </span>
        <p class="empty-title">No matches</p>
        <p class="empty-text">
          <template v-if="ui.query.trim()">Nothing matches “{{ ui.query.trim() }}”.</template>
          <template v-else>No bookmarks in this group.</template>
        </p>
        <button v-if="hasActiveFilter" type="button" class="btn" @click="clearFilters">
          Clear filters
        </button>
      </div>

      <div v-else class="bookmark-grid">
        <BookmarkCard
          v-for="(bookmark, index) in filtered"
          :key="bookmark.id"
          :bookmark="bookmark"
          :query="ui.query"
          :index="index"
          :editable="true"
          :class="{
            'is-dragging': ui.dragId === bookmark.id,
            'is-drag-over': ui.dragOverId === bookmark.id,
          }"
          :draggable="!ui.reorderBusy"
          @dragstart="onDragStart($event, bookmark)"
          @dragover="onDragOver($event, bookmark)"
          @dragleave="onDragLeave($event, bookmark)"
          @drop="onDrop($event, bookmark)"
          @dragend="onDragEnd"
          @edit="openEdit"
          @delete="openDelete"
        />
      </div>
    </template>

    <footer class="footer">
      <span>My Page</span>
      <span class="footer-dot" aria-hidden="true">·</span>
      <RouterLink class="footer-link" to="/">Back to page</RouterLink>
    </footer>

    <BookmarkFormModal
      :open="ui.formOpen"
      :bookmark="ui.editing"
      :saving="ui.formSaving"
      :error="ui.formError"
      :groups="groupNames"
      @close="closeForm"
      @submit="submitForm"
    />
    <input
      ref="importInput"
      type="file"
      accept="application/json,.json"
      hidden
      @change="onImportFileChange"
    />
    <ConfirmDialog
      :open="ui.deleteTarget !== null"
      title="Delete bookmark"
      :message="deleteMessage"
      :busy="ui.deleteBusy"
      :error="ui.deleteError"
      @cancel="closeDelete"
      @confirm="confirmDelete"
    />
    <ConfirmDialog
      :open="ui.importData !== null"
      title="Import bookmarks"
      :message="importMessage"
      :busy="ui.importBusy"
      :error="ui.importError"
      confirm-label="Import"
      busy-label="Importing…"
      @cancel="closeImport"
      @confirm="confirmImport"
    />
    <ToastStack :items="toast.state.items" @dismiss="toast.dismiss" />
  </main>
</template>

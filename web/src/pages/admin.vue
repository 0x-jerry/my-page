<script setup lang="ts">
import { computed, onMounted, reactive } from 'vue'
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
import { filterBookmarks, groupBookmarks } from '../helpers/bookmarks'
import type { Bookmark, BookmarkInput } from '../types'

const bookmarks = useBookmarks()
const state = bookmarks.state
const toast = useToast()

const ui = reactive({
  query: '',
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
})

const filtered = computed(() => filterBookmarks(state.bookmarks, ui.query))
const groups = computed(() => groupBookmarks(filtered.value))
const total = computed(() => state.bookmarks.length)
const canEdit = computed(() => state.editable && state.unlocked)
const isEmpty = computed(() => canEdit.value && total.value === 0)
const noMatches = computed(
  () => canEdit.value && total.value > 0 && filtered.value.length === 0,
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

function clearSearch() {
  ui.query = ''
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
        <p v-if="ui.query.trim()" class="search-summary">
          {{ filtered.length }} of {{ total }} {{ total === 1 ? 'bookmark' : 'bookmarks' }}
        </p>
      </section>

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
        <p class="empty-text">Nothing matches “{{ ui.query.trim() }}”.</p>
        <button type="button" class="btn" @click="clearSearch">Clear search</button>
      </div>

      <template v-else>
        <section v-for="group in groups" :key="group.name || '__ungrouped'" class="bookmark-group">
          <div v-if="group.name" class="group-head">
            <h2 class="group-title">{{ group.name }}</h2>
            <span class="group-count">{{ group.bookmarks.length }}</span>
          </div>
          <div class="bookmark-grid">
            <BookmarkCard
              v-for="(bookmark, index) in group.bookmarks"
              :key="bookmark.id"
              :bookmark="bookmark"
              :query="ui.query"
              :index="index"
              :editable="true"
              @edit="openEdit"
              @delete="openDelete"
            />
          </div>
        </section>
      </template>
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
    <ConfirmDialog
      :open="ui.deleteTarget !== null"
      title="Delete bookmark"
      :message="deleteMessage"
      :busy="ui.deleteBusy"
      :error="ui.deleteError"
      @cancel="closeDelete"
      @confirm="confirmDelete"
    />
    <ToastStack :items="toast.state.items" @dismiss="toast.dismiss" />
  </main>
</template>

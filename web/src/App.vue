<script setup lang="ts">
import { computed, onMounted, reactive } from 'vue'
import { ApiError, errorMessage } from './api'
import BookmarkCard from './components/BookmarkCard.vue'
import BookmarkFormModal from './components/BookmarkFormModal.vue'
import ConfirmDialog from './components/ConfirmDialog.vue'
import UnlockDialog from './components/UnlockDialog.vue'
import { useBookmarks } from './composables/useBookmarks'
import { filterBookmarks, groupBookmarks } from './helpers/bookmarks'
import type { Bookmark, BookmarkInput } from './types'

const bookmarks = useBookmarks()
const state = bookmarks.state

const ui = reactive({
  query: '',
  formOpen: false,
  editing: null as Bookmark | null,
  formSaving: false,
  formError: '',
  deleteTarget: null as Bookmark | null,
  deleteBusy: false,
  deleteError: '',
  unlockOpen: false,
  unlockBusy: false,
  unlockError: '',
})

const filtered = computed(() => filterBookmarks(state.bookmarks, ui.query))
const groups = computed(() => groupBookmarks(filtered.value))
const total = computed(() => state.bookmarks.length)
const canEdit = computed(() => state.editable && state.unlocked)
const showUnlock = computed(() => state.editable && !state.unlocked)
const isEmpty = computed(() => !state.loading && !state.loadError && total.value === 0)
const noMatches = computed(
  () => !state.loading && !state.loadError && total.value > 0 && filtered.value.length === 0,
)
const deleteMessage = computed(() =>
  ui.deleteTarget
    ? `Remove “${ui.deleteTarget.title}” from the page? This cannot be undone.`
    : '',
)

function authErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 401) return 'Invalid token.'
    if (error.status === 403) return 'Editing is disabled on this server.'
  }
  return errorMessage(error)
}

function openUnlock() {
  ui.unlockError = ''
  ui.unlockOpen = true
}

function closeUnlock() {
  if (!ui.unlockBusy) ui.unlockOpen = false
}

async function submitUnlock(token: string) {
  ui.unlockBusy = true
  ui.unlockError = ''
  try {
    await bookmarks.unlock(token)
    ui.unlockOpen = false
  } catch (error) {
    ui.unlockError = authErrorMessage(error)
  } finally {
    ui.unlockBusy = false
  }
}

function lock() {
  bookmarks.lock()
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
  ui.formSaving = true
  ui.formError = ''
  try {
    if (ui.editing) await bookmarks.update(ui.editing.id, input)
    else await bookmarks.create(input)
    ui.formOpen = false
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      ui.formOpen = false
      ui.unlockError = 'Session expired. Enter the token to continue.'
      ui.unlockOpen = true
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
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      ui.deleteTarget = null
      ui.unlockError = 'Session expired. Enter the token to continue.'
      ui.unlockOpen = true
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
      <div class="brand">
        <img src="/favicon.svg" alt="" width="40" height="40" />
        <div>
          <h1>My Page</h1>
          <p class="subtitle">{{ total }} {{ total === 1 ? 'bookmark' : 'bookmarks' }}</p>
        </div>
      </div>
      <div class="topbar-actions">
        <span v-if="!state.editable" class="badge">Read-only</span>
        <button v-if="showUnlock" type="button" class="btn" @click="openUnlock">Unlock to edit</button>
        <template v-if="canEdit">
          <button type="button" class="btn btn-primary" @click="openAdd">Add bookmark</button>
          <button type="button" class="btn" @click="lock">Lock</button>
        </template>
      </div>
    </header>

    <p v-if="state.authNotice" class="banner banner-warning" role="status">{{ state.authNotice }}</p>

    <section class="toolbar" aria-label="Search">
      <input
        v-model="ui.query"
        class="search-input"
        type="search"
        placeholder="Search bookmarks"
        aria-label="Search bookmarks"
      />
    </section>

    <p v-if="state.loading" class="state-message">Loading bookmarks…</p>

    <div v-else-if="state.loadError" class="banner banner-error" role="alert">
      <span>{{ state.loadError }}</span>
      <button type="button" class="btn btn-small" @click="bookmarks.load()">Retry</button>
    </div>

    <template v-else>
      <div v-if="isEmpty" class="empty-state">
        <p class="empty-title">No bookmarks yet</p>
        <p v-if="!state.editable" class="empty-text">This page is read-only.</p>
        <template v-else-if="!state.unlocked">
          <p class="empty-text">Unlock editing to add the first bookmark.</p>
          <button type="button" class="btn btn-primary" @click="openUnlock">Unlock to edit</button>
        </template>
        <button v-else type="button" class="btn btn-primary" @click="openAdd">Add bookmark</button>
      </div>

      <div v-else-if="noMatches" class="empty-state">
        <p class="empty-title">No matches</p>
        <p class="empty-text">Nothing matches “{{ ui.query }}”.</p>
        <button type="button" class="btn" @click="clearSearch">Clear search</button>
      </div>

      <template v-else>
        <section v-for="group in groups" :key="group.name || '__ungrouped'" class="bookmark-group">
          <h2 v-if="group.name" class="group-title">{{ group.name }}</h2>
          <div class="bookmark-grid">
            <BookmarkCard
              v-for="bookmark in group.bookmarks"
              :key="bookmark.id"
              :bookmark="bookmark"
              :editable="canEdit"
              @edit="openEdit"
              @delete="openDelete"
            />
          </div>
        </section>
      </template>
    </template>

    <footer class="footer">my-page</footer>

    <BookmarkFormModal
      :open="ui.formOpen"
      :bookmark="ui.editing"
      :saving="ui.formSaving"
      :error="ui.formError"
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
    <UnlockDialog
      :open="ui.unlockOpen"
      :busy="ui.unlockBusy"
      :error="ui.unlockError"
      @close="closeUnlock"
      @submit="submitUnlock"
    />
  </main>
</template>

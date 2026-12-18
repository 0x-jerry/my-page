<script setup lang="ts">
import { computed, onMounted, reactive } from 'vue'
import { RouterLink } from 'vue-router'
import { errorMessage, listBookmarks } from '../api'
import BookmarkCard from '../components/BookmarkCard.vue'
import { filterBookmarks, groupBookmarks } from '../helpers/bookmarks'
import type { Bookmark } from '../types'

const state = reactive({
  bookmarks: [] as Bookmark[],
  loading: true,
  error: '',
  query: '',
})

const filtered = computed(() => filterBookmarks(state.bookmarks, state.query))
const groups = computed(() => groupBookmarks(filtered.value))
const total = computed(() => state.bookmarks.length)
const isEmpty = computed(() => !state.loading && !state.error && total.value === 0)
const noMatches = computed(
  () => !state.loading && !state.error && total.value > 0 && filtered.value.length === 0,
)

async function load() {
  state.loading = true
  state.error = ''
  try {
    const data = await listBookmarks()
    state.bookmarks = data.bookmarks
  } catch (error) {
    state.error = errorMessage(error)
  } finally {
    state.loading = false
  }
}

function clearSearch() {
  state.query = ''
}

onMounted(() => {
  void load()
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
    </header>

    <section class="toolbar" aria-label="Search">
      <input
        v-model="state.query"
        class="search-input"
        type="search"
        placeholder="Search bookmarks"
        aria-label="Search bookmarks"
      />
    </section>

    <p v-if="state.loading" class="state-message">Loading bookmarks…</p>

    <div v-else-if="state.error" class="banner banner-error" role="alert">
      <span>{{ state.error }}</span>
      <button type="button" class="btn btn-small" @click="load">Retry</button>
    </div>

    <template v-else>
      <div v-if="isEmpty" class="empty-state">
        <p class="empty-title">No bookmarks yet</p>
        <p class="empty-text">No links have been added to this page.</p>
      </div>

      <div v-else-if="noMatches" class="empty-state">
        <p class="empty-title">No matches</p>
        <p class="empty-text">Nothing matches “{{ state.query }}”.</p>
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
              :editable="false"
            />
          </div>
        </section>
      </template>
    </template>

    <footer class="footer">
      <span>my-page</span>
      <RouterLink class="footer-link" to="/admin">Admin</RouterLink>
    </footer>
  </main>
</template>

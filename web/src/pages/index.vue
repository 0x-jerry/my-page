<script setup lang="ts">
import { computed, onMounted, reactive } from 'vue'
import { RouterLink } from 'vue-router'
import { errorMessage, listBookmarks } from '../api'
import BookmarkCard from '../components/BookmarkCard.vue'
import SearchBar from '../components/SearchBar.vue'
import ThemeToggle from '../components/ThemeToggle.vue'
import { filterBookmarks, groupBookmarks } from '../helpers/bookmarks'
import type { Bookmark } from '../types'

type GroupFilter = { type: 'all' } | { type: 'ungrouped' } | { type: 'group'; name: string }

const state = reactive({
  bookmarks: [] as Bookmark[],
  loading: true,
  error: '',
  query: '',
  filter: { type: 'all' } as GroupFilter,
})

const allGroups = computed(() => groupBookmarks(state.bookmarks))
const filtered = computed(() => {
  const matched = filterBookmarks(state.bookmarks, state.query)
  const filter = state.filter
  if (filter.type === 'all') return matched
  if (filter.type === 'ungrouped') return matched.filter((b) => !b.group.trim())
  return matched.filter((b) => b.group.trim() === filter.name)
})
const groups = computed(() => groupBookmarks(filtered.value))
const total = computed(() => state.bookmarks.length)
const groupCount = computed(() => allGroups.value.filter((group) => group.name).length)
const isEmpty = computed(() => !state.loading && !state.error && total.value === 0)
const noMatches = computed(
  () => !state.loading && !state.error && total.value > 0 && filtered.value.length === 0,
)
const hasActiveFilter = computed(
  () => state.query.trim() !== '' || state.filter.type !== 'all',
)
const greeting = computed(() => {
  const hour = new Date().getHours()
  if (hour < 12) return 'Good morning'
  if (hour < 18) return 'Good afternoon'
  return 'Good evening'
})
const subtitle = computed(() => {
  if (state.loading || state.error) return 'Your personal bookmark shelf'
  if (total.value === 0) return 'Nothing saved yet'
  const links = `${total.value} ${total.value === 1 ? 'bookmark' : 'bookmarks'}`
  return groupCount.value > 0 ? `${links} · ${groupCount.value} ${groupCount.value === 1 ? 'group' : 'groups'}` : links
})
const chips = computed(() => {
  if (allGroups.value.length <= 1 && (allGroups.value[0]?.name ?? '') === '') return []
  const list = [
    { key: 'all', label: 'All', count: total.value, filter: { type: 'all' } as GroupFilter },
    ...allGroups.value.map((group) => ({
      key: group.name ? `group:${group.name}` : 'ungrouped',
      label: group.name || 'Ungrouped',
      count: group.bookmarks.length,
      filter: (group.name
        ? { type: 'group', name: group.name }
        : { type: 'ungrouped' }) as GroupFilter,
    })),
  ]
  return list
})
const activeChipKey = computed(() => {
  if (state.filter.type === 'all') return 'all'
  if (state.filter.type === 'ungrouped') return 'ungrouped'
  return `group:${state.filter.name}`
})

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

function clearFilters() {
  state.query = ''
  state.filter = { type: 'all' }
}

function selectChip(filter: GroupFilter) {
  state.filter = filter
}

onMounted(() => {
  void load()
})
</script>

<template>
  <main class="page">
    <header class="topbar">
      <RouterLink class="brand" to="/" aria-label="My Page home">
        <img src="/favicon.svg" alt="" width="34" height="34" />
        <span class="brand-name">My Page</span>
      </RouterLink>
      <div class="topbar-actions">
        <ThemeToggle />
        <RouterLink class="btn btn-ghost btn-small" to="/admin">Admin</RouterLink>
      </div>
    </header>

    <section class="hero">
      <p class="eyebrow">Bookmarks</p>
      <h1>{{ greeting }}</h1>
      <p class="subtitle">{{ subtitle }}</p>
      <div class="hero-search">
        <SearchBar v-model="state.query" placeholder="Search title, URL, description…" @clear="clearSearch" />
      </div>
    </section>

    <nav v-if="!state.loading && !state.error && chips.length > 0" class="chip-row" aria-label="Groups">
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

    <div v-if="state.loading" class="bookmark-grid" aria-label="Loading bookmarks" aria-busy="true">
      <div v-for="n in 6" :key="n" class="bookmark-card skeleton-card">
        <div class="skeleton skeleton-tile"></div>
        <div class="skeleton-lines">
          <div class="skeleton skeleton-line skeleton-line-lg"></div>
          <div class="skeleton skeleton-line skeleton-line-sm"></div>
        </div>
      </div>
    </div>

    <div v-else-if="state.error" class="banner banner-error" role="alert">
      <span>{{ state.error }}</span>
      <button type="button" class="btn btn-small" @click="load">Retry</button>
    </div>

    <template v-else>
      <div v-if="isEmpty" class="empty-state">
        <span class="empty-icon" aria-hidden="true">
          <svg viewBox="0 0 24 24" width="24" height="24">
            <path
              d="M6 4h12a1 1 0 0 1 1 1v15l-7-4-7 4V5a1 1 0 0 1 1-1Z"
              fill="none"
              stroke="currentColor"
              stroke-width="1.6"
              stroke-linejoin="round"
            />
          </svg>
        </span>
        <p class="empty-title">No bookmarks yet</p>
        <p class="empty-text">Open the admin page to add the first link.</p>
        <RouterLink class="btn" to="/admin">Go to admin</RouterLink>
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
          <template v-if="state.query.trim()">Nothing matches “{{ state.query.trim() }}”.</template>
          <template v-else>No bookmarks in this group.</template>
        </p>
        <button v-if="hasActiveFilter" type="button" class="btn" @click="clearFilters">Clear filters</button>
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
              :query="state.query"
              :index="index"
              :editable="false"
            />
          </div>
        </section>
      </template>
    </template>

    <footer class="footer">
      <span>My Page</span>
      <span class="footer-dot" aria-hidden="true">·</span>
      <span class="footer-hint">Press <kbd>/</kbd> to search</span>
    </footer>
  </main>
</template>

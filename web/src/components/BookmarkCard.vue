<script setup lang="ts">
import { computed, onScopeDispose, ref } from 'vue'
import {
  bookmarkInitial,
  displayHost,
  highlightSegments,
  hueFromText,
} from '../helpers/bookmarks'
import type { Bookmark } from '../types'

export interface BookmarkCardProps {
  bookmark: Bookmark
  editable: boolean
  query?: string
  index?: number
}

export interface BookmarkCardEmits {
  edit: [bookmark: Bookmark]
  delete: [bookmark: Bookmark]
}

const props = withDefaults(defineProps<BookmarkCardProps>(), { query: '', index: 0 })
const emit = defineEmits<BookmarkCardEmits>()

const host = computed(() => displayHost(props.bookmark.url))
const description = computed(() => props.bookmark.description.trim())
const group = computed(() => props.bookmark.group.trim())
const initial = computed(() => bookmarkInitial(props.bookmark.title))
const titleParts = computed(() => highlightSegments(props.bookmark.title, props.query))
const descriptionParts = computed(() => highlightSegments(description.value, props.query))
const cardStyle = computed(() => ({
  '--tile-hue': hueFromText(host.value),
  '--stagger': Math.min(props.index, 12),
}))

const copied = ref(false)
let copyTimer: ReturnType<typeof setTimeout> | null = null

async function copyLink() {
  try {
    await navigator.clipboard.writeText(props.bookmark.url)
  } catch {
    return
  }
  copied.value = true
  if (copyTimer) clearTimeout(copyTimer)
  copyTimer = setTimeout(() => {
    copied.value = false
    copyTimer = null
  }, 1600)
}

onScopeDispose(() => {
  if (copyTimer) clearTimeout(copyTimer)
})
</script>

<template>
  <article class="bookmark-card" :style="cardStyle">
    <div class="bookmark-top">
      <span class="bookmark-tile" aria-hidden="true">{{ initial }}</span>
      <div class="bookmark-meta">
        <a
          class="bookmark-title"
          :href="bookmark.url"
          target="_blank"
          rel="noopener noreferrer"
          :draggable="editable ? false : undefined"
        >
          <span class="bookmark-title-text">
            <template v-for="(part, i) in titleParts" :key="i">
              <mark v-if="part.match" class="hl">{{ part.text }}</mark>
              <template v-else>{{ part.text }}</template>
            </template>
          </span>
          <svg class="bookmark-arrow" viewBox="0 0 24 24" width="15" height="15" aria-hidden="true">
            <path
              d="M8 16 16 8M9 8h7v7"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            />
          </svg>
        </a>
        <p class="bookmark-host">
          <span class="bookmark-order">#{{ bookmark.order }}</span>
          <span>{{ host }}</span>
        </p>
      </div>
      <button
        type="button"
        class="icon-btn copy-btn"
        :class="{ 'is-copied': copied }"
        :aria-label="copied ? 'Link copied' : 'Copy link'"
        :title="copied ? 'Copied!' : 'Copy link'"
        @click="copyLink"
      >
        <svg v-if="copied" viewBox="0 0 24 24" width="16" height="16" aria-hidden="true">
          <path
            d="m5 12.5 4.5 4.5L19 7.5"
            fill="none"
            stroke="currentColor"
            stroke-width="2.2"
            stroke-linecap="round"
            stroke-linejoin="round"
          />
        </svg>
        <svg v-else viewBox="0 0 24 24" width="16" height="16" aria-hidden="true">
          <rect x="9" y="9" width="10" height="10" rx="2" fill="none" stroke="currentColor" stroke-width="1.7" />
          <path
            d="M15 9V7a2 2 0 0 0-2-2H7a2 2 0 0 0-2 2v6a2 2 0 0 0 2 2h2"
            fill="none"
            stroke="currentColor"
            stroke-width="1.7"
          />
        </svg>
      </button>
    </div>

    <p v-if="description" class="bookmark-description">
      <template v-for="(part, i) in descriptionParts" :key="i">
        <mark v-if="part.match" class="hl">{{ part.text }}</mark>
        <template v-else>{{ part.text }}</template>
      </template>
    </p>

    <div v-if="group || editable" class="bookmark-foot">
      <span v-if="group" class="badge">{{ group }}</span>
      <div v-if="editable" class="bookmark-actions">
        <button type="button" class="btn btn-small" @click="emit('edit', bookmark)">Edit</button>
        <button type="button" class="btn btn-small btn-danger-ghost" @click="emit('delete', bookmark)">
          Delete
        </button>
      </div>
    </div>
  </article>
</template>

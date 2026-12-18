<script setup lang="ts">
import { computed } from 'vue'
import { displayHost } from '../helpers/bookmarks'
import type { Bookmark } from '../types'

interface BookmarkCardProps {
  bookmark: Bookmark
  editable: boolean
}

interface BookmarkCardEmits {
  edit: [bookmark: Bookmark]
  delete: [bookmark: Bookmark]
}

const props = defineProps<BookmarkCardProps>()
const emit = defineEmits<BookmarkCardEmits>()

const host = computed(() => displayHost(props.bookmark.url))
const description = computed(() => props.bookmark.description.trim())
const group = computed(() => props.bookmark.group.trim())
</script>

<template>
  <article class="bookmark-card">
    <div class="bookmark-head">
      <a class="bookmark-title" :href="bookmark.url" target="_blank" rel="noopener noreferrer">
        {{ bookmark.title }}
      </a>
      <span v-if="group" class="badge">{{ group }}</span>
    </div>
    <p class="bookmark-host">{{ host }}</p>
    <p v-if="description" class="bookmark-description">{{ description }}</p>
    <div v-if="editable" class="bookmark-actions">
      <button type="button" class="btn btn-small" @click="emit('edit', bookmark)">Edit</button>
      <button type="button" class="btn btn-small btn-danger" @click="emit('delete', bookmark)">Delete</button>
    </div>
  </article>
</template>

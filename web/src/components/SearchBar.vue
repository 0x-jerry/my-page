<script setup lang="ts">
import { onScopeDispose, ref } from 'vue'

export interface SearchBarProps {
  placeholder?: string
}

export interface SearchBarEmits {
  clear: []
}

withDefaults(defineProps<SearchBarProps>(), { placeholder: 'Search bookmarks' })
const emit = defineEmits<SearchBarEmits>()

const model = defineModel<string>({ default: '' })
const input = ref<HTMLInputElement | null>(null)

function isTyping(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  return target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.isContentEditable
}

function onKeydown(event: KeyboardEvent) {
  if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
    event.preventDefault()
    input.value?.focus()
    input.value?.select()
    return
  }
  if (event.key === '/' && !isTyping(event.target) && !event.metaKey && !event.ctrlKey && !event.altKey) {
    event.preventDefault()
    input.value?.focus()
  }
}

function onInputKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    if (model.value) emit('clear')
    input.value?.blur()
  }
}

window.addEventListener('keydown', onKeydown)
onScopeDispose(() => {
  window.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <div class="searchbar">
    <svg class="searchbar-icon" viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
      <circle cx="11" cy="11" r="6.5" fill="none" stroke="currentColor" stroke-width="1.8" />
      <path d="m16 16 4.2 4.2" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
    </svg>
    <input
      ref="input"
      v-model="model"
      class="searchbar-input"
      type="search"
      :placeholder="placeholder"
      aria-label="Search bookmarks"
      autocomplete="off"
      spellcheck="false"
      @keydown="onInputKeydown"
    />
    <button v-if="model" type="button" class="searchbar-clear" aria-label="Clear search" @click="emit('clear')">
      <svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true">
        <path d="M6 6l12 12M18 6 6 18" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
      </svg>
    </button>
    <kbd v-else class="searchbar-kbd" aria-hidden="true">/</kbd>
  </div>
</template>

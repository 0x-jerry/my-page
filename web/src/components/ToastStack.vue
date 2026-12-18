<script setup lang="ts">
import type { Toast } from '../composables/useToast'

export interface ToastStackProps {
  items: readonly Toast[]
}

export interface ToastStackEmits {
  dismiss: [id: number]
}

defineProps<ToastStackProps>()
const emit = defineEmits<ToastStackEmits>()
</script>

<template>
  <div class="toast-stack" role="status" aria-live="polite">
    <TransitionGroup name="toast">
      <div v-for="item in items" :key="item.id" class="toast" :class="`toast-${item.tone}`">
        <span class="toast-dot" aria-hidden="true"></span>
        <span class="toast-text">{{ item.message }}</span>
        <button type="button" class="toast-close" aria-label="Dismiss" @click="emit('dismiss', item.id)">
          <svg viewBox="0 0 24 24" width="14" height="14" aria-hidden="true">
            <path d="M6 6l12 12M18 6 6 18" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
          </svg>
        </button>
      </div>
    </TransitionGroup>
  </div>
</template>

<script setup lang="ts">
import { useTheme } from '../composables/useTheme'

export interface ThemeToggleProps {}

defineProps<ThemeToggleProps>()

const { state, toggle } = useTheme()
</script>

<template>
  <button
    type="button"
    class="icon-btn theme-toggle"
    :aria-label="state.theme === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'"
    :title="state.theme === 'dark' ? 'Light theme' : 'Dark theme'"
    @click="toggle"
  >
    <svg v-if="state.theme === 'dark'" viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
      <circle cx="12" cy="12" r="4.2" fill="none" stroke="currentColor" stroke-width="1.8" />
      <path
        d="M12 2.5v2.2M12 19.3v2.2M2.5 12h2.2M19.3 12h2.2M5.3 5.3l1.6 1.6M17.1 17.1l1.6 1.6M18.7 5.3l-1.6 1.6M6.9 17.1l-1.6 1.6"
        stroke="currentColor"
        stroke-width="1.8"
        stroke-linecap="round"
      />
    </svg>
    <svg v-else viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
      <path
        d="M20.5 14.2A8.6 8.6 0 0 1 9.8 3.5a8.6 8.6 0 1 0 10.7 10.7Z"
        fill="none"
        stroke="currentColor"
        stroke-width="1.8"
        stroke-linejoin="round"
      />
    </svg>
  </button>
</template>

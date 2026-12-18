<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'

interface UnlockDialogProps {
  open: boolean
  busy: boolean
  error: string
}

interface UnlockDialogEmits {
  close: []
  submit: [token: string]
}

const props = defineProps<UnlockDialogProps>()
const emit = defineEmits<UnlockDialogEmits>()

const dialog = ref<HTMLDialogElement | null>(null)
const token = ref('')
const localError = ref('')

const shownError = computed(() => props.error || localError.value)

function syncDialog() {
  const el = dialog.value
  if (!el) return
  if (props.open) {
    if (!el.open) el.showModal()
  } else if (el.open) {
    el.close()
  }
}

function close() {
  if (props.busy) return
  emit('close')
}

function submit() {
  const value = token.value.trim()
  if (!value) {
    localError.value = 'Token is required.'
    return
  }
  localError.value = ''
  emit('submit', value)
}

watch(
  () => props.open,
  (open) => {
    if (open) {
      token.value = ''
      localError.value = ''
    }
    syncDialog()
  },
  { immediate: true },
)

onMounted(syncDialog)
</script>

<template>
  <dialog ref="dialog" class="dialog dialog-small" aria-labelledby="unlock-title" @cancel.prevent="close" @click.self="close">
    <form class="dialog-body" @submit.prevent="submit">
      <h2 id="unlock-title" class="dialog-title">Unlock editing</h2>
      <p class="dialog-text">Enter the edit token to add, change, or remove bookmarks.</p>
      <label class="field">
        <span>Token</span>
        <input v-model="token" type="password" autocomplete="current-password" autofocus :disabled="props.busy" />
      </label>
      <p v-if="shownError" class="form-error" role="alert">{{ shownError }}</p>
      <div class="dialog-actions">
        <button type="button" class="btn" :disabled="props.busy" @click="close">Cancel</button>
        <button type="submit" class="btn btn-primary" :disabled="props.busy">
          {{ props.busy ? 'Checking…' : 'Unlock' }}
        </button>
      </div>
    </form>
  </dialog>
</template>

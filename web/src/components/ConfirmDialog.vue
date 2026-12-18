<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'

export interface ConfirmDialogProps {
  open: boolean
  title: string
  message: string
  busy: boolean
  error: string
  confirmLabel?: string
  busyLabel?: string
}

export interface ConfirmDialogEmits {
  cancel: []
  confirm: []
}

const props = withDefaults(defineProps<ConfirmDialogProps>(), {
  confirmLabel: 'Delete',
  busyLabel: 'Deleting…',
})
const emit = defineEmits<ConfirmDialogEmits>()

const dialog = ref<HTMLDialogElement | null>(null)

function syncDialog() {
  const el = dialog.value
  if (!el) return
  if (props.open) {
    if (!el.open) el.showModal()
  } else if (el.open) {
    el.close()
  }
}

function cancel() {
  if (props.busy) return
  emit('cancel')
}

function confirm() {
  if (props.busy) return
  emit('confirm')
}

watch(() => props.open, syncDialog, { immediate: true })
onMounted(syncDialog)
</script>

<template>
  <dialog
    ref="dialog"
    class="dialog dialog-small"
    aria-labelledby="confirm-title"
    @cancel.prevent="cancel"
    @click.self="cancel"
  >
    <div class="dialog-body">
      <span class="confirm-icon" aria-hidden="true">
        <svg viewBox="0 0 24 24" width="20" height="20">
          <path
            d="M4 7h16M9 7V5.5A1.5 1.5 0 0 1 10.5 4h3A1.5 1.5 0 0 1 15 5.5V7m-8 0 .8 11a1.5 1.5 0 0 0 1.5 1.4h5.4a1.5 1.5 0 0 0 1.5-1.4L17 7"
            fill="none"
            stroke="currentColor"
            stroke-width="1.7"
            stroke-linecap="round"
            stroke-linejoin="round"
          />
        </svg>
      </span>
      <h2 id="confirm-title" class="dialog-title">{{ props.title }}</h2>
      <p class="dialog-text">{{ props.message }}</p>
      <p v-if="props.error" class="form-error" role="alert">{{ props.error }}</p>
      <div class="dialog-actions">
        <button type="button" class="btn" :disabled="props.busy" @click="cancel">Cancel</button>
        <button type="button" class="btn btn-danger" :disabled="props.busy" @click="confirm">
          {{ props.busy ? props.busyLabel : props.confirmLabel }}
        </button>
      </div>
    </div>
  </dialog>
</template>

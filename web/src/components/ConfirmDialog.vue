<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'

interface ConfirmDialogProps {
  open: boolean
  title: string
  message: string
  busy: boolean
  error: string
}

interface ConfirmDialogEmits {
  cancel: []
  confirm: []
}

const props = defineProps<ConfirmDialogProps>()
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
      <h2 id="confirm-title" class="dialog-title">{{ props.title }}</h2>
      <p class="dialog-text">{{ props.message }}</p>
      <p v-if="props.error" class="form-error" role="alert">{{ props.error }}</p>
      <div class="dialog-actions">
        <button type="button" class="btn" :disabled="props.busy" @click="cancel">Cancel</button>
        <button type="button" class="btn btn-danger" :disabled="props.busy" @click="confirm">
          {{ props.busy ? 'Deleting…' : 'Delete' }}
        </button>
      </div>
    </div>
  </dialog>
</template>

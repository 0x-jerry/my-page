<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { isHttpUrl } from '../helpers/bookmarks'
import type { Bookmark, BookmarkInput } from '../types'

interface BookmarkFormModalProps {
  open: boolean
  bookmark: Bookmark | null
  saving: boolean
  error: string
}

interface BookmarkFormModalEmits {
  close: []
  submit: [input: BookmarkInput]
}

const props = defineProps<BookmarkFormModalProps>()
const emit = defineEmits<BookmarkFormModalEmits>()

const dialog = ref<HTMLDialogElement | null>(null)
const form = reactive<BookmarkInput>({ title: '', url: '', description: '', group: '' })
const errors = reactive({ title: '', url: '' })

const isEditing = computed(() => props.bookmark !== null)

function resetForm() {
  form.title = props.bookmark?.title ?? ''
  form.url = props.bookmark?.url ?? ''
  form.description = props.bookmark?.description ?? ''
  form.group = props.bookmark?.group ?? ''
  errors.title = ''
  errors.url = ''
}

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
  if (props.saving) return
  emit('close')
}

function handleSubmit() {
  errors.title = form.title.trim() ? '' : 'Title is required.'
  if (!form.url.trim()) errors.url = 'URL is required.'
  else if (!isHttpUrl(form.url)) errors.url = 'Enter an http:// or https:// URL.'
  else errors.url = ''

  if (errors.title || errors.url) return
  emit('submit', {
    title: form.title.trim(),
    url: form.url.trim(),
    description: form.description.trim(),
    group: form.group.trim(),
  })
}

watch(
  () => props.open,
  (open) => {
    if (open) resetForm()
    syncDialog()
  },
  { immediate: true },
)

onMounted(syncDialog)
</script>

<template>
  <dialog
    ref="dialog"
    class="dialog"
    aria-labelledby="bookmark-form-title"
    @cancel.prevent="close"
    @click.self="close"
  >
    <form class="dialog-body" novalidate @submit.prevent="handleSubmit">
      <h2 id="bookmark-form-title" class="dialog-title">{{ isEditing ? 'Edit bookmark' : 'Add bookmark' }}</h2>
      <div class="fields">
        <label class="field">
          <span>Title</span>
          <input v-model="form.title" type="text" maxlength="200" autocomplete="off" :disabled="props.saving" />
          <span v-if="errors.title" class="field-error">{{ errors.title }}</span>
        </label>
        <label class="field">
          <span>URL</span>
          <input
            v-model="form.url"
            type="url"
            placeholder="https://example.com"
            maxlength="2048"
            autocomplete="off"
            :disabled="props.saving"
          />
          <span v-if="errors.url" class="field-error">{{ errors.url }}</span>
        </label>
        <label class="field">
          <span>Description</span>
          <textarea v-model="form.description" rows="3" maxlength="1000" :disabled="props.saving"></textarea>
        </label>
        <label class="field">
          <span>Group</span>
          <input
            v-model="form.group"
            type="text"
            placeholder="Optional"
            maxlength="100"
            autocomplete="off"
            :disabled="props.saving"
          />
        </label>
      </div>
      <p v-if="props.error" class="form-error" role="alert">{{ props.error }}</p>
      <div class="dialog-actions">
        <button type="button" class="btn" :disabled="props.saving" @click="close">Cancel</button>
        <button type="submit" class="btn btn-primary" :disabled="props.saving">
          {{ props.saving ? 'Saving…' : 'Save' }}
        </button>
      </div>
    </form>
  </dialog>
</template>

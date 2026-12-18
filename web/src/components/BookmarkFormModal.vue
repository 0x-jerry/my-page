<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { displayHost, isHttpUrl } from '../helpers/bookmarks'
import type { Bookmark, BookmarkInput } from '../types'

export interface BookmarkFormModalProps {
  open: boolean
  bookmark: Bookmark | null
  saving: boolean
  error: string
  groups: readonly string[]
}

export interface BookmarkFormModalEmits {
  close: []
  submit: [input: BookmarkInput]
}

const props = defineProps<BookmarkFormModalProps>()
const emit = defineEmits<BookmarkFormModalEmits>()

const dialog = ref<HTMLDialogElement | null>(null)
const titleInput = ref<HTMLInputElement | null>(null)
const form = reactive<BookmarkInput>({ title: '', url: '', description: '', group: '' })
const errors = reactive({ title: '', url: '' })

const isEditing = computed(() => props.bookmark !== null)
const urlPreview = computed(() => (isHttpUrl(form.url) ? displayHost(form.url.trim()) : ''))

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
    void nextTick(() => titleInput.value?.focus())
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
      <div class="dialog-head">
        <h2 id="bookmark-form-title" class="dialog-title">
          {{ isEditing ? 'Edit bookmark' : 'Add bookmark' }}
        </h2>
        <p class="dialog-text">
          {{ isEditing ? 'Update the details for this link.' : 'Save a link to your page.' }}
        </p>
      </div>
      <div class="fields">
        <label class="field">
          <span>Title</span>
          <input
            ref="titleInput"
            v-model="form.title"
            type="text"
            maxlength="200"
            autocomplete="off"
            placeholder="A short, memorable name"
            :disabled="props.saving"
          />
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
          <span v-else-if="urlPreview" class="field-hint">Links to {{ urlPreview }}</span>
        </label>
        <label class="field">
          <span>Description <em class="field-optional">optional</em></span>
          <textarea
            v-model="form.description"
            rows="3"
            maxlength="1000"
            placeholder="Why is this worth keeping?"
            :disabled="props.saving"
          ></textarea>
        </label>
        <label class="field">
          <span>Group <em class="field-optional">optional</em></span>
          <input
            v-model="form.group"
            type="text"
            placeholder="e.g. Reading, Work"
            maxlength="100"
            autocomplete="off"
            list="bookmark-group-options"
            :disabled="props.saving"
          />
          <datalist id="bookmark-group-options">
            <option v-for="name in props.groups" :key="name" :value="name"></option>
          </datalist>
        </label>
      </div>
      <p v-if="props.error" class="form-error" role="alert">{{ props.error }}</p>
      <div class="dialog-actions">
        <button type="button" class="btn" :disabled="props.saving" @click="close">Cancel</button>
        <button type="submit" class="btn btn-primary" :disabled="props.saving">
          {{ props.saving ? 'Saving…' : isEditing ? 'Save changes' : 'Add bookmark' }}
        </button>
      </div>
    </form>
  </dialog>
</template>

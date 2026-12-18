import { onScopeDispose, reactive, readonly } from 'vue'

export type ToastTone = 'success' | 'info' | 'error'

export interface Toast {
  id: number
  message: string
  tone: ToastTone
}

export function useToast() {
  const state = reactive({ items: [] as Toast[] })
  const timers = new Set<ReturnType<typeof setTimeout>>()
  let nextId = 1

  function dismiss(id: number) {
    state.items = state.items.filter((item) => item.id !== id)
  }

  function push(message: string, tone: ToastTone = 'success') {
    const id = nextId++
    state.items.push({ id, message, tone })
    const timer = setTimeout(() => {
      timers.delete(timer)
      dismiss(id)
    }, 3200)
    timers.add(timer)
  }

  onScopeDispose(() => {
    for (const timer of timers) clearTimeout(timer)
    timers.clear()
  })

  return { state: readonly(state), push, dismiss }
}

import { onScopeDispose, reactive, readonly } from 'vue'

type Theme = 'light' | 'dark'

const STORAGE_KEY = 'my-page-theme'

function readStored(): Theme | null {
  try {
    const value = localStorage.getItem(STORAGE_KEY)
    return value === 'light' || value === 'dark' ? value : null
  } catch {
    return null
  }
}

function systemTheme(): Theme {
  if (typeof matchMedia === 'undefined') return 'light'
  return matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

export function useTheme() {
  const state = reactive({ theme: (readStored() ?? systemTheme()) as Theme })
  const media = typeof matchMedia === 'undefined' ? null : matchMedia('(prefers-color-scheme: dark)')

  function apply() {
    document.documentElement.dataset.theme = state.theme
  }

  function onSystemChange(event: MediaQueryListEvent) {
    if (readStored()) return
    state.theme = event.matches ? 'dark' : 'light'
    apply()
  }

  media?.addEventListener('change', onSystemChange)
  apply()

  onScopeDispose(() => {
    media?.removeEventListener('change', onSystemChange)
  })

  function toggle() {
    state.theme = state.theme === 'dark' ? 'light' : 'dark'
    try {
      localStorage.setItem(STORAGE_KEY, state.theme)
    } catch {
      // Storage can be unavailable in private mode; the theme still applies for this visit.
    }
    apply()
  }

  return { state: readonly(state), toggle }
}

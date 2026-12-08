// État global de l'interface (runes Svelte 5) : navigation, notifications et thème.

export type Page = 'accueil' | 'ajout' | 'actes' | 'acte' | 'editeur' | 'signatures' | 'parametres' | 'apropos'

export type RouteParams = { acteId?: number; documentId?: number; pjManquantes?: boolean; statut?: string }

export const route = $state<{ page: Page; params: RouteParams }>({ page: 'accueil', params: {} })

export function navigate(page: Page, params: RouteParams = {}) {
  route.page = page
  route.params = params
}

// Notifications éphémères (coin inférieur droit).
export type Toast = { id: number; kind: 'success' | 'error' | 'info'; text: string }
export const toasts = $state<Toast[]>([])
let toastId = 0
export function notify(text: string, kind: Toast['kind'] = 'success') {
  const id = ++toastId
  toasts.push({ id, kind, text })
  setTimeout(() => {
    const i = toasts.findIndex((t) => t.id === id)
    if (i >= 0) toasts.splice(i, 1)
  }, kind === 'error' ? 8000 : 4000)
}

// Thème clair / sombre / système, mémorisé dans le WebView (dossier de
// stockage du logiciel, voir main.go).
export type ThemeChoice = 'light' | 'dark' | 'system'

export const theme = $state<{ choice: ThemeChoice }>({ choice: loadTheme() })

function loadTheme(): ThemeChoice {
  try {
    const v = localStorage.getItem('theme')
    if (v === 'light' || v === 'dark' || v === 'system') return v
  } catch {
    /* stockage indisponible : thème système */
  }
  return 'system'
}

export function setTheme(choice: ThemeChoice) {
  theme.choice = choice
  try {
    localStorage.setItem('theme', choice)
  } catch {
    /* préférence non mémorisée */
  }
  applyTheme()
}

export function applyTheme() {
  const dark =
    theme.choice === 'dark' || (theme.choice === 'system' && window.matchMedia('(prefers-color-scheme: dark)').matches)
  document.documentElement.classList.toggle('dark', dark)
}

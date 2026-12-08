// État global de l'interface (runes Svelte 5) : navigation et thème.

export type Page = 'accueil' | 'ajout' | 'apropos'

export const route = $state<{ page: Page }>({ page: 'accueil' })

export function navigate(page: Page) {
  route.page = page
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

// État global de l'interface (runes Svelte 5) : navigation, notifications et thème.

export type Page =
  | 'accueil'
  | 'ajout'
  | 'pieces'
  | 'actes'
  | 'acte'
  | 'seances'
  | 'dossiers'
  | 'editeur'
  | 'signatures'
  | 'sauvegardes'
  | 'integrite'
  | 'parametres'
  | 'aide'
  | 'apropos'

export type RouteParams = { acteId?: number; documentId?: number; dossierId?: number; pjManquantes?: boolean; statut?: string; aVerser?: boolean; onglet?: string; section?: string; depot?: boolean; archives?: boolean }

export const route = $state<{ page: Page; params: RouteParams }>({ page: 'accueil', params: {} })

export function navigate(page: Page, params: RouteParams = {}) {
  route.page = page
  route.params = params
}

// Liste des actes : filtres en cours, gardés quand on revient sur la liste
// après avoir consulté un acte, et ordre des actes affichés, que la fiche
// d'un acte suit pour passer au précédent ou au suivant.
export type FiltresListe = { annee: string; categorieId: number; statut: string; texte: string; pjManquantes: boolean; archives: boolean }
export const listeActes = $state<{ filtres: FiltresListe | null; ids: number[] }>({ filtres: null, ids: [] })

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

// Confirmation des actions sensibles (retrait, restauration…).
export type ConfirmOptions = {
  title: string
  message: string
  confirmLabel?: string
  danger?: boolean
  /** Mot à saisir pour confirmer (actions irréversibles). */
  typeToConfirm?: string
}
export const confirmState = $state<{ open: boolean; options: ConfirmOptions | null }>({ open: false, options: null })
let confirmResolve: ((ok: boolean) => void) | null = null

export function confirm(options: ConfirmOptions): Promise<boolean> {
  confirmState.options = options
  confirmState.open = true
  return new Promise((resolve) => (confirmResolve = resolve))
}
export function closeConfirm(ok: boolean) {
  confirmState.open = false
  confirmResolve?.(ok)
  confirmResolve = null
}

// Aperçu d'un document (fenêtre ouverte depuis n'importe quelle page).
export const apercu = $state<{ id: number; nom: string }>({ id: 0, nom: '' })
export function ouvrirApercu(id: number, nom: string) {
  apercu.id = id
  apercu.nom = nom
}

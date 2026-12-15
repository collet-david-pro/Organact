<script lang="ts">
  // Structure de l'application : menu latéral, barre supérieure et page courante.
  import { CalendarDays, CircleHelp, Sparkles, DatabaseBackup, DatabaseZap, Download, FilePlus2, Files, FolderKanban, Info, LayoutDashboard, Moon, Paperclip, PenLine, Power, Settings, ShieldCheck, Sun, X } from '@lucide/svelte'
  import type { Component } from 'svelte'
  import { Api } from './lib/api'
  import logo from './assets/logo.svg'
  import Apercu from './lib/components/Apercu.svelte'
  import ConfirmDialog from './lib/components/ConfirmDialog.svelte'
  import Toasts from './lib/components/Toasts.svelte'
  import { navigate, notify, route, setTheme, theme, type Page } from './lib/state.svelte'
  import About from './pages/About.svelte'
  import Accueil from './pages/Accueil.svelte'
  import Acte from './pages/Acte.svelte'
  import Actes from './pages/Actes.svelte'
  import Ajout from './pages/Ajout.svelte'
  import Aide from './pages/Aide.svelte'
  import Dossiers from './pages/Dossiers.svelte'
  import Editeur from './pages/Editeur.svelte'
  import Integrite from './pages/Integrite.svelte'
  import Sauvegardes from './pages/Sauvegardes.svelte'
  import Seances from './pages/Seances.svelte'
  import Parametres from './pages/Parametres.svelte'
  import Pieces from './pages/Pieces.svelte'
  import Signatures from './pages/Signatures.svelte'
  import PremierLancement from './pages/PremierLancement.svelte'
  import Conversion from './pages/Conversion.svelte'
  import { quitterDecouverte } from './lib/decouverte'
  import { demarrerReconnaissance } from './lib/ocr.svelte'

  type NavItem = { page: Page; label: string; icon: Component<{ size?: number; class?: string }> }
  const nav: { title: string; items: NavItem[] }[] = [
    {
      title: '',
      items: [
        { page: 'accueil', label: 'Accueil', icon: LayoutDashboard },
        { page: 'actes', label: 'Actes', icon: Files },
        { page: 'seances', label: 'Séances', icon: CalendarDays },
        { page: 'dossiers', label: 'Dossiers', icon: FolderKanban },
        { page: 'ajout', label: 'Ajouter des actes', icon: FilePlus2 },
        { page: 'pieces', label: 'Rattacher des PJ', icon: Paperclip },
      ],
    },
    {
      title: 'Outils',
      items: [
        { page: 'signatures', label: 'Signatures', icon: PenLine },
        { page: 'sauvegardes', label: 'Sauvegardes', icon: DatabaseBackup },
        { page: 'integrite', label: 'Contrôle du dossier', icon: ShieldCheck },
        { page: 'parametres', label: 'Paramètres', icon: Settings },
        { page: 'aide', label: 'Aide', icon: CircleHelp },
        { page: 'apropos', label: 'À propos', icon: Info },
      ],
    },
  ]

  const pages: Record<Page, Component> = {
    accueil: Accueil,
    ajout: Ajout,
    pieces: Pieces,
    actes: Actes,
    acte: Acte,
    editeur: Editeur,
    signatures: Signatures,
    parametres: Parametres,
    seances: Seances,
    dossiers: Dossiers,
    sauvegardes: Sauvegardes,
    integrite: Integrite,
    aide: Aide,
    apropos: About,
  }
  const CurrentPage = $derived(pages[route.page])

  let version = $state('')
  let erreur = $state('')
  let stockage = $state('')
  let aChoisir = $state(false)
  let aConvertir = $state(0)
  let decouverte = $state(false)
  let installee = $state(false)
  void Api.GetAppInfo().then((info) => {
    version = info.version
    erreur = info.erreur
    stockage = info.stockage
    aChoisir = info.aChoisir
    aConvertir = info.aConvertir
    decouverte = info.decouverte
    installee = info.installee
    // Lecture des documents scannés en arrière-plan, une fois la base ouverte.
    if (!info.erreur && !info.aChoisir && !info.aConvertir) demarrerReconnaissance()
    // Nouvelle version publiée sur GitHub (réglage dans Paramètres › Général).
    void Api.ChercherNouvelleVersion().then((n) => (nouvelle = n))
  })
  let nouvelle = $state<{ version: string; adresse: string } | null>(null)
  // Message laissé avant un rechargement (déplacement des données).
  const message = sessionStorage.getItem('organact-message')
  if (message) {
    sessionStorage.removeItem('organact-message')
    notify(message)
  }

  const isDark = $derived(theme.choice === 'dark' || (theme.choice === 'system' && document.documentElement.classList.contains('dark')))
</script>

<div class="flex h-screen overflow-hidden">
  <aside class="flex w-60 shrink-0 flex-col bg-sidebar text-sidebar-text">
    <div class="flex items-center gap-2.5 px-5 pt-4 pb-3">
      <img src={logo} alt="" class="size-9 shrink-0 rounded-[10px] shadow-sm" />
      <div class="min-w-0 leading-tight">
        <p class="truncate text-[14px] font-semibold text-white">Organ'act</p>
        <p class="truncate text-[11.5px] text-sidebar-text/70">Actes Dém'Act</p>
      </div>
    </div>

    <div class="px-3 pb-3">
      <button class="btn h-10 w-full bg-sidebar-accent text-white shadow-sm hover:bg-sidebar-accent-hover" onclick={() => navigate('ajout')}>
        <FilePlus2 size={17} />Ajouter des actes
      </button>
    </div>

    <nav class="sidebar-nav flex-1 space-y-3 overflow-y-auto px-3 pb-3">
      {#each nav as group}
        <div>
          {#if group.title}<p class="px-3 pb-1 text-[11px] font-semibold tracking-wider text-sidebar-text/50 uppercase">{group.title}</p>{/if}
          {#each group.items as item}
            {@const Icon = item.icon}
            <button
              class="flex h-8 w-full cursor-pointer items-center gap-3 rounded-control px-3 text-[13.5px] transition-colors {route.page === item.page || (item.page === 'actes' && route.page === 'acte')
                ? 'bg-sidebar-active font-medium text-white'
                : 'hover:bg-sidebar-active/60 hover:text-white'}"
              onclick={() => navigate(item.page)}
            >
              <Icon size={17} class={route.page === item.page ? 'text-sidebar-icon' : ''} />
              {item.label}
            </button>
          {/each}
        </div>
      {/each}
    </nav>
    <div class="flex items-center justify-between border-t border-white/5 px-3 py-2.5">
      <span class="px-3 text-[11px] text-sidebar-text/50">Version {version}</span>
      <button class="flex h-8 cursor-pointer items-center gap-2 rounded-control px-3 text-[13px] hover:bg-sidebar-active/60 hover:text-white" onclick={() => Api.Quit()} title="Fermer l'application">
        <Power size={15} />Quitter
      </button>
    </div>
  </aside>

  <div class="flex min-w-0 flex-1 flex-col">
    <header class="flex h-14 shrink-0 items-center gap-3 border-b border-line bg-surface px-6">
      {#if decouverte}
        <div class="flex min-w-0 flex-1 items-center gap-2 text-[13px]">
          <span class="badge badge-warning shrink-0"><Sparkles size={12} />Mode découverte</span>
          <span class="truncate text-muted">Actes fictifs : essayez librement, vos vrais actes ne sont pas touchés.</span>
          <button class="btn btn-secondary btn-sm shrink-0" onclick={quitterDecouverte}>Quitter le mode découverte</button>
        </div>
      {:else}
        <div class="flex-1"></div>
      {/if}
      {#if nouvelle}
        <div class="flex shrink-0 items-center gap-1 rounded-control border border-primary/30 bg-primary-soft pl-3 text-[12.5px]">
          <Download size={14} class="text-primary" />
          <span>Organ'act {nouvelle.version} est disponible.</span>
          <button class="btn btn-ghost btn-sm text-primary" onclick={() => Api.OuvrirNouvelleVersion(nouvelle!.adresse)} title="Ouvrir la page de la version sur GitHub (rien n'est installé automatiquement)">Voir la version</button>
          <button class="btn btn-ghost btn-icon btn-sm" onclick={() => (nouvelle = null)} title="Masquer jusqu'à la prochaine ouverture" aria-label="Masquer"><X size={13} /></button>
        </div>
      {/if}
      <button class="btn btn-ghost btn-icon" onclick={() => setTheme(isDark ? 'light' : 'dark')} title={isDark ? 'Passer en mode clair' : 'Passer en mode sombre'} aria-label="Changer de thème">
        {#if isDark}<Sun size={17} />{:else}<Moon size={17} />{/if}
      </button>
    </header>

    <main class="min-h-0 flex-1 overflow-y-auto">
      <div class="mx-auto max-w-[1400px] px-8 py-7">
        {#if aChoisir}
          <PremierLancement />
        {:else if aConvertir}
          <Conversion {version} {stockage} format={aConvertir} />
        {:else if erreur}
          <div class="card mx-auto mt-10 max-w-2xl p-6">
            <div class="flex items-start gap-3">
              <DatabaseZap size={22} class="mt-0.5 shrink-0 text-danger" />
              <div class="space-y-2 text-[13.5px]">
                <p class="font-semibold">Les données d'Organ'act ne peuvent pas être ouvertes</p>
                <p>{erreur}</p>
                <p class="text-muted">Dossier de stockage : <span class="font-mono">{stockage}</span></p>
                {#if installee}
                  <button class="btn btn-secondary btn-sm" onclick={() => (aChoisir = true)}>Choisir un autre dossier</button>
                {/if}
              </div>
            </div>
          </div>
        {:else}
          {#key route.page + JSON.stringify(route.params)}
            <CurrentPage />
          {/key}
        {/if}
      </div>
    </main>
  </div>
</div>

<Toasts />
<Apercu />
<ConfirmDialog />

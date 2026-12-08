<script lang="ts">
  // Accueil : chiffres clés, actes à afficher, derniers actes rangés et
  // répartition par catégorie.
  import { ChevronRight, FilePlus2, Files, FolderKanban, Lightbulb, Megaphone, Paperclip } from '@lucide/svelte'
  import { Api, dateFr, filtreVide, type ActeResume, type TableauDeBord } from '../lib/api'
  import AffichageDialog from '../lib/components/AffichageDialog.svelte'
  import EmptyState from '../lib/components/EmptyState.svelte'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { navigate, notify } from '../lib/state.svelte'

  let t = $state<TableauDeBord | null>(null)
  let actes = $state<ActeResume[]>([])
  let affichageOuvert = $state(false)

  async function charger() {
    try {
      ;[t, actes] = await Promise.all([Api.GetTableauDeBord(), Api.ListeActes(filtreVide())])
    } catch (e) {
      notify(String(e), 'error')
    }
  }
  void charger()

  const aAfficher = $derived(actes.filter((a) => a.statut === 'affichable'))
  const derniers = $derived(actes.slice(0, 6))
  const anneeCourante = $derived(t?.annees[0] ?? '')
  const parCategorie = $derived.by(() => {
    const n = new Map<string, number>()
    for (const a of actes) if (a.annee === anneeCourante) n.set(a.categorie, (n.get(a.categorie) ?? 0) + 1)
    return [...n.entries()].sort((x, y) => y[1] - x[1])
  })
  const maxCategorie = $derived(Math.max(1, ...parCategorie.map(([, v]) => v)))

  async function marquerAffiches(date: string, mode: string) {
    try {
      await Api.ChangerStatut({ actes: aAfficher.map((a) => a.id), statut: 'affiche', date, mode })
      notify(`${aAfficher.length} acte(s) marqué(s) affiché(s)`)
      await charger()
    } catch (e) {
      notify(String(e), 'error')
    }
  }
</script>

<PageHeader title="Accueil" subtitle="Rangement et suivi des actes administratifs issus de Dém'Act" />

{#if t && t.total === 0}
  <div class="card">
    <EmptyState
      icon={FolderKanban}
      title="Aucun acte pour l'instant"
      text="Déposez les PDF téléchargés depuis Dém'Act : Organ'act reconnaît les actes, les récépissés, les accusés de réception et les bordereaux d'instruction, puis les range par année et par catégorie."
    >
      <button class="btn btn-primary" onclick={() => navigate('ajout')}><FilePlus2 size={16} />Ajouter des actes</button>
    </EmptyState>
  </div>
{:else if t}
  <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
    <button class="card cursor-pointer p-5 text-left hover:border-primary/40" onclick={() => navigate('actes')}>
      <p class="flex items-center gap-2 text-[12.5px] text-muted"><Files size={15} />Actes rangés</p>
      <p class="mt-1 text-[28px] font-semibold">{t.total}</p>
      <p class="text-[12px] text-muted">{t.annees.length} année(s) scolaire(s)</p>
    </button>
    <button class="card cursor-pointer p-5 text-left hover:border-primary/40" onclick={() => navigate('actes', { statut: 'affichable' })}>
      <p class="flex items-center gap-2 text-[12.5px] text-muted"><Megaphone size={15} />À afficher</p>
      <p class="mt-1 text-[28px] font-semibold {t.aAfficher ? 'text-warning' : 'text-success'}">{t.aAfficher}</p>
      <p class="text-[12px] text-muted">affichable(s), pas encore affiché(s)</p>
    </button>
    <button class="card cursor-pointer p-5 text-left hover:border-primary/40" onclick={() => navigate('actes', { statut: 'a_confirmer' })}>
      <p class="flex items-center gap-2 text-[12.5px] text-muted"><Lightbulb size={15} />Statut à confirmer</p>
      <p class="mt-1 text-[28px] font-semibold {t.aConfirmer ? 'text-info' : ''}">{t.aConfirmer}</p>
      <p class="text-[12px] text-muted">proposé d'après les documents</p>
    </button>
    <button class="card cursor-pointer p-5 text-left hover:border-primary/40" onclick={() => navigate('actes', { pjManquantes: true })}>
      <p class="flex items-center gap-2 text-[12.5px] text-muted"><Paperclip size={15} />Pièces jointes à fournir</p>
      <p class="mt-1 text-[28px] font-semibold {t.pjManquantes ? 'text-warning' : 'text-success'}">{t.pjManquantes}</p>
      <p class="text-[12px] text-muted">acte(s) incomplet(s)</p>
    </button>
  </div>

  <div class="mt-4 grid gap-4 lg:grid-cols-3">
    <div class="card lg:col-span-2">
      <div class="flex items-center justify-between gap-3 px-5 pt-4 pb-2">
        <h2 class="section-title flex items-center gap-2"><Megaphone size={16} />À afficher</h2>
        {#if aAfficher.length}
          <button class="btn btn-primary btn-sm" onclick={() => (affichageOuvert = true)}><Megaphone size={14} />Marquer affichés…</button>
        {/if}
      </div>
      {#if aAfficher.length}
        <ul class="divide-y divide-line">
          {#each aAfficher as a (a.id)}
            <li>
              <button class="flex w-full cursor-pointer items-center gap-3 px-5 py-2.5 text-left text-[13px] hover:bg-surface-2" onclick={() => navigate('acte', { acteId: a.id })}>
                <span class="w-16 shrink-0 font-semibold">n° {a.numero}</span>
                <span class="min-w-0 flex-1 truncate">{a.titre || a.objet}</span>
                <span class="text-[12px] text-muted">{a.categorie}</span>
                <ChevronRight size={15} class="text-muted" />
              </button>
            </li>
          {/each}
        </ul>
      {:else}
        <p class="px-5 pb-5 text-[13px] text-muted">Aucun acte en attente d'affichage.</p>
      {/if}

      <h2 class="section-title flex items-center gap-2 border-t border-line px-5 pt-4 pb-2"><Files size={16} />Derniers actes</h2>
      <ul class="divide-y divide-line">
        {#each derniers as a (a.id)}
          <li>
            <button class="flex w-full cursor-pointer items-center gap-3 px-5 py-2.5 text-left text-[13px] hover:bg-surface-2" onclick={() => navigate('acte', { acteId: a.id })}>
              <span class="w-16 shrink-0 font-semibold">n° {a.numero}</span>
              <span class="min-w-0 flex-1 truncate">{a.titre || a.objet}</span>
              <span class="text-[12px] text-muted">{a.seanceDate ? `séance du ${dateFr(a.seanceDate)}` : a.annee}</span>
              <ChevronRight size={15} class="text-muted" />
            </button>
          </li>
        {/each}
      </ul>
    </div>

    <div class="card p-5">
      <h2 class="section-title mb-3">Par catégorie · {anneeCourante}</h2>
      <div class="space-y-2.5">
        {#each parCategorie as [nom, n]}
          <div class="text-[12.5px]">
            <div class="mb-1 flex justify-between"><span>{nom}</span><span class="text-muted">{n}</span></div>
            <div class="h-1.5 overflow-hidden rounded-full bg-surface-2"><div class="h-full rounded-full bg-primary" style="width: {(n / maxCategorie) * 100}%"></div></div>
          </div>
        {/each}
      </div>
    </div>
  </div>
{/if}

<AffichageDialog bind:open={affichageOuvert} nombre={aAfficher.length} onvalider={marquerAffiches} />

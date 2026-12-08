<script lang="ts">
  // Accueil : chiffres clés et raccourcis.
  import { FilePlus2, Files, FolderKanban, Paperclip } from '@lucide/svelte'
  import { Api } from '../lib/api'
  import EmptyState from '../lib/components/EmptyState.svelte'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { navigate, notify } from '../lib/state.svelte'

  let total = $state<number | null>(null)
  let pjManquantes = $state(0)
  let annees = $state<string[]>([])

  void Promise.all([
    Api.ListeActes({ annee: '', categorieId: 0, statut: '', texte: '', pjManquantes: false }),
    Api.ListeActes({ annee: '', categorieId: 0, statut: '', texte: '', pjManquantes: true }),
    Api.GetAnnees(),
  ])
    .then(([tous, manquantes, a]) => {
      total = tous.length
      pjManquantes = manquantes.length
      annees = a
    })
    .catch((e) => notify(String(e), 'error'))
</script>

<PageHeader title="Accueil" subtitle="Rangement et suivi des actes administratifs issus de Dém'Act" />

{#if total === 0}
  <div class="card">
    <EmptyState
      icon={FolderKanban}
      title="Aucun acte pour l'instant"
      text="Déposez les PDF téléchargés depuis Dém'Act : Organ'act reconnaît les actes, les récépissés, les accusés de réception et les bordereaux d'instruction, puis les range par année et par catégorie."
    >
      <button class="btn btn-primary" onclick={() => navigate('ajout')}><FilePlus2 size={16} />Ajouter des actes</button>
    </EmptyState>
  </div>
{:else if total !== null}
  <div class="grid gap-4 md:grid-cols-3">
    <button class="card cursor-pointer p-5 text-left hover:border-primary/40" onclick={() => navigate('actes')}>
      <p class="flex items-center gap-2 text-[12.5px] text-muted"><Files size={15} />Actes rangés</p>
      <p class="mt-1 text-[28px] font-semibold">{total}</p>
      <p class="text-[12px] text-muted">{annees.length} année(s) scolaire(s)</p>
    </button>
    <button class="card cursor-pointer p-5 text-left hover:border-primary/40" onclick={() => navigate('actes', { pjManquantes: true })}>
      <p class="flex items-center gap-2 text-[12.5px] text-muted"><Paperclip size={15} />Pièces jointes à fournir</p>
      <p class="mt-1 text-[28px] font-semibold {pjManquantes ? 'text-warning' : 'text-success'}">{pjManquantes}</p>
      <p class="text-[12px] text-muted">acte(s) incomplet(s)</p>
    </button>
    <button class="card cursor-pointer p-5 text-left hover:border-primary/40" onclick={() => navigate('ajout')}>
      <p class="flex items-center gap-2 text-[12.5px] text-muted"><FilePlus2 size={15} />Ajouter des actes</p>
      <p class="mt-2 text-[13px]">Déposez des PDF ou un dossier entier téléchargé depuis Dém'Act.</p>
    </button>
  </div>
{/if}

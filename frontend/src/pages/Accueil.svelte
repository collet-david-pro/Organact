<script lang="ts">
  // Accueil : chiffres clés et raccourcis vers ce qui demande une action.
  import { FilePlus2, Files, FolderKanban, Lightbulb, Megaphone, Paperclip } from '@lucide/svelte'
  import { Api, type TableauDeBord } from '../lib/api'
  import EmptyState from '../lib/components/EmptyState.svelte'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { navigate, notify } from '../lib/state.svelte'

  let t = $state<TableauDeBord | null>(null)
  void Api.GetTableauDeBord()
    .then((r) => (t = r))
    .catch((e) => notify(String(e), 'error'))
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
{/if}

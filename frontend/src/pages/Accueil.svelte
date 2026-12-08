<script lang="ts">
  // Accueil : en attendant la base de données, invite à ajouter des actes.
  import { FilePlus2, FolderKanban } from '@lucide/svelte'
  import EmptyState from '../lib/components/EmptyState.svelte'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { navigate } from '../lib/state.svelte'
</script>

<PageHeader title="Accueil" subtitle="Rangement et suivi des actes administratifs issus de Dém'Act" />

<div class="card">
  <EmptyState
    icon={FolderKanban}
    title="Aucun acte pour l'instant"
    text="Déposez les PDF téléchargés depuis Dém'Act : Organ'act reconnaît les actes, les récépissés, les accusés de réception et les bordereaux d'instruction, et propose un classement."
  >
    <button class="btn btn-primary" onclick={() => navigate('ajout')}><FilePlus2 size={16} />Ajouter des actes</button>
  </EmptyState>
</div>

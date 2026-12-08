<script lang="ts">
  // Saisie de l'affichage d'un ou plusieurs actes : date et mode.
  import { Megaphone } from '@lucide/svelte'
  import { aujourdhuiISO, modesAffichage } from '../api'
  import Modal from './Modal.svelte'

  let {
    open = $bindable(false),
    nombre = 1,
    onvalider,
  }: { open?: boolean; nombre?: number; onvalider: (date: string, mode: string) => void } = $props()

  let date = $state(aujourdhuiISO())
  let mode = $state('affichage')
</script>

<Modal bind:open title="Marquer comme affiché" subtitle={nombre > 1 ? `${nombre} actes` : ''} size="sm">
  <div class="space-y-3">
    <div><label class="label" for="date-aff">Date</label><input id="date-aff" class="input" type="date" bind:value={date} /></div>
    <div>
      <label class="label" for="mode-aff">Mode</label>
      <select id="mode-aff" class="input" bind:value={mode}>
        {#each Object.entries(modesAffichage) as [v, l]}<option value={v}>{l}</option>{/each}
      </select>
    </div>
  </div>
  {#snippet footer()}
    <button class="btn btn-secondary" onclick={() => (open = false)}>Annuler</button>
    <button class="btn btn-primary" disabled={!date} onclick={() => { open = false; onvalider(date, mode) }}><Megaphone size={16} />Enregistrer</button>
  {/snippet}
</Modal>

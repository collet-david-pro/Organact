<script lang="ts">
  // Date et mode d'affichage d'un ou plusieurs actes : date calculée (séance,
  // délais) ou saisie à la main.
  import { Megaphone } from '@lucide/svelte'
  import { aujourdhuiISO, modesAffichage } from '../api'
  import Modal from './Modal.svelte'

  let {
    open = $bindable(false),
    nombre = 1,
    dateActuelle = '',
    modeActuel = '',
    onvalider,
  }: {
    open?: boolean
    nombre?: number
    dateActuelle?: string
    modeActuel?: string
    onvalider: (date: string, mode: string, calculer: boolean) => void
  } = $props()

  let calculer = $state(false)
  let date = $state(aujourdhuiISO())
  // Vide : mode inchangé (plusieurs actes).
  let mode = $state('')
  $effect(() => {
    if (open) {
      date = dateActuelle || aujourdhuiISO()
      mode = modeActuel || (nombre > 1 ? '' : 'affichage')
      calculer = false
    }
  })
</script>

<Modal bind:open title="Date et mode d'affichage" subtitle={nombre > 1 ? `${nombre} actes` : ''} size="sm">
  <div class="space-y-3 text-[13px]">
    <label class="flex cursor-pointer items-start gap-2">
      <input type="radio" class="mt-0.5" name="date-aff-choix" checked={!calculer} onchange={() => (calculer = false)} />
      <span class="flex-1">
        Date saisie
        {#if !calculer}<input id="date-aff" class="input mt-1.5" type="date" bind:value={date} aria-label="Date d'affichage" />{/if}
      </span>
    </label>
    <label class="flex cursor-pointer items-start gap-2">
      <input type="radio" class="mt-0.5" name="date-aff-choix" checked={calculer} onchange={() => (calculer = true)} />
      <span class="flex-1">
        Date calculée
        <span class="hint block">Date de séance, + 15 jours pour un acte transmis, + 30 jours pour le budget initial.</span>
      </span>
    </label>
    <div>
      <label class="label" for="mode-aff">Mode</label>
      <select id="mode-aff" class="input" bind:value={mode}>
        {#if nombre > 1}<option value="">Inchangé</option>{/if}
        {#each Object.entries(modesAffichage) as [v, l]}<option value={v}>{l}</option>{/each}
      </select>
    </div>
  </div>
  {#snippet footer()}
    <button class="btn btn-secondary" onclick={() => (open = false)}>Annuler</button>
    <button class="btn btn-primary" disabled={!calculer && !date} onclick={() => { open = false; onvalider(calculer ? '' : date, mode, calculer) }}><Megaphone size={16} />Enregistrer</button>
  {/snippet}
</Modal>

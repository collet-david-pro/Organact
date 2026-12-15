<script lang="ts">
  // Archivage d'un ou plusieurs actes (remplacés, plus en vigueur, classés
  // sans suite) : choix du
  // motif. L'acte reste consultable, mais quitte le dossier public, les
  // listes et les rappels.
  import { Archive } from '@lucide/svelte'
  import Modal from './Modal.svelte'

  let {
    open = $bindable(false),
    nombre = 1,
    onvalider,
  }: { open?: boolean; nombre?: number; onvalider: (motif: string) => void } = $props()

  let choix = $state<'remplace' | 'caduc' | 'sans_suite' | 'autre'>('remplace')
  let remplacePar = $state('')
  let autre = $state('')
  const motif = $derived(
    choix === 'remplace'
      ? `remplacé${remplacePar.trim() ? ` par l'acte n° ${remplacePar.trim()}` : ' par un autre acte'}`
      : choix === 'caduc'
        ? "n'est plus en vigueur"
        : choix === 'sans_suite'
          ? 'classé sans suite'
          : autre.trim(),
  )
</script>

<Modal
  bind:open
  title={nombre > 1 ? `Archiver ${nombre} actes` : "Archiver l'acte"}
  subtitle="Les actes archivés restent consultables avec leurs documents, mais ils sont retirés du dossier public, des listes et des rappels."
  size="sm"
>
  <div class="space-y-2 text-[13px]">
    <label class="flex cursor-pointer items-start gap-2">
      <input type="radio" class="mt-0.5" name="motif-archivage" checked={choix === 'remplace'} onchange={() => (choix = 'remplace')} />
      <span class="flex-1">
        Remplacé par un autre acte
        {#if choix === 'remplace'}
          <input class="input mt-1.5 h-8 text-[12.5px]" placeholder="N° de l'acte qui le remplace (facultatif)" bind:value={remplacePar} />
        {/if}
      </span>
    </label>
    <label class="flex cursor-pointer items-start gap-2">
      <input type="radio" class="mt-0.5" name="motif-archivage" checked={choix === 'caduc'} onchange={() => (choix = 'caduc')} />
      N'est plus en vigueur
    </label>
    <label class="flex cursor-pointer items-start gap-2">
      <input type="radio" class="mt-0.5" name="motif-archivage" checked={choix === 'sans_suite'} onchange={() => (choix = 'sans_suite')} />
      Classé sans suite
    </label>
    <label class="flex cursor-pointer items-start gap-2">
      <input type="radio" class="mt-0.5" name="motif-archivage" checked={choix === 'autre'} onchange={() => (choix = 'autre')} />
      <span class="flex-1">
        Autre raison
        {#if choix === 'autre'}
          <input class="input mt-1.5 h-8 text-[12.5px]" placeholder="Par exemple : convention résiliée" bind:value={autre} />
        {/if}
      </span>
    </label>
    {#if nombre > 1}<p class="hint">Le même motif est noté pour chaque acte ; un acte déjà archivé garde le sien.</p>{/if}
  </div>
  {#snippet footer()}
    <button class="btn btn-secondary" onclick={() => (open = false)}>Annuler</button>
    <button class="btn btn-primary" disabled={!motif} onclick={() => { open = false; onvalider(motif) }}><Archive size={16} />Archiver</button>
  {/snippet}
</Modal>

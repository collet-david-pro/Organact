<script lang="ts">
  // Dossiers thématiques : regrouper des actes autour d'un même sujet
  // (« Voyage à Rome 2027 » : principe, financement, conventions…).
  import { FileStack, FolderPlus, FolderKanban, Loader2, Pencil, Trash2, X } from '@lucide/svelte'
  import { Api, filtreVide, type ActeResume } from '../lib/api'
  import EmptyState from '../lib/components/EmptyState.svelte'
  import Modal from '../lib/components/Modal.svelte'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { confirm, navigate, notify, route } from '../lib/state.svelte'
  import { store } from '../lib/wailsjs/go/models'

  let dossiers = $state<store.Dossier[]>([])
  let choisi = $state(route.params.dossierId ?? 0)
  let actes = $state<ActeResume[]>([])
  let charge = $state(false)
  let enCours = $state(false)

  // Création / modification
  let editionOuverte = $state(false)
  let editionId = $state(0)
  let nom = $state('')
  let description = $state('')

  async function charger() {
    try {
      dossiers = await Api.ListeDossiers()
      if (!choisi && dossiers.length) choisi = dossiers[0].id
      charge = true
    } catch (e) {
      notify(String(e), 'error')
    }
  }
  void charger()

  $effect(() => {
    const id = choisi
    if (id) void Api.ListeActes({ ...filtreVide(), dossierId: id }).then((l) => (actes = l))
    else actes = []
  })

  const courant = $derived(dossiers.find((d) => d.id === choisi))

  function editer(d?: store.Dossier) {
    editionId = d?.id ?? 0
    nom = d?.nom ?? ''
    description = d?.description ?? ''
    editionOuverte = true
  }

  async function enregistrer() {
    try {
      if (editionId) await Api.ModifierDossier(editionId, nom, description)
      else choisi = await Api.CreerDossier(nom, description)
      editionOuverte = false
      await charger()
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  async function supprimer(d: store.Dossier) {
    const ok = await confirm({ title: `Supprimer le dossier « ${d.nom} » ?`, message: 'Les actes ne sont pas touchés : ils quittent seulement ce dossier.', confirmLabel: 'Supprimer', danger: true })
    if (!ok) return
    await Api.SupprimerDossier(d.id)
    choisi = 0
    await charger()
  }

  async function retirer(a: ActeResume) {
    await Api.RetirerActeDossier(choisi, a.id)
    actes = actes.filter((x) => x.id !== a.id)
    await charger()
  }

  async function pdf() {
    enCours = true
    try {
      const n = await Api.PDFDossier(choisi)
      notify(`PDF du dossier enregistré dans Exports : ${n}`)
    } catch (e) {
      notify(String(e), 'error')
    } finally {
      enCours = false
    }
  }
</script>

<PageHeader title="Dossiers" subtitle="Regroupez des actes autour d'un même sujet, quelle que soit leur catégorie ou leur année.">
  {#snippet actions()}
    <button class="btn btn-primary" onclick={() => editer()}><FolderPlus size={16} />Nouveau dossier</button>
  {/snippet}
</PageHeader>

{#if charge && dossiers.length === 0}
  <div class="card">
    <EmptyState icon={FolderKanban} title="Aucun dossier" text="Créez un dossier, puis ajoutez-y des actes depuis leur fiche ou depuis la liste des actes (sélection, puis « Dossier… »).">
      <button class="btn btn-primary" onclick={() => editer()}><FolderPlus size={16} />Nouveau dossier</button>
    </EmptyState>
  </div>
{:else}
  <div class="grid gap-4 lg:grid-cols-3">
    <div class="card self-start">
      <ul class="divide-y divide-line">
        {#each dossiers as d (d.id)}
          <li>
            <button class="flex w-full cursor-pointer items-center justify-between gap-2 px-4 py-2.5 text-left text-[13px] {d.id === choisi ? 'bg-primary-soft font-medium' : 'hover:bg-surface-2'}" onclick={() => (choisi = d.id)}>
              <span class="truncate">{d.nom}</span><span class="text-[12px] text-muted">{d.nbActes}</span>
            </button>
          </li>
        {/each}
      </ul>
    </div>
    {#if courant}
      <div class="card lg:col-span-2">
        <div class="flex items-start justify-between gap-3 px-5 pt-4 pb-3">
          <div>
            <h2 class="text-[16px] font-semibold">{courant.nom}</h2>
            {#if courant.description}<p class="text-[13px] text-muted">{courant.description}</p>{/if}
          </div>
          <div class="flex gap-1.5">
            <button class="btn btn-ghost btn-icon btn-sm" title="Renommer" onclick={() => editer(courant)}><Pencil size={14} /></button>
            <button class="btn btn-danger-ghost btn-icon btn-sm" title="Supprimer le dossier" onclick={() => supprimer(courant!)}><Trash2 size={14} /></button>
            <button class="btn btn-secondary btn-sm" disabled={enCours || actes.length === 0} onclick={pdf}>
              {#if enCours}<Loader2 size={14} class="animate-spin" />{:else}<FileStack size={14} />{/if}PDF du dossier
            </button>
          </div>
        </div>
        <ul class="divide-y divide-line border-t border-line">
          {#each actes as a (a.id)}
            <li class="flex items-center gap-3 px-5 py-2.5 text-[13px]">
              <button class="flex min-w-0 flex-1 cursor-pointer items-center gap-3 text-left hover:text-primary" onclick={() => navigate('acte', { acteId: a.id })}>
                <span class="w-32 shrink-0 whitespace-nowrap"><span class="font-semibold">n° {a.numero}</span> <span class="text-[11.5px] text-muted">{a.annee}</span></span>
                <span class="min-w-0 flex-1 truncate">{a.titre || a.objet}</span>
                <span class="text-[12px] text-muted">{a.categorie}</span>
              </button>
              <button class="btn btn-ghost btn-icon btn-sm" title="Retirer du dossier" onclick={() => retirer(a)}><X size={14} /></button>
            </li>
          {:else}
            <li class="px-5 py-6 text-center text-[13px] text-muted">Aucun acte : ajoutez-en depuis la fiche d'un acte ou la liste des actes.</li>
          {/each}
        </ul>
      </div>
    {/if}
  </div>
{/if}

<Modal bind:open={editionOuverte} title={editionId ? 'Modifier le dossier' : 'Nouveau dossier'} size="sm">
  <div class="space-y-3">
    <div><label class="label" for="nom-dossier">Nom</label><input id="nom-dossier" class="input" bind:value={nom} placeholder="Voyage à Rome 2027" /></div>
    <div><label class="label" for="desc-dossier">Description (facultatif)</label><textarea id="desc-dossier" class="input h-20 py-2" bind:value={description}></textarea></div>
  </div>
  {#snippet footer()}
    <button class="btn btn-secondary" onclick={() => (editionOuverte = false)}>Annuler</button>
    <button class="btn btn-primary" disabled={!nom.trim()} onclick={enregistrer}>Enregistrer</button>
  {/snippet}
</Modal>

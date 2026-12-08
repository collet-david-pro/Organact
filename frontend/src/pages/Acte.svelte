<script lang="ts">
  // Fiche d'un acte : informations lues dans Dém'Act, catégorie, documents
  // rangés, et ajout des pièces jointes (glisser-déposer ou sélection).
  import { ArrowLeft, ExternalLink, FileText, FolderOpen, Loader2, Paperclip, Upload } from '@lucide/svelte'
  import { onDestroy, onMount } from 'svelte'
  import { Api, dateFr, emetteurs, statuts, type Categorie, type Fiche } from '../lib/api'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { navigate, notify, route } from '../lib/state.svelte'
  import { OnFileDrop, OnFileDropOff } from '../lib/wailsjs/runtime/runtime'

  const id = route.params.acteId ?? 0
  let fiche = $state<Fiche | null>(null)
  let categories = $state<Categorie[]>([])
  let ajoutEnCours = $state(false)
  let survol = $state(false)

  async function charger() {
    try {
      fiche = await Api.FicheActe(id)
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  onMount(() => {
    void charger()
    void Api.GetCategories().then((c) => (categories = c))
    OnFileDrop((_x, _y, paths) => {
      survol = false
      void ajouterPJ(paths)
    }, false)
  })
  onDestroy(() => OnFileDropOff())

  async function ajouterPJ(chemins: string[]) {
    if (!chemins?.length) return
    ajoutEnCours = true
    try {
      const res = await Api.AjouterPiecesJointes(id, chemins)
      for (const r of res) {
        const nom = r.chemin.split(/[\\/]/).pop()
        notify(`${nom} : ${r.message}`, r.statut === 'erreur' ? 'error' : r.statut === 'piece_jointe' ? 'success' : 'info')
      }
      await charger()
    } catch (e) {
      notify(String(e), 'error')
    } finally {
      ajoutEnCours = false
    }
  }

  async function changerCategorie(e: Event) {
    const nom = (e.target as HTMLSelectElement).value
    try {
      await Api.ChangerCategorie(id, nom)
      notify(`Acte classé dans « ${nom} », dossier déplacé`)
      await charger()
    } catch (err) {
      notify(String(err), 'error')
      await charger()
    }
  }

  const roles: Record<string, string> = {
    acte: 'Acte',
    piece_jointe: 'Pièce jointe',
    recepisse: 'Récépissé',
    accuse_reception: 'Accusé de réception',
    bordereau: "Bordereau d'instruction",
    derive: 'Document modifié',
    pv: 'Procès-verbal',
    autre: 'Document',
  }

  const attendues = $derived(Math.max(fiche?.acte.pjAttendues ?? 0, 0))
  const manquantes = $derived(Math.max(attendues - (fiche?.pjPresentes ?? 0), 0))
  const vote = $derived(fiche?.details?.vote as Record<string, number> | undefined)
  const champs = $derived(Object.entries((fiche?.details?.champs as Record<string, string> | undefined) ?? {}))
  const bordereaux = $derived(fiche?.documents.filter((d) => d.role === 'bordereau') ?? [])
</script>

<svelte:window ondragenter={() => (survol = true)} ondragleave={(e) => { if (!e.relatedTarget) survol = false }} />

<button class="btn btn-ghost btn-sm mb-3 -ml-2" onclick={() => navigate('actes')}><ArrowLeft size={15} />Actes</button>

{#if fiche}
  {@const a = fiche.acte}
  <PageHeader title={`Acte n° ${a.numero} · ${a.annee}`} subtitle={a.objet}>
    {#snippet actions()}
      <button class="btn btn-secondary" onclick={() => Api.OuvrirDossierActe(id).catch((e) => notify(String(e), 'error'))}><FolderOpen size={16} />Ouvrir le dossier</button>
    {/snippet}
  </PageHeader>

  <div class="grid gap-4 lg:grid-cols-3">
    <div class="space-y-4 lg:col-span-2">
      <!-- Pièces jointes -->
      <div class="card p-5 {survol ? 'ring-2 ring-primary' : ''}">
        <div class="mb-3 flex items-center justify-between gap-3">
          <h2 class="section-title flex items-center gap-2"><Paperclip size={16} />Pièces jointes</h2>
          <button class="btn btn-secondary btn-sm" disabled={ajoutEnCours} onclick={async () => ajouterPJ(await Api.ChoisirPiecesJointes())}>
            <Upload size={14} />Ajouter
          </button>
        </div>
        {#if attendues > 0}
          <div class="mb-3">
            <div class="mb-1 flex justify-between text-[12.5px]">
              <span>{fiche.pjPresentes} sur {attendues} annoncée(s) dans l'acte</span>
              {#if manquantes > 0}<span class="font-medium text-warning">{manquantes} à fournir</span>{:else}<span class="font-medium text-success">Complet</span>{/if}
            </div>
            <div class="h-1.5 overflow-hidden rounded-full bg-surface-2">
              <div class="h-full rounded-full {manquantes ? 'bg-warning' : 'bg-success'}" style="width: {Math.min(100, (fiche.pjPresentes / attendues) * 100)}%"></div>
            </div>
          </div>
        {/if}
        <div class="rounded-control border-2 border-dashed px-4 py-5 text-center text-[13px] {survol ? 'border-primary bg-primary-soft' : 'border-line text-muted'}">
          {#if ajoutEnCours}<Loader2 size={16} class="mr-1 inline animate-spin" />Rangement…{:else}Glissez ici les pièces jointes (PDF, images, Word…){/if}
        </div>
      </div>

      <!-- Documents -->
      <div class="card">
        <h2 class="section-title px-5 pt-4 pb-2">Documents rangés</h2>
        <table class="table w-full text-[13px]">
          <tbody>
            {#each fiche.documents as d (d.id)}
              <tr>
                <td class="w-40 text-[12px] text-muted">{roles[d.role] ?? d.role}{d.role === 'piece_jointe' ? ` ${d.ordre}` : ''}</td>
                <td>
                  <button class="flex cursor-pointer items-center gap-2 text-left hover:text-primary" onclick={() => Api.OuvrirDocument(d.id).catch((e) => notify(String(e), 'error'))}>
                    <FileText size={15} class="shrink-0" /><span class="truncate">{d.libelle !== roles[d.role] && d.role !== 'acte' ? d.libelle : d.nom}</span>
                  </button>
                  {#if d.infos?.decision}<p class="mt-0.5 pl-6 text-[12px]">Décision : <span class="font-medium">{d.infos.decision}</span></p>{/if}
                </td>
                <td class="w-10 text-right">
                  <button class="btn btn-ghost btn-icon btn-sm" title="Montrer dans l'Explorateur" onclick={() => Api.MontrerDocument(d.id)}><ExternalLink size={14} /></button>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>

      {#each bordereaux as b (b.id)}
        {#if (b.infos?.observations as string[] | undefined)?.length}
          <div class="card p-5">
            <h2 class="section-title mb-2">Observations : {b.infos.autoriteNom || b.libelle}</h2>
            <ol class="list-decimal space-y-2 pl-5 text-[13px]">
              {#each b.infos.observations as string[] as o}<li>{o}</li>{/each}
            </ol>
          </div>
        {/if}
      {/each}

      {#if a.deliberation}
        <div class="card p-5">
          <h2 class="section-title mb-2">Délibération</h2>
          <p class="text-[13px] whitespace-pre-line">{a.deliberation}</p>
        </div>
      {/if}
    </div>

    <div class="space-y-4">
      <div class="card space-y-3 p-5 text-[13px]">
        <div>
          <p class="label">Catégorie</p>
          <select class="input" value={fiche.categorie} onchange={changerCategorie}>
            {#each categories as c}<option value={c.nom}>{c.nom}</option>{/each}
          </select>
        </div>
        <div><p class="label">Émetteur</p><p>{emetteurs[a.emetteur] ?? a.emetteur} · {a.transmissible ? 'transmissible' : 'non transmissible'}</p></div>
        {#if fiche.seance}
          <div>
            <p class="label">Séance</p>
            <p>n° {fiche.seance.numero}{fiche.seance.reunieLe ? `, réunie le ${dateFr(fiche.seance.reunieLe)}` : ''}</p>
            {#if fiche.seance.presidence}<p class="text-muted">Présidence : {fiche.seance.presidence}</p>{/if}
          </div>
        {/if}
        {#if vote}
          <div><p class="label">Vote</p><p>{vote.Pour} pour, {vote.Contre} contre, {vote.Abstentions} abstention(s) sur {vote.Exprimes} exprimés</p></div>
        {/if}
        {#if a.remplace}<div><p class="label">Rectificatif</p><p>Annule et remplace l'acte n° {a.remplace}</p></div>{/if}
        <div><p class="label">Suivi</p><p>{statuts[a.statut] ?? a.statut}</p></div>
        <div><p class="label">Établissement</p><p>{fiche.etablissement} ({a.uai})</p></div>
        {#each champs as [k, v]}<div><p class="label">{k}</p><p>{v}</p></div>{/each}
      </div>
    </div>
  </div>
{:else}
  <div class="card flex items-center gap-3 p-5 text-[13.5px]"><Loader2 size={18} class="animate-spin text-primary" />Chargement…</div>
{/if}

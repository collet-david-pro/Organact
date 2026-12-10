<script lang="ts">
  // Liste des actes : filtres (année, catégorie, statut, pièces jointes
  // manquantes), recherche dans le texte de tous les documents, et actions
  // de suivi sur une sélection d'actes.
  import { Archive, BookText, FilePlus2, Files, FolderPlus, Lightbulb, Megaphone, Paperclip, Search } from '@lucide/svelte'
  import { Api, badgesStatut, dateFr, emetteurs, statuts, type ActeResume, type Categorie } from '../lib/api'
  import AffichageDialog from '../lib/components/AffichageDialog.svelte'
  import ArchivageDialog from '../lib/components/ArchivageDialog.svelte'
  import EmptyState from '../lib/components/EmptyState.svelte'
  import Modal from '../lib/components/Modal.svelte'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { navigate, notify, route } from '../lib/state.svelte'
  import { store } from '../lib/wailsjs/go/models'

  let actes = $state<ActeResume[]>([])
  let annees = $state<string[]>([])
  let categories = $state<Categorie[]>([])
  let charge = $state(false)
  let version = $state(0)

  let annee = $state('')
  let categorieId = $state(0)
  let statut = $state(route.params.aVerser ? 'a_verser' : (route.params.statut ?? ''))
  let texte = $state('')
  let pjManquantes = $state(route.params.pjManquantes ?? false)
  // Actes archivés (remplacés, plus en vigueur) : affichés seulement sur demande.
  let archives = $state(route.params.archives ?? false)

  let selection = $state<Set<number>>(new Set())
  let affichageOuvert = $state(false)

  void Promise.all([Api.GetAnnees(), Api.GetCategories()]).then(([a, c]) => {
    annees = a
    categories = c
  })

  let timer: ReturnType<typeof setTimeout>
  $effect(() => {
    const aVerser = statut === 'a_verser'
    const f = { annee, categorieId, statut: aVerser ? '' : statut, texte, pjManquantes, seanceId: 0, dossierId: 0, aVerser, archives: archives ? 'seuls' : '' }
    void version
    clearTimeout(timer)
    timer = setTimeout(() => {
      Api.ListeActes(f)
        .then((l) => {
          actes = l
          charge = true
          selection = new Set([...selection].filter((id) => l.some((a) => a.id === id)))
        })
        .catch((e) => notify(String(e), 'error'))
    }, texte ? 250 : 0)
  })

  const filtre = $derived(annee !== '' || categorieId !== 0 || statut !== '' || texte !== '' || pjManquantes || archives)
  const tousCoches = $derived(actes.length > 0 && actes.every((a) => selection.has(a.id)))
  const propositionsSelection = $derived(actes.filter((a) => selection.has(a.id) && a.proposition))

  function basculer(id: number) {
    const s = new Set(selection)
    if (s.has(id)) s.delete(id)
    else s.add(id)
    selection = s
  }

  async function appliquer(statutCible: string, ids = [...selection], date = '', mode = '') {
    try {
      await Api.ChangerStatut({ actes: ids, statut: statutCible, date, mode })
      notify(`${ids.length} acte(s) : ${statuts[statutCible].toLowerCase()}`)
      selection = new Set()
      version++
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  // Registre des actes affichés (filtres en cours).
  let exportEnCours = $state(false)
  async function registre() {
    exportEnCours = true
    try {
      const aVerser = statut === 'a_verser'
      const titre = 'Registre des actes' + (annee ? ' ' + annee : '')
      const e = await Api.ExporterRegistre({ annee, categorieId, statut: aVerser ? '' : statut, texte, pjManquantes, seanceId: 0, dossierId: 0, aVerser, archives: archives ? 'seuls' : '' }, titre)
      notify(`Registre enregistré dans Exports : ${e.pdf} et ${e.csv} (Excel)`)
    } catch (e) {
      notify(String(e), 'error')
    } finally {
      exportEnCours = false
    }
  }

  // Ajout de la sélection à un dossier thématique.
  let dossierOuvert = $state(false)
  let dossiers = $state<store.Dossier[]>([])
  let dossierChoisi = $state('')
  let nouveauDossier = $state('')
  async function ouvrirDossiers() {
    dossiers = await Api.ListeDossiers()
    dossierChoisi = dossiers.length ? String(dossiers[0].id) : 'nouveau'
    dossierOuvert = true
  }
  async function ajouterAuDossier() {
    try {
      let id = Number(dossierChoisi)
      if (dossierChoisi === 'nouveau') id = await Api.CreerDossier(nouveauDossier, '')
      for (const acte of selection) await Api.AjouterActeDossier(id, acte)
      notify(`${selection.size} acte(s) ajouté(s) au dossier`)
      dossierOuvert = false
      nouveauDossier = ''
      selection = new Set()
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  async function verser() {
    try {
      await Api.MarquerVerses([...selection], new Date().toISOString().slice(0, 10))
      notify(`${selection.size} acte(s) marqué(s) versé(s) aux archives`)
      selection = new Set()
      version++
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  // Changement de statut de la sélection, depuis le menu de la barre.
  let archivageOuvert = $state(false)
  const selectionArchivee = $derived(actes.some((a) => selection.has(a.id) && a.archiveLe))
  const selectionToutArchivee = $derived(actes.filter((a) => selection.has(a.id)).every((a) => a.archiveLe))
  function changerStatut(choix: string) {
    if (choix === 'affiche') affichageOuvert = true
    else if (choix === 'archive') archivageOuvert = true
    else if (choix === 'vigueur') void archiver(false)
    else if (choix) void appliquer(choix)
  }
  async function archiver(archive: boolean, motif = '') {
    const ids = [...selection]
    try {
      await Api.ArchiverActes(ids, archive, motif)
      notify(
        archive
          ? `${ids.length} acte(s) archivé(s) : retirés du dossier public et de la liste (case « Archivés » pour les retrouver)`
          : `${ids.length} acte(s) remis en vigueur`,
      )
      selection = new Set()
      version++
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  async function confirmerPropositions() {
    const parStatut = new Map<string, number[]>()
    for (const a of propositionsSelection) parStatut.set(a.proposition, [...(parStatut.get(a.proposition) ?? []), a.id])
    for (const [s, ids] of parStatut) await appliquer(s, ids)
  }
</script>

<PageHeader title="Actes" subtitle={charge ? `${actes.length} acte(s)${filtre ? ' correspondant aux filtres' : ''}` : ''}>
  {#snippet actions()}
    <button class="btn btn-secondary" disabled={exportEnCours || actes.length === 0} onclick={registre} title="Registre des actes de la liste, en PDF et pour Excel"><BookText size={16} />Registre</button>
    <button class="btn btn-primary" onclick={() => navigate('ajout')}><FilePlus2 size={16} />Ajouter des actes</button>
  {/snippet}
</PageHeader>

<div class="mb-4 flex flex-wrap items-center gap-2">
  <div class="relative min-w-72 flex-1">
    <Search size={15} class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-muted" />
    <input class="input pl-9" placeholder="Rechercher dans les actes et leurs documents…" bind:value={texte} />
  </div>
  <select class="input w-44" bind:value={annee}>
    <option value="">Toutes les années</option>
    {#each annees as a}<option value={a}>{a}</option>{/each}
  </select>
  <select class="input w-52" bind:value={categorieId}>
    <option value={0}>Toutes les catégories</option>
    {#each categories as c}<option value={c.id}>{c.nom}</option>{/each}
  </select>
  <select class="input w-44" bind:value={statut}>
    <option value="">Tous les statuts</option>
    <option value="a_confirmer">À confirmer</option>
    <option value="a_verser">À verser aux archives</option>
    {#each Object.entries(statuts) as [v, l]}<option value={v}>{l}</option>{/each}
  </select>
  <label class="flex h-9 cursor-pointer items-center gap-2 rounded-control border border-line bg-surface px-3 text-[13px]">
    <input type="checkbox" bind:checked={pjManquantes} />PJ manquantes
  </label>
  <label class="flex h-9 cursor-pointer items-center gap-2 rounded-control border border-line bg-surface px-3 text-[13px]" title="Actes remplacés ou qui ne sont plus en vigueur">
    <input type="checkbox" bind:checked={archives} />Archivés
  </label>
</div>

{#if selection.size > 0}
  <div class="sticky top-0 z-20 mb-3 flex flex-wrap items-center gap-2 rounded-control border border-primary/30 bg-surface px-4 py-2.5 text-[13px] shadow-sm">
    <span class="font-medium">{selection.size} acte(s) sélectionné(s)</span>
    <div class="flex-1"></div>
    {#if propositionsSelection.length}
      <button class="btn btn-secondary btn-sm" onclick={confirmerPropositions}><Lightbulb size={14} />Confirmer les propositions ({propositionsSelection.length})</button>
    {/if}
    <button class="btn btn-secondary btn-sm" onclick={ouvrirDossiers}><FolderPlus size={14} />Dossier…</button>
    {#if statut === 'a_verser'}
      <button class="btn btn-secondary btn-sm" onclick={verser}><Archive size={14} />Versés aux archives</button>
    {/if}
    <select class="input h-8 w-52 text-[12.5px]" value="" onchange={(e) => { changerStatut(e.currentTarget.value); e.currentTarget.value = '' }} aria-label="Changer le statut de la sélection">
      <option value="" disabled>Changer le statut…</option>
      <option value="importe">Importé</option>
      <option value="affichable">Affichable</option>
      <option value="affiche">Affiché…</option>
      <option value="sans_suite">Classé sans suite</option>
      {#if selectionArchivee}<option value="vigueur">Remis en vigueur</option>{/if}
      {#if !selectionToutArchivee}<option value="archive">Archivé…</option>{/if}
    </select>
    <button class="btn btn-primary btn-sm" onclick={() => (affichageOuvert = true)}><Megaphone size={14} />Marquer affichés…</button>
    <button class="btn btn-ghost btn-sm" onclick={() => (selection = new Set())}>Désélectionner</button>
  </div>
{/if}

{#if charge && actes.length === 0 && !filtre}
  <div class="card">
    <EmptyState icon={Files} title="Aucun acte enregistré" text="Ajoutez les PDF téléchargés depuis Dém'Act : ils seront lus, classés et rangés automatiquement.">
      <button class="btn btn-primary" onclick={() => navigate('ajout')}><FilePlus2 size={16} />Ajouter des actes</button>
    </EmptyState>
  </div>
{:else}
  <div class="card overflow-x-auto">
    <table class="table table-hover w-full text-[13px]">
      <thead>
        <tr>
          <th class="w-8"><input type="checkbox" checked={tousCoches} onchange={() => (selection = tousCoches ? new Set() : new Set(actes.map((a) => a.id)))} aria-label="Tout sélectionner" /></th>
          <th class="w-24">N°</th>
          <th>Objet</th>
          <th class="w-28">Émetteur</th>
          <th class="w-28">Séance</th>
          <th class="w-44">Catégorie</th>
          <th class="w-16 text-center">PJ</th>
          <th class="w-40">Suivi</th>
        </tr>
      </thead>
      <tbody>
        {#each actes as a (a.id)}
          <tr class="cursor-pointer {selection.has(a.id) ? 'bg-primary-soft/50' : ''}" onclick={() => navigate('acte', { acteId: a.id })}>
            <td onclick={(e) => e.stopPropagation()}><input type="checkbox" checked={selection.has(a.id)} onchange={() => basculer(a.id)} aria-label="Sélectionner" /></td>
            <td class="whitespace-nowrap"><p class="font-semibold">{a.numero}</p><p class="text-[11.5px] text-muted">{a.annee}</p></td>
            <td>
              <p class="font-medium">{a.titre || a.objet || '(objet inconnu)'}</p>
              {#if a.titre && a.titre !== a.objet}<p class="text-[12px] text-muted">{a.objet}</p>{/if}
              {#if a.remplace}<p class="text-[12px] text-info">Rectificatif de l'acte n° {a.remplace}</p>{/if}
              {#if !a.aSonPdf}<p class="text-[12px] text-warning">PDF de l'acte non rangé</p>{/if}
              {#if a.archiveLe}<p class="text-[12px] text-muted">Archivé le {dateFr(a.archiveLe)}</p>{/if}
            </td>
            <td>
              <span class="badge badge-neutral" title={emetteurs[a.emetteur]}>{a.emetteur}</span>
              <span class="badge {a.transmissible ? 'badge-info' : 'badge-neutral'}">{a.transmissible ? 'TR' : 'NTR'}</span>
            </td>
            <td>{#if a.seanceNumero}<p>n° {a.seanceNumero}</p><p class="text-[11.5px] text-muted">{dateFr(a.seanceDate)}</p>{/if}</td>
            <td class="text-[12.5px]">{a.categorie}</td>
            <td class="text-center">
              {#if a.pjAttendues > 0 || a.pjPresentes > 0}
                <span
                  class="badge {a.pjPresentes < a.pjAttendues && !a.pjIndisponible ? 'badge-warning' : a.pjPresentes < a.pjAttendues ? 'badge-neutral' : 'badge-success'}"
                  title={a.pjIndisponible && a.pjPresentes < a.pjAttendues ? 'Pièces jointes manquantes signalées non disponibles' : "Pièces jointes rangées / annoncées dans l'acte"}
                >
                  <Paperclip size={12} />{a.pjPresentes}/{Math.max(a.pjAttendues, 0)}
                </span>
              {/if}
            </td>
            <td>
              <span class="badge {badgesStatut[a.statut]}">{statuts[a.statut] ?? a.statut}</span>
              {#if a.statut === 'affiche' && a.afficheLe}<p class="mt-0.5 text-[11.5px] text-muted">le {dateFr(a.afficheLe)}</p>{/if}
              {#if a.proposition}<p class="mt-0.5 flex items-center gap-1 text-[11.5px] text-info" title={a.propositionRaison}><Lightbulb size={11} />{statuts[a.proposition]} ?</p>{/if}
            </td>
          </tr>
        {:else}
          <tr><td colspan="8" class="py-8 text-center text-muted">Aucun acte ne correspond aux filtres.</td></tr>
        {/each}
      </tbody>
    </table>
  </div>
{/if}

<ArchivageDialog bind:open={archivageOuvert} nombre={selection.size} onvalider={(motif) => archiver(true, motif)} />

<AffichageDialog bind:open={affichageOuvert} nombre={selection.size} onvalider={(date, mode) => appliquer('affiche', [...selection], date, mode)} />

<Modal bind:open={dossierOuvert} title="Ajouter à un dossier" subtitle={`${selection.size} acte(s) sélectionné(s)`} size="sm">
  <div class="space-y-3">
    <select class="input" bind:value={dossierChoisi}>
      {#each dossiers as d}<option value={String(d.id)}>{d.nom}</option>{/each}
      <option value="nouveau">Nouveau dossier…</option>
    </select>
    {#if dossierChoisi === 'nouveau'}
      <input class="input" placeholder="Nom du dossier, par exemple « Voyage à Rome 2027 »" bind:value={nouveauDossier} />
    {/if}
  </div>
  {#snippet footer()}
    <button class="btn btn-secondary" onclick={() => (dossierOuvert = false)}>Annuler</button>
    <button class="btn btn-primary" disabled={dossierChoisi === 'nouveau' && !nouveauDossier.trim()} onclick={ajouterAuDossier}>Ajouter</button>
  {/snippet}
</Modal>

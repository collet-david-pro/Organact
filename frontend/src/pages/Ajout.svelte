<script lang="ts">
  // Ajout en masse : l'utilisateur dépose ou choisit des fichiers (ou des
  // dossiers) ; Organ'act les lit et présente ce qu'il a reconnu, acte par
  // acte, avec la catégorie proposée. Les fichiers qui ne viennent pas de
  // Dém'Act sont des pièces jointes : rattachées à l'acte de leur dossier, ou
  // mises en attente. « Enregistrer » range le tout.
  import { AlertTriangle, CheckCircle2, Copy, FileQuestion, FileText, FolderDown, FolderOpen, Loader2, Paperclip, Save, Upload } from '@lucide/svelte'
  import { onDestroy, onMount } from 'svelte'
  import { Api, emetteurs, type Analyse, type Categorie, type EtatDepot, type RapportExport, type Resultat } from '../lib/api'
  import EmptyState from '../lib/components/EmptyState.svelte'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { navigate, notify, route } from '../lib/state.svelte'
  import { OnFileDrop, OnFileDropOff } from '../lib/wailsjs/runtime/runtime'

  type Filtre = 'actes' | 'suivi' | 'pieces' | 'alertes'

  let resultats = $state<Analyse[]>([])
  let categories = $state<Categorie[]>([])
  let enregistrement = $state(false)
  type Bilan = { ajoutes: number; rattaches: number; attente: number; pj: number; pjAttente: number; deja: number; erreurs: Resultat[]; actesAvecPJ: number; archives: number }
  let bilan = $state<Bilan | null>(null)
  let rapportCSV = $state<RapportExport | null>(null)
  let enCours = $state(false)
  let survol = $state(false)
  let filtre = $state<Filtre>('actes')
  let depot = $state<EtatDepot | null>(null)

  // Fichier posé directement dans le dossier de dépôt (déplacé dans « Importés » une fois rangé).
  const dansDepot = (chemin: string) => {
    const d = depot?.dossier.replace(/[\\/]+$/, '').toLowerCase()
    const parent = chemin.replace(/[\\/][^\\/]*$/, '').toLowerCase()
    return !!d && parent === d
  }

  async function chargerDepot() {
    try {
      depot = await Api.GetDepot()
    } catch {
      depot = null
    }
  }

  async function examinerDepot() {
    await chargerDepot()
    if (depot?.erreur) return notify(depot.erreur, 'error')
    if (!depot?.fichiers.length) return notify('Le dossier de dépôt est vide.', 'info')
    await analyser(depot.fichiers)
  }

  const actes = $derived(resultats.filter((r) => r.type === 'acte'))
  const suivi = $derived(resultats.filter((r) => r.type && r.type !== 'acte' && r.type !== 'piece_jointe'))
  const pieces = $derived(resultats.filter((r) => r.type === 'piece_jointe'))
  const avecAlertes = $derived(resultats.filter((r) => r.alertes.length > 0 || r.erreur || r.doublon))
  const visibles = $derived(
    filtre === 'actes' ? actes : filtre === 'suivi' ? suivi : filtre === 'pieces' ? pieces : avecAlertes,
  )
  const pjAttendues = $derived(actes.filter((r) => !r.doublon).reduce((n, r) => n + Math.max(0, r.piecesJointes), 0))
  const aEnregistrer = $derived(resultats.filter((r) => r.type && !r.doublon && !r.erreur))

  async function enregistrer() {
    enregistrement = true
    try {
      const res = await Api.Importer(
        aEnregistrer.map((r) => ({ chemin: r.chemin, categorie: r.type === 'acte' ? r.theme : '', pieceJointe: r.type === 'piece_jointe', acte: r.type === 'piece_jointe' ? r.acte : '' })),
      )
      const parChemin = new Map(resultats.map((r) => [r.chemin, r]))
      bilan = {
        ajoutes: res.filter((r) => r.statut === 'ajoute').length,
        rattaches: res.filter((r) => r.statut === 'rattache').length,
        attente: res.filter((r) => r.statut === 'en_attente').length,
        pj: res.filter((r) => r.statut === 'piece_jointe').length,
        pjAttente: res.filter((r) => r.statut === 'pj_en_attente').length,
        deja: res.filter((r) => r.statut === 'deja_present').length,
        erreurs: res.filter((r) => r.statut === 'erreur'),
        actesAvecPJ: res.filter((r) => r.statut === 'ajoute' && (parChemin.get(r.chemin)?.piecesJointes ?? 0) > 0).length,
        archives: res.filter((r) => ['ajoute', 'rattache', 'en_attente', 'deja_present', 'piece_jointe', 'pj_en_attente'].includes(r.statut) && dansDepot(r.chemin)).length,
      }
      void chargerDepot()
      resultats = []
    } catch (e) {
      notify(String(e), 'error')
    } finally {
      enregistrement = false
    }
  }

  onMount(() => {
    if (route.params.depot) void examinerDepot()
    else void chargerDepot()
    void Api.GetCategories().then((c) => (categories = c)).catch((e) => notify(String(e), 'error'))
    OnFileDrop((_x, _y, paths) => {
      survol = false
      void analyser(paths)
    }, false)
  })
  onDestroy(() => OnFileDropOff())

  async function analyser(chemins: string[]) {
    if (!chemins?.length) return
    // L'export CSV de Dém'Act est traité à part : il met à jour l'état des
    // actes déjà rangés et liste ceux qui manquent.
    const csv = chemins.filter((c) => c.toLowerCase().endsWith('.csv'))
    chemins = chemins.filter((c) => !c.toLowerCase().endsWith('.csv'))
    for (const c of csv) {
      try {
        rapportCSV = await Api.ImporterExportCSV(c)
        if (dansDepot(c)) void chargerDepot()
      } catch (e) {
        notify(`${c.split(/[\\/]/).pop()} : ${e}`, 'error')
      }
    }
    if (!chemins.length) return
    enCours = true
    try {
      const nouveaux = await Api.AnalyserFichiers(chemins)
      const deja = new Set(resultats.map((r) => r.chemin))
      resultats = [...resultats, ...nouveaux.filter((r) => !deja.has(r.chemin))]
      bilan = null
      filtre = 'actes'
    } finally {
      enCours = false
    }
  }

  async function choisirFichiers() {
    await analyser(await Api.ChoisirFichiers())
  }
  async function choisirDossier() {
    const d = await Api.ChoisirDossier()
    if (d) await analyser([d])
  }
</script>

<svelte:window ondragenter={() => (survol = true)} ondragleave={(e) => { if (!e.relatedTarget) survol = false }} />

<PageHeader title="Ajouter des actes" subtitle="Déposez les PDF téléchargés depuis Dém'Act, ou un dossier entier.">
  {#snippet actions()}
    {#if depot?.dossier}
      <button class="btn btn-secondary" onclick={examinerDepot} disabled={enCours} title={depot.dossier}>
        <FolderDown size={16} />Dossier de dépôt{depot.fichiers.length ? ` (${depot.fichiers.length})` : ''}
      </button>
    {/if}
    <button class="btn btn-secondary" onclick={choisirDossier} disabled={enCours}><FolderOpen size={16} />Choisir un dossier</button>
    <button class="btn btn-primary" onclick={choisirFichiers} disabled={enCours}><Upload size={16} />Choisir des fichiers</button>
  {/snippet}
</PageHeader>

{#if rapportCSV}
  <div class="card mb-4 p-5 text-[13.5px]">
    <p class="font-semibold">Export Dém'Act : {rapportCSV.lignes} ligne(s) lue(s)</p>
    <p class="mt-1">{rapportCSV.misAJour} acte(s) mis à jour avec leur état Dém'Act.</p>
    {#if rapportCSV.sansSuite}<p>{rapportCSV.sansSuite} acte(s) classé(s) sans suite dans Dém'Act : archivé(s) avec ce motif.</p>{/if}
    {#if rapportCSV.ambigus}<p class="text-warning">{rapportCSV.ambigus} ligne(s) ambiguë(s) : le même numéro existe dans plusieurs établissements.</p>{/if}
    {#if rapportCSV.absents.length}
      <p class="mt-3 font-medium">{rapportCSV.absents.length} acte(s) connu(s) de Dém'Act mais absent(s) d'Organ'act : à télécharger depuis Dém'Act.</p>
      <ul class="mt-1 max-h-48 list-disc space-y-0.5 overflow-y-auto pl-5 text-[12.5px]">
        {#each rapportCSV.absents as l}<li>n° {l.numero} · {l.annee} · {l.objet} <span class="text-muted">({l.etat})</span></li>{/each}
      </ul>
    {/if}
    <div class="mt-3 flex gap-2">
      <button class="btn btn-ghost btn-sm" onclick={() => (rapportCSV = null)}>Fermer</button>
    </div>
  </div>
{/if}

{#if bilan}
  <div class="card mb-4 p-5">
    <div class="flex items-start gap-3">
      <CheckCircle2 size={22} class="mt-0.5 shrink-0 text-success" />
      <div class="space-y-1 text-[13.5px]">
        <p class="font-semibold">{bilan.ajoutes} acte(s) rangé(s){bilan.rattaches ? `, ${bilan.rattaches} document(s) de suivi rattaché(s)` : ''}</p>
        {#if bilan.attente}<p class="text-muted">{bilan.attente} document(s) de suivi attendent leur acte (dossier « _En attente »).</p>{/if}
        {#if bilan.pj}<p>{bilan.pj} pièce(s) jointe(s) rattachée(s) à leur acte.</p>{/if}
        {#if bilan.pjAttente}<p class="text-muted">{bilan.pjAttente} pièce(s) jointe(s) en attente : rattachez-les depuis la page « Rattacher des PJ ».</p>{/if}
        {#if bilan.deja}<p class="text-muted">{bilan.deja} fichier(s) déjà présent(s), non ajouté(s).</p>{/if}
        {#if bilan.archives}<p class="text-muted">{bilan.archives} fichier(s) du dossier de dépôt déplacé(s) dans son sous-dossier « Importés ».</p>{/if}
        {#each bilan.erreurs as e}<p class="text-danger">{e.chemin.split(/[\\/]/).pop()} : {e.message}</p>{/each}
        <div class="flex flex-wrap gap-2 pt-2">
          {#if bilan.pjAttente}
            <button class="btn btn-primary" onclick={() => navigate('pieces')}><Paperclip size={16} />Rattacher les pièces en attente ({bilan.pjAttente})</button>
          {/if}
          {#if bilan.actesAvecPJ}
            <button class="btn btn-primary" onclick={() => navigate('actes', { pjManquantes: true })}><Paperclip size={16} />Fournir les pièces jointes ({bilan.actesAvecPJ} acte(s))</button>
          {/if}
          <button class="btn btn-secondary" onclick={() => navigate('actes')}>Voir les actes</button>
        </div>
      </div>
    </div>
  </div>
{/if}

{#if enCours}
  <div class="card flex items-center gap-3 p-5 text-[13.5px]"><Loader2 size={18} class="animate-spin text-primary" />Lecture des documents…</div>
{:else if resultats.length === 0}
  <div class="card border-2 border-dashed {survol ? 'border-primary bg-primary-soft' : 'border-line'}">
    <EmptyState icon={Upload} title="Glissez vos fichiers ici" text="Actes, récépissés, accusés de réception, bordereaux d'instruction, export CSV de Dém'Act, et pièces jointes : tout est reconnu automatiquement. Une pièce jointe rangée dans le même dossier que son acte lui est rattachée. Rien n'est enregistré tant que vous n'avez pas validé." />
  </div>
{:else}
  <div class="mb-4 grid grid-cols-2 gap-3 md:grid-cols-4">
    <div class="card p-4"><p class="text-[12px] text-muted">Actes</p><p class="text-[22px] font-semibold">{actes.filter((r) => !r.doublon).length}</p></div>
    <div class="card p-4"><p class="text-[12px] text-muted">Documents de suivi</p><p class="text-[22px] font-semibold">{suivi.filter((r) => !r.doublon).length}</p></div>
    <div class="card p-4"><p class="text-[12px] text-muted">Pièces jointes (fournies / attendues)</p><p class="text-[22px] font-semibold">{pieces.filter((r) => !r.doublon).length} / {pjAttendues}</p></div>
    <div class="card p-4"><p class="text-[12px] text-muted">À vérifier</p><p class="text-[22px] font-semibold {avecAlertes.length ? 'text-warning' : ''}">{avecAlertes.length}</p></div>
  </div>

  <div class="mb-3 flex items-center justify-between gap-3">
    <div class="segmented">
      <button aria-pressed={filtre === 'actes'} onclick={() => (filtre = 'actes')}>Actes ({actes.length})</button>
      <button aria-pressed={filtre === 'suivi'} onclick={() => (filtre = 'suivi')}>Suivi ({suivi.length})</button>
      <button aria-pressed={filtre === 'pieces'} onclick={() => (filtre = 'pieces')}>Pièces jointes ({pieces.length})</button>
      <button aria-pressed={filtre === 'alertes'} onclick={() => (filtre = 'alertes')}>À vérifier ({avecAlertes.length})</button>
    </div>
    <button class="btn btn-ghost btn-sm" onclick={() => (resultats = [])}>Vider la liste</button>
  </div>

  <div class="card overflow-x-auto">
    <table class="table table-hover w-full text-[13px]">
      <thead>
        <tr>
          <th class="w-24">N°</th>
          <th>Document</th>
          <th class="w-28">Émetteur</th>
          <th class="w-32">Séance</th>
          <th class="w-16 text-center" title="Pièces jointes annoncées dans l'acte">PJ</th>
          <th class="w-64">Catégorie ou rattachement</th>
        </tr>
      </thead>
      <tbody>
        {#each visibles as r (r.chemin)}
          <tr class={r.doublon ? 'opacity-50' : ''}>
            <td class="align-top">
              {#if r.numero}
                <p class="font-semibold">{r.numero}</p>
                <p class="text-[11.5px] text-muted">{r.annee}</p>
              {:else}<span class="text-muted">—</span>{/if}
            </td>
            <td class="align-top">
              <div class="flex items-start gap-2">
                {#if r.type === 'piece_jointe'}<Paperclip size={15} class="mt-0.5 shrink-0 text-muted" />{:else if r.type}<FileText size={15} class="mt-0.5 shrink-0 text-primary" />{:else}<FileQuestion size={15} class="mt-0.5 shrink-0 text-muted" />{/if}
                <div class="min-w-0">
                  <p class="font-medium">{r.objet || r.typeLibelle}</p>
                  {#if r.type && r.type !== 'acte'}<p class="text-[12px] text-ink">{r.typeLibelle}{r.decision ? ` : ${r.decision}` : ''}</p>{/if}
                  {#if r.type === 'piece_jointe'}<p class="truncate text-[11.5px] text-muted" title={r.chemin}>{r.chemin.replace(/[\\/][^\\/]*$/, '')}</p>{/if}
                  {#if r.remplace}<p class="text-[12px] text-info">Rectificatif : annule et remplace l'acte n° {r.remplace}</p>{/if}
                  <p class="truncate text-[11.5px] text-muted" title={r.chemin}>{r.nomFichier}</p>
                  {#if r.doublon}<p class="mt-1 flex items-center gap-1 text-[12px] text-muted"><Copy size={12} />Copie identique d'un fichier déjà dans la liste : ne sera pas ajoutée</p>{/if}
                  {#if r.erreur}<p class="mt-1 text-[12px] text-danger">{r.erreur}</p>{/if}
                  {#each r.alertes as a}<p class="mt-1 flex items-center gap-1 text-[12px] text-warning"><AlertTriangle size={12} />{a}</p>{/each}
                </div>
              </div>
            </td>
            <td class="align-top">
              {#if r.emetteur}<span class="badge badge-neutral" title={emetteurs[r.emetteur]}>{r.emetteur}</span>{/if}
              {#if r.categorie}<span class="badge {r.categorie === 'TR' ? 'badge-info' : 'badge-neutral'}" title={r.categorie === 'TR' ? 'Transmissible' : 'Non transmissible'}>{r.categorie}</span>{/if}
            </td>
            <td class="align-top">
              {#if r.seance}<p>n° {r.seance}</p>{/if}
              {#if r.dateSeance}<p class="text-[11.5px] text-muted">{r.dateSeance}</p>{/if}
            </td>
            <td class="text-center align-top">
              {#if r.type === 'acte' && r.piecesJointes > 0}
                <span class="badge badge-warning" title="Pièces jointes à fournir"><Paperclip size={12} />{r.piecesJointes}</span>
              {:else if r.type === 'acte' && r.piecesJointes === 0}<span class="text-muted">0</span>{/if}
            </td>
            <td class="align-top">
              {#if r.type === 'acte'}
                <select class="input h-8 text-[12.5px]" bind:value={r.theme} title={r.themeRaison}>
                  {#each categories as c}<option value={c.nom}>{c.nom}</option>{/each}
                </select>
                <p class="mt-1 text-[11px] text-muted">{r.themeRaison}</p>
              {:else if r.type === 'piece_jointe' && !r.doublon}
                <select class="input h-8 text-[12.5px]" bind:value={r.acte} aria-label="Acte auquel rattacher la pièce">
                  <option value="">En attente (à rattacher plus tard)</option>
                  {#if r.actesDossier.length}
                    <optgroup label="Même dossier">
                      {#each r.actesDossier as c (c.cle)}<option value={c.cle}>{c.libelle}</option>{/each}
                    </optgroup>
                  {/if}
                  {#if actes.some((x) => !x.doublon && !r.actesDossier.some((c) => c.cle === x.cle))}
                    <optgroup label="Autres actes de cet ajout">
                      {#each actes.filter((x) => !x.doublon && !r.actesDossier.some((c) => c.cle === x.cle)) as x (x.chemin)}<option value={x.cle}>n° {x.numero} · {x.annee} · {x.objet}</option>{/each}
                    </optgroup>
                  {/if}
                </select>
                <p class="mt-1 text-[11px] text-muted">{r.association}</p>
              {/if}
            </td>
          </tr>
        {:else}
          <tr><td colspan="6" class="py-8 text-center text-muted">Aucun document dans cette catégorie.</td></tr>
        {/each}
      </tbody>
    </table>
  </div>

  <div class="sticky bottom-0 mt-4 flex items-center justify-between gap-3 rounded-card border border-line bg-surface p-4 shadow-pop">
    <p class="text-[13px] text-muted">
      {aEnregistrer.filter((r) => r.type === 'acte').length} acte(s), {aEnregistrer.filter((r) => r.type !== 'acte' && r.type !== 'piece_jointe').length} document(s) de suivi
      et {aEnregistrer.filter((r) => r.type === 'piece_jointe').length} pièce(s) jointe(s) seront rangés
      ({aEnregistrer.filter((r) => r.type === 'piece_jointe' && r.acte).length} rattachée(s) à leur acte, les autres en attente).
    </p>
    <button class="btn btn-primary" disabled={enregistrement || aEnregistrer.length === 0} onclick={enregistrer}>
      {#if enregistrement}<Loader2 size={16} class="animate-spin" />Rangement…{:else}<Save size={16} />Enregistrer{/if}
    </button>
  </div>
{/if}

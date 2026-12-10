<script lang="ts">
  // Fiche d'un acte : informations lues dans Dém'Act, catégorie, documents
  // rangés, et ajout des pièces jointes (glisser-déposer ou sélection).
  import { Archive, ArrowDown, ArrowLeft, ArrowUp, Ban, Check, ExternalLink, FileStack, FileText, FileType2, FolderOpen, FolderPlus, Globe, History, Lightbulb, Link2, Loader2, Megaphone, Paperclip, PenLine, RefreshCw, RotateCcw, StickyNote, Trash2, Upload, X } from '@lucide/svelte'
  import { onDestroy, onMount } from 'svelte'
  import { Api, badgesStatut, dateFr, emetteurs, modesAffichage, statuts, type Categorie, type Fiche } from '../lib/api'
  import AffichageDialog from '../lib/components/AffichageDialog.svelte'
  import Modal from '../lib/components/Modal.svelte'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { confirm, navigate, notify, ouvrirApercu, route } from '../lib/state.svelte'
  import { store } from '../lib/wailsjs/go/models'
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

  // PDF combiné : documents choisis et ordre. Par défaut : l'acte, puis les
  // pièces jointes (dans leur version signée quand elle existe).
  type Choix = { id: number; titre: string; coche: boolean; integrable: boolean }
  let combineOuvert = $state(false)
  let choix = $state<Choix[]>([])
  let pageGarde = $state(true)
  let generation = $state(false)

  const integrable = (nom: string) => /\.(pdf|jpe?g|png)$/i.test(nom)

  function ouvrirCombine() {
    if (!fiche) return
    const remplaces = new Set(fiche.documents.filter((d) => d.role === 'derive').map((d) => Number(d.infos?.source)))
    // Un document Word converti est représenté par sa version PDF.
    const docs = fiche.documents.filter((d) => d.role !== 'combine' && !(remplaces.has(d.id) && !integrable(d.nom)))
    const rang = (r: string) => ({ acte: 0, piece_jointe: 1, derive: 1, recepisse: 2, accuse_reception: 2, bordereau: 2 })[r] ?? 3
    choix = [...docs]
      .sort((a, b) => rang(a.role) - rang(b.role) || a.ordre - b.ordre || a.id - b.id)
      .map((d) => ({
        id: d.id,
        titre: d.role === 'acte' ? `Acte : ${d.nom}` : d.libelle || d.nom,
        integrable: integrable(d.nom),
        coche: integrable(d.nom) && (d.role === 'acte' || d.role === 'derive' || (d.role === 'piece_jointe' && !remplaces.has(d.id))),
      }))
    combineOuvert = true
  }

  function deplacer(i: number, delta: number) {
    const j = i + delta
    if (j < 0 || j >= choix.length) return
    ;[choix[i], choix[j]] = [choix[j], choix[i]]
  }

  async function generer() {
    generation = true
    try {
      const id = await Api.CombinerActe(acteIdNum, choix.filter((c) => c.coche).map((c) => c.id), pageGarde)
      combineOuvert = false
      notify('PDF combiné enregistré dans le dossier de l’acte')
      await charger()
      await Api.OuvrirDocument(id)
    } catch (e) {
      notify(String(e), 'error')
    } finally {
      generation = false
    }
  }
  const acteIdNum = id

  // Conversion des documents Word (avec Word ou LibreOffice, s'ils sont installés).
  let moteur = $state('')
  void Api.GetMoteurConversion().then((m) => (moteur = m))
  let conversionEnCours = $state(0)
  const convertible = (nom: string) => /\.(docx?|odt|rtf)$/i.test(nom)
  async function convertir(docId: number) {
    conversionEnCours = docId
    try {
      await Api.ConvertirDocument(docId)
      notify(`Converti en PDF avec ${moteur}`)
      await charger()
    } catch (e) {
      notify(String(e), 'error')
    } finally {
      conversionEnCours = 0
    }
  }
  const convertis = $derived(new Set((fiche?.documents ?? []).filter((d) => d.role === 'derive').map((d) => Number(d.infos?.source))))

  // Retrait et remplacement des documents.
  async function retirer(d: { id: number; nom: string; lie: boolean; role: string }) {
    const ok = await confirm({
      title: 'Retirer ce document ?',
      message: d.lie
        ? `« ${d.nom} » est partagé avec un autre acte : il est seulement détaché de celui-ci.`
        : `« ${d.nom} » va dans la corbeille (Outils › Sauvegardes), d'où il peut être restauré.`,
      confirmLabel: 'Retirer',
      danger: true,
    })
    if (!ok) return
    try {
      await Api.RetirerDocument(id, d.id)
      notify(d.lie ? 'Document détaché' : 'Document mis dans la corbeille')
      await charger()
    } catch (e) {
      notify(String(e), 'error')
    }
  }
  async function remplacer(d: { id: number; ordre: number }) {
    const chemin = await Api.ChoisirFichier('Remplacer la pièce jointe ' + d.ordre)
    if (!chemin) return
    const r = await Api.RemplacerPieceJointe(id, d.id, chemin)
    notify(r.message, r.statut === 'erreur' ? 'error' : 'success')
    await charger()
  }

  // Notes libres.
  let notes = $state('')
  let notesInit = ''
  $effect(() => {
    if (fiche && fiche.acte.notes !== notesInit) {
      notesInit = fiche.acte.notes
      notes = fiche.acte.notes
    }
  })
  async function enregistrerNotes() {
    if (!fiche || notes.trim() === fiche.acte.notes) return
    try {
      await Api.ModifierNotes(id, notes)
      notify('Notes enregistrées')
      await charger()
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  // Dossiers thématiques.
  let dossiers = $state<store.Dossier[]>([])
  void Api.ListeDossiers().then((d) => (dossiers = d))
  let choixDossier = $state('')
  let nomNouveauDossier = $state('')
  async function ajouterDossier() {
    try {
      let dossierId = Number(choixDossier)
      if (choixDossier === 'nouveau') {
        if (!nomNouveauDossier.trim()) return
        dossierId = await Api.CreerDossier(nomNouveauDossier, '')
        dossiers = await Api.ListeDossiers()
        nomNouveauDossier = ''
      }
      if (!dossierId) return
      await Api.AjouterActeDossier(dossierId, id)
      choixDossier = ''
      await charger()
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  // Durée d'utilité administrative : 10 ans après la fin de l'année scolaire.
  const finDUA = (annee: string) => Number(annee.slice(5, 9)) + 10
  async function verser(date: string) {
    try {
      await Api.MarquerVerses([id], date)
      notify(date ? 'Versement aux archives noté' : 'Versement annulé')
      await charger()
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  // Suivi de l'affichage.
  let affichageOuvert = $state(false)
  async function statut(s: string, date = '', mode = '') {
    try {
      await Api.ChangerStatut({ actes: [id], statut: s, date, mode })
      notify(`Statut : ${statuts[s].toLowerCase()}`)
      await charger()
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  const roles: Record<string, string> = {
    acte: 'Acte',
    piece_jointe: 'Pièce jointe',
    recepisse: 'Récépissé',
    accuse_reception: 'Accusé de réception',
    bordereau: "Bordereau d'instruction",
    derive: 'Copie signée',
    combine: 'PDF combiné',
    pv: 'Procès-verbal',
    autre: 'Document',
  }

  const attendues = $derived(Math.max(fiche?.acte.pjAttendues ?? 0, 0))
  const manquantes = $derived(Math.max(attendues - (fiche?.pjPresentes ?? 0), 0))
  const vote = $derived(fiche?.details?.vote as Record<string, number> | undefined)
  const champs = $derived(Object.entries((fiche?.details?.champs as Record<string, string> | undefined) ?? {}))
  const bordereaux = $derived(fiche?.documents.filter((d) => d.role === 'bordereau') ?? [])

  // Dossier public : l'acte affiché y est copié, avec les pièces cochées.
  const piecesJointes = $derived(fiche?.documents.filter((d) => d.role === 'piece_jointe') ?? [])
  const signe = $derived((fiche?.documents ?? []).some((d) => d.role === 'derive' && fiche!.documents.some((x) => x.role === 'acte' && x.id === Number(d.infos?.source))))
  async function publierNotifie(publier: boolean) {
    try {
      await Api.PublierNotifie(id, publier)
      notify(publier ? 'Acte notifié publié dans le dossier public' : 'Acte notifié retiré du dossier public')
    } catch (e) {
      notify(String(e), 'error')
    }
    await charger()
  }
  // Historique : libellé lisible de chaque opération du journal.
  const actionsJournal: Record<string, string> = {
    import: 'Import',
    import_sauvegarde: "Import d'une sauvegarde",
    piece_jointe: 'Pièce jointe',
    retrait: 'Retrait',
    restauration: 'Restauration',
    categorie: 'Catégorie',
    statut: 'Suivi',
    export_demact: "Export Dém'Act",
    derive: 'Copie modifiée',
    combine: 'PDF combiné',
    publication: 'Dossier public',
    archives: 'Archives',
    integrite: 'Contrôle du dossier',
  }
  let historiqueComplet = $state(false)
  function detailJournal(action: string, details: string): string {
    const m = /^statut : (\w+)(?: \((\w+) le ([\d-]+)\))?$/.exec(details)
    if (action === 'statut' && m) {
      let t = statuts[m[1]] ?? m[1]
      if (m[2]) t += ` (${(modesAffichage[m[2]] ?? m[2]).toLowerCase()}, le ${dateFr(m[3])})`
      return t
    }
    return details.charAt(0).toUpperCase() + details.slice(1)
  }
  const heureFr = (quand: string) => `${dateFr(quand)} à ${quand.slice(11, 16)}`

  // Versions d'une pièce jointe : l'originale, puis ses copies (version PDF,
  // copie signée), copies de copies comprises. Chacune se publie au choix.
  type DocFiche = NonNullable<typeof fiche>['documents'][number]
  function versionsDe(d: DocFiche): DocFiche[] {
    const out = [d]
    for (let i = 0; i < out.length && out.length < 20; i++) {
      for (const x of fiche?.documents ?? []) {
        if (x.role === 'derive' && Number(x.infos?.source) === out[i].id && !out.includes(x)) out.push(x)
      }
    }
    return out
  }
  function libelleVersion(v: DocFiche, i: number): string {
    if (i === 0) return /\.pdf$/i.test(v.nom) ? "Version d'origine" : `Version d'origine (${v.nom.split('.').pop()?.toUpperCase()})`
    if (v.libelle.endsWith('(PDF)')) return 'Version PDF'
    if (v.libelle.endsWith('(signé)')) return 'Version signée'
    return 'Copie modifiée'
  }

  // Pièces jointes annoncées mais non disponibles : plus réclamées.
  async function pjIndisponibles(indisponible: boolean) {
    try {
      await Api.DefinirPJIndisponible(id, indisponible)
      notify(indisponible ? 'Pièces manquantes signalées non disponibles : elles ne sont plus réclamées' : 'Pièces manquantes de nouveau attendues')
    } catch (e) {
      notify(String(e), 'error')
    }
    await charger()
  }

  // Archivage : acte remplacé ou qui n'est plus en vigueur.
  let archivageOuvert = $state(false)
  let motifArchivage = $state<'remplace' | 'caduc' | 'autre'>('remplace')
  let remplacePar = $state('')
  let autreMotif = $state('')
  const motifChoisi = $derived(
    motifArchivage === 'remplace'
      ? `remplacé${remplacePar.trim() ? ` par l'acte n° ${remplacePar.trim()}` : ' par un autre acte'}`
      : motifArchivage === 'caduc'
        ? "n'est plus en vigueur"
        : autreMotif.trim(),
  )
  async function archiver(archive: boolean) {
    try {
      await Api.ArchiverActe(id, archive, archive ? motifChoisi : '')
      notify(archive ? 'Acte archivé : retiré du dossier public et des listes' : 'Acte remis en vigueur')
      archivageOuvert = false
    } catch (e) {
      notify(String(e), 'error')
    }
    await charger()
  }

  async function basculerPublique(d: { id: number }, publique: boolean) {
    try {
      await Api.DefinirPiecePublique(id, d.id, publique)
      notify(publique ? 'Version publiée dans le dossier public' : 'Version retirée du dossier public')
    } catch (e) {
      notify(String(e), 'error')
    }
    await charger()
  }
</script>

<svelte:window ondragenter={() => (survol = true)} ondragleave={(e) => { if (!e.relatedTarget) survol = false }} />

<button class="btn btn-ghost btn-sm mb-3 -ml-2" onclick={() => navigate('actes')}><ArrowLeft size={15} />Actes</button>

{#if fiche}
  {@const a = fiche.acte}
  <PageHeader title={`Acte n° ${a.numero} · ${a.annee}${a.archiveLe ? ' (archivé)' : ''}`} subtitle={a.objet}>
    {#snippet actions()}
      <button class="btn btn-secondary" onclick={() => Api.OuvrirDossierActe(id).catch((e) => notify(String(e), 'error'))}><FolderOpen size={16} />Ouvrir le dossier</button>
      <button class="btn btn-primary" onclick={ouvrirCombine}><FileStack size={16} />PDF combiné</button>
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
              {#if manquantes > 0 && a.pjIndisponible}<span class="font-medium text-muted">{manquantes} non disponible(s)</span>{:else if manquantes > 0}<span class="font-medium text-warning">{manquantes} à fournir</span>{:else}<span class="font-medium text-success">Complet</span>{/if}
            </div>
            <div class="h-1.5 overflow-hidden rounded-full bg-surface-2">
              <div class="h-full rounded-full {manquantes && !a.pjIndisponible ? 'bg-warning' : manquantes ? 'bg-muted' : 'bg-success'}" style="width: {Math.min(100, (fiche.pjPresentes / attendues) * 100)}%"></div>
            </div>
          </div>
        {/if}
        {#if manquantes > 0 || a.pjIndisponible}
          <label class="mb-3 flex cursor-pointer items-start gap-2 text-[12.5px]">
            <input type="checkbox" class="mt-0.5" checked={a.pjIndisponible} onchange={(ev) => pjIndisponibles(ev.currentTarget.checked)} />
            <span>
              Pas de pièce jointe disponible
              <span class="block text-muted">Les pièces manquantes ne seront pas fournies : l'acte ne figure plus parmi ceux à compléter.</span>
            </span>
          </label>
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
                <td class="w-40 text-[12px] text-muted">{d.role === 'derive' && d.libelle.endsWith('(PDF)') ? 'Version PDF' : (roles[d.role] ?? d.role)}{d.role === 'piece_jointe' ? ` ${d.ordre}` : ''}</td>
                <td>
                  <button class="flex cursor-pointer items-center gap-2 text-left hover:text-primary" title="Aperçu" onclick={() => ouvrirApercu(d.id, d.nom)}>
                    <FileText size={15} class="shrink-0" /><span class="truncate">{d.libelle !== roles[d.role] && d.role !== 'acte' ? d.libelle : d.nom}</span>
                    {#if d.lie}<span class="badge badge-info shrink-0" title="Document rangé avec un autre acte, rattaché sans copie"><Link2 size={11} />partagée</span>{/if}
                    {#if d.publique}<span class="badge badge-success shrink-0" title="Copiée dans le dossier public quand l'acte est affiché"><Globe size={11} />publique</span>{/if}
                  </button>
                  {#if d.infos?.decision}<p class="mt-0.5 pl-6 text-[12px]">Décision : <span class="font-medium">{d.infos.decision}</span></p>{/if}
                </td>
                <td class="w-36 text-right whitespace-nowrap">
                  {#if convertible(d.nom) && !convertis.has(d.id)}
                    <button
                      class="btn btn-ghost btn-icon btn-sm"
                      disabled={!moteur || conversionEnCours !== 0}
                      title={moteur ? `Convertir en PDF avec ${moteur}` : 'Conversion impossible : ni Word ni LibreOffice sur ce poste'}
                      onclick={() => convertir(d.id)}
                    >
                      {#if conversionEnCours === d.id}<Loader2 size={14} class="animate-spin" />{:else}<FileType2 size={14} />{/if}
                    </button>
                  {/if}
                  {#if d.nom.toLowerCase().endsWith('.pdf') && d.role !== 'combine'}
                    <button class="btn btn-ghost btn-icon btn-sm" title="Signer, annoter (crée une copie)" onclick={() => navigate('editeur', { acteId: id, documentId: d.id })}><PenLine size={14} /></button>
                  {/if}
                  {#if d.role === 'piece_jointe'}
                    <button class="btn btn-ghost btn-icon btn-sm" title="Remplacer par un autre fichier" onclick={() => remplacer(d)}><RefreshCw size={14} /></button>
                  {/if}
                  <button class="btn btn-ghost btn-icon btn-sm" title="Montrer dans l'Explorateur" onclick={() => Api.MontrerDocument(d.id)}><ExternalLink size={14} /></button>
                  {#if d.role !== 'acte'}
                    <button class="btn btn-danger-ghost btn-icon btn-sm" title="Retirer" onclick={() => retirer(d)}><Trash2 size={14} /></button>
                  {/if}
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

      {#if fiche.historique?.length}
        {@const lignes = historiqueComplet ? fiche.historique : fiche.historique.slice(0, 6)}
        <div class="card p-5">
          <h2 class="section-title mb-3 flex items-center gap-2"><History size={15} />Historique</h2>
          <ol class="space-y-2 text-[13px]">
            {#each lignes as h, i (i)}
              <li class="flex gap-3">
                <span class="w-36 shrink-0 text-muted tabular-nums">{heureFr(h.quand)}</span>
                <span class="w-32 shrink-0 font-medium">{actionsJournal[h.action] ?? h.action}</span>
                <span class="min-w-0 flex-1 break-words">{detailJournal(h.action, h.details)}</span>
              </li>
            {/each}
          </ol>
          {#if fiche.historique.length > 6}
            <button class="btn btn-ghost btn-sm mt-2 -ml-2" onclick={() => (historiqueComplet = !historiqueComplet)}>
              {historiqueComplet ? 'Réduire' : `Tout afficher (${fiche.historique.length} opérations)`}
            </button>
          {/if}
          <p class="hint mt-2">Opérations enregistrées par Organ'act sur cet acte et ses documents.</p>
        </div>
      {/if}
    </div>

    <div class="space-y-4">
      <div class="card space-y-3 p-5 text-[13px]">
        <div class="flex items-center justify-between">
          <h2 class="section-title">Suivi</h2>
          <span class="badge {badgesStatut[a.statut]}">{statuts[a.statut] ?? a.statut}</span>
        </div>
        {#if a.statut === 'affiche'}
          <p>{modesAffichage[a.afficheMode] ?? 'Affiché'} le {dateFr(a.afficheLe)}</p>
        {/if}
        {#if a.etatDemact}<p class="text-muted">État Dém'Act (export) : {a.etatDemact}</p>{/if}
        {#if fiche.proposition}
          <div class="alert alert-info flex gap-2 text-[12.5px]">
            <Lightbulb size={15} class="mt-0.5 shrink-0" />
            <div>
              <p>Proposé : <span class="font-medium">{statuts[fiche.proposition.statut]}</span> ({fiche.proposition.raison}).</p>
              <button class="btn btn-secondary btn-sm mt-2" onclick={() => statut(fiche!.proposition!.statut)}><Check size={14} />Confirmer</button>
            </div>
          </div>
        {/if}
        <div class="flex flex-col gap-1.5">
          {#if a.statut === 'importe'}
            <button class="btn btn-secondary btn-sm justify-start" onclick={() => statut('affichable')} title="L'acte figure dans le menu « Actes affichables » de Dém'Act">
              <Check size={14} />Présent dans les actes affichables
            </button>
          {/if}
          {#if a.statut === 'importe' || a.statut === 'affichable'}
            <button class="btn btn-primary btn-sm justify-start" onclick={() => (affichageOuvert = true)}><Megaphone size={14} />Marquer affiché…</button>
            <button class="btn btn-ghost btn-sm justify-start" onclick={() => statut('sans_suite')}><Ban size={14} />Classer sans suite</button>
          {/if}
          {#if a.statut !== 'importe'}
            <button class="btn btn-ghost btn-sm justify-start" onclick={() => statut('importe')}><RotateCcw size={14} />Revenir à « importé »</button>
          {/if}
        </div>
        <div class="border-t border-line pt-3">
          {#if a.archiveLe}
            <p class="flex items-center gap-1.5 font-medium"><Archive size={14} />Archivé le {dateFr(a.archiveLe)}</p>
            <p class="text-muted">{a.archiveMotif[0]?.toUpperCase() + a.archiveMotif.slice(1)}. Il n'est plus publié ni réclamé.</p>
            <button class="btn btn-ghost btn-sm mt-1 -ml-2" onclick={() => archiver(false)}><RotateCcw size={14} />Remettre en vigueur</button>
          {:else}
            <button class="btn btn-ghost btn-sm justify-start -ml-2" onclick={() => (archivageOuvert = true)} title="Acte remplacé ou qui n'est plus en vigueur">
              <Archive size={14} />Archiver l'acte…
            </button>
          {/if}
        </div>
        {#if a.verseLe}
          <div class="flex items-center justify-between border-t border-line pt-3">
            <p class="flex items-center gap-1.5"><Archive size={14} />Versé aux archives le {dateFr(a.verseLe)}</p>
            <button class="btn btn-ghost btn-icon btn-sm" title="Annuler le versement" onclick={() => verser('')}><X size={14} /></button>
          </div>
        {:else if finDUA(a.annee) <= new Date().getFullYear()}
          <div class="border-t border-line pt-3">
            <p class="text-warning">Durée de conservation écoulée : à verser aux archives départementales.</p>
            <button class="btn btn-secondary btn-sm mt-2" onclick={() => verser(new Date().toISOString().slice(0, 10))}><Archive size={14} />Marquer versé aujourd'hui</button>
          </div>
        {/if}
      </div>

      {#if fiche.publication}
        {@const pub = fiche.publication}
        <div class="card space-y-2.5 p-5 text-[13px]">
          <div class="flex items-center justify-between gap-2">
            <h2 class="section-title flex items-center gap-2"><Globe size={15} />Dossier public</h2>
            {#if !pub.active}<span class="badge badge-neutral">Non configuré</span>{:else if pub.publie}<span class="badge badge-success">Publié</span>{:else}<span class="badge badge-neutral">Non publié</span>{/if}
          </div>
          {#if !pub.active}
            <p class="text-muted">Aucun dossier public n'est choisi pour cet établissement. <button class="cursor-pointer text-primary hover:underline" onclick={() => navigate('parametres', { onglet: 'publication' })}>Paramètres › Publication</button></p>
          {:else if pub.publie}
            <p class="text-muted">L'acte{signe ? ', dans sa version signée,' : ''} figure dans le dossier public : <span class="break-all">{pub.dossier}</span>.</p>
          {:else}
            <p class="text-muted">{pub.raison[0].toUpperCase() + pub.raison.slice(1)}.{a.statut !== 'affiche' && a.statut !== 'sans_suite' ? ' Il sera publié une fois marqué « affiché ».' : ''}</p>
          {/if}
          {#if a.statut === 'affiche' && a.afficheMode === 'notification'}
            <label class="flex cursor-pointer items-start gap-2 rounded-control border border-line p-2.5">
              <input type="checkbox" class="mt-0.5" checked={a.publierNotifie} onchange={(ev) => publierNotifie(ev.currentTarget.checked)} />
              <span>
                <span class="font-medium">Publier quand même cet acte notifié</span>
                <span class="block text-[12px] text-muted">Une décision notifiée à l'intéressé n'est jamais publiée sans ce choix. Vérifiez qu'elle peut être rendue publique (données personnelles).</span>
              </span>
            </label>
          {/if}
          {#if piecesJointes.length}
            <div class="border-t border-line pt-2.5">
              <p class="label">Pièces jointes publiques</p>
              <div class="mt-1 space-y-1.5">
                {#each piecesJointes as d (d.id)}
                  {@const versions = versionsDe(d)}
                  {#if versions.length === 1}
                    <label class="flex cursor-pointer items-start gap-2" title={d.lie ? 'Pièce partagée : le choix vaut pour tous les actes qui la partagent' : ''}>
                      <input type="checkbox" class="mt-0.5" checked={d.publique} onchange={(ev) => basculerPublique(d, ev.currentTarget.checked)} />
                      <span>PJ {d.ordre} · {d.libelle || d.nom}{#if d.lie}<span class="text-muted"> (partagée)</span>{/if}</span>
                    </label>
                  {:else}
                    <div title={d.lie ? 'Pièce partagée : le choix vaut pour tous les actes qui la partagent' : ''}>
                      <p>PJ {d.ordre} · {d.libelle || d.nom}{#if d.lie}<span class="text-muted"> (partagée)</span>{/if}</p>
                      <div class="mt-1 space-y-1 pl-3">
                        {#each versions as v, i (v.id)}
                          <label class="flex cursor-pointer items-center gap-2 text-[12.5px]">
                            <input type="checkbox" checked={v.publique} onchange={(ev) => basculerPublique(v, ev.currentTarget.checked)} />
                            {libelleVersion(v, i)}
                          </label>
                        {/each}
                      </div>
                    </div>
                  {/if}
                {/each}
              </div>
              <p class="hint mt-2">
                Ne cochez que des pièces sans données personnelles. Pour une pièce signée ou convertie, cochez la ou les versions à publier : l'originale, la
                version signée, ou les deux.
              </p>
            </div>
          {/if}
        </div>
      {/if}

      <div class="card space-y-2 p-5 text-[13px]">
        <h2 class="section-title flex items-center gap-2"><StickyNote size={15} />Notes</h2>
        <textarea class="input h-24 py-2" placeholder="En attente de la signature du prestataire…" bind:value={notes} onblur={enregistrerNotes}></textarea>
        <p class="hint">Enregistrées en quittant le champ ; comprises dans la recherche.</p>
      </div>

      <div class="card space-y-2 p-5 text-[13px]">
        <h2 class="section-title flex items-center gap-2"><FolderPlus size={15} />Dossiers</h2>
        <div class="flex flex-wrap gap-1.5">
          {#each fiche.dossiers as d (d.id)}
            <span class="badge badge-primary">
              <button class="cursor-pointer" onclick={() => navigate('dossiers', { dossierId: d.id })}>{d.nom}</button>
              <button class="cursor-pointer" title="Retirer de ce dossier" onclick={() => Api.RetirerActeDossier(d.id, id).then(charger)}><X size={11} /></button>
            </span>
          {:else}
            <p class="text-muted">Dans aucun dossier.</p>
          {/each}
        </div>
        <div class="flex gap-2">
          <select class="input h-8 text-[12.5px]" bind:value={choixDossier}>
            <option value="">Ajouter à un dossier…</option>
            {#each dossiers.filter((x) => !fiche?.dossiers.some((y) => y.id === x.id)) as d}<option value={String(d.id)}>{d.nom}</option>{/each}
            <option value="nouveau">Nouveau dossier…</option>
          </select>
          <button class="btn btn-secondary btn-sm" disabled={!choixDossier || (choixDossier === 'nouveau' && !nomNouveauDossier.trim())} onclick={ajouterDossier}>Ajouter</button>
        </div>
        {#if choixDossier === 'nouveau'}
          <input class="input h-8 text-[12.5px]" placeholder="Nom du dossier, par exemple « Voyage à Rome 2027 »" bind:value={nomNouveauDossier} onkeydown={(e) => e.key === 'Enter' && ajouterDossier()} />
        {/if}
      </div>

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
        <div><p class="label">Établissement</p><p>{fiche.etablissement} ({a.uai})</p></div>
        {#each champs as [k, v]}<div><p class="label">{k}</p><p>{v}</p></div>{/each}
      </div>
    </div>
  </div>
{:else}
  <div class="card flex items-center gap-3 p-5 text-[13.5px]"><Loader2 size={18} class="animate-spin text-primary" />Chargement…</div>
{/if}

<Modal bind:open={combineOuvert} title="PDF combiné" subtitle="Un seul PDF réunissant les documents cochés, dans cet ordre." size="md">
  <div class="space-y-1.5">
    {#each choix as c, i (c.id)}
      <div class="flex items-center gap-2 rounded-control border border-line px-3 py-2 {c.integrable ? '' : 'opacity-60'}">
        <input type="checkbox" bind:checked={c.coche} disabled={!c.integrable} />
        <div class="min-w-0 flex-1">
          <p class="truncate text-[13px]">{c.titre}</p>
          {#if !c.integrable}<p class="text-[11.5px] text-warning">Format non intégrable : convertissez-le en PDF depuis la liste des documents</p>{/if}
        </div>
        <button class="btn btn-ghost btn-icon btn-sm" disabled={i === 0} onclick={() => deplacer(i, -1)} aria-label="Monter"><ArrowUp size={14} /></button>
        <button class="btn btn-ghost btn-icon btn-sm" disabled={i === choix.length - 1} onclick={() => deplacer(i, 1)} aria-label="Descendre"><ArrowDown size={14} /></button>
      </div>
    {/each}
  </div>
  <label class="mt-4 flex cursor-pointer items-center gap-2 text-[13px]"><input type="checkbox" bind:checked={pageGarde} />Page de garde avec sommaire</label>
  {#snippet footer()}
    <button class="btn btn-secondary" onclick={() => (combineOuvert = false)}>Annuler</button>
    <button class="btn btn-primary" disabled={generation || !choix.some((c) => c.coche)} onclick={generer}>
      {#if generation}<Loader2 size={16} class="animate-spin" />Génération…{:else}<FileStack size={16} />Générer et ouvrir{/if}
    </button>
  {/snippet}
</Modal>

<Modal bind:open={archivageOuvert} title="Archiver l'acte" subtitle="L'acte reste consultable avec ses documents, mais il est retiré du dossier public, des listes et des rappels." size="sm">
  <div class="space-y-2 text-[13px]">
    <label class="flex cursor-pointer items-start gap-2">
      <input type="radio" class="mt-0.5" name="motif" checked={motifArchivage === 'remplace'} onchange={() => (motifArchivage = 'remplace')} />
      <span class="flex-1">
        Remplacé par un autre acte
        {#if motifArchivage === 'remplace'}
          <input class="input mt-1.5 h-8 text-[12.5px]" placeholder="N° de l'acte qui le remplace (facultatif)" bind:value={remplacePar} />
        {/if}
      </span>
    </label>
    <label class="flex cursor-pointer items-start gap-2">
      <input type="radio" class="mt-0.5" name="motif" checked={motifArchivage === 'caduc'} onchange={() => (motifArchivage = 'caduc')} />
      N'est plus en vigueur
    </label>
    <label class="flex cursor-pointer items-start gap-2">
      <input type="radio" class="mt-0.5" name="motif" checked={motifArchivage === 'autre'} onchange={() => (motifArchivage = 'autre')} />
      <span class="flex-1">
        Autre raison
        {#if motifArchivage === 'autre'}
          <input class="input mt-1.5 h-8 text-[12.5px]" placeholder="Par exemple : convention résiliée" bind:value={autreMotif} />
        {/if}
      </span>
    </label>
  </div>
  {#snippet footer()}
    <button class="btn btn-secondary" onclick={() => (archivageOuvert = false)}>Annuler</button>
    <button class="btn btn-primary" disabled={!motifChoisi} onclick={() => archiver(true)}><Archive size={16} />Archiver</button>
  {/snippet}
</Modal>

<AffichageDialog bind:open={affichageOuvert} onvalider={(date, mode) => statut('affiche', date, mode)} />

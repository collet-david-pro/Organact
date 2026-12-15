<script lang="ts">
  // Paramètres : catégories (les dossiers suivent), règles de classement,
  // établissements, dossier public, dossier de stockage, dossier de dépôt des
  // téléchargements, date d'affichage des actes, reconnaissance de texte et
  // sauvegardes de la base.
  import { ArrowDown, ArrowUp, BookOpen, Building2, DatabaseBackup, FlaskConical, FolderDown, FolderInput, FolderOpen, Globe, Loader2, Megaphone, Plus, Printer, QrCode, RefreshCw, RotateCcw, Save, ScanText, Shuffle, Tags, Trash2, TriangleAlert, Wand2, X } from '@lucide/svelte'
  import { onMount } from 'svelte'
  import { Api, dateFr } from '../lib/api'
  import Modal from '../lib/components/Modal.svelte'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { etatOCR } from '../lib/ocr.svelte'
  import { deplacerDonnees, ouvrirAutreDossier } from '../lib/stockage'
  import { confirm, navigate, notify, route } from '../lib/state.svelte'
  import { app, classement, ged, store } from '../lib/wailsjs/go/models'
  import { EventsOn } from '../lib/wailsjs/runtime/runtime'

  type Onglet = 'categories' | 'regles' | 'etablissements' | 'publication' | 'general'
  let onglet = $state<Onglet>((route.params.onglet as Onglet) ?? 'categories')

  // ------------------------------------------------------------------ Catégories
  let categories = $state<app.CategorieDetail[]>([])
  let noms = $state<Record<number, string>>({})
  let nouvelle = $state('')
  let occupe = $state(false)
  let aSupprimer = $state<app.CategorieDetail | null>(null)
  let supOuvert = $state(false)
  let cible = $state(0)

  async function chargerCategories() {
    try {
      categories = await Api.GetCategoriesDetail()
      noms = Object.fromEntries(categories.map((c) => [c.id, c.nom]))
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  async function action(f: () => Promise<unknown>, message: string) {
    occupe = true
    try {
      await f()
      notify(message)
    } catch (e) {
      notify(String(e), 'error')
    } finally {
      occupe = false
      await chargerCategories()
      if (onglet === 'regles') await chargerRegles()
    }
  }

  function renommer(c: app.CategorieDetail) {
    const nom = (noms[c.id] ?? '').trim()
    if (!nom || nom === c.nom) {
      noms[c.id] = c.nom
      return
    }
    void action(() => Api.RenommerCategorie(c.id, nom), c.nbActes ? `Catégorie renommée, ${c.nbActes} dossier(s) déplacé(s)` : 'Catégorie renommée')
  }

  function deplacer(i: number, delta: number) {
    const j = i + delta
    if (j < 0 || j >= categories.length) return
    const ids = categories.map((c) => c.id)
    ;[ids[i], ids[j]] = [ids[j], ids[i]]
    void action(() => Api.OrdonnerCategories(ids), 'Ordre enregistré')
  }

  function demanderSuppression(c: app.CategorieDetail) {
    aSupprimer = c
    cible = categories.find((x) => x.protegee)?.id ?? 0
    supOuvert = true
  }

  // ------------------------------------------------------------------ Règles
  type RegleEdit = { categorie: string; mots: string }
  let regles = $state<RegleEdit[]>([])
  let generiques = $state<classement.Modele[]>([])
  let reglesModifiees = $state(false)
  let essaiObjet = $state('')
  let essaiDelib = $state('')
  let essai = $state<classement.Resultat | null>(null)

  async function chargerRegles() {
    try {
      const cfg = await Api.GetReglesClassement()
      regles = cfg.regles.map((r) => ({ categorie: r.categorie, mots: r.motsCles.join(', ') }))
      generiques = cfg.generiques
      reglesModifiees = false
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  function deplacerRegle(i: number, delta: number) {
    const j = i + delta
    if (j < 0 || j >= regles.length) return
    ;[regles[i], regles[j]] = [regles[j], regles[i]]
    reglesModifiees = true
  }

  async function enregistrerRegles() {
    try {
      await Api.EnregistrerRegles(regles.map((r) => ({ categorie: r.categorie, motsCles: r.mots.split(',').map((m) => m.trim()).filter(Boolean) })))
      notify('Règles de classement enregistrées')
      await chargerRegles()
      await tester()
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  async function tester() {
    if (!essaiObjet.trim() && !essaiDelib.trim()) {
      essai = null
      return
    }
    essai = await Api.TesterClassement(essaiObjet, essaiDelib)
  }

  // Reclassement des actes déjà rangés selon les règles en vigueur.
  let reclassementOuvert = $state(false)
  let propositions = $state<(ged.Reclassement & { coche: boolean })[]>([])
  let reclassementEnCours = $state(false)
  async function ouvrirReclassement() {
    try {
      propositions = (await Api.PropositionsReclassement()).map((p) => ({ ...p, coche: true }))
      reclassementOuvert = true
    } catch (e) {
      notify(String(e), 'error')
    }
  }
  async function reclasser() {
    reclassementEnCours = true
    try {
      const n = await Api.Reclasser(propositions.filter((p) => p.coche).map((p) => p.acteId))
      notify(`${n} acte(s) reclassé(s), dossiers déplacés`)
      reclassementOuvert = false
      await chargerCategories()
    } catch (e) {
      notify(String(e), 'error')
    } finally {
      reclassementEnCours = false
    }
  }

  const sansRegle = $derived(categories.filter((c) => !c.protegee && !regles.some((r) => r.categorie === c.nom)))

  // ------------------------------------------------------------------ Établissements
  let etablissements = $state<store.Etablissement[]>([])
  let nouvelEtab = $state({ uai: '', nom: '', academie: '', adresse: '', dossierPublic: '', lienPublic: '' })

  async function chargerEtablissements() {
    try {
      etablissements = await Api.GetEtablissements()
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  async function enregistrerEtab(e: store.Etablissement, nouveau = false) {
    try {
      await Api.ModifierEtablissement(e)
      notify('Établissement enregistré')
      if (nouveau) nouvelEtab = { uai: '', nom: '', academie: '', adresse: '', dossierPublic: '', lienPublic: '' }
      await chargerEtablissements()
    } catch (err) {
      notify(String(err), 'error')
    }
  }

  // ------------------------------------------------------------------ Publication
  // Dossier public de chaque établissement : copie des actes affichés, tenue à
  // jour en arrière-plan ; lien de partage pour l'affiche à QR code.
  let publications = $state<app.EtatPublication[]>([])
  let liens = $state<Record<string, string>>({})
  let pubEnCours = $state('')
  let choixDossier = $state<{ uai: string; nom: string; chemin: string } | null>(null)
  let choixOuvert = $state(false)

  async function chargerPublications() {
    try {
      publications = await Api.GetPublications()
      for (const p of publications) if (liens[p.etablissement.uai] === undefined) liens[p.etablissement.uai] = p.etablissement.lienPublic
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  onMount(() => EventsOn('publication', () => onglet === 'publication' && void chargerPublications()))

  const bilan = (r: ged.RapportPublication) => {
    const changes = [r.ajoutes && `${r.ajoutes} ajouté(s)`, r.misAJour && `${r.misAJour} mis à jour`, r.retires && `${r.retires} retiré(s)`].filter(Boolean)
    return `Dossier public : ${r.actes} acte(s) publié(s)` + (changes.length ? ` (${changes.join(', ')})` : ', déjà à jour')
  }

  async function travailPublic(uai: string, f: () => Promise<unknown>) {
    pubEnCours = uai
    try {
      await f()
    } catch (e) {
      notify(String(e), 'error')
    } finally {
      pubEnCours = ''
      await chargerPublications()
    }
  }

  async function choisirDossierPublic(e: store.Etablissement) {
    const chemin = await Api.ChoisirDossierPublic()
    if (!chemin) return
    choixDossier = { uai: e.uai, nom: e.nom || e.uai, chemin }
    choixOuvert = true
  }

  function confirmerDossierPublic() {
    const c = choixDossier!
    choixOuvert = false
    void travailPublic(c.uai, async () => notify(bilan(await Api.DefinirDossierPublic(c.uai, c.chemin))))
  }

  async function arreterPublication(e: store.Etablissement) {
    const ok = await confirm({
      title: 'Arrêter la publication ?',
      message: `Organ'act ne mettra plus à jour le dossier public de ${e.nom || e.uai}. Les fichiers déjà publiés restent en place : supprimez-les ou arrêtez le partage dans Nuage si besoin.`,
      confirmLabel: 'Arrêter',
      danger: true,
    })
    if (ok) void travailPublic(e.uai, async () => { await Api.DefinirDossierPublic(e.uai, ''); notify('Publication arrêtée') })
  }

  const publierMaintenant = (uai: string) => travailPublic(uai, async () => notify(bilan(await Api.PublierMaintenant(uai))))
  const enregistrerLien = (uai: string) => travailPublic(uai, async () => { await Api.DefinirLienPublic(uai, liens[uai] ?? ''); notify('Lien public enregistré') })
  const creerAffiche = (uai: string) => travailPublic(uai, async () => notify(`${await Api.CreerAffiche(uai)} enregistrée dans le dossier Exports`))
  const creerQRCode = (uai: string) => travailPublic(uai, async () => notify(`${await Api.CreerQRCode(uai)} enregistré dans le dossier Exports`))

  // ------------------------------------------------------------------ Général
  let info = $state<app.AppInfo | null>(null)
  let sauvegardes = $state<app.Sauvegarde[]>([])
  let moteur = $state('')
  let depot = $state<app.EtatDepot | null>(null)
  let ocr = $state<app.EtatOCR | null>(null)
  let calculAffichage = $state<boolean | null>(null)
  let verifierVersion = $state<boolean | null>(null)

  async function definirVerificationVersion(actif: boolean) {
    try {
      await Api.DefinirVerificationVersion(actif)
      notify(actif ? "Nouvelle version cherchée à l'ouverture" : "Plus aucune connexion à internet à l'ouverture")
    } catch (e) {
      notify(String(e), 'error')
    }
    verifierVersion = await Api.GetVerificationVersion().catch(() => null)
  }

  async function definirCalculAffichage(actif: boolean) {
    try {
      await Api.DefinirCalculAffichage(actif)
      notify(actif ? "Date d'affichage calculée pour les actes déposés" : "Actes déposés affichés à leur date d'import")
    } catch (e) {
      notify(String(e), 'error')
    }
    calculAffichage = await Api.GetCalculAffichage().catch(() => null)
  }

  const chargerOCR = async () => (ocr = await Api.GetOCR().catch(() => null))
  onMount(() => EventsOn('ocr', () => onglet === 'general' && void chargerOCR()))

  // Les compteurs suivent l'avancement de la lecture en arrière-plan.
  $effect(() => {
    void etatOCR.faits
    void etatOCR.enCours
    if (onglet === 'general') void chargerOCR()
  })

  async function activerOCR(actif: boolean) {
    try {
      await Api.ActiverOCR(actif)
      notify(actif ? 'Reconnaissance de texte activée' : 'Reconnaissance de texte désactivée')
    } catch (e) {
      notify(String(e), 'error')
    }
    await chargerOCR()
  }

  async function relancerOCR() {
    try {
      await Api.RelancerOCR()
      notify('Reconnaissance relancée')
    } catch (e) {
      notify(String(e), 'error')
    }
    await chargerOCR()
  }

  async function chargerGeneral() {
    info = await Api.GetAppInfo()
    sauvegardes = await Api.ListeSauvegardes()
    moteur = await Api.GetMoteurConversion()
    depot = await Api.GetDepot().catch(() => null)
    calculAffichage = await Api.GetCalculAffichage().catch(() => null)
    verifierVersion = await Api.GetVerificationVersion().catch(() => null)
    await chargerOCR()
  }

  async function choisirDossierDepot() {
    const chemin = await Api.ChoisirDossierDepot()
    if (!chemin) return
    try {
      await Api.DefinirDossierDepot(chemin)
      notify('Dossier de dépôt enregistré')
    } catch (e) {
      notify(String(e), 'error')
    }
    depot = await Api.GetDepot().catch(() => null)
  }

  async function retirerDossierDepot() {
    const ok = await confirm({
      title: 'Ne plus utiliser ce dossier de dépôt ?',
      message: "Organ'act ne surveillera plus ce dossier. Les fichiers qu'il contient restent en place.",
      confirmLabel: 'Ne plus utiliser',
    })
    if (!ok) return
    try {
      await Api.DefinirDossierDepot('')
      notify('Dossier de dépôt retiré')
    } catch (e) {
      notify(String(e), 'error')
    }
    depot = await Api.GetDepot().catch(() => null)
  }

  const taille = (o: number) => (o > 1 << 20 ? `${(o / (1 << 20)).toFixed(1)} Mo` : `${Math.max(1, Math.round(o / 1024))} Ko`)

  $effect(() => {
    if (onglet === 'categories') void chargerCategories()
    if (onglet === 'regles') void Promise.all([chargerCategories(), chargerRegles()])
    if (onglet === 'etablissements') void chargerEtablissements()
    if (onglet === 'publication') void chargerPublications()
    if (onglet === 'general') void chargerGeneral()
  })
</script>

<PageHeader title="Paramètres" />

<div class="segmented mb-5">
  <button aria-pressed={onglet === 'categories'} onclick={() => (onglet = 'categories')}>Catégories</button>
  <button aria-pressed={onglet === 'regles'} onclick={() => (onglet = 'regles')}>Règles de classement</button>
  <button aria-pressed={onglet === 'etablissements'} onclick={() => (onglet = 'etablissements')}>Établissements</button>
  <button aria-pressed={onglet === 'publication'} onclick={() => (onglet = 'publication')}>Publication</button>
  <button aria-pressed={onglet === 'general'} onclick={() => (onglet = 'general')}>Général</button>
</div>

{#if onglet === 'categories'}
  <div class="grid gap-4 lg:grid-cols-3">
    <div class="card lg:col-span-2">
      <div class="px-5 pt-4 pb-2">
        <h2 class="section-title flex items-center gap-2"><Tags size={16} />Catégories</h2>
        <p class="hint">Renommer une catégorie déplace les dossiers de ses actes. Fermez les documents ouverts avant de le faire.</p>
      </div>
      <table class="table w-full text-[13px]">
        <tbody>
          {#each categories as c, i (c.id)}
            <tr>
              <td class="w-16 whitespace-nowrap">
                <button class="btn btn-ghost btn-icon btn-sm" disabled={i === 0 || occupe} onclick={() => deplacer(i, -1)} aria-label="Monter"><ArrowUp size={14} /></button>
                <button class="btn btn-ghost btn-icon btn-sm" disabled={i === categories.length - 1 || occupe} onclick={() => deplacer(i, 1)} aria-label="Descendre"><ArrowDown size={14} /></button>
              </td>
              <td>
                {#if c.protegee}
                  <p class="px-3 py-1.5">{c.nom} <span class="text-[11.5px] text-muted">(actes non classés)</span></p>
                {:else}
                  <input class="input h-8" bind:value={noms[c.id]} disabled={occupe} onblur={() => renommer(c)} onkeydown={(e) => e.key === 'Enter' && (e.target as HTMLInputElement).blur()} />
                {/if}
              </td>
              <td class="w-24 text-right text-[12.5px] text-muted">{c.nbActes} acte(s)</td>
              <td class="w-12 text-right">
                {#if !c.protegee}
                  <button class="btn btn-danger-ghost btn-icon btn-sm" disabled={occupe} title="Supprimer" onclick={() => demanderSuppression(c)}><Trash2 size={14} /></button>
                {/if}
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
      <div class="flex gap-2 border-t border-line p-4">
        <input class="input" placeholder="Nouvelle catégorie…" bind:value={nouvelle} onkeydown={(e) => e.key === 'Enter' && nouvelle.trim() && action(() => Api.AjouterCategorie(nouvelle), 'Catégorie ajoutée').then(() => (nouvelle = ''))} />
        <button class="btn btn-primary" disabled={!nouvelle.trim() || occupe} onclick={() => action(() => Api.AjouterCategorie(nouvelle), 'Catégorie ajoutée').then(() => (nouvelle = ''))}><Plus size={16} />Ajouter</button>
      </div>
    </div>
    <div class="card space-y-2 p-5 text-[13px]">
      <p class="font-semibold">Comment sont rangés les actes ?</p>
      <p class="text-muted">Chaque acte a son dossier : <span class="font-mono text-[12px]">Actes/année/catégorie/numéro - titre/</span>.</p>
      <p class="text-muted">À l'import, la catégorie est proposée par les <button class="cursor-pointer text-primary underline" onclick={() => (onglet = 'regles')}>règles de classement</button>. Une nouvelle catégorie n'a pas de règle : ajoutez-lui des mots-clés pour qu'elle soit proposée.</p>
    </div>
  </div>
{:else if onglet === 'regles'}
  <div class="grid gap-4 lg:grid-cols-3">
    <div class="card lg:col-span-2">
      <div class="flex items-start justify-between gap-3 px-5 pt-4 pb-2">
        <div>
          <h2 class="section-title flex items-center gap-2"><Wand2 size={16} />Mots-clés par catégorie</h2>
          <p class="hint">
            Cherchés dans l'objet de l'acte, puis dans sa délibération. Les règles sont lues de haut en bas : la première qui trouve un mot gagne. Séparez les mots par des virgules.
            Un mot reconnaît les mots qui commencent par lui (« amortissement » trouve « amortissements ») ; terminé par « = », il ne reconnaît que le mot exact (« don= »). Majuscules et accents sont ignorés.
          </p>
        </div>
      </div>
      <div class="space-y-2 px-5 pb-4">
        {#each regles as r, i}
          <div class="flex items-start gap-2 rounded-control border border-line p-2">
            <div class="flex flex-col">
              <button class="btn btn-ghost btn-icon btn-sm" disabled={i === 0} onclick={() => deplacerRegle(i, -1)} aria-label="Monter"><ArrowUp size={13} /></button>
              <button class="btn btn-ghost btn-icon btn-sm" disabled={i === regles.length - 1} onclick={() => deplacerRegle(i, 1)} aria-label="Descendre"><ArrowDown size={13} /></button>
            </div>
            <div class="min-w-0 flex-1">
              <p class="mb-1 text-[12.5px] font-semibold">{r.categorie}</p>
              <textarea class="input h-16 py-1.5 text-[12.5px]" bind:value={r.mots} oninput={() => (reglesModifiees = true)}></textarea>
            </div>
            <button class="btn btn-danger-ghost btn-icon btn-sm" title="Retirer la règle" onclick={() => { regles.splice(i, 1); reglesModifiees = true }}><Trash2 size={14} /></button>
          </div>
        {/each}
        {#if sansRegle.length}
          <div class="flex items-center gap-2 pt-1 text-[12.5px]">
            <span class="text-muted">Ajouter une règle pour :</span>
            {#each sansRegle as c}
              <button class="btn btn-secondary btn-sm" onclick={() => { regles.push({ categorie: c.nom, mots: '' }); reglesModifiees = true }}><Plus size={13} />{c.nom}</button>
            {/each}
          </div>
        {/if}
      </div>
      <div class="flex items-center justify-between gap-2 border-t border-line p-4">
        <button class="btn btn-ghost btn-sm" onclick={() => Api.RetablirRegles().then(chargerRegles).then(() => notify('Règles d’origine rétablies')).catch((e) => notify(String(e), 'error'))}>
          <RotateCcw size={14} />Rétablir les règles d'origine
        </button>
        <div class="flex gap-2">
          <button class="btn btn-secondary" disabled={reglesModifiees} onclick={ouvrirReclassement} title="Appliquer les règles aux actes déjà rangés">
            <Shuffle size={16} />Reclasser les actes existants…
          </button>
          <button class="btn btn-primary" disabled={!reglesModifiees} onclick={enregistrerRegles}><Save size={16} />Enregistrer les règles</button>
        </div>
      </div>
    </div>

    <div class="space-y-4">
      <div class="card space-y-2 p-5 text-[13px]">
        <p class="flex items-center gap-2 font-semibold"><FlaskConical size={15} />Essayer</p>
        <input class="input" placeholder="Objet de l'acte" bind:value={essaiObjet} oninput={tester} />
        <textarea class="input h-20 py-2" placeholder="Texte de la délibération (facultatif)" bind:value={essaiDelib} oninput={tester}></textarea>
        {#if essai}
          <p>Catégorie proposée : <span class="font-semibold">{essai.categorie}</span></p>
          <p class="text-[12px] text-muted">{essai.raison}</p>
        {/if}
        {#if reglesModifiees}<p class="hint">L'essai utilise les règles enregistrées : enregistrez vos modifications pour les essayer.</p>{/if}
      </div>
      <div class="card space-y-2 p-5 text-[13px]">
        <p class="font-semibold">Objets génériques</p>
        <p class="text-[12.5px] text-muted">Pour ces modèles d'acte, l'objet ne dit pas de quoi parle l'acte : la catégorie se lit dans la délibération.</p>
        <ul class="space-y-1.5 text-[12.5px]">
          {#each generiques as m}
            <li>
              <p>{m.objet}</p>
              <p class="text-muted">
                {m.lireDeliberation ? `délibération lue${m.possibles?.length ? ` (${m.possibles.join(', ')})` : ''}, sinon` : 'toujours'} « {m.defaut} »
              </p>
            </li>
          {/each}
        </ul>
      </div>
    </div>
  </div>
{:else if onglet === 'etablissements'}
  <div class="card">
    <div class="px-5 pt-4 pb-2">
      <h2 class="section-title flex items-center gap-2"><Building2 size={16} />Établissements</h2>
      <p class="hint">Ils sont ajoutés automatiquement à l'import des actes (UAI lu dans l'en-tête). Avec plusieurs établissements (cité scolaire), les dossiers sont séparés par UAI.</p>
    </div>
    <table class="table w-full text-[13px]">
      <thead><tr><th class="w-32">UAI</th><th>Nom</th><th>Académie</th><th class="w-28"></th></tr></thead>
      <tbody>
        {#each etablissements as e (e.uai)}
          <tr>
            <td class="font-mono">{e.uai}</td>
            <td><input class="input h-8" bind:value={e.nom} /></td>
            <td><input class="input h-8" bind:value={e.academie} /></td>
            <td class="text-right"><button class="btn btn-secondary btn-sm" onclick={() => enregistrerEtab(e)}>Enregistrer</button></td>
          </tr>
        {/each}
        <tr>
          <td><input class="input h-8 font-mono uppercase" placeholder="0999999Z" bind:value={nouvelEtab.uai} /></td>
          <td><input class="input h-8" placeholder="Nom" bind:value={nouvelEtab.nom} /></td>
          <td><input class="input h-8" placeholder="Académie" bind:value={nouvelEtab.academie} /></td>
          <td class="text-right"><button class="btn btn-primary btn-sm" disabled={!nouvelEtab.uai} onclick={() => enregistrerEtab(nouvelEtab, true)}><Plus size={14} />Ajouter</button></td>
        </tr>
      </tbody>
    </table>
  </div>
{:else if onglet === 'publication'}
  <div class="space-y-4">
    <div class="card p-5 text-[13px]">
      <h2 class="section-title flex items-center gap-2"><Globe size={16} />Dossier public</h2>
      <p class="mt-1 text-muted">
        Organ'act peut copier les actes dans un dossier public, par exemple un dossier synchronisé avec Nuage et partagé en lecture seule. Il garde ses propres
        documents ; le dossier public n'en est qu'un reflet, tenu à jour automatiquement.
      </p>
      <ul class="mt-2 list-disc space-y-0.5 pl-5 text-muted">
        <li>Sont publiés : les actes <span class="font-medium text-ink">affichés</span> (ceux notifiés à l'intéressé seulement si on le demande sur leur fiche), dans leur version signée quand elle existe, et un registre des actes publiés.</li>
        <li>Les pièces jointes ne sont publiées que si elles sont cochées « publique » sur la fiche de l'acte.</li>
        <li>Un acte annulé et remplacé par un rectificatif affiché est retiré. Aucun fichier technique n'est copié, et les fichiers déposés par quelqu'un d'autre ne sont jamais touchés.</li>
      </ul>
      <button class="btn btn-secondary btn-sm mt-3" onclick={() => navigate('aide', { section: 'publication' })}><BookOpen size={14} />Tutoriel : partager le dossier avec Nuage et créer l'affiche</button>
    </div>

    {#each publications as p (p.etablissement.uai)}
      {@const e = p.etablissement}
      {@const occupe = pubEnCours === e.uai}
      <div class="card">
        <div class="flex items-center justify-between gap-3 border-b border-line px-5 py-3">
          <h2 class="section-title flex items-center gap-2"><Building2 size={16} />{e.nom || e.uai} <span class="font-mono text-[12px] font-normal text-muted">{e.uai}</span></h2>
          {#if e.dossierPublic}<span class="badge badge-success">Publication active</span>{:else}<span class="badge badge-neutral">Pas de dossier public</span>{/if}
        </div>
        <div class="grid gap-5 p-5 text-[13px] lg:grid-cols-2">
          <div class="space-y-3">
            <p class="label">Dossier public</p>
            {#if e.dossierPublic}
              <p class="font-mono text-[12px] break-all">{e.dossierPublic}</p>
              {#if p.erreur}
                <div class="alert alert-danger flex gap-2 text-[12.5px]"><TriangleAlert size={15} class="mt-0.5 shrink-0" /><span>{p.erreur}</span></div>
              {:else if p.rapport}
                <p>{p.rapport.actes} acte(s) publié(s), {p.rapport.fichiers} fichier(s) · mis à jour le {dateFr(p.rapport.date.slice(0, 10))} à {p.rapport.date.slice(11)}</p>
              {:else}
                <p class="text-muted">{p.fichiers} fichier(s) publié(s) · mise à jour en attente…</p>
              {/if}
              {#if p.rapport?.problemes?.length}
                <div class="alert alert-warning text-[12.5px]">
                  <p class="font-medium">{p.rapport.problemes.length} fichier(s) laissé(s) de côté :</p>
                  <ul class="mt-1 list-disc space-y-0.5 pl-5">{#each p.rapport.problemes as pb}<li class="break-all">{pb}</li>{/each}</ul>
                </div>
              {/if}
              <div class="flex flex-wrap gap-2">
                <button class="btn btn-primary btn-sm" disabled={occupe} onclick={() => publierMaintenant(e.uai)}>
                  {#if occupe}<Loader2 size={14} class="animate-spin" />{:else}<RefreshCw size={14} />{/if}Mettre à jour maintenant
                </button>
                <button class="btn btn-secondary btn-sm" onclick={() => Api.OuvrirDossierPublic(e.uai).catch((err) => notify(String(err), 'error'))}><FolderOpen size={14} />Ouvrir</button>
                <button class="btn btn-ghost btn-sm" disabled={occupe} onclick={() => choisirDossierPublic(e)}>Changer…</button>
                <button class="btn btn-danger-ghost btn-sm" disabled={occupe} onclick={() => arreterPublication(e)}><X size={14} />Arrêter</button>
              </div>
            {:else}
              <p class="text-muted">Choisissez un dossier vide, réservé à la publication : de préférence un dossier synchronisé avec Nuage.</p>
              <button class="btn btn-primary btn-sm" disabled={occupe} onclick={() => choisirDossierPublic(e)}><FolderOpen size={14} />Choisir le dossier public…</button>
            {/if}
          </div>
          <div class="space-y-3">
            <p class="label">Lien public et affiche</p>
            <div class="flex gap-2">
              <input class="input h-8 font-mono text-[12px]" placeholder="https://nuageXX.apps.education.fr/index.php/s/…" bind:value={liens[e.uai]} onkeydown={(ev) => ev.key === 'Enter' && enregistrerLien(e.uai)} />
              <button class="btn btn-secondary btn-sm" disabled={occupe || (liens[e.uai] ?? '') === e.lienPublic} onclick={() => enregistrerLien(e.uai)}><Save size={14} />Enregistrer</button>
            </div>
            <p class="hint">Collez le lien de partage en lecture seule créé dans Nuage. Organ'act en tire une affiche A4 avec QR code, et l'image du QR code (dossier Exports).</p>
            <div class="flex flex-wrap gap-2">
              <button class="btn btn-secondary btn-sm" disabled={occupe || !e.lienPublic} onclick={() => creerAffiche(e.uai)}><Printer size={14} />Créer l'affiche (PDF)</button>
              <button class="btn btn-secondary btn-sm" disabled={occupe || !e.lienPublic} onclick={() => creerQRCode(e.uai)}><QrCode size={14} />QR code (image)</button>
            </div>
          </div>
        </div>
      </div>
    {:else}
      <div class="card p-5 text-[13px] text-muted">Aucun établissement pour l'instant : il apparaît au premier import d'actes.</div>
    {/each}
  </div>
{:else}
  <div class="grid gap-4 lg:grid-cols-2">
    <div class="card space-y-3 p-5 text-[13px]">
      <h2 class="section-title flex items-center gap-2"><FolderOpen size={16} />Dossier de stockage</h2>
      <p class="font-mono text-[12px] break-all">{info?.stockage}</p>
      {#if info?.installee}
        <p class="text-muted">
          Les actes, leurs pièces jointes et la base d'Organ'act sont rangés dans ce dossier. Vous pouvez les déplacer ailleurs (autre disque, dossier
          synchronisé…) : Organ'act les y emmène et les rouvre.
        </p>
        <div class="flex flex-wrap gap-2">
          <button class="btn btn-secondary btn-sm" onclick={() => Api.OuvrirDossierStockage()}><FolderOpen size={14} />Ouvrir le dossier</button>
          <button class="btn btn-secondary btn-sm" disabled={info.decouverte} onclick={deplacerDonnees}><FolderInput size={14} />Déplacer les données…</button>
          <button class="btn btn-ghost btn-sm" disabled={info.decouverte} onclick={ouvrirAutreDossier}>Ouvrir un autre dossier…</button>
        </div>
        {#if info.decouverte}<p class="text-[12px] text-muted">Quittez d'abord le mode découverte.</p>{/if}
      {:else}
        <p class="text-muted">
          Version portable : le logiciel et ses données sont dans ce dossier. Pour les déplacer, changer de poste ou faire une sauvegarde complète, fermez
          Organ'act et copiez le dossier entier.
        </p>
        <button class="btn btn-secondary btn-sm" onclick={() => Api.OuvrirDossierStockage()}><FolderOpen size={14} />Ouvrir le dossier</button>
      {/if}
      <div class="border-t border-line pt-3">
        <p class="label">Conversion des documents Word</p>
        <p>{moteur ? `Avec ${moteur}` : 'Indisponible : ni Microsoft Word ni LibreOffice sur ce poste'}</p>
      </div>
      <div class="border-t border-line pt-3">
        <p class="label">Version</p>
        <p>{info?.version}</p>
        {#if verifierVersion !== null}
          <label class="mt-2 flex items-center gap-2">
            <input type="checkbox" checked={verifierVersion} onchange={(e) => definirVerificationVersion(e.currentTarget.checked)} />
            Signaler à l'ouverture une nouvelle version publiée sur GitHub
          </label>
          <p class="hint">
            Seule connexion à internet d'Organ'act : une demande de lecture à GitHub, sans aucune donnée de l'établissement ni des actes. La nouvelle version
            est signalée avec un lien ; rien n'est téléchargé ni installé automatiquement.
          </p>
        {/if}
      </div>
    </div>
    <div class="card space-y-3 p-5 text-[13px] lg:order-last">
      <h2 class="section-title flex items-center gap-2"><FolderDown size={16} />Dossier de dépôt des téléchargements</h2>
      <p class="text-muted">
        Réglez votre navigateur pour qu'il enregistre les téléchargements de Dém'Act dans ce dossier : à l'ouverture, l'accueil signale les nouveaux fichiers,
        que vous vérifiez avant de les ranger. Une fois rangés, ils sont déplacés dans son sous-dossier « Importés ».
      </p>
      {#if depot?.dossier}
        <p class="font-mono text-[12px] break-all">{depot.dossier}</p>
        {#if depot.erreur}
          <p class="text-warning">Dossier introuvable : rebranchez le disque, ou choisissez un autre dossier.</p>
        {:else}
          <p class="text-muted">{depot.fichiers.length ? `${depot.fichiers.length} fichier(s) en attente.` : 'Aucun fichier en attente.'}</p>
        {/if}
        <div class="flex flex-wrap gap-2">
          {#if !depot.erreur}<button class="btn btn-secondary btn-sm" onclick={() => Api.OuvrirDossierDepot().catch((e) => notify(String(e), 'error'))}><FolderOpen size={14} />Ouvrir le dossier</button>{/if}
          <button class="btn btn-secondary btn-sm" onclick={choisirDossierDepot}><FolderDown size={14} />Changer de dossier…</button>
          <button class="btn btn-ghost btn-sm" onclick={retirerDossierDepot}><X size={14} />Ne plus utiliser</button>
        </div>
      {:else}
        <p class="text-muted">Aucun dossier de dépôt. Choisissez un dossier réservé à cet usage, en dehors du dossier d'Organ'act et des dossiers publics.</p>
        <button class="btn btn-primary btn-sm" disabled={info?.decouverte} onclick={choisirDossierDepot}><FolderDown size={14} />Choisir le dossier de dépôt…</button>
        {#if info?.decouverte}<p class="hint">Indisponible en mode découverte.</p>{/if}
      {/if}
      <button class="cursor-pointer text-[12.5px] text-primary hover:underline" onclick={() => navigate('aide', { section: 'depot' })}>Voir le tutoriel</button>
    </div>
    <div class="card space-y-3 p-5 text-[13px] lg:order-last">
      <h2 class="section-title flex items-center gap-2"><Megaphone size={16} />Date d'affichage des actes</h2>
      <p class="text-muted">
        Un acte déposé est affiché. Sa date d'affichage, qui est celle où il devient exécutoire, est calculée d'après la date de séance : le jour même pour un
        acte non transmis, 15 jours après pour un acte transmis, 30 jours après pour le budget initial. Pour un acte du chef d'établissement, la date de
        validation du récépissé de transmission sert de date de l'acte. L'acte rejoint le dossier public à cette date, vérifiée à chaque ouverture d'Organ'act.
      </p>
      {#if calculAffichage !== null}
        <label class="flex items-center gap-2">
          <input type="checkbox" checked={calculAffichage} onchange={(e) => definirCalculAffichage(e.currentTarget.checked)} />
          Calculer la date d'affichage des actes déposés
        </label>
        <p class="hint">Décoché : l'acte est affiché à sa date d'import et publié tout de suite. Les actes déjà présents gardent leur date ; elle se modifie sur la fiche de chaque acte.</p>
      {/if}
    </div>
    <div class="card space-y-3 p-5 text-[13px] lg:order-last">
      <h2 class="section-title flex items-center gap-2"><ScanText size={16} />Reconnaissance du texte des documents scannés</h2>
      <p class="text-muted">
        Un PDF scanné ou une photo n'a pas de texte : Organ'act le fait lire par Tesseract, moteur de reconnaissance libre intégré au logiciel (modèle
        français inclus), sur ce poste et sans internet, pour que la recherche le trouve. Les documents ne sont jamais modifiés.
      </p>
      {#if ocr}
        <label class="flex items-center gap-2">
          <input type="checkbox" checked={ocr.actif} disabled={info?.decouverte} onchange={(e) => activerOCR(e.currentTarget.checked)} />
          Reconnaître automatiquement le texte des documents scannés
        </label>
        {#if etatOCR.erreur}
          <p class="text-warning">{etatOCR.erreur[0].toUpperCase() + etatOCR.erreur.slice(1)}.</p>
        {/if}
        {#if etatOCR.enCours}
          <p class="flex items-center gap-2 text-info">
            <Loader2 size={14} class="shrink-0 animate-spin" /><span class="min-w-0 truncate">Lecture en cours{etatOCR.document ? ` : ${etatOCR.document}` : ''} ({ocr.aReconnaitre} restant(s))</span>
          </p>
        {/if}
        <p class="text-muted">
          {ocr.reconnus} document(s) reconnu(s) · {ocr.aReconnaitre} en attente · {ocr.vides} sans texte lisible{ocr.echecs ? ` · ${ocr.echecs} en échec` : ''}
        </p>
        {#if info?.decouverte}<p class="hint">Indisponible en mode découverte.</p>{/if}
        {#if ocr.echecs || etatOCR.erreur}
          <button class="btn btn-secondary btn-sm" onclick={relancerOCR}><RefreshCw size={14} />Réessayer</button>
        {/if}
      {/if}
    </div>
    <div class="card">
      <div class="flex items-center justify-between gap-3 px-5 pt-4 pb-2">
        <div>
          <h2 class="section-title flex items-center gap-2"><DatabaseBackup size={16} />Sauvegardes de la base</h2>
          <p class="hint">Une copie est faite à chaque ouverture (les 10 plus récentes sont gardées), et avant chaque mise à jour du format de la base (les 3 dernières).</p>
        </div>
        <button class="btn btn-primary btn-sm" onclick={() => Api.SauvegarderBase().then((n) => { notify(`Sauvegarde ${n} créée`); return chargerGeneral() }).catch((e) => notify(String(e), 'error'))}>
          <Save size={14} />Sauvegarder maintenant
        </button>
      </div>
      <table class="table w-full text-[12.5px]">
        <tbody>
          {#each sauvegardes as s (s.nom)}
            <tr>
              <td class="font-mono">
                {s.nom}{#if s.nom.startsWith('avant-mise-a-jour-')}<span class="badge badge-info ml-2 font-sans">avant la mise à jour</span>{/if}
              </td>
              <td class="text-muted">{s.date}</td>
              <td class="text-right text-muted">{taille(s.taille)}</td>
            </tr>
          {:else}
            <tr><td class="py-4 text-center text-muted">Aucune sauvegarde pour l'instant.</td></tr>
          {/each}
        </tbody>
      </table>
      <div class="border-t border-line p-3"><button class="btn btn-ghost btn-sm" onclick={() => Api.OuvrirDossierSauvegardes()}><FolderOpen size={14} />Ouvrir le dossier des sauvegardes</button></div>
    </div>
  </div>
{/if}

<Modal bind:open={supOuvert} title="Supprimer la catégorie" subtitle={aSupprimer?.nom} size="sm">
  {#if aSupprimer?.nbActes}
    <label class="label" for="cible">Ranger ses {aSupprimer.nbActes} acte(s) dans</label>
    <select id="cible" class="input" bind:value={cible}>
      {#each categories.filter((c) => c.id !== aSupprimer?.id) as c}<option value={c.id}>{c.nom}</option>{/each}
    </select>
    <p class="hint mt-2">Leurs dossiers seront déplacés.</p>
  {:else}
    <p class="text-[13px]">Cette catégorie ne contient aucun acte.</p>
  {/if}
  {#snippet footer()}
    <button class="btn btn-secondary" onclick={() => (supOuvert = false)}>Annuler</button>
    <button class="btn btn-danger" disabled={occupe} onclick={() => { supOuvert = false; void action(() => Api.SupprimerCategorie(aSupprimer!.id, cible), 'Catégorie supprimée') }}>Supprimer</button>
  {/snippet}
</Modal>

<Modal bind:open={reclassementOuvert} title="Reclasser les actes existants" subtitle="Actes que les règles actuelles rangeraient dans une autre catégorie." size="lg">
  {#if propositions.length === 0}
    <p class="text-[13px]">Tous les actes sont déjà dans la catégorie que proposent les règles.</p>
  {:else}
    <table class="table w-full text-[13px]">
      <thead><tr><th class="w-8"></th><th>Acte</th><th>Catégorie actuelle</th><th>Proposée</th></tr></thead>
      <tbody>
        {#each propositions as p (p.acteId)}
          <tr>
            <td><input type="checkbox" bind:checked={p.coche} /></td>
            <td><p class="font-medium">n° {p.numero} · {p.annee}</p><p class="text-[12px] text-muted">{p.titre}</p></td>
            <td class="text-muted">{p.actuelle}</td>
            <td><p class="font-medium">{p.proposee}</p><p class="text-[11.5px] text-muted">{p.raison}</p></td>
          </tr>
        {/each}
      </tbody>
    </table>
    <p class="hint mt-3">Les dossiers des actes cochés seront déplacés. Fermez les documents ouverts avant de continuer.</p>
  {/if}
  {#snippet footer()}
    <button class="btn btn-secondary" onclick={() => (reclassementOuvert = false)}>Fermer</button>
    {#if propositions.length}
      <button class="btn btn-primary" disabled={reclassementEnCours || !propositions.some((p) => p.coche)} onclick={reclasser}>
        {#if reclassementEnCours}<Loader2 size={16} class="animate-spin" />{:else}<Shuffle size={16} />{/if}Reclasser {propositions.filter((p) => p.coche).length} acte(s)
      </button>
    {/if}
  {/snippet}
</Modal>

<Modal bind:open={choixOuvert} title="Publier dans ce dossier ?" subtitle={choixDossier?.chemin} size="md">
  <div class="space-y-3 text-[13px]">
    <div class="alert alert-warning flex gap-2 text-[12.5px]">
      <TriangleAlert size={15} class="mt-0.5 shrink-0" />
      <div>
        <p class="font-medium">Tout ce qui est copié dans ce dossier pourra être lu par toute personne qui dispose du lien de partage.</p>
        <p class="mt-1">Avant de cocher une pièce jointe « publique », vérifiez qu'elle ne contient pas de données personnelles (noms d'élèves, de familles ou d'agents, coordonnées, informations de santé ou financières…), ou occultez-les.</p>
      </div>
    </div>
    <p>Les actes affichés de <span class="font-medium">{choixDossier?.nom}</span> y seront copiés maintenant, puis tenus à jour automatiquement.</p>
    <p class="text-muted">Choisissez un dossier réservé à la publication. Organ'act ne modifie pas les fichiers qui s'y trouvent déjà.</p>
  </div>
  {#snippet footer()}
    <button class="btn btn-secondary" onclick={() => (choixOuvert = false)}>Annuler</button>
    <button class="btn btn-primary" onclick={confirmerDossierPublic}><Globe size={16} />Publier dans ce dossier</button>
  {/snippet}
</Modal>

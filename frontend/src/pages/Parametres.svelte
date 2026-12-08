<script lang="ts">
  // Paramètres : catégories (les dossiers suivent), règles de classement,
  // établissements, dossier de stockage et sauvegardes de la base.
  import { ArrowDown, ArrowUp, Building2, DatabaseBackup, FlaskConical, FolderOpen, Loader2, Plus, RotateCcw, Save, Shuffle, Tags, Trash2, Wand2 } from '@lucide/svelte'
  import { Api } from '../lib/api'
  import Modal from '../lib/components/Modal.svelte'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { notify } from '../lib/state.svelte'
  import { app, classement, ged, store } from '../lib/wailsjs/go/models'

  type Onglet = 'categories' | 'regles' | 'etablissements' | 'general'
  let onglet = $state<Onglet>('categories')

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
  let nouvelEtab = $state({ uai: '', nom: '', academie: '', adresse: '' })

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
      if (nouveau) nouvelEtab = { uai: '', nom: '', academie: '', adresse: '' }
      await chargerEtablissements()
    } catch (err) {
      notify(String(err), 'error')
    }
  }

  // ------------------------------------------------------------------ Général
  let info = $state<app.AppInfo | null>(null)
  let sauvegardes = $state<app.Sauvegarde[]>([])
  let moteur = $state('')

  async function chargerGeneral() {
    info = await Api.GetAppInfo()
    sauvegardes = await Api.ListeSauvegardes()
    moteur = await Api.GetMoteurConversion()
  }

  const taille = (o: number) => (o > 1 << 20 ? `${(o / (1 << 20)).toFixed(1)} Mo` : `${Math.max(1, Math.round(o / 1024))} Ko`)

  $effect(() => {
    if (onglet === 'categories') void chargerCategories()
    if (onglet === 'regles') void Promise.all([chargerCategories(), chargerRegles()])
    if (onglet === 'etablissements') void chargerEtablissements()
    if (onglet === 'general') void chargerGeneral()
  })
</script>

<PageHeader title="Paramètres" />

<div class="segmented mb-5">
  <button aria-pressed={onglet === 'categories'} onclick={() => (onglet = 'categories')}>Catégories</button>
  <button aria-pressed={onglet === 'regles'} onclick={() => (onglet = 'regles')}>Règles de classement</button>
  <button aria-pressed={onglet === 'etablissements'} onclick={() => (onglet = 'etablissements')}>Établissements</button>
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
{:else}
  <div class="grid gap-4 lg:grid-cols-2">
    <div class="card space-y-3 p-5 text-[13px]">
      <h2 class="section-title flex items-center gap-2"><FolderOpen size={16} />Dossier de stockage</h2>
      <p class="font-mono text-[12px] break-all">{info?.stockage}</p>
      <p class="text-muted">Le logiciel et ses données sont dans ce dossier : pour changer de poste ou faire une sauvegarde complète, copiez le dossier entier.</p>
      <button class="btn btn-secondary btn-sm" onclick={() => Api.OuvrirDossierStockage()}><FolderOpen size={14} />Ouvrir le dossier</button>
      <div class="border-t border-line pt-3">
        <p class="label">Conversion des documents Word</p>
        <p>{moteur ? `Avec ${moteur}` : 'Indisponible : ni Microsoft Word ni LibreOffice sur ce poste'}</p>
      </div>
      <div class="border-t border-line pt-3"><p class="label">Version</p><p>{info?.version}</p></div>
    </div>
    <div class="card">
      <div class="flex items-center justify-between gap-3 px-5 pt-4 pb-2">
        <div>
          <h2 class="section-title flex items-center gap-2"><DatabaseBackup size={16} />Sauvegardes de la base</h2>
          <p class="hint">Une copie est faite à chaque ouverture ; les 10 plus récentes sont gardées.</p>
        </div>
        <button class="btn btn-primary btn-sm" onclick={() => Api.SauvegarderBase().then((n) => { notify(`Sauvegarde ${n} créée`); return chargerGeneral() }).catch((e) => notify(String(e), 'error'))}>
          <Save size={14} />Sauvegarder maintenant
        </button>
      </div>
      <table class="table w-full text-[12.5px]">
        <tbody>
          {#each sauvegardes as s (s.nom)}
            <tr><td class="font-mono">{s.nom}</td><td class="text-muted">{s.date}</td><td class="text-right text-muted">{taille(s.taille)}</td></tr>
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

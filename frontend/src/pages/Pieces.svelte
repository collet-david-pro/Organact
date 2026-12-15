<script lang="ts">
  // Pièces jointes en attente de leur acte : déposées ici, ou importées avec
  // les actes sans acte reconnu dans leur dossier. Organ'act lit leur texte
  // (reconnaissance en arrière-plan pour les images et les scans) et propose
  // les actes qui leur ressemblent, du plus probable au moins probable, avec
  // les caractéristiques communes. L'utilisateur choisit l'acte, puis
  // « Rattacher ».
  import { CheckCircle2, ExternalLink, FileText, Image, Link2, Loader2, Paperclip, ScanText, Trash2, Upload } from '@lucide/svelte'
  import { onDestroy, onMount } from 'svelte'
  import { Api } from '../lib/api'
  import EmptyState from '../lib/components/EmptyState.svelte'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { confirm, notify } from '../lib/state.svelte'
  import { EventsOn, OnFileDrop, OnFileDropOff } from '../lib/wailsjs/runtime/runtime'
  import type { ged } from '../lib/wailsjs/go/models'

  type Acte = ged.ActeACompleter
  type Piece = ged.PieceEnAttente & { choix: number; voirTexte: boolean; enCours: boolean }

  let pieces = $state<Piece[]>([])
  let aCompleter = $state<Acte[]>([])
  let charge = $state(false)
  let ajout = $state(false)
  let survol = $state(false)
  let rattachees = $state(0)

  const images = ['.jpg', '.jpeg', '.png', '.bmp', '.gif', '.webp', '.tif', '.tiff']
  const ext = (p: Piece) => (p.nom.match(/\.[^.]+$/)?.[0] ?? '').toLowerCase()
  const apercu = (p: Piece) => `/organact-fichiers/doc/${p.document.id}${ext(p).startsWith('.tif') ? '?png=1' : ''}`
  const taille = (n: number) => (n < 1024 * 1024 ? `${Math.max(1, Math.round(n / 1024))} Ko` : `${(n / 1024 / 1024).toFixed(1)} Mo`)
  const libelleActe = (a: Acte) => `n° ${a.numero} · ${a.annee} · ${a.titre || a.objet}`
  const origine = (p: Piece) => {
    try {
      return (JSON.parse(p.document.details) as { dossierOrigine?: string }).dossierOrigine ?? ''
    } catch {
      return ''
    }
  }

  // Recharge la liste en gardant les choix déjà faits.
  async function charger() {
    try {
      const [l, a] = await Promise.all([Api.PiecesEnAttente(), Api.ActesACompleter()])
      const avant = new Map(pieces.map((p) => [p.document.id, p]))
      pieces = l.map((p) => {
        const old = avant.get(p.document.id)
        const choix = old?.choix && (p.propositions.some((x) => x.id === old.choix) || a.some((x) => x.id === old.choix)) ? old.choix : (p.propositions[0]?.id ?? 0)
        return { ...p, choix, voirTexte: old?.voirTexte ?? false, enCours: false } as Piece
      })
      aCompleter = a
      charge = true
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  async function ajouter(chemins: string[]) {
    if (!chemins?.length) return
    ajout = true
    try {
      const res = await Api.MettrePiecesEnAttente(chemins)
      const deja = res.filter((r) => r.statut === 'deja_present')
      const erreurs = res.filter((r) => r.statut === 'erreur')
      for (const r of [...deja, ...erreurs]) notify(`${r.chemin.split(/[\\/]/).pop()} : ${r.message}`, r.statut === 'erreur' ? 'error' : 'info')
      await charger()
    } catch (e) {
      notify(String(e), 'error')
    } finally {
      ajout = false
    }
  }

  async function rattacher(p: Piece) {
    if (!p.choix) return
    p.enCours = true
    try {
      const r = await Api.RattacherPieceEnAttente(p.document.id, p.choix)
      if (r.statut === 'erreur') {
        notify(r.message, 'error')
        return
      }
      notify(`${p.nom} : ${r.message}`)
      rattachees++
      await charger()
    } catch (e) {
      notify(String(e), 'error')
    } finally {
      p.enCours = false
    }
  }

  async function supprimer(p: Piece) {
    const ok = await confirm({
      title: 'Supprimer cette pièce en attente ?',
      message: `${p.nom} est retirée d'Organ'act. Le fichier d'origine, s'il existe encore, n'est pas touché.`,
      confirmLabel: 'Supprimer',
      danger: true,
    })
    if (!ok) return
    try {
      await Api.SupprimerPieceEnAttente(p.document.id)
      await charger()
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  onMount(() => {
    void charger()
    OnFileDrop((_x, _y, paths) => {
      survol = false
      void ajouter(paths)
    }, false)
    // Le texte des images et des scans arrive en arrière-plan : les propositions suivent.
    return EventsOn('ocr', () => void charger())
  })
  onDestroy(() => OnFileDropOff())
</script>

<svelte:window ondragenter={() => (survol = true)} ondragleave={(e) => { if (!e.relatedTarget) survol = false }} />

<PageHeader title="Rattacher des pièces jointes" subtitle="Pièces jointes en attente de leur acte : Organ'act propose les actes qui leur ressemblent, du plus probable au moins probable.">
  {#snippet actions()}
    <button class="btn btn-primary" disabled={ajout} onclick={async () => ajouter(await Api.ChoisirPiecesRecues())}><Upload size={16} />Ajouter des fichiers</button>
  {/snippet}
</PageHeader>

<div class="space-y-4">
  <div class="card border-2 border-dashed {survol ? 'border-primary bg-primary-soft' : 'border-line'}">
    {#if ajout}
      <div class="flex items-center justify-center gap-2 p-8 text-[13px]"><Loader2 size={16} class="animate-spin text-primary" />Rangement des fichiers…</div>
    {:else if charge && !pieces.length}
      <EmptyState icon={Paperclip} title="Aucune pièce jointe en attente" text="Glissez ici les pièces reçues à part (PDF, photos, scans, documents Word…). Elles sont rangées en attente, puis proposées aux actes qui leur ressemblent. Les pièces importées avec les actes sans acte dans leur dossier arrivent aussi ici.">
        <button class="btn btn-secondary" onclick={async () => ajouter(await Api.ChoisirPiecesRecues())}><Upload size={16} />Ajouter des fichiers</button>
      </EmptyState>
    {:else}
      <p class="p-4 text-center text-[13px] text-muted">Glissez d'autres fichiers ici pour les mettre en attente.</p>
    {/if}
  </div>

  {#if rattachees}
    <div class="alert alert-success flex items-center gap-2 text-[13px]"><CheckCircle2 size={15} />{rattachees} pièce(s) rattachée(s) depuis l'ouverture de cette page.</div>
  {/if}

  {#each pieces as p (p.document.id)}
    <div class="card space-y-3 p-5 text-[13px]">
      <div class="flex items-start gap-4">
        {#if images.includes(ext(p))}
          <img src={apercu(p)} alt="" class="h-24 w-20 shrink-0 rounded-control border border-line object-cover" />
        {:else}
          <div class="flex h-24 w-20 shrink-0 items-center justify-center rounded-control border border-line bg-surface-2 text-muted">
            {#if ext(p) === '.pdf'}<FileText size={26} />{:else}<Image size={26} />{/if}
          </div>
        {/if}
        <div class="min-w-0 flex-1 space-y-1">
          <div class="flex items-start justify-between gap-2">
            <p class="truncate font-medium" title={p.nom}>{p.nom}</p>
            <div class="flex shrink-0 gap-1">
              <button class="btn btn-ghost btn-icon btn-sm" title="Ouvrir" onclick={() => Api.OuvrirDocument(p.document.id).catch((e) => notify(String(e), 'error'))}><ExternalLink size={14} /></button>
              <button class="btn btn-ghost btn-icon btn-sm" title="Supprimer la pièce en attente" onclick={() => supprimer(p)}><Trash2 size={14} /></button>
            </div>
          </div>
          <p class="text-[12px] text-muted">{taille(p.document.taille)}{origine(p) ? ` · venue de ${origine(p)}` : ''}</p>
          {#if p.texte}
            <button class="flex cursor-pointer items-center gap-1.5 text-[12px] text-primary hover:underline" onclick={() => (p.voirTexte = !p.voirTexte)}>
              <ScanText size={13} />{p.voirTexte ? 'Masquer le texte lu' : 'Voir le texte lu'}
            </button>
            {#if p.voirTexte}<p class="max-h-40 overflow-auto rounded-control bg-surface-2 p-2 text-[12px] whitespace-pre-line">{p.texte}</p>{/if}
          {:else}
            <p class="text-muted">Aucun texte lu pour l'instant : une image ou un scan est lu en arrière-plan (Paramètres › Général), un document Word ne l'est pas.</p>
          {/if}
        </div>
      </div>

      <div class="space-y-1.5 border-t border-line pt-3">
        {#if p.propositions.length}
          <p class="label">Actes proposés, du plus probable au moins probable</p>
          {#each p.propositions as a (a.id)}
            <label class="flex cursor-pointer items-start gap-2 rounded-control border p-2.5 {p.choix === a.id ? 'border-primary bg-primary-soft' : 'border-line'}">
              <input type="radio" class="mt-0.5" name={`choix-${p.document.id}`} checked={p.choix === a.id} onchange={() => (p.choix = a.id)} />
              <span class="min-w-0">
                <span class="block">
                  {libelleActe(a)}
                  {#if a.autreCategorie}<span class="badge badge-warning ml-1" title="La pièce semble d'une autre catégorie que l'acte : proposé sur des indices sûrs">autre catégorie</span>{/if}
                </span>
                <span class="block text-[12px] text-muted">
                  {a.raisons.join(', ')}{a.manquantes > 0 ? ` · ${a.manquantes} pièce(s) manquante(s)` : ''}
                </span>
              </span>
            </label>
          {/each}
        {:else}
          <p class="text-muted">Aucun acte ne partage de caractéristique sûre avec cette pièce (numéro d'acte, montant, date, nom, dossier) : choisissez l'acte dans la liste.</p>
        {/if}
        <div class="flex flex-wrap items-center gap-2 pt-1">
          <select class="input h-8 max-w-md text-[12.5px]" value={String(p.choix)} onchange={(e) => (p.choix = Number(e.currentTarget.value))}>
            <option value="0">{p.propositions.length ? 'Ou un autre acte à compléter…' : 'Choisir un acte à compléter…'}</option>
            {#each p.propositions.filter((a) => !aCompleter.some((x) => x.id === a.id)) as a (a.id)}<option value={String(a.id)}>{libelleActe(a)}</option>{/each}
            {#each aCompleter as a (a.id)}<option value={String(a.id)}>{libelleActe(a)} ({a.manquantes} manquante(s))</option>{/each}
          </select>
          <button class="btn btn-primary btn-sm" disabled={!p.choix || p.enCours} onclick={() => rattacher(p)}>
            {#if p.enCours}<Loader2 size={14} class="animate-spin" />{:else}<Link2 size={14} />{/if}Rattacher
          </button>
        </div>
      </div>
    </div>
  {/each}
</div>

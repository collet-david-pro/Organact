<script lang="ts">
  // Pièces jointes reçues à part (scans, photos, PDF) : Organ'act lit chaque
  // fichier (texte du PDF, ou reconnaissance de texte pour une image ou un
  // scan) et propose les actes auxquels il manque une pièce jointe et qui lui
  // ressemblent. L'utilisateur choisit l'acte, puis « Rattacher ».
  import { CheckCircle2, FileText, Image, Link2, Loader2, Paperclip, ScanText, Upload, X } from '@lucide/svelte'
  import { onDestroy, onMount } from 'svelte'
  import { Api } from '../lib/api'
  import EmptyState from '../lib/components/EmptyState.svelte'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { lireTexte } from '../lib/ocr.svelte'
  import { notify } from '../lib/state.svelte'
  import { OnFileDrop, OnFileDropOff } from '../lib/wailsjs/runtime/runtime'
  import type { ged } from '../lib/wailsjs/go/models'

  type Acte = ged.ActeACompleter
  type Piece = {
    jeton: string
    nom: string
    ext: string
    taille: number
    texte: string
    aLire: boolean
    lecture: 'attente' | 'encours' | 'faite' | 'echec'
    propositions: Acte[]
    choix: number // acte choisi (0 : aucun)
    voirTexte: boolean
    rattachement: boolean
  }

  let pieces = $state<Piece[]>([])
  let aCompleter = $state<Acte[]>([])
  let analyse = $state(false)
  let survol = $state(false)
  let rattachees = $state(0)

  const images = ['.jpg', '.jpeg', '.png', '.bmp', '.gif', '.webp']
  const url = (p: Piece) => `/organact-fichiers/recu/${p.jeton}`
  const taille = (n: number) => (n < 1024 * 1024 ? `${Math.max(1, Math.round(n / 1024))} Ko` : `${(n / 1024 / 1024).toFixed(1)} Mo`)
  const libelleActe = (a: Acte) => `n° ${a.numero} · ${a.annee} · ${a.titre || a.objet}`

  async function chargerACompleter() {
    aCompleter = await Api.ActesACompleter().catch(() => [])
  }

  async function analyser(chemins: string[]) {
    if (!chemins?.length) return
    analyse = true
    try {
      const deja = new Set(pieces.map((p) => p.nom + p.taille))
      const recues = await Api.AnalyserPiecesRecues(chemins)
      for (const r of recues) {
        if (deja.has(r.nom + r.taille)) continue
        pieces.push({ ...r, lecture: r.aLire ? 'attente' : 'faite', choix: r.propositions[0]?.id ?? 0, voirTexte: false, rattachement: false })
      }
    } catch (e) {
      notify(String(e), 'error')
    } finally {
      analyse = false
    }
    void lireEnAttente()
  }

  // Lecture des images et des scans, une pièce à la fois.
  let lectureActive = false
  async function lireEnAttente() {
    if (lectureActive) return
    lectureActive = true
    try {
      for (let p = pieces.find((x) => x.lecture === 'attente'); p; p = pieces.find((x) => x.lecture === 'attente')) {
        p.lecture = 'encours'
        try {
          p.texte = await lireTexte(url(p), p.ext)
          p.lecture = 'faite'
          p.propositions = await Api.ProposerActesPiece(p.texte, p.nom)
          if (!p.choix) p.choix = p.propositions[0]?.id ?? 0
        } catch (e) {
          p.lecture = 'echec'
          console.warn('lecture impossible', p.nom, e)
        }
      }
    } finally {
      lectureActive = false
    }
  }

  async function rattacher(p: Piece) {
    if (!p.choix) return
    p.rattachement = true
    try {
      const r = await Api.RattacherPiece(p.jeton, p.choix, p.lecture === 'faite' && p.aLire ? p.texte : '')
      if (r.statut === 'erreur') {
        notify(r.message, 'error')
        return
      }
      notify(`${p.nom} : ${r.message}`)
      pieces = pieces.filter((x) => x !== p)
      rattachees++
      await chargerACompleter()
      // Un acte complété ne se propose plus.
      const restants = new Set(aCompleter.map((a) => a.id))
      for (const x of pieces) {
        x.propositions = x.propositions.filter((a) => restants.has(a.id))
        if (!restants.has(x.choix)) x.choix = x.propositions[0]?.id ?? 0
      }
    } catch (e) {
      notify(String(e), 'error')
    } finally {
      p.rattachement = false
    }
  }

  onMount(() => {
    void chargerACompleter()
    OnFileDrop((_x, _y, paths) => {
      survol = false
      void analyser(paths)
    }, false)
  })
  onDestroy(() => OnFileDropOff())
</script>

<svelte:window ondragenter={() => (survol = true)} ondragleave={(e) => { if (!e.relatedTarget) survol = false }} />

<PageHeader title="Rattacher des pièces jointes" subtitle="Scans, photos ou PDF reçus à part : Organ'act les lit et propose les actes auxquels il manque une pièce jointe.">
  {#snippet actions()}
    <button class="btn btn-primary" disabled={analyse} onclick={async () => analyser(await Api.ChoisirPiecesRecues())}><Upload size={16} />Choisir des fichiers</button>
  {/snippet}
</PageHeader>

<div class="space-y-4">
  <div class="card border-2 border-dashed {survol ? 'border-primary bg-primary-soft' : 'border-line'}">
    {#if analyse}
      <div class="flex items-center justify-center gap-2 p-8 text-[13px]"><Loader2 size={16} class="animate-spin text-primary" />Lecture des fichiers…</div>
    {:else if !pieces.length}
      <EmptyState icon={Paperclip} title="Glissez ici les pièces jointes reçues" text="PDF, photos ou scans (JPEG, PNG, TIFF…). Le texte des images et des documents scannés est lu sur ce poste, sans internet.">
        <button class="btn btn-secondary" onclick={async () => analyser(await Api.ChoisirPiecesRecues())}><Upload size={16} />Choisir des fichiers</button>
      </EmptyState>
    {:else}
      <p class="p-4 text-center text-[13px] text-muted">Glissez d'autres fichiers ici pour les ajouter à la liste.</p>
    {/if}
  </div>

  {#if rattachees}
    <div class="alert alert-success flex items-center gap-2 text-[13px]"><CheckCircle2 size={15} />{rattachees} pièce(s) rattachée(s) depuis l'ouverture de cette page.</div>
  {/if}
  {#if !aCompleter.length}
    <div class="alert alert-info text-[13px]">Aucun acte n'attend de pièce jointe : les pièces reçues ne peuvent être rattachées que depuis la fiche d'un acte.</div>
  {/if}

  {#each pieces as p (p.jeton)}
    <div class="card space-y-3 p-5 text-[13px]">
      <div class="flex items-start gap-4">
        {#if images.includes(p.ext)}
          <img src={url(p)} alt="" class="h-24 w-20 shrink-0 rounded-control border border-line object-cover" />
        {:else}
          <div class="flex h-24 w-20 shrink-0 items-center justify-center rounded-control border border-line bg-surface-2 text-muted">
            {#if p.ext === '.pdf'}<FileText size={26} />{:else}<Image size={26} />{/if}
          </div>
        {/if}
        <div class="min-w-0 flex-1 space-y-1">
          <div class="flex items-start justify-between gap-2">
            <p class="truncate font-medium" title={p.nom}>{p.nom}</p>
            <button class="btn btn-ghost btn-icon btn-sm" title="Retirer de la liste" onclick={() => (pieces = pieces.filter((x) => x !== p))}><X size={14} /></button>
          </div>
          <p class="text-[12px] text-muted">{taille(p.taille)}</p>
          {#if p.lecture === 'attente' || p.lecture === 'encours'}
            <p class="flex items-center gap-1.5 text-info"><Loader2 size={13} class="animate-spin" />{p.lecture === 'encours' ? 'Lecture du texte…' : 'En attente de lecture…'}</p>
          {:else if p.lecture === 'echec'}
            <p class="text-warning">Texte illisible : choisissez l'acte dans la liste.</p>
          {:else if p.texte}
            <button class="flex cursor-pointer items-center gap-1.5 text-[12px] text-primary hover:underline" onclick={() => (p.voirTexte = !p.voirTexte)}>
              <ScanText size={13} />{p.voirTexte ? 'Masquer le texte lu' : 'Voir le texte lu'}
            </button>
            {#if p.voirTexte}<p class="max-h-40 overflow-auto rounded-control bg-surface-2 p-2 text-[12px] whitespace-pre-line">{p.texte}</p>{/if}
          {:else}
            <p class="text-muted">Aucun texte lu : choisissez l'acte dans la liste.</p>
          {/if}
        </div>
      </div>

      {#if p.lecture !== 'attente' && p.lecture !== 'encours' && aCompleter.length}
        <div class="space-y-1.5 border-t border-line pt-3">
          {#if p.propositions.length}
            <p class="label">Actes proposés</p>
            {#each p.propositions as a (a.id)}
              <label class="flex cursor-pointer items-start gap-2 rounded-control border p-2.5 {p.choix === a.id ? 'border-primary bg-primary-soft' : 'border-line'}">
                <input type="radio" class="mt-0.5" name={`choix-${p.jeton}`} checked={p.choix === a.id} onchange={() => (p.choix = a.id)} />
                <span class="min-w-0">
                  <span class="block">{libelleActe(a)}</span>
                  <span class="block text-[12px] text-muted">
                    {a.manquantes} pièce(s) manquante(s){a.motsCommuns.length ? ` · en commun : ${a.motsCommuns.join(', ')}` : ''}
                  </span>
                </span>
              </label>
            {/each}
          {:else}
            <p class="text-muted">Aucun acte à compléter ne ressemble à ce fichier.</p>
          {/if}
          <div class="flex flex-wrap items-center gap-2 pt-1">
            <select class="input h-8 max-w-md text-[12.5px]" value={String(p.choix)} onchange={(e) => (p.choix = Number(e.currentTarget.value))}>
              <option value="0">{p.propositions.length ? 'Ou un autre acte à compléter…' : 'Choisir un acte à compléter…'}</option>
              {#each aCompleter as a (a.id)}<option value={String(a.id)}>{libelleActe(a)} ({a.manquantes} manquante(s))</option>{/each}
            </select>
            <button class="btn btn-primary btn-sm" disabled={!p.choix || p.rattachement} onclick={() => rattacher(p)}>
              {#if p.rattachement}<Loader2 size={14} class="animate-spin" />{:else}<Link2 size={14} />{/if}Rattacher
            </button>
          </div>
        </div>
      {/if}
    </div>
  {/each}
</div>

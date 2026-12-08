<script lang="ts">
  // Aperçu d'un document sans quitter Organ'act : PDF (PDF.js) ou image.
  // Les autres formats s'ouvrent avec le logiciel associé.
  import { ExternalLink, Loader2, Minus, Plus, X } from '@lucide/svelte'
  import { tick } from 'svelte'
  import { Api } from '../api'
  import { lireFichier, ouvrirPdf, urlDocument, type PdfDocument } from '../pdf'
  import { apercu, notify } from '../state.svelte'

  let chargement = $state(false)
  let nbPages = $state(0)
  let zoom = $state(1)
  let erreur = $state('')
  let pdf: PdfDocument | null = null
  const canvases: HTMLCanvasElement[] = []
  let conteneur = $state<HTMLDivElement>()

  const estPdf = $derived(/\.pdf$/i.test(apercu.nom))
  const estImage = $derived(/\.(png|jpe?g|gif|webp)$/i.test(apercu.nom))

  $effect(() => {
    const id = apercu.id
    if (id && estPdf) void charger(id)
    return () => {
      void pdf?.destroy()
      pdf = null
      nbPages = 0
    }
  })

  async function charger(id: number) {
    chargement = true
    erreur = ''
    try {
      pdf = await ouvrirPdf(await lireFichier(urlDocument(id)))
      nbPages = pdf.numPages
      await tick()
      await dessiner()
    } catch (e) {
      erreur = String(e)
    } finally {
      chargement = false
    }
  }

  async function dessiner() {
    if (!pdf || !conteneur) return
    const largeur = Math.min(conteneur.clientWidth - 48, 980) * zoom
    const dpr = window.devicePixelRatio || 1
    for (let i = 1; i <= pdf.numPages; i++) {
      const page = await pdf.getPage(i)
      const base = page.getViewport({ scale: 1 })
      const vp = page.getViewport({ scale: (largeur / base.width) * dpr })
      const c = canvases[i - 1]
      if (!c) continue
      c.width = vp.width
      c.height = vp.height
      c.style.width = `${vp.width / dpr}px`
      c.style.height = `${vp.height / dpr}px`
      await page.render({ canvas: c, viewport: vp }).promise
    }
  }

  function fermer() {
    apercu.id = 0
  }
  function zoomer(delta: number) {
    zoom = Math.min(2.5, Math.max(0.5, zoom + delta))
    void dessiner()
  }
</script>

<svelte:window onkeydown={(e) => apercu.id && e.key === 'Escape' && fermer()} />

{#if apercu.id}
  <div class="fixed inset-0 z-40 flex flex-col bg-black/70 backdrop-blur-[2px]">
    <div class="flex h-12 shrink-0 items-center gap-2 bg-sidebar px-4 text-[13px] text-white">
      <p class="min-w-0 flex-1 truncate font-medium">{apercu.nom}</p>
      {#if estPdf}
        <span class="text-white/60">{nbPages} page(s)</span>
        <button class="btn btn-ghost btn-icon btn-sm text-white hover:bg-white/10" onclick={() => zoomer(-0.25)} aria-label="Réduire"><Minus size={15} /></button>
        <span class="w-12 text-center">{Math.round(zoom * 100)} %</span>
        <button class="btn btn-ghost btn-icon btn-sm text-white hover:bg-white/10" onclick={() => zoomer(0.25)} aria-label="Agrandir"><Plus size={15} /></button>
      {/if}
      <button class="btn btn-ghost btn-sm text-white hover:bg-white/10" onclick={() => Api.OuvrirDocument(apercu.id).catch((e) => notify(String(e), 'error'))}>
        <ExternalLink size={14} />Ouvrir avec…
      </button>
      <button class="btn btn-ghost btn-icon btn-sm text-white hover:bg-white/10" onclick={fermer} aria-label="Fermer"><X size={17} /></button>
    </div>
    <div class="min-h-0 flex-1 overflow-auto py-6" bind:this={conteneur}>
      {#if estPdf}
        {#if chargement}<p class="flex items-center justify-center gap-2 pt-16 text-white"><Loader2 size={18} class="animate-spin" />Ouverture…</p>{/if}
        {#if erreur}<p class="pt-16 text-center text-white">Aperçu impossible : {erreur}</p>{/if}
        {#each { length: nbPages } as _, i}
          <canvas bind:this={canvases[i]} class="mx-auto mb-4 block bg-white shadow-pop"></canvas>
        {/each}
      {:else if estImage}
        <img src={urlDocument(apercu.id)} alt={apercu.nom} class="mx-auto max-w-[95%] bg-white shadow-pop" />
      {:else}
        <div class="mx-auto mt-16 max-w-md rounded-card bg-surface p-6 text-center text-[13.5px]">
          <p>Pas d'aperçu pour ce format.</p>
          <button class="btn btn-primary mt-4" onclick={() => Api.OuvrirDocument(apercu.id)}><ExternalLink size={15} />Ouvrir avec le logiciel associé</button>
        </div>
      {/if}
    </div>
  </div>
{/if}

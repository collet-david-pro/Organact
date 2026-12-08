<script lang="ts">
  // Éditeur de PDF : apposer des signatures (images PNG) et du texte, puis
  // enregistrer une copie. L'original n'est jamais modifié.
  //
  // Les éléments sont positionnés en fractions de la page affichée (donc
  // indépendants du zoom). À l'enregistrement, PDF.js convertit ces
  // positions en coordonnées PDF (rotation et marges de la page comprises),
  // et pdf-lib dessine les éléments dans une copie du document.
  import { AlertTriangle, ArrowLeft, Loader2, Minus, PenLine, Plus, Save, Stamp, Trash2, Type } from '@lucide/svelte'
  import { PDFDocument, PDFSignature, StandardFonts, degrees, rgb, type PDFFont, type PDFImage } from 'pdf-lib'
  import { onDestroy, onMount, tick } from 'svelte'
  import { Api } from '../lib/api'
  import { lireFichier, ouvrirPdf, urlDocument, urlSignature, type PdfDocument, type PdfPage } from '../lib/pdf'
  import { navigate, notify, route } from '../lib/state.svelte'
  import { store } from '../lib/wailsjs/go/models'

  const acteId = route.params.acteId ?? 0
  const documentId = route.params.documentId ?? 0

  type Elt = {
    id: number
    page: number // index à partir de 0
    kind: 'image' | 'texte'
    x: number // fractions de la page affichée
    y: number
    w: number
    h: number
    signataire?: store.Signataire
    ratio?: number // largeur / hauteur de l'image
    texte?: string
    taille?: number // points
  }
  type PageVue = { page: PdfPage; largeur: number; hauteur: number } // dimensions à l'échelle 1 (points)

  let nomDocument = $state('')
  let signataires = $state<store.Signataire[]>([])
  let pages = $state<PageVue[]>([])
  let elts = $state<Elt[]>([])
  let selection = $state<number | null>(null)
  let pageCourante = $state(0)
  let texteLibre = $state('')
  let tailleTexte = $state(11)
  let chargement = $state(true)
  let enregistrement = $state(false)
  let documentSigne = $state(false)
  let largeurAffichage = $state(820)

  let original: ArrayBuffer
  let pdf: PdfDocument | null = null
  let conteneur: HTMLDivElement
  const canvases: HTMLCanvasElement[] = []
  const wrappers: HTMLDivElement[] = []
  let nextId = 1

  const aujourdhui = new Date().toLocaleDateString('fr-FR')

  onMount(async () => {
    try {
      const [f, s] = await Promise.all([Api.FicheActe(acteId), Api.ListeSignataires()])
      signataires = s
      const doc = f.documents.find((d) => d.id === documentId)
      nomDocument = doc ? doc.nom : ''
      documentSigne = !!doc && ['acte', 'recepisse', 'accuse_reception', 'bordereau'].includes(doc.role)

      original = await lireFichier(urlDocument(documentId))
      try {
        const lib = await PDFDocument.load(original, { ignoreEncryption: true, updateMetadata: false })
        if (lib.getForm().getFields().some((field) => field instanceof PDFSignature)) documentSigne = true
      } catch {
        /* simple détection : sans effet si pdf-lib ne lit pas le document */
      }
      pdf = await ouvrirPdf(original)
      const vues: PageVue[] = []
      for (let i = 1; i <= pdf.numPages; i++) {
        const page = await pdf.getPage(i)
        const vp = page.getViewport({ scale: 1 })
        vues.push({ page, largeur: vp.width, hauteur: vp.height })
      }
      pages = vues
      chargement = false
      await tick()
      largeurAffichage = Math.min(900, Math.max(500, conteneur.clientWidth - 48))
      await dessiner()
    } catch (e) {
      notify(`Ouverture impossible : ${e}`, 'error')
      chargement = false
    }
  })
  onDestroy(() => void pdf?.destroy())

  async function dessiner() {
    const dpr = window.devicePixelRatio || 1
    for (const [i, v] of pages.entries()) {
      const canvas = canvases[i]
      if (!canvas) continue
      const scale = largeurAffichage / v.largeur
      const vp = v.page.getViewport({ scale: scale * dpr })
      canvas.width = vp.width
      canvas.height = vp.height
      canvas.style.width = `${largeurAffichage}px`
      canvas.style.height = `${v.hauteur * scale}px`
      await v.page.render({ canvas, viewport: vp }).promise
    }
  }

  // Page la plus visible : c'est là qu'arrivent les nouveaux éléments.
  function suivrePage() {
    const milieu = conteneur.getBoundingClientRect().top + conteneur.clientHeight / 2
    wrappers.forEach((w, i) => {
      const r = w?.getBoundingClientRect()
      if (r && r.top <= milieu && r.bottom >= milieu) pageCourante = i
    })
  }

  function ajouterSignature(s: store.Signataire) {
    const img = new Image()
    img.onload = () => {
      const v = pages[pageCourante]
      const ratio = img.naturalWidth / img.naturalHeight
      const w = s.type === 'tampon' ? 0.18 : 0.28
      const h = (w * v.largeur) / ratio / v.hauteur
      const id = nextId++
      elts.push({ id, page: pageCourante, kind: 'image', x: 0.62, y: Math.min(0.78, 1 - h - 0.04), w, h, signataire: s, ratio })
      selection = id
      void montrer(id)
    }
    img.src = urlSignature(s.id)
  }

  function ajouterTexte(texte: string) {
    texte = texte.trim()
    if (!texte) return
    const id = nextId++
    elts.push({ id, page: pageCourante, kind: 'texte', x: 0.1, y: 0.82, w: 0, h: 0, texte, taille: tailleTexte })
    selection = id
    texteLibre = ''
    void montrer(id)
  }

  // Amène à l'écran l'élément qui vient d'être ajouté (il peut tomber en bas
  // d'une page, hors de la zone visible).
  async function montrer(id: number) {
    await tick()
    document.querySelector(`[data-elt="${id}"]`)?.scrollIntoView({ block: 'center', behavior: 'smooth' })
  }

  function supprimer(id: number) {
    elts = elts.filter((e) => e.id !== id)
    selection = null
  }

  function tailleSelection(delta: number) {
    const e = elts.find((x) => x.id === selection)
    if (!e) return
    if (e.kind === 'texte') e.taille = Math.max(6, Math.min(48, (e.taille ?? 11) + delta))
    else {
      const v = pages[e.page]
      const w = Math.max(0.05, Math.min(0.9, e.w + delta * 0.02))
      e.w = w
      e.h = (w * v.largeur) / (e.ratio ?? 1) / v.hauteur
    }
  }

  // Glisser-déplacer et redimensionner (poignée en bas à droite des images).
  function demarrer(ev: PointerEvent, e: Elt, mode: 'deplacer' | 'redimensionner') {
    ev.stopPropagation()
    ev.preventDefault()
    selection = e.id
    const wrap = wrappers[e.page].getBoundingClientRect()
    const depart = { x: ev.clientX, y: ev.clientY, ex: e.x, ey: e.y, ew: e.w }
    const cible = ev.currentTarget as HTMLElement
    cible.setPointerCapture(ev.pointerId)
    const bouger = (m: PointerEvent) => {
      const dx = (m.clientX - depart.x) / wrap.width
      const dy = (m.clientY - depart.y) / wrap.height
      if (mode === 'deplacer') {
        e.x = Math.max(0, Math.min(1 - Math.max(e.w, 0.02), depart.ex + dx))
        e.y = Math.max(0, Math.min(1 - Math.max(e.h, 0.01), depart.ey + dy))
      } else {
        const v = pages[e.page]
        e.w = Math.max(0.05, Math.min(1 - e.x, depart.ew + dx))
        e.h = (e.w * v.largeur) / (e.ratio ?? 1) / v.hauteur
      }
    }
    const fin = () => {
      cible.removeEventListener('pointermove', bouger)
      cible.removeEventListener('pointerup', fin)
    }
    cible.addEventListener('pointermove', bouger)
    cible.addEventListener('pointerup', fin)
  }

  // Les polices standard du PDF ne connaissent que l'alphabet Windows-1252 :
  // un caractère hors de cet alphabet est remplacé plutôt que de faire échouer.
  function texteCompatible(font: PDFFont, s: string): string {
    const remplacements: Record<string, string> = { '’': "'", '‘': "'", '“': '"', '”': '"', '–': '-', '—': '-', '…': '...', ' ': ' ', ' ': ' ' }
    let out = ''
    for (const ch of s) {
      const c = remplacements[ch] ?? ch
      try {
        font.encodeText(c)
        out += c
      } catch {
        out += '?'
      }
    }
    return out
  }

  async function enregistrer() {
    if (!elts.length) return
    enregistrement = true
    try {
      const doc = await PDFDocument.load(original, { ignoreEncryption: true, updateMetadata: false })
      const font = await doc.embedFont(StandardFonts.Helvetica)
      const images = new Map<number, PDFImage>()
      const description: string[] = []
      for (const e of elts) {
        const v = pages[e.page]
        const vp = v.page.getViewport({ scale: 1 })
        const page = doc.getPage(e.page)
        const rot = ((page.getRotation().angle % 360) + 360) % 360
        const gauche = e.x * v.largeur
        const haut = e.y * v.hauteur
        if (e.kind === 'image' && e.signataire) {
          let img = images.get(e.signataire.id)
          if (!img) {
            img = await doc.embedPng(await lireFichier(urlSignature(e.signataire.id)))
            images.set(e.signataire.id, img)
          }
          const w = e.w * v.largeur
          const h = e.h * v.hauteur
          // Coin inférieur gauche affiché, converti en coordonnées PDF.
          const [x, y] = vp.convertToPdfPoint(gauche, haut + h)
          page.drawImage(img, { x, y, width: w, height: h, rotate: degrees(rot) })
          description.push(e.signataire.type === 'tampon' ? `tampon « ${e.signataire.nom} »` : `signature de ${e.signataire.nom}`)
        } else if (e.kind === 'texte' && e.texte) {
          const taille = e.taille ?? 11
          e.texte.split('\n').forEach((ligne, i) => {
            // Ligne de base : Arial (police d'affichage sous Windows), interligne 1,2.
            const [x, y] = vp.convertToPdfPoint(gauche, haut + taille * 0.94 + i * taille * 1.2)
            page.drawText(texteCompatible(font, ligne), { x, y, size: taille, font, color: rgb(0, 0, 0), rotate: degrees(rot) })
          })
          description.push(`texte « ${e.texte.split('\n')[0]} »`)
        }
      }
      const bytes = await doc.save()
      let binaire = ''
      for (let i = 0; i < bytes.length; i += 0x8000) binaire += String.fromCharCode(...bytes.subarray(i, i + 0x8000))
      await Api.EnregistrerCopieModifiee(documentId, btoa(binaire), description.join(', '))
      notify('Copie signée enregistrée à côté de l’original')
      navigate('acte', { acteId })
    } catch (e) {
      notify(`Enregistrement impossible : ${e}`, 'error')
    } finally {
      enregistrement = false
    }
  }

  function valide(s: store.Signataire): boolean {
    if (s.type === 'tampon') return true
    const j = new Date().toISOString().slice(0, 10)
    return (!s.valideDu || s.valideDu <= j) && (!s.valideAu || s.valideAu >= j)
  }
  const signataireParDefaut = $derived(signataires.find(valide))
</script>

<svelte:window onkeydown={(e) => { if ((e.key === 'Delete' || e.key === 'Backspace') && selection !== null && !(e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement)) supprimer(selection) }} />

<div class="-mx-8 -my-7 flex h-[calc(100vh-3.5rem)]">
  <!-- Outils -->
  <aside class="flex w-72 shrink-0 flex-col gap-5 overflow-y-auto border-r border-line bg-surface p-5">
    <button class="btn btn-ghost btn-sm -ml-2 self-start" onclick={() => navigate('acte', { acteId })}><ArrowLeft size={15} />Retour à l'acte</button>
    <div>
      <p class="text-[15px] font-semibold">Signer, annoter</p>
      <p class="truncate text-[12px] text-muted" title={nomDocument}>{nomDocument}</p>
    </div>

    {#if documentSigne}
      <div class="alert alert-warning flex gap-2 text-[12px]">
        <AlertTriangle size={15} class="mt-0.5 shrink-0" />
        <span>Ce PDF porte une signature électronique : la copie modifiée ne l'aura plus. L'original est conservé, intact.</span>
      </div>
    {/if}

    <div>
      <p class="label mb-2 flex items-center gap-1.5"><PenLine size={14} />Signatures</p>
      {#if signataires.filter((s) => s.type !== 'tampon').length === 0}
        <p class="text-[12.5px] text-muted">Aucune signature enregistrée. <button class="cursor-pointer text-primary underline" onclick={() => navigate('signatures')}>En ajouter</button></p>
      {/if}
      <div class="space-y-2">
        {#each signataires.filter((s) => s.type !== 'tampon') as s (s.id)}
          {@const ok = valide(s)}
          <button
            class="w-full cursor-pointer rounded-control border border-line p-2 text-left transition-colors hover:border-primary disabled:cursor-not-allowed disabled:opacity-50"
            disabled={!ok}
            onclick={() => ajouterSignature(s)}
            title={ok ? 'Ajouter cette signature sur la page courante' : 'Délégation hors période de validité'}
          >
            <div class="damier mb-1.5 flex h-14 items-center justify-center rounded-[6px]"><img src={urlSignature(s.id)} alt="" class="max-h-12 max-w-full" /></div>
            <p class="text-[12.5px] font-medium">{s.nom}</p>
            <p class="text-[11.5px] text-muted">{s.fonction}{!ok ? ' · délégation expirée' : ''}</p>
          </button>
        {/each}
      </div>
    </div>

    {#if signataires.some((s) => s.type === 'tampon')}
      <div>
        <p class="label mb-2 flex items-center gap-1.5"><Stamp size={14} />Tampons</p>
        <div class="space-y-2">
          {#each signataires.filter((s) => s.type === 'tampon') as s (s.id)}
            <button class="w-full cursor-pointer rounded-control border border-line p-2 text-left transition-colors hover:border-primary" onclick={() => ajouterSignature(s)} title="Ajouter ce tampon sur la page courante">
              <div class="damier mb-1.5 flex h-16 items-center justify-center rounded-[6px]"><img src={urlSignature(s.id)} alt="" class="max-h-14 max-w-full" /></div>
              <p class="text-[12.5px] font-medium">{s.nom}</p>
            </button>
          {/each}
        </div>
      </div>
    {/if}

    <div>
      <p class="label mb-2 flex items-center gap-1.5"><Type size={14} />Texte</p>
      <div class="mb-2 flex flex-wrap gap-1.5">
        <button class="btn btn-secondary btn-sm" onclick={() => ajouterTexte(aujourdhui)}>Date du jour</button>
        <button class="btn btn-secondary btn-sm" onclick={() => ajouterTexte('Lu et approuvé')}>Lu et approuvé</button>
        {#if signataireParDefaut}
          <button class="btn btn-secondary btn-sm" onclick={() => ajouterTexte(`${signataireParDefaut.nom}\n${signataireParDefaut.fonction}`)}>Nom et fonction</button>
        {/if}
      </div>
      <textarea class="input h-20 py-2" placeholder="Texte libre…" bind:value={texteLibre}></textarea>
      <div class="mt-2 flex items-center gap-2">
        <select class="input h-8 w-24 text-[12.5px]" bind:value={tailleTexte}>
          {#each [8, 9, 10, 11, 12, 14, 16, 20] as t}<option value={t}>{t} pt</option>{/each}
        </select>
        <button class="btn btn-secondary btn-sm flex-1" disabled={!texteLibre.trim()} onclick={() => ajouterTexte(texteLibre)}>Ajouter le texte</button>
      </div>
    </div>

    {#if selection !== null}
      <div class="rounded-control border border-line p-3">
        <p class="label mb-2">Élément sélectionné</p>
        <div class="flex gap-1.5">
          <button class="btn btn-secondary btn-icon btn-sm" title="Plus petit" onclick={() => tailleSelection(-1)}><Minus size={14} /></button>
          <button class="btn btn-secondary btn-icon btn-sm" title="Plus grand" onclick={() => tailleSelection(1)}><Plus size={14} /></button>
          <button class="btn btn-danger-ghost btn-sm ml-auto" onclick={() => supprimer(selection!)}><Trash2 size={14} />Retirer</button>
        </div>
        <p class="hint mt-2">Glissez l'élément pour le déplacer.</p>
      </div>
    {/if}

    <div class="mt-auto space-y-2">
      <p class="text-[12px] text-muted">{elts.length} élément(s) · page {pageCourante + 1} sur {pages.length}</p>
      <button class="btn btn-primary w-full" disabled={!elts.length || enregistrement} onclick={enregistrer}>
        {#if enregistrement}<Loader2 size={16} class="animate-spin" />Enregistrement…{:else}<Save size={16} />Enregistrer une copie{/if}
      </button>
    </div>
  </aside>

  <!-- Pages -->
  <div class="min-w-0 flex-1 overflow-y-auto bg-surface-2 py-6" bind:this={conteneur} onscroll={suivrePage}>
    {#if chargement}
      <div class="flex items-center justify-center gap-3 pt-20 text-[13.5px]"><Loader2 size={18} class="animate-spin text-primary" />Ouverture du document…</div>
    {/if}
    {#each pages as v, i}
      <div
        class="relative mx-auto mb-6 bg-white shadow-card"
        style="width: {largeurAffichage}px; height: {(v.hauteur * largeurAffichage) / v.largeur}px"
        bind:this={wrappers[i]}
        role="presentation"
        onpointerdown={() => { selection = null; pageCourante = i }}
      >
        <canvas bind:this={canvases[i]} class="block"></canvas>
        {#each elts.filter((e) => e.page === i) as e (e.id)}
          {#if e.kind === 'image' && e.signataire}
            <div
              data-elt={e.id}
              class="absolute cursor-move {selection === e.id ? 'outline-2 outline-primary outline-dashed' : 'hover:outline hover:outline-primary/50'}"
              style="left: {e.x * 100}%; top: {e.y * 100}%; width: {e.w * 100}%; height: {e.h * 100}%"
              role="presentation"
              onpointerdown={(ev) => demarrer(ev, e, 'deplacer')}
            >
              <img src={urlSignature(e.signataire.id)} alt="" class="pointer-events-none h-full w-full select-none" draggable="false" />
              {#if selection === e.id}
                <div class="absolute -right-1.5 -bottom-1.5 size-3 cursor-nwse-resize rounded-full bg-primary" role="presentation" onpointerdown={(ev) => demarrer(ev, e, 'redimensionner')}></div>
              {/if}
            </div>
          {:else if e.kind === 'texte'}
            <div
              data-elt={e.id}
              class="absolute cursor-move whitespace-pre text-black {selection === e.id ? 'outline-2 outline-primary outline-dashed' : 'hover:outline hover:outline-primary/50'}"
              style="left: {e.x * 100}%; top: {e.y * 100}%; font-family: Arial, Helvetica, sans-serif; font-size: {((e.taille ?? 11) * largeurAffichage) / v.largeur}px; line-height: 1.2"
              role="presentation"
              onpointerdown={(ev) => demarrer(ev, e, 'deplacer')}
            >{e.texte}</div>
          {/if}
        {/each}
      </div>
    {/each}
  </div>
</div>

<style>
  .damier {
    background-color: #fff;
    background-image: linear-gradient(45deg, #eef0f4 25%, transparent 25%), linear-gradient(-45deg, #eef0f4 25%, transparent 25%),
      linear-gradient(45deg, transparent 75%, #eef0f4 75%), linear-gradient(-45deg, transparent 75%, #eef0f4 75%);
    background-size: 12px 12px;
    background-position: 0 0, 0 6px, 6px -6px, -6px 0;
  }
</style>

// Reconnaissance du texte des documents scannés avec Tesseract, moteur libre
// embarqué dans l'application (WebAssembly, modèle français inclus, voir
// vite.config.ts) : tout se passe sur le poste, sans réseau. Les pages des
// PDF sont rendues avec PDF.js, puis lues une à une.
//
// En arrière-plan, la file tenue par le moteur Go (PDF sans texte, images)
// est traitée document par document ; le texte reconnu rejoint la recherche.
import { createWorker, OEM, type Worker } from 'tesseract.js'
import { relaxedSimd, simd } from 'wasm-feature-detect'
import { Api } from './api'
import { lireFichier, ouvrirPdf, urlDocument } from './pdf'
import { EventsOn } from './wailsjs/runtime/runtime'

/** Pages lues au plus par document (au-delà, le reste est ignoré). */
const MAX_PAGES = 100
/** Résolution de lecture : 300 points par pouce, 4 000 pixels au plus. */
const DPI = 300
const MAX_PX = 4000
const SEUIL_TEXTE = 40

export const etatOCR = $state({ enCours: false, faits: 0, erreur: '', document: '' })

// Les fichiers du moteur sont lus par la page, puis confiés au worker sous
// forme d'adresses « blob: » : le worker n'a rien à télécharger lui-même.
async function blobDe(chemin: string, type: string): Promise<string> {
  const r = await fetch(chemin)
  if (!r.ok) throw new Error(`${chemin} introuvable (${r.status})`)
  return URL.createObjectURL(new Blob([await r.arrayBuffer()], { type }))
}

async function creerMoteur(): Promise<Worker> {
  const variante = (await relaxedSimd()) ? 'relaxedsimd-lstm' : (await simd()) ? 'simd-lstm' : 'lstm'
  const [worker, coeur, modele] = await Promise.all([
    blobDe('/tesseract/worker.min.js', 'text/javascript'),
    blobDe(`/tesseract/tesseract-core-${variante}.wasm.js`, 'text/javascript'),
    blobDe('/tesseract/fra.traineddata.gz', 'application/octet-stream'),
  ])
  return createWorker('fra', OEM.LSTM_ONLY, {
    workerPath: worker,
    workerBlobURL: false,
    // Le fragment est ignoré au chargement ; tesseract.js reconnaît ainsi
    // un fichier (« …js ») et lit « <langPath>/fra.traineddata.gz » dans le blob.
    corePath: `${coeur}#tesseract-core.js`,
    langPath: `${modele}#`,
    gzip: true,
    cacheMethod: 'none',
  })
}

let moteur: Promise<Worker> | null = null
function obtenirMoteur(): Promise<Worker> {
  moteur ??= creerMoteur().catch((e) => {
    moteur = null
    throw e
  })
  return moteur
}

const pause = (ms: number) => new Promise((r) => setTimeout(r, ms))

async function lireCanvas(canvas: HTMLCanvasElement): Promise<string> {
  const w = await obtenirMoteur()
  const { data } = await w.recognize(canvas)
  return data.text.trim()
}

/** Lit le texte d'une image (PNG, JPEG, BMP, GIF, WebP…). */
async function lireImage(blob: Blob): Promise<string> {
  const bitmap = await createImageBitmap(blob)
  const echelle = Math.min(1, MAX_PX / Math.max(bitmap.width, bitmap.height))
  const canvas = document.createElement('canvas')
  canvas.width = Math.round(bitmap.width * echelle)
  canvas.height = Math.round(bitmap.height * echelle)
  const ctx = canvas.getContext('2d')!
  ctx.fillStyle = '#fff'
  ctx.fillRect(0, 0, canvas.width, canvas.height)
  ctx.drawImage(bitmap, 0, 0, canvas.width, canvas.height)
  bitmap.close()
  try {
    return await lireCanvas(canvas)
  } finally {
    canvas.width = canvas.height = 0
  }
}

/** Lit le texte de chaque page d'un PDF (scanné), pages séparées par une ligne vide. */
async function lirePdf(data: ArrayBuffer): Promise<string> {
  const doc = await ouvrirPdf(data)
  const textes: string[] = []
  try {
    for (let n = 1; n <= Math.min(doc.numPages, MAX_PAGES); n++) {
      const page = await doc.getPage(n)
      const base = page.getViewport({ scale: 1 })
      const echelle = Math.min(DPI / 72, MAX_PX / Math.max(base.width, base.height))
      const vue = page.getViewport({ scale: echelle })
      const canvas = document.createElement('canvas')
      canvas.width = Math.round(vue.width)
      canvas.height = Math.round(vue.height)
      const ctx = canvas.getContext('2d')!
      ctx.fillStyle = '#fff'
      ctx.fillRect(0, 0, canvas.width, canvas.height)
      try {
        await page.render({ canvas, viewport: vue }).promise
        const t = await lireCanvas(canvas)
        if (t) textes.push(t)
      } finally {
        canvas.width = canvas.height = 0
        page.cleanup()
      }
    }
  } finally {
    await doc.destroy()
  }
  return textes.join('\n\n')
}

/**
 * Lit le texte d'un fichier servi par le moteur Go (document rangé ou pièce
 * reçue). Les images TIFF sont converties en PNG par le moteur Go.
 */
export async function lireTexte(url: string, ext: string): Promise<string> {
  ext = ext.toLowerCase()
  if (ext === '.pdf') return lirePdf(await lireFichier(url))
  const tiff = ext === '.tif' || ext === '.tiff'
  const r = await fetch(tiff ? `${url}?png=1` : url)
  if (!r.ok) throw new Error(`fichier inaccessible (${r.status})`)
  return lireImage(await r.blob())
}

// File d'arrière-plan.
let demande = false
let actif = false

/** Demande le traitement des documents en attente de reconnaissance. */
export function demanderReconnaissance() {
  demande = true
  if (!actif) void traiterFile()
}

async function traiterFile() {
  actif = true
  try {
    while (demande) {
      demande = false
      etatOCR.faits = 0
      for (;;) {
        const lot = await Api.DocumentsAReconnaitre(5)
        if (!lot.documents.length) break
        etatOCR.enCours = true
        try {
          await obtenirMoteur()
          etatOCR.erreur = ''
        } catch (e) {
          // Moteur impossible à charger : les documents restent dans la file.
          etatOCR.erreur = `moteur de reconnaissance indisponible : ${e}`
          return
        }
        let perime = false
        for (const d of lot.documents) {
          etatOCR.document = d.nom
          let etat = 'reconnu'
          let message = ''
          let texte = ''
          try {
            texte = await lireTexte(urlDocument(d.id), d.ext)
            if (texte.length < SEUIL_TEXTE) etat = 'vide'
          } catch (e) {
            etat = 'echec'
            message = String(e)
          }
          if (!(await Api.EnregistrerOCR(lot.base, d.id, etat, message, texte))) {
            perime = true // autre base ouverte entre-temps
            break
          }
          etatOCR.faits++
          await pause(150) // laisse respirer l'interface
        }
        if (perime) demande = true
      }
    }
  } catch (e) {
    etatOCR.erreur = String(e)
  } finally {
    actif = false
    etatOCR.enCours = false
    etatOCR.document = ''
  }
}

/** Lance la reconnaissance en arrière-plan (à l'ouverture, puis à chaque signal du moteur Go). */
export function demarrerReconnaissance() {
  EventsOn('ocr', demanderReconnaissance)
  setTimeout(demanderReconnaissance, 3000) // après l'ouverture de l'accueil
}

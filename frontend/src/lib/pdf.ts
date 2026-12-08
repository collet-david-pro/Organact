// Affichage des PDF avec PDF.js (version « legacy », compatible avec les
// WebView2 anciens des postes jamais mis à jour). Tout est embarqué : le
// worker est inclus par Vite, les fichiers annexes sont dans public/pdfjs.
import * as pdfjs from 'pdfjs-dist/legacy/build/pdf.mjs'
import workerUrl from 'pdfjs-dist/legacy/build/pdf.worker.min.mjs?url'

pdfjs.GlobalWorkerOptions.workerSrc = workerUrl

export type PdfDocument = Awaited<ReturnType<typeof pdfjs.getDocument>['promise']>
export type PdfPage = Awaited<ReturnType<PdfDocument['getPage']>>

/** Adresse interne d'un document rangé (servi par le moteur Go). */
export const urlDocument = (id: number) => `/organact-fichiers/doc/${id}`
/** Adresse interne d'une image de signature. */
export const urlSignature = (id: number) => `/organact-fichiers/signature/${id}`

export function ouvrirPdf(data: ArrayBuffer): Promise<PdfDocument> {
  return pdfjs.getDocument({
    data: new Uint8Array(data.slice(0)),
    cMapUrl: '/pdfjs/cmaps/',
    cMapPacked: true,
    standardFontDataUrl: '/pdfjs/standard_fonts/',
    wasmUrl: '/pdfjs/wasm/',
    iccUrl: '/pdfjs/iccs/',
    isEvalSupported: false,
  }).promise
}

/** Lit un fichier servi par le moteur Go. */
export async function lireFichier(url: string): Promise<ArrayBuffer> {
  const r = await fetch(url)
  if (!r.ok) throw new Error(`fichier inaccessible (${r.status})`)
  return r.arrayBuffer()
}

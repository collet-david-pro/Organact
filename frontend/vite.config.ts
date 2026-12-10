import { cpSync, existsSync } from 'node:fs'
import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import tailwindcss from '@tailwindcss/vite'

// Fichiers annexes de PDF.js (polices standard, tables de caractères,
// décodeurs, profils de couleur), copiés dans public/ pour être embarqués :
// l'application n'accède jamais au réseau.
const pdfjs = 'node_modules/pdfjs-dist'
for (const dir of ['cmaps', 'standard_fonts', 'wasm', 'iccs']) {
  if (existsSync(`${pdfjs}/${dir}`)) cpSync(`${pdfjs}/${dir}`, `public/pdfjs/${dir}`, { recursive: true })
}

// Moteur de reconnaissance de texte Tesseract (WebAssembly) et modèle
// français, copiés de même : la lecture des scans se fait sur le poste.
const tesseract = {
  'node_modules/tesseract.js/dist/worker.min.js': 'worker.min.js',
  'node_modules/tesseract.js-core/tesseract-core-lstm.wasm.js': 'tesseract-core-lstm.wasm.js',
  'node_modules/tesseract.js-core/tesseract-core-simd-lstm.wasm.js': 'tesseract-core-simd-lstm.wasm.js',
  'node_modules/tesseract.js-core/tesseract-core-relaxedsimd-lstm.wasm.js': 'tesseract-core-relaxedsimd-lstm.wasm.js',
  'node_modules/@tesseract.js-data/fra/4.0.0_best_int/fra.traineddata.gz': 'fra.traineddata.gz',
}
for (const [src, dest] of Object.entries(tesseract)) {
  if (existsSync(src)) cpSync(src, `public/tesseract/${dest}`)
}

// Interface embarquée dans l'exécutable par Wails (frontend/dist).
export default defineConfig({
  plugins: [svelte(), tailwindcss()],
})

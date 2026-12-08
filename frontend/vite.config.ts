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

// Interface embarquée dans l'exécutable par Wails (frontend/dist).
export default defineConfig({
  plugins: [svelte(), tailwindcss()],
})

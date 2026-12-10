// Régénère les captures d'écran de la documentation (docs/images/app-*.png)
// à partir de l'interface compilée et de DONNÉES FICTIVES (mock.js) :
// aucune donnée réelle, aucun moteur Go nécessaire.
//
//   cd frontend && npm install && npm run build && cd ..
//   node docs/captures/capture.mjs
//
// Utilise playwright-core (dépendance de développement de frontend/) et son
// navigateur Chromium (npx playwright-core install chromium, une fois).
import fs from 'node:fs'
import http from 'node:http'
import path from 'node:path'
import { createRequire } from 'node:module'

const racine = path.resolve(import.meta.dirname, '..', '..')
const require = createRequire(path.join(racine, 'frontend', 'package.json'))
const { chromium } = require('playwright-core')
const { PDFDocument, StandardFonts, rgb } = require('pdf-lib')

const dist = path.join(racine, 'frontend', 'dist')
const sortie = path.join(racine, 'docs', 'images')
if (!fs.existsSync(path.join(dist, 'index.html'))) {
  console.error("Interface non compilée : lancez d'abord « npm run build » dans frontend/.")
  process.exit(1)
}

// ---------------------------------------------------------------- Documents fictifs

async function contratFictif() {
  const doc = await PDFDocument.create()
  const page = doc.addPage([595, 842])
  const f = await doc.embedFont(StandardFonts.Helvetica)
  const g = await doc.embedFont(StandardFonts.HelveticaBold)
  let y = 780
  const ligne = (t, { taille = 10.5, gras = false, x = 60, espace = 15 } = {}) => {
    page.drawText(t, { x, y, size: taille, font: gras ? g : f, color: rgb(0.1, 0.1, 0.12) })
    y -= espace
  }
  ligne('CONTRAT DE MAINTENANCE DES PHOTOCOPIEURS', { taille: 15, gras: true, espace: 30 })
  ligne('Entre les soussignés :', { gras: true, espace: 18 })
  ligne('Le Collège des Tilleuls, 12 rue des Écoles, 99000 Villefictive (UAI 0999999Z),')
  ligne("représenté par sa principale, Mme Camille Martin, ci-après « l'établissement »,", { espace: 20 })
  ligne('et la société Copitech Services (fictive), 3 avenue du Papier, 99100 Imprimeville,')
  ligne('ci-après « le prestataire ».', { espace: 26 })
  const articles = [
    ['Article 1 - Objet', ['Le présent contrat a pour objet la maintenance préventive et curative des', 'quatre photocopieurs installés dans les locaux de l\'établissement.']],
    ['Article 2 - Durée', ['Le contrat est conclu pour une durée de quatre ans à compter du 1er janvier 2027.', 'Il peut être résilié chaque année avec un préavis de trois mois.']],
    ['Article 3 - Prix', ['Le coût de la maintenance est fixé à 0,004 € HT par copie noir et blanc et', 'à 0,04 € HT par copie couleur, pièces et main-d\'œuvre comprises.']],
    ['Article 4 - Interventions', ['Le prestataire intervient dans un délai de huit heures ouvrées après', 'le signalement d\'une panne par l\'établissement.']],
  ]
  for (const [titre, lignes] of articles) {
    ligne(titre, { gras: true, espace: 16 })
    for (const l of lignes) ligne(l)
    y -= 12
  }
  y -= 10
  ligne('Fait à Villefictive, en deux exemplaires.', { espace: 40 })
  page.drawText("Pour l'établissement", { x: 60, y, size: 10.5, font: g })
  page.drawText('Pour le prestataire', { x: 340, y, size: 10.5, font: g })
  y -= 15
  page.drawText('La principale, Camille Martin', { x: 60, y, size: 10, font: f })
  page.drawText('Le directeur, Paul Lefèvre', { x: 340, y, size: 10, font: f })
  page.drawRectangle({ x: 60, y: y - 120, width: 200, height: 105, borderColor: rgb(0.8, 0.8, 0.85), borderWidth: 1 })
  page.drawRectangle({ x: 340, y: y - 120, width: 200, height: 105, borderColor: rgb(0.8, 0.8, 0.85), borderWidth: 1 })
  page.drawText('Document fictif, produit pour la documentation.', { x: 60, y: 40, size: 8, font: f, color: rgb(0.5, 0.5, 0.55) })
  return Buffer.from(await doc.save())
}

// Signatures manuscrites fictives (tracés SVG rendus en PNG transparent).
const signatures = {
  1: '<path d="M12 70 C 30 20, 46 18, 48 52 S 60 96, 78 46 S 100 14, 112 58 S 130 80, 150 40 C 160 22, 170 30, 168 50 C 166 66, 186 66, 206 44 M 120 78 C 160 74, 210 70, 260 62" />',
  2: '<path d="M14 58 C 26 26, 52 24, 46 58 C 42 84, 70 80, 84 52 C 94 32, 104 40, 106 60 C 108 78, 128 70, 140 48 L 150 72 C 168 40, 188 36, 200 56 M 40 82 C 100 86, 170 84, 230 76" />',
}

async function signaturePNG(navigateur, id) {
  const p = await navigateur.newPage({ viewport: { width: 280, height: 100 }, deviceScaleFactor: 2 })
  await p.setContent(`<style>html,body{margin:0;background:transparent}</style>
    <svg width="280" height="100" viewBox="0 0 280 100" fill="none" stroke="#1e3a8a" stroke-width="3.2" stroke-linecap="round" stroke-linejoin="round">${signatures[id]}</svg>`)
  const png = await p.screenshot({ omitBackground: true })
  await p.close()
  return png
}

// ---------------------------------------------------------------- Serveur

const types = { '.html': 'text/html', '.js': 'text/javascript', '.mjs': 'text/javascript', '.css': 'text/css', '.woff2': 'font/woff2', '.svg': 'image/svg+xml', '.png': 'image/png', '.wasm': 'application/wasm', '.bcmap': 'application/octet-stream' }

function serveur(fichiers) {
  return http.createServer((req, res) => {
    let p = decodeURIComponent(new URL(req.url, 'http://x').pathname)
    if (fichiers[p]) {
      res.writeHead(200, { 'Content-Type': p.includes('signature') ? 'image/png' : 'application/pdf' })
      return res.end(fichiers[p])
    }
    if (p.startsWith('/organact-fichiers/doc/')) {
      res.writeHead(200, { 'Content-Type': 'application/pdf' })
      return res.end(fichiers.contrat)
    }
    if (p === '/') p = '/index.html'
    const f = path.join(dist, p)
    if (!f.startsWith(dist) || !fs.existsSync(f)) {
      res.writeHead(404)
      return res.end()
    }
    res.writeHead(200, { 'Content-Type': types[path.extname(f)] || 'application/octet-stream' })
    fs.createReadStream(f).pipe(res)
  })
}

// ---------------------------------------------------------------- Scènes

const navigateur = await chromium.launch()
const fichiers = {
  contrat: await contratFictif(),
  '/organact-fichiers/signature/1': await signaturePNG(navigateur, 1),
  '/organact-fichiers/signature/2': await signaturePNG(navigateur, 2),
}
const srv = serveur(fichiers).listen(4731)
const mock = fs.readFileSync(path.join(import.meta.dirname, 'mock.js'), 'utf8')

async function ouvrir(theme = 'light', options = '') {
  const page = await navigateur.newPage({ viewport: { width: 1360, height: 860 }, deviceScaleFactor: 1.5 })
  page.on('pageerror', (e) => console.error('Erreur de la page :', e.message))
  await page.addInitScript(mock)
  await page.goto(`http://localhost:4731/?theme=${theme}${options}`)
  await page.waitForTimeout(600)
  return page
}
const menu = (page, libelle) => page.click(`nav button:has-text("${libelle}")`)
const photo = async (page, nom) => {
  await page.waitForTimeout(500)
  await page.screenshot({ path: path.join(sortie, nom) })
  console.log('  ' + nom)
}

console.log('Captures dans docs/images :')
let page = await ouvrir()
await photo(page, 'app-accueil.png')

await menu(page, 'Actes')
await photo(page, 'app-actes.png')

await page.click('text=Contrat de maintenance des photocopieurs')
await photo(page, 'app-fiche-acte.png')
await page.locator('h2:has-text("Historique")').scrollIntoViewIfNeeded()
await photo(page, 'app-historique.png')
await page.locator('main').evaluate((m) => m.scrollTo(0, 0))

await page.click('button:has-text("PDF combiné")')
await photo(page, 'app-pdf-combine.png')
await page.keyboard.press('Escape')

await page.click('button[title="Aperçu"]:has-text("Contrat de maintenance")')
await page.waitForSelector('canvas')
await page.waitForTimeout(1200)
await photo(page, 'app-apercu.png')
await page.keyboard.press('Escape')

await page.click('tr:has-text("Contrat de maintenance") button[title^="Signer"]')
await page.waitForSelector('canvas')
await page.waitForTimeout(1200)
await page.click('aside button:has-text("Camille Martin")')
await page.waitForTimeout(400)
await page.click('aside button:has-text("Date du jour")')
// Place la signature et la date dans le cadre « Pour l'établissement ».
const deplacer = async (selecteur, fx, fy) => {
  const el = await page.$(selecteur)
  await el.scrollIntoViewIfNeeded()
  await page.waitForTimeout(600)
  const boite = await (await page.$('div.relative.mx-auto')).boundingBox()
  const b = await el.boundingBox()
  await page.mouse.move(b.x + 10, b.y + 10)
  await page.mouse.down()
  await page.mouse.move(boite.x + boite.width * fx + 10, boite.y + boite.height * fy + 10, { steps: 8 })
  await page.mouse.up()
}
await deplacer('div.relative.mx-auto div.cursor-move:has(img)', 0.115, 0.6)
await deplacer('div.relative.mx-auto div.cursor-move.whitespace-pre', 0.115, 0.675)
await page.click('div.relative.mx-auto div.cursor-move:has(img)')
await photo(page, 'app-signature.png')

await menu(page, 'Séances')
await page.click("text=Conseil d'administration · séance n° 2")
await photo(page, 'app-seances.png')

await menu(page, 'Dossiers')
await page.click('button:has-text("Voyage à Rome 2027")')
await photo(page, 'app-dossiers.png')

await menu(page, 'Ajouter des actes')
await page.click('button:has-text("Choisir des fichiers")')
await photo(page, 'app-ajout.png')

await menu(page, 'Rattacher des PJ')
await page.locator('button:has-text("Choisir des fichiers")').first().click()
await photo(page, 'app-pieces.png')

await menu(page, 'Signatures')
await photo(page, 'app-signatures.png')

await menu(page, 'Paramètres')
await page.click('.segmented button:has-text("Règles de classement")')
await page.fill('input[placeholder="Objet de l\'acte"]', 'Passation de conventions, de contrats et de marchés')
await page.fill('textarea[placeholder^="Texte de la délibération"]', 'Contrat de maintenance des photocopieurs pour quatre ans.')
await photo(page, 'app-parametres.png')

await page.click('.segmented button:has-text("Publication")')
await photo(page, 'app-publication.png')
await page.close()

page = await ouvrir('dark')
await menu(page, 'Actes')
await photo(page, 'app-actes-sombre.png')
await page.close()

page = await ouvrir('light', '&decouverte')
await menu(page, 'À propos')
await photo(page, 'app-decouverte.png')
await page.close()

page = await ouvrir('light', '&conversion')
await photo(page, 'app-mise-a-jour.png')
await page.close()

// Couverture et aperçu de partage (hub, réseaux) : l'accueil, affiché en
// 1440 × 756 puis réduit à 1200 × 630.
page = await navigateur.newPage({ viewport: { width: 1440, height: 756 }, deviceScaleFactor: 1200 / 1440 })
await page.addInitScript(mock)
await page.goto('http://localhost:4731/?theme=light')
await page.waitForTimeout(800)
await photo(page, 'couverture.png')

await navigateur.close()
srv.close()

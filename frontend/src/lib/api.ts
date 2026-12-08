// Accès aux services Go. Les fonctions sont générées par Wails dans
// ./wailsjs (ne pas modifier ces fichiers : `make bindings` les régénère).
import * as Api from './wailsjs/go/app/App'
import { app, ged, store } from './wailsjs/go/models'

export { Api }
export type Analyse = app.Analyse
export type AppInfo = app.AppInfo
export type Fiche = app.Fiche
export type DocumentFiche = app.DocumentFiche
export type Resultat = ged.Resultat
export type Demande = ged.Demande
export type Categorie = store.Categorie
export type ActeResume = store.ActeResume
export type FiltreActes = store.FiltreActes

/** Libellés des émetteurs. */
export const emetteurs: Record<string, string> = {
  CA: "Conseil d'administration",
  CP: 'Commission permanente',
  CE: "Chef d'établissement",
}

/** Libellés des statuts de suivi. */
export const statuts: Record<string, string> = {
  importe: 'Importé',
  affichable: 'Affichable',
  affiche: 'Affiché',
  sans_suite: 'Classé sans suite',
}

/** AAAA-MM-JJ → JJ/MM/AAAA. */
export function dateFr(iso: string): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(iso ?? '')
  return m ? `${m[3]}/${m[2]}/${m[1]}` : ''
}

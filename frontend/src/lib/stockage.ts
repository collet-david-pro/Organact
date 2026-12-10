// Dossier des données de la version installée : déplacer les données, ou
// ouvrir un autre dossier. La page est rechargée pour que toutes les vues
// repartent du nouveau dossier.
import { Api } from './api'
import { confirm, notify } from './state.svelte'

export async function deplacerDonnees(): Promise<void> {
  const ok = await confirm({
    title: 'Déplacer les données',
    message:
      "Choisissez le nouvel emplacement (autre disque, dossier synchronisé…). Organ'act y déplace ses données : base, actes et pièces jointes, signatures, sauvegardes et exports. Dans un dossier qui contient déjà d'autres fichiers, elles sont rangées dans un sous-dossier « Organ'act ». Fermez avant les documents d'actes ouverts dans d'autres logiciels. En cas d'échec, rien ne bouge.",
    confirmLabel: 'Choisir le nouvel emplacement',
  })
  if (!ok) return
  const dir = await Api.ChoisirDossierStockage()
  if (!dir) return
  notify('Déplacement des données en cours…', 'info')
  try {
    const res = await Api.DeplacerStockage(dir)
    sessionStorage.setItem(
      'organact-message',
      res.reste
        ? `Données déplacées dans ${res.dossier}. Quelques fichiers de l'ancien dossier n'ont pas pu être supprimés : vous pouvez effacer ${res.reste}.`
        : `Données déplacées dans ${res.dossier}.`,
    )
    location.reload()
  } catch (e) {
    notify(String(e), 'error')
  }
}

export async function ouvrirAutreDossier(): Promise<void> {
  const ok = await confirm({
    title: 'Ouvrir un autre dossier',
    message:
      "Organ'act ouvrira le dossier choisi : un dossier Organ'act existant (par exemple celui d'une version portable), ou un dossier vide pour repartir de zéro. Les données du dossier actuel ne sont pas déplacées : elles restent où elles sont. Pour les emmener, utilisez plutôt « Déplacer les données ».",
    confirmLabel: 'Choisir le dossier',
  })
  if (!ok) return
  const dir = await Api.ChoisirDossierStockage()
  if (!dir) return
  try {
    await Api.DefinirStockage(dir)
    location.reload()
  } catch (e) {
    notify(String(e), 'error')
  }
}

<script lang="ts">
  // Aide intégrée, consultable hors ligne : prise en main et questions
  // fréquentes.
  import { ChevronDown } from '@lucide/svelte'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { navigate, type Page } from '../lib/state.svelte'

  const etapes: { titre: string; texte: string; page?: Page; lien?: string }[] = [
    { titre: 'Ajouter les actes', texte: "Téléchargez les actes depuis Dém'Act, puis glissez les PDF (ou le dossier) sur « Ajouter des actes ». Vérifiez la catégorie proposée et cliquez sur « Enregistrer ». Les récépissés, accusés de réception et bordereaux se déposent de la même façon : ils rejoignent leur acte. L'export CSV de Dém'Act met à jour l'état des actes.", page: 'ajout', lien: 'Ajouter des actes' },
    { titre: 'Fournir les pièces jointes', texte: "L'accueil indique les actes incomplets. Ouvrez un acte et glissez ses pièces jointes dans la zone prévue : elles sont numérotées et rangées avec lui. Une pièce déjà rangée avec un autre acte est rattachée sans copie. Les documents Word sont convertis en PDF si Word ou LibreOffice est installé.", page: 'actes', lien: 'Actes' },
    { titre: 'Signer un contrat', texte: "Dans « Signatures », définissez un mot de passe, puis enregistrez les signatures (image PNG à fond transparent) et le tampon de l'établissement. Sur la fiche d'un acte, l'icône crayon d'un PDF ouvre l'éditeur : cliquez sur une signature, glissez-la à sa place, ajoutez la date, puis « Enregistrer une copie ». L'original n'est jamais modifié.", page: 'signatures', lien: 'Signatures' },
    { titre: 'Produire les PDF', texte: "Sur la fiche d'un acte, « PDF combiné » réunit l'acte et ses pièces. La page « Séances » produit le PDF d'une séance entière, la page « Dossiers » celui d'un dossier thématique, et le bouton « Registre » de la liste des actes le registre en PDF et pour Excel (dossier Exports).", page: 'seances', lien: 'Séances' },
    { titre: "Suivre l'affichage", texte: "Quand un acte apparaît dans les « Actes affichables » de Dém'Act, marquez-le « affichable », puis « affiché » avec la date et le mode. L'accueil rappelle ce qui reste à afficher. Après dix ans, les actes à verser aux archives départementales sont signalés.", page: 'accueil', lien: 'Accueil' },
    { titre: 'Sauvegarder', texte: "Faites régulièrement une sauvegarde complète (page « Sauvegardes ») sur une clé USB ou un serveur. Elle sert aussi à changer de poste, ou à importer les actes d'un autre établissement d'une cité scolaire.", page: 'sauvegardes', lien: 'Sauvegardes' },
  ]

  const questions: [string, string][] = [
    ["Où sont rangés mes documents ?", "Dans le dossier « Actes », à côté de l'exécutable : un dossier par année, puis par catégorie, puis un dossier par acte. Les fichiers techniques (base, sauvegardes automatiques, signatures) sont dans le dossier masqué « organact_donnees »."],
    ["Puis-je modifier les fichiers dans l'Explorateur ?", "Mieux vaut passer par Organ'act. Si un fichier est supprimé, déplacé ou modifié à la main, la page « Contrôle du dossier » le signale et propose une réparation. Les fichiers rangés sont en lecture seule pour éviter les erreurs."],
    ['Pourquoi un acte est-il « À ranger » ?', "Aucune règle de classement n'a reconnu son objet. Choisissez sa catégorie sur sa fiche, et ajoutez au besoin des mots-clés dans Paramètres › Règles de classement."],
    ["Que devient la signature électronique de Dém'Act ?", "Les PDF téléchargés depuis Dém'Act portent une signature électronique. Organ'act ne les modifie jamais : une copie signée ou un PDF combiné ne la contient plus, mais l'original reste intact dans le dossier de l'acte."],
    ['Windows affiche « Windows a protégé votre ordinateur »', "L'exécutable n'est pas signé par un éditeur. Choisissez « Informations complémentaires », puis « Exécuter quand même »."],
    ['Comment changer de poste ?', "Fermez Organ'act et copiez le dossier entier (exécutable, « Actes » et « organact_donnees ») sur le nouveau poste. Ou faites une sauvegarde complète, puis « Restaurer » sur le nouveau poste."],
    ['Le logiciel se connecte-t-il à internet ?', "Jamais. Aucune donnée ne quitte le poste."],
    ['Un message dit que le dossier est ouvert sur un autre poste', "Organ'act ne s'ouvre que sur un poste à la fois. Fermez-le sur l'autre poste. Si celui-ci a été éteint brutalement, supprimez le fichier « verrou » indiqué dans le message."],
  ]
  let ouverte = $state(-1)
</script>

<PageHeader title="Aide" subtitle="Prise en main et questions fréquentes." />

<div class="grid gap-4 lg:grid-cols-2">
  <div class="card p-5">
    <h2 class="section-title mb-3">Prise en main</h2>
    <ol class="space-y-4">
      {#each etapes as e, i}
        <li class="flex gap-3 text-[13px]">
          <span class="flex size-7 shrink-0 items-center justify-center rounded-full bg-primary-soft font-semibold text-primary">{i + 1}</span>
          <div>
            <p class="font-semibold">{e.titre}</p>
            <p class="mt-0.5 text-muted">{e.texte}</p>
            {#if e.page}<button class="mt-1 cursor-pointer text-[12.5px] text-primary hover:underline" onclick={() => navigate(e.page!)}>Aller à « {e.lien} »</button>{/if}
          </div>
        </li>
      {/each}
    </ol>
  </div>
  <div class="card self-start">
    <h2 class="section-title px-5 pt-4 pb-2">Questions fréquentes</h2>
    <ul class="divide-y divide-line">
      {#each questions as [q, r], i}
        <li>
          <button class="flex w-full cursor-pointer items-center justify-between gap-3 px-5 py-3 text-left text-[13px] font-medium" onclick={() => (ouverte = ouverte === i ? -1 : i)}>
            {q}<ChevronDown size={15} class="shrink-0 text-muted transition-transform {ouverte === i ? 'rotate-180' : ''}" />
          </button>
          {#if ouverte === i}<p class="px-5 pb-4 text-[13px] text-muted">{r}</p>{/if}
        </li>
      {/each}
    </ul>
  </div>
</div>

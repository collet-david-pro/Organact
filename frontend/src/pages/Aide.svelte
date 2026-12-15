<script lang="ts">
  // Aide intégrée, consultable hors ligne : prise en main, dossier de dépôt
  // des téléchargements, publication en ligne (tutoriel Nuage) et questions
  // fréquentes.
  import { ChevronDown, FolderDown, Globe, Info, TriangleAlert } from '@lucide/svelte'
  import { onMount } from 'svelte'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { navigate, route, type Page } from '../lib/state.svelte'

  const etapes: { titre: string; texte: string; page?: Page; lien?: string }[] = [
    { titre: 'Ajouter les actes', texte: "Téléchargez les actes depuis Dém'Act, puis glissez les PDF (ou le dossier) sur « Ajouter des actes ». Vérifiez la catégorie proposée et cliquez sur « Enregistrer ». Les récépissés, accusés de réception et bordereaux se déposent de la même façon : ils rejoignent leur acte. Les pièces jointes aussi : rangées dans le même dossier que leur acte, elles lui sont rattachées ; les autres attendent dans « Rattacher des PJ ». L'export CSV de Dém'Act met à jour l'état des actes. Pour aller plus vite, un dossier de dépôt peut recevoir directement les téléchargements (voir le tutoriel ci-dessous).", page: 'ajout', lien: 'Ajouter des actes' },
    { titre: 'Fournir les pièces jointes', texte: "L'accueil indique les actes incomplets et les pièces en attente. Ouvrez un acte et glissez ses pièces jointes dans la zone prévue : elles sont numérotées et rangées avec lui. Les pièces reçues à part se déposent dans « Rattacher des PJ », qui propose les actes qui leur ressemblent. Une pièce déjà rangée avec un autre acte est rattachée sans copie. Les documents Word sont convertis en PDF si Word ou LibreOffice est installé.", page: 'actes', lien: 'Actes' },
    { titre: 'Signer un contrat', texte: "Dans « Signatures », définissez un mot de passe, puis enregistrez les signatures (image PNG à fond transparent) et le tampon de l'établissement. Sur la fiche d'un acte, l'icône crayon d'un PDF ouvre l'éditeur : cliquez sur une signature, glissez-la à sa place, ajoutez la date, puis « Enregistrer une copie ». L'original n'est jamais modifié.", page: 'signatures', lien: 'Signatures' },
    { titre: 'Produire les PDF', texte: "Sur la fiche d'un acte, « PDF combiné » réunit l'acte et ses pièces ; il est publié dans le dossier public avec l'acte, et ses pièces passent en publique. La page « Séances » produit le PDF d'une séance entière, la page « Dossiers » celui d'un dossier thématique, et le bouton « Registre » de la liste des actes le registre en PDF et pour Excel (dossier Exports).", page: 'seances', lien: 'Séances' },
    { titre: "Suivre l'affichage", texte: "Un acte déposé est affiché ; sa date d'affichage, qui est celle où il devient exécutoire, est calculée : la date de séance pour un acte non transmis, 15 jours après pour un acte transmis, 30 jours après pour le budget initial (date de validation du récépissé pour un acte du chef d'établissement). Il rejoint le dossier public à cette date, vérifiée à chaque ouverture d'Organ'act ; l'accueil liste les prochains affichages. La date et le mode se modifient sur la fiche. Un acte rejeté en séance est classé sans suite (archivé). Après dix ans, les actes à verser aux archives départementales sont signalés.", page: 'accueil', lien: 'Accueil' },
    { titre: 'Sauvegarder', texte: "Faites régulièrement une sauvegarde complète (page « Sauvegardes ») sur une clé USB ou un serveur. Elle sert aussi à changer de poste, ou à importer les actes d'un autre établissement d'une cité scolaire.", page: 'sauvegardes', lien: 'Sauvegardes' },
    { titre: 'Publier en ligne (facultatif)', texte: "Organ'act peut copier les actes affichés dans un dossier public, partagé en lecture seule avec Nuage, et produire une affiche à QR code. Voir le tutoriel ci-dessous." },
  ]

  // Tutoriel du dossier de dépôt : les menus des navigateurs peuvent évoluer.
  const tutoDepot: { titre: string; texte: string[]; parametres?: boolean }[] = [
    {
      titre: 'Créer le dossier',
      texte: [
        "Dans l'Explorateur, créez un dossier réservé aux téléchargements de Dém'Act, par exemple « Téléchargements Dém'Act » dans Documents.",
        "Il doit être en dehors du dossier d'Organ'act et des dossiers publics : Organ'act refuse ces emplacements.",
      ],
    },
    {
      titre: "Le choisir dans Organ'act",
      texte: ["Paramètres › Général › « Choisir le dossier de dépôt… », puis sélectionnez le dossier créé."],
      parametres: true,
    },
    {
      titre: 'Régler le navigateur',
      texte: [
        "Microsoft Edge ou Google Chrome : Paramètres › Téléchargements › Emplacement › « Modifier », puis choisissez le dossier.",
        "Firefox : Paramètres › Général › Téléchargements › « Enregistrer les fichiers dans » › « Parcourir », puis choisissez le dossier.",
        "Ce réglage vaut pour tous les téléchargements. Pour ne l'appliquer qu'à Dém'Act, activez plutôt « Toujours demander où enregistrer les fichiers » et choisissez le dossier de dépôt au moment de télécharger.",
      ],
    },
    {
      titre: "Télécharger depuis Dém'Act",
      texte: ["Téléchargez comme d'habitude les actes, récépissés, accusés de réception, bordereaux et l'export CSV : ils arrivent dans le dossier de dépôt."],
    },
    {
      titre: 'Vérifier et ranger',
      texte: [
        "À l'ouverture d'Organ'act, l'accueil indique le nombre de fichiers en attente : « Examiner » les présente dans « Ajouter des actes ». Le bouton « Dossier de dépôt » de cette page fait de même à tout moment.",
        "Vérifiez la catégorie proposée, puis « Enregistrer ». Rien n'est rangé sans votre accord.",
      ],
    },
  ]
  const bonASavoirDepot = [
    "Une fois rangés, les fichiers sont déplacés dans le sous-dossier « Importés » du dossier de dépôt : il ne reste que les nouveaux. Vous pouvez vider « Importés » quand vous voulez, Organ'act garde sa propre copie.",
    "Un fichier déjà rangé et téléchargé une seconde fois n'est pas ajouté en double : il rejoint aussi « Importés ».",
    "Les fichiers qui ne sont pas des documents Dém'Act (pièces jointes, par exemple) restent dans le dossier de dépôt : ajoutez-les depuis la fiche de l'acte, puis supprimez-les ou déplacez-les.",
    "Organ'act ne regarde que les PDF et l'export CSV posés directement dans le dossier, pas ceux des sous-dossiers.",
  ]

  // Tutoriel générique : les menus de Nuage peuvent évoluer d'une version à l'autre.
  const tuto: { titre: string; texte: string[] }[] = [
    {
      titre: 'Créer le dossier dans Nuage',
      texte: [
        "Connectez-vous à Nuage depuis le portail apps.education.fr, puis créez un dossier réservé à la publication, par exemple « Actes publics ».",
        "Notez l'adresse de votre Nuage, visible dans la barre d'adresse du navigateur : https://nuageXX.apps.education.fr, où XX est un numéro (02, 03…).",
      ],
    },
    {
      titre: 'Installer le client de synchronisation',
      texte: [
        "Téléchargez le client de synchronisation Nextcloud (Nuage repose sur Nextcloud), depuis votre espace Nuage ou le site de Nextcloud, et installez-le.",
        "Au premier lancement, indiquez l'adresse de votre Nuage, connectez-vous, puis choisissez de synchroniser le dossier « Actes publics » avec un dossier de l'ordinateur.",
      ],
    },
    {
      titre: "Le choisir comme dossier public dans Organ'act",
      texte: [
        "Paramètres › Publication › « Choisir le dossier public… », puis sélectionnez le dossier synchronisé sur l'ordinateur (et non le dossier d'Organ'act).",
        "Organ'act y copie aussitôt les actes affichés, puis le tient à jour. Le client envoie les fichiers dans Nuage : vérifiez qu'ils y apparaissent.",
      ],
    },
    {
      titre: 'Créer le lien public en lecture seule',
      texte: [
        "Dans Nuage, ouvrez le partage du dossier « Actes publics » (icône de partage), puis créez un lien de partage. Laissez-le en lecture seule : ni modification ni dépôt de fichiers.",
        "N'ajoutez pas de date d'expiration : passé cette date, le QR code de l'affiche ne mènerait plus nulle part. Un mot de passe est inutile pour des actes publics. Copiez le lien.",
      ],
    },
    {
      titre: "Créer l'affiche",
      texte: [
        "Collez le lien dans Paramètres › Publication › « Lien public » et enregistrez. « Créer l'affiche (PDF) » produit une page A4 avec le QR code, prête à imprimer et à afficher.",
        "« QR code (image) » donne l'image seule, pour le site de l'établissement, l'ENT ou une lettre aux familles. Les deux fichiers sont dans le dossier Exports.",
      ],
    },
    {
      titre: 'Vérifier',
      texte: [
        "Scannez l'affiche avec un téléphone, ou ouvrez le lien dans une fenêtre de navigation privée : le dossier doit s'afficher sans connexion, sans bouton pour modifier ou déposer.",
      ],
    },
  ]
  const bonASavoir = [
    "Organ'act ne se connecte jamais à internet : il écrit dans le dossier de l'ordinateur, et c'est le client Nuage qui envoie les fichiers. Les mises à jour partent quand le poste est allumé et le client lancé.",
    "Chaque acte marqué « affiché » est publié, dans sa version signée quand elle existe. Un acte notifié à l'intéressé n'est publié que si vous cochez « Publier quand même » sur sa fiche. Un acte annulé et remplacé par un rectificatif affiché est retiré.",
    "Les pièces jointes ne sont publiées que si elles sont cochées « publique » sur la fiche de l'acte.",
    "Pour arrêter : Paramètres › Publication › « Arrêter », puis supprimez le lien de partage dans Nuage.",
    "Avec un autre outil (serveur de l'établissement, autre service de stockage) la démarche est la même : un dossier de l'ordinateur, synchronisé et partagé en lecture seule.",
  ]

  let sectionPublication = $state<HTMLElement>()
  let sectionDepot = $state<HTMLElement>()
  onMount(() => {
    if (route.params.section === 'publication') sectionPublication?.scrollIntoView({ behavior: 'smooth', block: 'start' })
    if (route.params.section === 'depot') sectionDepot?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  })

  const questions: [string, string][] = [
    ["Où sont rangés mes documents ?", "Dans le dossier des données, indiqué dans « À propos » et dans « Paramètres » : à côté de organact.exe pour la version portable, dans le dossier choisi au premier lancement pour la version installée. Le dossier « Actes » contient un dossier par année, puis par catégorie, puis un dossier par acte. Les fichiers techniques (base, sauvegardes automatiques, signatures) sont dans le dossier masqué « organact_donnees »."],
    ['Version installée ou version portable ?', "Les deux font la même chose. La version installée (organact-installation.exe) s'installe sans droits administrateur, avec un raccourci dans le menu Démarrer, et range les données dans le dossier de votre choix. La version portable (ZIP) se décompresse dans un dossier qui contient aussi les données : pratique sur une clé ou un serveur. Pour passer de la portable à l'installée, choisissez au premier lancement le dossier qui contenait organact.exe."],
    ['Comment essayer sans toucher à mes actes ?', "Le mode découverte (« À propos », ou l'accueil quand aucun acte n'est rangé) ouvre Organ'act sur une quinzaine d'actes fictifs. Tout peut être essayé ; en le quittant, les exemples sont effacés et vos données reviennent telles quelles."],
    ["Puis-je modifier les fichiers dans l'Explorateur ?", "Mieux vaut passer par Organ'act. Si un fichier est supprimé, déplacé ou modifié à la main, la page « Contrôle du dossier » le signale et propose une réparation. Les fichiers rangés sont en lecture seule pour éviter les erreurs."],
    ['Pourquoi un acte est-il « À ranger » ?', "Aucune règle de classement n'a reconnu son objet. Choisissez sa catégorie sur sa fiche, et ajoutez au besoin des mots-clés dans Paramètres › Règles de classement."],
    ["Que devient la signature électronique de Dém'Act ?", "Les PDF téléchargés depuis Dém'Act portent une signature électronique. Organ'act ne les modifie jamais : une copie signée ou un PDF combiné ne la contient plus, mais l'original reste intact dans le dossier de l'acte."],
    ['Windows affiche « Windows a protégé votre ordinateur »', "Organ'act (installateur ou exécutable) n'est pas signé par un éditeur. Choisissez « Informations complémentaires », puis « Exécuter quand même »."],
    ['L\'antivirus signale une menace dans Organ\'act', "C'est une fausse alerte de Microsoft Defender, fréquente pour les logiciels récents non signés. Si le fichier vient bien de la page Releases du projet : Sécurité Windows › Protection contre les virus et menaces › Historique de protection, ouvrez l'alerte, puis Actions › « Autoriser sur l'appareil ». Sur un poste géré, demandez à votre service informatique."],
    ['Comment déplacer mes données ailleurs (autre disque, dossier synchronisé) ?', "Avec la version installée : « Paramètres » › « Général » › « Déplacer les données… », puis choisissez le nouvel emplacement. Organ'act y emmène la base, les actes, les signatures, les sauvegardes et les exports, puis les rouvre ; en cas d'échec, rien ne bouge. « Ouvrir un autre dossier… » sert à l'inverse à reprendre un dossier Organ'act existant sans rien déplacer. Avec la version portable, fermez Organ'act et déplacez le dossier entier."],
    ['Comment changer de poste ?', "Faites une sauvegarde complète, puis « Restaurer » sur le nouveau poste. Ou fermez Organ'act et copiez le dossier des données entier (« Actes » et « organact_donnees », avec organact.exe pour la version portable) sur le nouveau poste ; avec la version installée, choisissez-le au premier lancement."],
    ["Que deviennent mes données quand je mets Organ'act à jour ?", "Elles sont conservées : relancez le nouvel installateur, Organ'act fermé. Quand une version change le format des données, Organ'act l'annonce à son ouverture et ne touche à rien avant votre accord : il propose d'abord une sauvegarde complète (base et documents, en un fichier), puis convertit la base en gardant une copie de celle d'avant (Paramètres › Général, « avant la mise à jour »). Une fois convertie, la base ne s'ouvre plus avec les versions précédentes : la sauvegarde complète faite juste avant permet d'y revenir."],
    ["Puis-je restaurer une sauvegarde faite avec une ancienne version ?", "Oui : « Sauvegardes » › Restaurer (ou Importer). Organ'act l'indique avant de commencer et convertit ses données au format de la version installée. Une sauvegarde faite avec une version plus récente est refusée sans rien modifier : mettez d'abord Organ'act à jour."],
    ['Puis-je chercher dans un document scanné ?', "Oui. Le texte des PDF scannés et des images est reconnu par Tesseract, moteur de reconnaissance libre intégré à Organ'act (modèle français inclus), sur ce poste et sans internet, en arrière-plan après chaque ajout : quelques secondes par page. Paramètres › Général indique l'avancement. L'écriture manuscrite n'est pas reconnue, et le document n'est jamais modifié."],
    ["J'ai reçu une pièce jointe à part (scan, photo) : comment la ranger ?", "Menu « Rattacher des PJ » : glissez le fichier (ou plusieurs). Il est rangé parmi les pièces en attente, et son texte est lu, même sur une photo ou un scan (en arrière-plan). Organ'act propose les actes qui lui ressemblent, du plus probable au moins probable, en indiquant les points communs : même dossier d'origine, numéro de l'acte cité, montant, date, nom (entreprise, destination…), même catégorie. Un acte d'une autre catégorie n'est proposé que sur au moins deux indices sûrs, et il est signalé. Vérifiez la proposition (ou choisissez un autre acte dans la liste), puis « Rattacher »."],
    ["J'ai les pièces jointes avant les actes : que faire ?", "Déposez-les dans « Ajouter des actes » ou dans « Rattacher des PJ » : elles attendent leur acte dans le dossier « _Pièces jointes en attente ». Une fois les actes importés, la page « Rattacher des PJ » les leur propose ; si elles venaient du même dossier que l'acte, c'est le premier indice retenu."],
    ["Comment passer d'un acte à l'autre ?", "Sur la fiche d'un acte, « Précédent » et « Suivant » (ou Alt + flèche gauche ou droite) suivent la liste des actes telle que vous l'avez filtrée et dans son ordre. En revenant sur la liste, vous retrouvez vos filtres."],
    ["Quand un acte est-il publié dans le dossier public ?", "À sa date d'affichage : le jour même pour un acte non transmis, 15 jours après la séance pour un acte transmis, 30 jours après pour le budget initial. Organ'act vérifie les dates à chaque ouverture (et chaque jour s'il reste ouvert). Pour afficher les actes dès leur import, décochez « Calculer la date d'affichage » dans Paramètres › Général. Sur la fiche, « Modifier la date ou le mode… » permet de saisir une autre date ou de recalculer."],
    ['Une pièce jointe annoncée ne sera jamais fournie : comment arrêter le rappel ?', "Sur la fiche de l'acte, cochez « Pas de pièce jointe disponible » sous le décompte des pièces jointes. L'acte ne figure plus parmi ceux à compléter ; décochez la case si la pièce arrive finalement."],
    ['Pièce signée : quelle version est publiée ?', "Vous choisissez. Dans le cadre « Dossier public » de la fiche, une pièce qui a une copie signée (ou une version PDF) montre chacune de ses versions : cochez l'originale, la signée, ou les deux. Quand vous signez une pièce déjà publique, la copie signée prend sa place ; cochez de nouveau l'originale pour publier les deux."],
    ["Un acte a été remplacé ou n'est plus en vigueur : que faire ?", "Sur sa fiche, « Archiver l'acte… » (cadre Suivi), avec la raison : remplacé par un autre acte, plus en vigueur, ou autre. Pour plusieurs actes à la fois : cochez-les dans la liste des actes, puis « Changer le statut… » › Archivé. Un acte classé sans suite s'archive de la même façon (raison « Classé sans suite »). L'acte archivé est retiré du dossier public, des listes et des rappels ; il reste consultable avec ses documents (case « Archivés » de la liste des actes, séances et dossiers) et peut être remis en vigueur. Un rectificatif Dém'Act (« annule et remplace ») est déjà retiré automatiquement du dossier public."],
    ['Le logiciel se connecte-t-il à internet ?', "Une seule fois, à l'ouverture : il demande à GitHub si une nouvelle version d'Organ'act est publiée, et la signale avec un lien (rien n'est téléchargé ni installé). Aucune donnée de l'établissement ni des actes n'est envoyée. Cette vérification se coupe dans Paramètres › Général. Aucune autre donnée ne quitte le poste, sauf si vous choisissez un dossier public synchronisé avec Nuage : c'est alors le client de synchronisation, et non Organ'act, qui envoie les actes publiés."],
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

<div class="card mt-4 scroll-mt-4 p-5" bind:this={sectionDepot}>
  <h2 class="section-title flex items-center gap-2"><FolderDown size={16} />Télécharger directement dans un dossier de dépôt</h2>
  <p class="mt-1 text-[13px] text-muted">
    Plutôt que de glisser les PDF un par un : le navigateur enregistre les téléchargements de Dém'Act dans un dossier choisi, et Organ'act vous les présente à
    l'ouverture.
  </p>
  <div class="mt-4 grid gap-4 lg:grid-cols-2">
    <ol class="space-y-4">
      {#each tutoDepot as e, i}
        <li class="flex gap-3 text-[13px]">
          <span class="flex size-7 shrink-0 items-center justify-center rounded-full bg-primary-soft font-semibold text-primary">{i + 1}</span>
          <div>
            <p class="font-semibold">{e.titre}</p>
            {#each e.texte as t}<p class="mt-0.5 text-muted">{t}</p>{/each}
            {#if e.parametres}<button class="mt-1 cursor-pointer text-[12.5px] text-primary hover:underline" onclick={() => navigate('parametres', { onglet: 'general' })}>Aller à « Paramètres › Général »</button>{/if}
          </div>
        </li>
      {/each}
    </ol>
    <div class="self-start rounded-control bg-surface-2 p-4 text-[13px]">
      <p class="flex items-center gap-2 font-semibold"><Info size={15} />Bon à savoir</p>
      <ul class="mt-2 list-disc space-y-1.5 pl-5 text-muted">
        {#each bonASavoirDepot as b}<li>{b}</li>{/each}
      </ul>
    </div>
  </div>
</div>

<div class="card mt-4 scroll-mt-4 p-5" bind:this={sectionPublication}>
  <h2 class="section-title flex items-center gap-2"><Globe size={16} />Publier les actes en ligne avec Nuage</h2>
  <p class="mt-1 text-[13px] text-muted">
    Nuage est le service de stockage en ligne fourni aux personnels de l'Éducation nationale (apps.education.fr). L'idée : un dossier de l'ordinateur, synchronisé
    avec Nuage et partagé par un lien en lecture seule, reçoit une copie des actes affichés. Une affiche à QR code renvoie vers ce lien.
  </p>
  <div class="alert alert-warning mt-3 flex gap-2 text-[12.5px]">
    <TriangleAlert size={15} class="mt-0.5 shrink-0" />
    <p>Il faut un poste sur lequel vous pouvez installer un logiciel (le client de synchronisation). Si ce n'est pas le cas, rapprochez-vous de votre direction informatique.</p>
  </div>
  <div class="mt-4 grid gap-4 lg:grid-cols-2">
    <ol class="space-y-4">
      {#each tuto as e, i}
        <li class="flex gap-3 text-[13px]">
          <span class="flex size-7 shrink-0 items-center justify-center rounded-full bg-primary-soft font-semibold text-primary">{i + 1}</span>
          <div>
            <p class="font-semibold">{e.titre}</p>
            {#each e.texte as t}<p class="mt-0.5 text-muted">{t}</p>{/each}
            {#if i === 2 || i === 4}<button class="mt-1 cursor-pointer text-[12.5px] text-primary hover:underline" onclick={() => navigate('parametres', { onglet: 'publication' })}>Aller à « Paramètres › Publication »</button>{/if}
          </div>
        </li>
      {/each}
    </ol>
    <div class="self-start rounded-control bg-surface-2 p-4 text-[13px]">
      <p class="flex items-center gap-2 font-semibold"><Info size={15} />Bon à savoir</p>
      <ul class="mt-2 list-disc space-y-1.5 pl-5 text-muted">
        {#each bonASavoir as b}<li>{b}</li>{/each}
      </ul>
      <p class="mt-3 text-[12px] text-muted">Données personnelles : tout ce qui est publié peut être lu par toute personne qui dispose du lien. Ne cochez une pièce jointe « publique » qu'après avoir vérifié qu'elle n'en contient pas, ou après les avoir occultées.</p>
    </div>
  </div>
</div>

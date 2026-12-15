<div align="center">

<img src="docs/images/logo.svg" alt="Logo d'Organ'act : un dossier validé d'où dépasse un document" width="96">

# Organ'act

<!-- hub:accroche -->Ranger, classer et suivre les actes administratifs d'un établissement scolaire issus de Dém'Act, hors ligne.<!-- /hub:accroche -->

![Version](https://img.shields.io/badge/version-1.2.2-4f46e5)
![Windows](https://img.shields.io/badge/Windows-x64-0078d4)
![Internet : vérification de version uniquement](https://img.shields.io/badge/internet-v%C3%A9rification%20de%20version%20uniquement-0e8a5f)
![Licence MIT](https://img.shields.io/badge/licence-MIT-667085)

[Télécharger la dernière version](https://github.com/collet-david-pro/Organact/releases) ·
[Notice d'installation](LISEZMOI.txt)

![Accueil d'Organ'act : actes rangés, actes à afficher, pièces jointes à fournir et répartition par catégorie](docs/images/couverture.png)

</div>

---

## Le problème

<!-- hub:probleme -->

Les établissements scolaires (EPLE) rédigent et transmettent leurs actes dans Dém'Act, l'application de l'Éducation nationale. Une fois téléchargés, les PDF des actes, leurs pièces jointes, les récépissés et les bordereaux des autorités de contrôle finissent dans des dossiers rangés à la main. Retrouver un acte, savoir s'il a été affiché ou vérifier qu'il ne manque pas une pièce jointe devient vite laborieux. Dém'Act ne conserve pas d'archive exploitable et sa recherche s'arrête à 50 résultats. Organ'act prend le relais : il lit les documents, les range et garde le fil de chaque acte.

<!-- /hub:probleme -->

## ✨ Fonctionnalités

<!-- hub:fonctionnalites -->

- **Lecture automatique** : on dépose les PDF téléchargés depuis Dém'Act, Organ'act reconnaît l'année, le numéro, la séance, l'émetteur, le vote et le nombre de pièces jointes. Les pièces jointes se déposent avec les actes : celle rangée dans le même dossier que son acte lui est rattachée, les autres attendent leur acte.
- **Rangement par catégorie** : une catégorie est proposée (Budget, Conventions, Voyages scolaires…) et chaque acte a son dossier, visible dans l'Explorateur.
- **Pièces jointes réclamées** : le nombre annoncé dans l'acte est suivi, les actes incomplets sont signalés ; une case « pas de pièce jointe disponible » arrête le rappel.
- **Pièces jointes reçues à part** : un scan, une photo ou un PDF déposé dans « Rattacher des PJ » est lu et attend son acte ; Organ'act propose les actes qui lui correspondent, du plus probable au moins probable, d'après leurs points communs (dossier d'origine, numéro d'acte cité, montant, date, nom, catégorie).
- **Signature des contrats** : signatures enregistrées en image, posées à la souris ; l'original n'est jamais modifié.
- **Dossier complet en un clic** : l'acte et ses pièces dans un seul PDF, avec page de garde et sommaire, publié avec l'acte.
- **Séances et dossiers** : tous les actes d'une séance du conseil d'administration, ou d'un dossier thématique (« Voyage à Rome »), réunis en un seul PDF.
- **Suivi de l'affichage et de la conservation** : un acte déposé est affiché, à une date calculée (celle où il devient exécutoire) ; acte archivé quand il est remplacé, classé sans suite ou n'est plus en vigueur ; actes à verser aux archives après dix ans.
- **Tout se retrouve** : recherche dans le texte de tous les documents et dans les notes, sans limite de résultats ; aperçu sans quitter le logiciel ; passage d'un acte au suivant sans quitter sa fiche, filtres gardés au retour sur la liste.
- **Documents scannés lisibles** : le texte des PDF scannés et des photos est reconnu par Tesseract, moteur libre intégré au logiciel, sur le poste, pour que la recherche les trouve aussi.
- **Sauvegarde complète en un fichier** : à garder sur une clé USB, à restaurer sur un autre poste, ou pour importer les actes d'un autre établissement.
- **Publication en ligne, si on le souhaite** : les actes affichés sont copiés dans un dossier public (par exemple partagé avec Nuage en lecture seule), avec une affiche à QR code prête à imprimer.
- **Historique de chaque acte** : import, pièces jointes, affichage, signature, publication, avec la date et l'heure.
- **Mode découverte** : une quinzaine d'actes fictifs pour essayer ou faire une démonstration, sans toucher aux vrais.
- **Hors ligne, à installer sans droits administrateur ou en version portable** : Organ'act ne se connecte à internet que pour vérifier, au démarrage, si une nouvelle version est publiée sur GitHub (option désactivable dans les Paramètres). Aucune donnée n'est envoyée.
- **Nouvelle version signalée** : à l'ouverture, une nouvelle version publiée sur GitHub est annoncée avec un lien vers sa page ; rien n'est téléchargé ni installé automatiquement.

### En détail

| | |
|---|---|
| **Documents reconnus** | Actes du conseil d'administration, de la commission permanente et du chef d'établissement (rectificatifs compris), récépissés de transmission, accusés de réception, bordereaux d'instruction avec décision et observations, export CSV de Dém'Act |
| **Ajout** | Plusieurs PDF ou un dossier entier d'un coup, ou dossier de dépôt où le navigateur enregistre les téléchargements de Dém'Act, tableau récapitulatif avant enregistrement, doublons écartés, documents de suivi rattachés automatiquement à leur acte (ou mis en attente), pièces jointes reconnues : rattachées à l'acte de leur dossier, ou mises en attente |
| **Rangement** | `Actes/année/catégorie/numéro - titre/`, copies en lecture seule, originaux intacts, catégories et règles de classement modifiables, plusieurs établissements possibles (cité scolaire) |
| **Pièces jointes** | Tout format conservé ; pièces en attente de leur acte (dossier `_Pièces jointes en attente`) ; page « Rattacher des PJ » : lecture du texte, actes proposés du plus probable au moins probable d'après leurs points communs, un acte d'une autre catégorie seulement sur deux indices sûrs ; case « pas de pièce jointe disponible » ; documents Word convertis en PDF quand Microsoft Word ou LibreOffice est installé ; pièce commune à plusieurs actes rangée une seule fois ; remplacement, retrait vers une corbeille restaurable |
| **PDF** | Aperçu intégré, signature, tampon de l'établissement et texte libre (copie « signée » à côté de l'original), PDF combiné d'un acte (publié avec lui), d'une séance ou d'un dossier, avec page de garde, sommaire et signets |
| **Séances** | Actes de chaque séance du CA et de la commission permanente, procès-verbal joint, PDF de la séance entière |
| **Dossiers** | Regroupement d'actes autour d'un sujet, quelles que soient leur catégorie et leur année |
| **Suivi** | Acte affiché dès son dépôt, à une date calculée : date de séance pour un acte non transmis, + 15 jours pour un acte transmis, + 30 jours pour le budget initial (calcul désactivable : date d'import) ; date et mode (affichage, publication, notification) modifiables ; acte rejeté en séance classé sans suite ; archivage d'un acte remplacé, classé sans suite ou qui n'est plus en vigueur (retiré du dossier public et des listes, toujours consultable) ; notes libres ; historique daté de chaque acte ; durée de conservation de dix ans et versement aux archives |
| **Registre** | Liste des actes (année, séance, filtres) en PDF et pour Excel |
| **Publication** | Un dossier public par établissement, hors du dossier d'Organ'act : actes arrivés à leur date d'affichage (version signée quand elle existe), PDF combiné de l'acte, pièces jointes cochées « publique », dans la version choisie (originale, signée, ou les deux), registre des actes publiés ; rectificatifs pris en compte ; mise à jour automatique ; affiche A4 et image du QR code du lien de partage |
| **Recherche** | Texte de tous les documents, notes, sans limite de résultats ; reconnaissance du texte des PDF scannés et des images (JPEG, PNG, TIFF) en arrière-plan, avec Tesseract intégré au logiciel (modèle français inclus) : aucun logiciel à installer, aucun envoi sur internet, documents jamais modifiés |
| **Données** | Base locale sauvegardée à chaque ouverture, conversion proposée après une mise à jour (sauvegarde complète d'abord, copie de la base d'avant gardée), sauvegardes des versions précédentes converties à la restauration, sauvegarde complète en ZIP (restauration, import d'un autre établissement), contrôle des fichiers modifiés hors du logiciel, fichier `acte.json` dans chaque dossier |
| **Confort** | Mode clair ou sombre, accueil avec ce qui reste à faire, glisser-déposer depuis l'Explorateur, aide intégrée, mode découverte sur des actes fictifs |
| **Installation** | Installateur sans droits administrateur (menu Démarrer, Bureau, dossier des données au choix, déplaçable ensuite depuis les Paramètres) ou version portable en ZIP ; rapidité vérifiée sur un volume simulé de dix ans d'actes (2 000 actes, 8 000 fichiers) |

<!-- /hub:fonctionnalites -->

<table>
  <tr>
    <td align="center"><img src="docs/images/app-actes.png" alt="Liste des actes avec leur catégorie, leurs pièces jointes et leur statut d'affichage"><br><sub>Liste des actes</sub></td>
    <td align="center"><img src="docs/images/app-fiche-acte.png" alt="Fiche d'un acte : pièces jointes, documents rangés, suivi et séance"><br><sub>Fiche d'un acte</sub></td>
  </tr>
  <tr>
    <td align="center"><img src="docs/images/app-ajout.png" alt="Ajout en masse : actes reconnus et catégorie proposée pour chacun"><br><sub>Ajout en masse</sub></td>
    <td align="center"><img src="docs/images/app-signature.png" alt="Signature d'un contrat : la signature est posée dans le cadre prévu"><br><sub>Signature d'un contrat</sub></td>
  </tr>
  <tr>
    <td align="center"><img src="docs/images/app-seances.png" alt="Séances du conseil d'administration avec leurs actes et le PDF de la séance"><br><sub>Séances</sub></td>
    <td align="center"><img src="docs/images/app-dossiers.png" alt="Dossier thématique regroupant les actes d'un voyage scolaire"><br><sub>Dossiers thématiques</sub></td>
  </tr>
  <tr>
    <td align="center"><img src="docs/images/app-apercu.png" alt="Aperçu d'un contrat sans quitter le logiciel"><br><sub>Aperçu intégré</sub></td>
    <td align="center"><img src="docs/images/app-pdf-combine.png" alt="Choix des documents et de leur ordre pour le PDF combiné"><br><sub>PDF combiné</sub></td>
  </tr>
  <tr>
    <td align="center"><img src="docs/images/app-parametres.png" alt="Règles de classement par mots-clés, avec essai en direct"><br><sub>Règles de classement</sub></td>
    <td align="center"><img src="docs/images/app-actes-sombre.png" alt="Liste des actes affichée en mode sombre"><br><sub>Mode sombre</sub></td>
  </tr>
  <tr>
    <td align="center"><img src="docs/images/app-publication.png" alt="Paramètres de publication : dossier public synchronisé avec Nuage, lien de partage et création de l'affiche"><br><sub>Publication en ligne</sub></td>
    <td align="center"><img src="docs/images/affiche-qr.png" alt="Affiche A4 produite par Organ'act : titre, QR code et adresse du dossier public" width="70%"><br><sub>Affiche à QR code</sub></td>
  </tr>
  <tr>
    <td align="center"><img src="docs/images/app-historique.png" alt="Historique daté d'un acte : import, pièces jointes, affichage et signature"><br><sub>Historique d'un acte</sub></td>
    <td align="center"><img src="docs/images/app-decouverte.png" alt="Mode découverte : bandeau signalant des actes fictifs et bouton pour le quitter"><br><sub>Mode découverte</sub></td>
  </tr>
  <tr>
    <td align="center"><img src="docs/images/app-pieces.png" alt="Pièces jointes reçues à part : texte lu et actes proposés, avec les points communs"><br><sub>Rattacher des pièces jointes</sub></td>
    <td align="center"><img src="docs/images/app-mise-a-jour.png" alt="Écran de mise à jour : sauvegarde complète proposée avant la conversion des données"><br><sub>Mise à jour des données</sub></td>
  </tr>
</table>

> **Note :** les captures montrent un établissement et des actes fictifs.

---

## 🚀 Prise en main en 8 étapes

### 1. Installer

<!-- hub:installation -->

1. Prérequis : un PC sous Windows 10 ou 11 (64 bits). Rien d'autre à installer : l'affichage utilise Microsoft Edge WebView2, fourni avec Windows.
2. Téléchargez `organact-installation.exe` depuis la page [Releases du projet](https://github.com/collet-david-pro/Organact/releases) et double-cliquez dessus. L'installation ne demande pas de droits administrateur et ajoute un raccourci dans le menu Démarrer et sur le Bureau.

   > [!WARNING]
   > **Windows peut bloquer l'installation.** Organ'act n'est pas signé par un certificat payant, ce qui déclenche deux alertes possibles :
   >
   > - **« Windows a protégé votre ordinateur »** (fenêtre bleue) : Windows ne connaît pas encore le fichier. Choisissez « Informations complémentaires », puis « Exécuter quand même ».
   > - **« Menace détectée »** (alerte rouge de l'antivirus Microsoft Defender) : il s'agit d'une fausse alerte, fréquente pour les logiciels récents non signés ; le fichier est mis en quarantaine. Pour le récupérer : Sécurité Windows → Protection contre les virus et menaces → Historique de protection, ouvrez l'alerte, puis **Actions** → **Autoriser sur l'appareil**.
   >
   > Ne passez outre que pour un fichier téléchargé depuis la page [Releases du projet](https://github.com/collet-david-pro/Organact/releases), jamais pour une copie reçue par courriel ou d'une autre source. Son origine peut être vérifiée : voir [Vérifier l'origine des fichiers](#vérifier-lorigine-des-fichiers). Sur un poste géré par un service informatique, l'antivirus peut empêcher toute exception : demandez-lui d'autoriser le fichier.

3. Au premier lancement, choisissez le dossier où ranger les actes (par défaut `Documents\Organ'act`), de préférence un dossier sauvegardé. Pour simplement essayer, choisissez plutôt le **mode découverte** : des actes fictifs, effacés en le quittant.

Les données sont créées dans ce dossier : `Actes` pour les documents, `organact_donnees` (masqué) pour la base et ses sauvegardes. La désinstallation ne les supprime jamais. Pour les déplacer ailleurs sur le poste (autre disque, dossier synchronisé) : **Paramètres › Général › Déplacer les données…**. Pour changer de poste, faites une sauvegarde complète (étape 7) ou copiez le dossier entier.

**Mettre à jour** : relancez simplement le nouvel installateur, Organ'act fermé ; les actes et les réglages sont conservés. Quand une version change le format des données, Organ'act l'annonce à son ouverture, propose une sauvegarde complète, puis convertit la base en gardant une copie de celle d'avant. Une sauvegarde faite avec une version précédente se restaure ou s'importe toujours : elle est convertie au passage.

**Version portable** : `organact-windows-amd64.zip` se décompresse dans un dossier dédié (par exemple `C:\Organact`), qui contiendra aussi les données ; pratique sur un serveur ou une clé. Pour passer de la version portable à la version installée, choisissez au premier lancement le dossier qui contenait `organact.exe` : les actes sont repris tels quels.

<!-- /hub:installation -->

### 2. Ajouter les actes

Téléchargez les actes depuis Dém'Act, puis glissez les PDF (ou le dossier) sur **Ajouter des actes**. Vérifiez la catégorie proposée pour chacun et cliquez sur **Enregistrer**. Les récépissés, accusés de réception et bordereaux se déposent de la même façon : ils rejoignent leur acte.

Les pièces jointes peuvent être déposées en même temps, dans un dossier ou en vrac. Une pièce rangée dans le même sous-dossier qu'un seul acte lui est associée d'avance ; le tableau l'indique (« même dossier que l'acte n° 12 ») et vous pouvez choisir un autre acte. Les autres pièces attendent leur acte dans la page **Rattacher des PJ** : vous pouvez ainsi fournir les pièces jointes avant d'avoir les actes.

**Dossier de dépôt (facultatif)** : pour ne plus glisser les fichiers, le navigateur peut enregistrer directement les téléchargements de Dém'Act dans un dossier qu'Organ'act surveille.

1. Créez un dossier réservé à cet usage, par exemple `Documents\Téléchargements Dém'Act`, en dehors du dossier d'Organ'act et des dossiers publics.
2. Dans Organ'act : **Paramètres › Général › Choisir le dossier de dépôt…**
3. Dans le navigateur, choisissez ce dossier comme emplacement des téléchargements (Edge ou Chrome : Paramètres › Téléchargements › Emplacement ; Firefox : Paramètres › Général › Téléchargements). Pour ne l'utiliser que pour Dém'Act, activez plutôt « Toujours demander où enregistrer les fichiers ».
4. Téléchargez depuis Dém'Act comme d'habitude. À l'ouverture d'Organ'act, l'accueil indique les fichiers en attente : **Examiner**, vérifiez, puis **Enregistrer**.

Les fichiers rangés (pièces jointes comprises) sont déplacés dans le sous-dossier `Importés`, que vous pouvez vider quand vous voulez.

### 3. Fournir les pièces jointes

L'accueil indique les actes incomplets. Ouvrez un acte et glissez ses pièces jointes dans la zone prévue : elles sont numérotées et rangées avec lui. Pour des pièces reçues à part (scan, photo), la page **Rattacher des PJ** les garde en attente, lit leur texte et propose les actes qui leur correspondent, du plus probable au moins probable, avec les points communs trouvés : même dossier d'origine, numéro de l'acte cité, montant, date, nom (entreprise, destination…), catégorie. Un acte d'une autre catégorie que la pièce n'est proposé que sur au moins deux indices sûrs, et il est signalé. Une pièce qui ne sera jamais fournie se signale sur la fiche (« Pas de pièce jointe disponible ») : l'acte n'est plus réclamé.

### 4. Signer un contrat

Dans **Signatures**, définissez un mot de passe puis enregistrez les signatures (image PNG à fond transparent) du chef d'établissement et des délégataires. Sur la fiche d'un acte, l'icône crayon d'un PDF ouvre l'éditeur : cliquez sur une signature, glissez-la à sa place, ajoutez la date, puis **Enregistrer une copie**.

### 5. Produire les PDF

Sur la fiche d'un acte, **PDF combiné** réunit l'acte et ses pièces dans l'ordre choisi, avec une page de garde. Il est publié dans le dossier public avec l'acte, et remplacé à chaque nouvelle génération ; les pièces jointes qu'il contient passent en « publique ». Si l'une d'elles est ensuite décochée, le PDF combiné est retiré du dossier public jusqu'à la génération suivante. La page **Séances** produit le PDF d'une séance entière (procès-verbal compris), la page **Dossiers** celui d'un dossier thématique, et le bouton **Registre** de la liste des actes le registre en PDF et pour Excel.

### 6. Suivre l'affichage

Un acte déposé est **affiché** : un acte est affiché ou archivé. Sa date d'affichage, qui est celle où il devient exécutoire, est calculée à partir de la date de séance :

- acte non transmis : la date de séance ;
- acte transmis : la date de séance + 15 jours ;
- budget initial : la date de séance + 30 jours.

Pour un acte du chef d'établissement, qui n'a pas de séance, la date de validation du récépissé de transmission sert de date de l'acte (à défaut, la date d'import). L'acte rejoint le dossier public à sa date : Organ'act vérifie les dates à chaque ouverture, et chaque jour s'il reste ouvert. L'accueil liste les prochains affichages. Sur la fiche, **Modifier la date ou le mode…** permet de saisir une autre date ou de la recalculer. Pour afficher les actes dès leur import, décochez **Calculer la date d'affichage des actes déposés** dans **Paramètres › Général**.

Un acte rejeté en séance est classé sans suite (archivé). Un acte remplacé, classé sans suite ou qui n'est plus en vigueur s'**archive** depuis sa fiche : il quitte le dossier public et les listes, mais reste consultable. Pour traiter un lot, cochez les actes dans la liste, puis **Changer le statut…** : date d'affichage, classé sans suite, archivé ou remis en vigueur. L'accueil rappelle aussi les actes à verser aux archives départementales après dix ans.

Sur la fiche d'un acte, **Précédent** et **Suivant** (ou Alt + flèche gauche ou droite) passent d'un acte à l'autre dans l'ordre de la liste filtrée ; en revenant sur la liste, les filtres sont toujours là.

### 7. Sauvegarder

La page **Sauvegardes** crée une archive complète (base, documents, signatures) à garder sur une clé USB ou un serveur. La même archive sert à changer de poste (**Restaurer**) ou à ajouter les actes d'un autre établissement d'une cité scolaire (**Importer**). L'accueil rappelle de sauvegarder quand la dernière sauvegarde date de plus d'un mois.

### 8. Publier les actes en ligne avec Nuage (facultatif)

Organ'act peut tenir à jour un **dossier public** : une copie des actes affichés, que l'on partage en lecture seule. Organ'act garde ses propres documents ; le dossier public n'en est qu'un reflet, sans fichier technique. Nuage, le service de stockage en ligne fourni aux personnels de l'Éducation nationale (apps.education.fr), s'y prête bien. Ce tutoriel est générique : les menus de Nuage peuvent varier d'une version à l'autre.

> **Prérequis :** un poste sur lequel vous pouvez installer un logiciel (le client de synchronisation). Si ce n'est pas le cas, rapprochez-vous de votre direction informatique.

1. **Créer le dossier dans Nuage.** Connectez-vous à Nuage depuis le portail apps.education.fr et créez un dossier réservé à la publication, par exemple « Actes publics ». Notez l'adresse de votre Nuage dans la barre d'adresse du navigateur : `https://nuageXX.apps.education.fr`, où `XX` est un numéro.
2. **Installer le client de synchronisation.** Nuage repose sur Nextcloud : installez le client de synchronisation Nextcloud (proposé dans votre espace Nuage ou sur le site de Nextcloud). Au premier lancement, indiquez l'adresse de votre Nuage, connectez-vous, puis synchronisez le dossier « Actes publics » avec un dossier de l'ordinateur.
3. **Le choisir dans Organ'act.** **Paramètres › Publication › Choisir le dossier public…**, puis sélectionnez le dossier synchronisé. Organ'act y copie aussitôt les actes affichés et le tient à jour ; le client les envoie dans Nuage.
4. **Créer le lien public en lecture seule.** Dans Nuage, ouvrez le partage du dossier, créez un lien de partage et laissez-le en lecture seule (ni modification ni dépôt). N'ajoutez pas de date d'expiration : passé cette date, le QR code de l'affiche ne mènerait plus nulle part. Copiez le lien.
5. **Créer l'affiche.** Collez le lien dans **Paramètres › Publication › Lien public** et enregistrez. **Créer l'affiche (PDF)** produit une page A4 avec le QR code, prête à imprimer ; **QR code (image)** donne l'image seule, pour le site de l'établissement ou l'ENT. Les deux fichiers sont dans le dossier `Exports`.
6. **Vérifier.** Scannez l'affiche avec un téléphone, ou ouvrez le lien dans une fenêtre de navigation privée : le dossier doit s'afficher sans connexion et sans possibilité de modifier.

Ce qui est publié :

- chaque acte **affiché** dont la date d'affichage est arrivée, dans sa version signée quand elle existe ; un acte notifié à l'intéressé ne l'est que si l'on coche **Publier quand même** sur sa fiche ;
- le **PDF combiné** de l'acte, s'il ne contient que l'acte et des pièces jointes publiques ;
- les pièces jointes cochées **publique** sur la fiche de l'acte, et elles seules ; pour une pièce signée (ou convertie en PDF), on coche la ou les versions à publier : l'originale, la signée, ou les deux ;
- un **registre des actes publiés** à la racine du dossier.

Un acte annulé et remplacé par un rectificatif affiché est retiré, de même qu'un acte **archivé** (remplacé ou qui n'est plus en vigueur). Organ'act ne touche qu'aux fichiers qu'il a lui-même placés dans le dossier public. Avant de cocher une pièce jointe, vérifiez qu'elle ne contient pas de données personnelles : tout ce qui est publié peut être lu par quiconque dispose du lien.

---

## 🔒 Confidentialité

Organ'act ne se connecte à internet que pour vérifier, au démarrage, si une nouvelle version est publiée sur GitHub (option désactivable dans **Paramètres › Général**) : une seule demande de lecture à GitHub, qui ne voit que l'adresse IP du poste. Aucune donnée n'est envoyée. Une nouvelle version est seulement signalée, avec un lien : rien n'est téléchargé ni installé automatiquement. La publication en ligne, facultative, passe par le client de synchronisation de Nuage, qui envoie le seul contenu du dossier public. Les documents restent dans le dossier choisi, sur le poste. Les fichiers d'origine ne sont jamais modifiés : le logiciel en range une copie. Si un fichier est modifié, déplacé ou supprimé dans l'Explorateur, la page **Contrôle du dossier** le signale et propose une réparation.

### Vérifier l'origine des fichiers

Chaque fichier publié dans les [Releases](https://github.com/collet-david-pro/Organact/releases) est accompagné d'une **attestation de provenance** établie par GitHub au moment de la compilation. Elle garantit que le fichier a été produit par la compilation automatique de ce dépôt, à partir du code source public visible ici, et qu'il n'a pas été modifié depuis.

L'attestation ne contrôle pas le code lui-même : elle garantit que le fichier téléchargé correspond exactement au code publié, que chacun peut lire. Un fichier modifié ou venu d'ailleurs échoue à la vérification.

Les attestations sont listées sur la page [Attestations du dépôt](https://github.com/collet-david-pro/Organact/attestations). Pour vérifier un fichier téléchargé (par exemple pour un service informatique), avec l'outil en ligne de commande [GitHub CLI](https://cli.github.com) :

```sh
gh attestation verify organact-installation.exe --repo collet-david-pro/Organact
```

## 🛠️ Stack technique

<!-- hub:stack -->

- **Go** : le moteur (lecture des PDF, rangement des fichiers, base de données).
- **Wails** : transforme l'application en un exécutable Windows avec sa fenêtre.
- **Svelte, TypeScript et Tailwind CSS** : l'interface.
- **SQLite** (modernc.org/sqlite) : la base locale, avec recherche plein texte.
- **PDF.js et pdf-lib** : affichage et signature des PDF.
- **pdfcpu et gofpdf** : PDF combinés et pages de garde.
- **go-qrcode** : QR code de l'affiche du dossier public.
- **Tesseract** (tesseract.js, WebAssembly, licence Apache 2.0) avec son modèle français : reconnaissance du texte des documents scannés, embarquée dans le logiciel.

<!-- /hub:stack -->

## 🤖 Fait avec l'IA

<!-- hub:ia -->

Conçu et codé par Claude (Claude Code). David a défini le besoin du secrétariat de direction, fourni des documents réels pour les essais, testé et validé chaque étape.

<!-- /hub:ia -->

<details>
<summary><strong>Développement</strong></summary>

Prérequis : Go 1.25 et Node.js 20 ou plus. Le Makefile appelle la CLI Wails dans la version du projet (v2.16) via `go run`.

```sh
make install-deps   # dépendances Go et npm
make dev            # lancement avec rechargement à chaud
make test           # tests Go
make check          # vérification des types de l'interface
make build          # compilation locale
make installer      # exécutable Windows et installateur (NSIS requis : brew install makensis)
```

`ORGANACT_VOLUME=1 go test ./internal/ged -run TestVolume -v` simule dix ans d'actes (2 000 actes, 8 000 fichiers) et mesure la durée des opérations courantes.

Les tests n'utilisent que des données fictives. Des tests complémentaires lisent des documents réels placés dans `donnees_test/` : ce dossier n'est jamais publié, et ces tests sont ignorés en son absence.

Captures de la documentation, avec des données fictives :

```sh
cd frontend && npm run build && cd ..
node docs/captures/capture.mjs
```

Publication : un tag `v*` lance la compilation Windows (exécutable portable et installateur) et crée la release GitHub.

```sh
git tag v1.2.2
git push origin v1.2.2
```

| Dossier | Rôle |
|---|---|
| `internal/pdftext` | extraction du texte des PDF, ligne par ligne |
| `internal/demact` | reconnaissance des documents Dém'Act et de l'export CSV |
| `internal/classement` | proposition de catégorie |
| `internal/store` | base SQLite (schéma, migrations et conversion des bases anciennes, sauvegardes, verrou) |
| `internal/ged` | rangement des documents, pièces jointes et rapprochement des pièces reçues, suivi, archivage, publication, sauvegardes complètes |
| `internal/pdfgen` | PDF combiné (fusion, images, page de garde, signets) |
| `internal/conversion` | conversion Word vers PDF (Microsoft Word ou LibreOffice) |
| `internal/app` | services exposés à l'interface (dont la file de reconnaissance de texte et les pièces reçues à part) |
| `frontend` | interface Svelte ; lecture des scans avec Tesseract (`src/lib/ocr.svelte.ts`) |
| `docs/captures` | génération des captures avec des données fictives |

</details>

## Licence

MIT — voir [LICENSE](LICENSE).

Organ'act embarque Tesseract et tesseract.js (licence Apache 2.0) et le modèle français de Tesseract (licence Apache 2.0, distribué par le paquet @tesseract.js-data/fra sous licence MIT).

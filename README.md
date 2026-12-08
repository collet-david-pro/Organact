# Organ'act

<!-- hub:accroche -->
Ranger, classer et suivre les actes administratifs d'un établissement scolaire issus de Dém'Act, hors ligne.
<!-- /hub:accroche -->

## Le problème

<!-- hub:probleme -->
Les établissements scolaires (EPLE) rédigent et transmettent leurs actes dans Dém'Act, l'application de l'Éducation nationale. Une fois téléchargés, les PDF des actes, leurs pièces jointes, les récépissés et les bordereaux des autorités de contrôle finissent dans des dossiers rangés à la main. Retrouver un acte, savoir s'il a été affiché ou vérifier qu'il ne manque pas une pièce jointe devient vite laborieux. Dém'Act ne conserve pas d'archive exploitable et sa recherche est limitée à 50 résultats.
<!-- /hub:probleme -->

## Fonctionnalités

<!-- hub:fonctionnalites -->
- **Lecture automatique des actes** : on dépose les PDF téléchargés depuis Dém'Act ; l'année, le numéro, la séance, l'émetteur, le vote et le nombre de pièces jointes sont reconnus.
- **Classement par catégorie** : une catégorie est proposée (Budget, Conventions, Voyages scolaires…) et les fichiers sont rangés dans `Actes/année/catégorie/numéro - titre/`. Catégories et règles de classement sont modifiables.
- **Documents de suivi rattachés** : récépissés de transmission, accusés de réception et bordereaux d'instruction rejoignent automatiquement leur acte ; les observations des autorités de contrôle s'affichent sur la fiche.
- **Pièces jointes demandées** : le nombre annoncé dans l'acte est suivi, les actes incomplets sont signalés. Tout format est conservé ; les documents Word sont convertis en PDF quand Word ou LibreOffice est installé.
- **Signature et annotation des PDF** : signatures enregistrées en image PNG (protégées par un mot de passe), placées à la souris, texte libre. Le résultat est une copie : l'original n'est jamais modifié.
- **PDF combiné en un clic** : l'acte et ses pièces jointes dans un seul PDF, avec page de garde, sommaire et signets.
- **Suivi de l'affichage** : importé, affichable, affiché (date et mode), avec des propositions tirées des documents et de l'export CSV de Dém'Act.
- **Recherche plein texte** dans les actes et tous leurs documents, sans limite de résultats.
- **Hors ligne et portable** : un seul exécutable Windows, sans installation ; aucune donnée ne quitte le poste.
<!-- /hub:fonctionnalites -->

## Stack technique

<!-- hub:stack -->
- **Go** : le moteur (lecture des PDF, rangement des fichiers, base de données).
- **Wails** : transforme l'application en un exécutable Windows avec sa fenêtre.
- **Svelte, TypeScript et Tailwind CSS** : l'interface.
- **SQLite** (modernc.org/sqlite) : la base locale, avec recherche plein texte.
- **PDF.js et pdf-lib** : affichage et signature des PDF dans l'interface.
- **pdfcpu et gofpdf** : PDF combinés et pages de garde.
<!-- /hub:stack -->

## Fait avec l'IA

<!-- hub:ia -->
Conçu et codé par Claude (Claude Code). David a défini le besoin du secrétariat de direction, fourni des documents réels pour les essais, testé et validé chaque étape.
<!-- /hub:ia -->

## Installation

<!-- hub:installation -->
1. Prérequis : Windows 10 ou 11 (64 bits), avec WebView2 (présent par défaut).
2. Téléchargez `organact-windows-amd64.zip` dans les [releases du projet](https://github.com/collet-david-pro/Organact/releases).
3. Décompressez l'archive dans un dossier dédié, puis double-cliquez sur `organact.exe`. Rien d'autre à installer.
4. Au premier lancement, Windows peut afficher une alerte, car l'exécutable n'est pas signé : choisissez « Informations complémentaires », puis « Exécuter quand même ».

Les données (dossier `Actes` et dossier technique `organact_donnees`) sont créées à côté de l'exécutable. Pour sauvegarder ou changer de poste, copiez le dossier entier. Voir aussi [LISEZMOI.txt](LISEZMOI.txt).
<!-- /hub:installation -->

## Confidentialité

Organ'act ne se connecte jamais à internet et n'envoie aucune donnée. Les documents restent dans le dossier choisi, sur le poste.

## Feuille de route

- PDF combiné d'une séance entière du conseil d'administration.
- Contrôle d'intégrité du dossier (fichiers modifiés ou supprimés en dehors du logiciel).
- Sauvegarde complète en un fichier.

## Développement

Prérequis : Go 1.25 et Node.js 20 ou plus. Le Makefile appelle la CLI Wails dans la version du projet (v2.16) via `go run`.

```sh
make install-deps   # dépendances Go et npm
make dev            # lancement avec rechargement à chaud
make test           # tests Go
make check          # vérification des types de l'interface
make build          # compilation locale
```

Les tests n'utilisent que des données fictives. Des tests complémentaires lisent des documents réels placés dans `donnees_test/` : ce dossier n'est jamais publié, et ces tests sont ignorés en son absence.

Publication : un tag `v*` lance la compilation Windows et crée la release GitHub.

```sh
git tag v0.1.0
git push origin v0.1.0
```

Organisation du code :

| Dossier | Rôle |
|---|---|
| `internal/pdftext` | extraction du texte des PDF, ligne par ligne |
| `internal/demact` | reconnaissance des documents Dém'Act et de l'export CSV |
| `internal/classement` | proposition de catégorie |
| `internal/store` | base SQLite (schéma, migrations, sauvegardes, verrou) |
| `internal/ged` | rangement des documents, pièces jointes, suivi, paramètres |
| `internal/pdfgen` | PDF combiné (fusion, images, page de garde, signets) |
| `internal/conversion` | conversion Word vers PDF (Microsoft Word ou LibreOffice) |
| `internal/app` | services exposés à l'interface |
| `frontend` | interface Svelte |

## Licence

MIT — voir [LICENSE](LICENSE).

# Organ'act

Logiciel de bureau pour **ranger et suivre les actes administratifs** des établissements scolaires (EPLE) issus de **Dém'Act**, l'application de l'Éducation nationale de dématérialisation des actes.

- **Hors ligne** : aucune connexion à internet, aucune donnée ne quitte le poste.
- **Windows 10 et 11**, version portable : un seul `.exe`, sans installation ni droits administrateur.
- **Licence MIT.**

> Projet en cours de développement.

## Ce que fait Organ'act

- **Lit les PDF téléchargés depuis Dém'Act** et reconnaît :
  - les actes du conseil d'administration, de la commission permanente et du chef d'établissement (objet, numéro, année scolaire, séance, vote, nombre de pièces jointes) ;
  - les récépissés de transmission, les accusés de réception et les bordereaux d'instruction, rattachés automatiquement à leur acte.
- **Propose une catégorie** pour chaque acte (Budget et Finances, Conventions, Voyages scolaires…), que l'utilisateur confirme ou corrige.
- **Ajout en masse** : on dépose plusieurs PDF ou un dossier entier, un tableau récapitule ce qui a été reconnu, puis tout est rangé en un clic.
- **Range les documents** dans `Actes/<année>/<catégorie>/<numéro> - <titre>/`, visibles dans l'Explorateur. Les fichiers d'origine ne sont jamais modifiés ; les copies rangées sont en lecture seule.
- **Pièces jointes** : le nombre annoncé dans l'acte est suivi, les pièces se déposent sur la fiche de l'acte (tout format).
- **Recherche plein texte** dans les actes et tous leurs documents.
- **Signer et annoter les PDF** : signatures enregistrées en PNG transparent (protégées par un mot de passe pour l'ajout et la suppression), placées à la souris, texte libre, date du jour. Le résultat est une copie rangée à côté de l'original, qui n'est jamais modifié.
- **Documents Word** : conservés tels quels et convertis automatiquement en PDF quand Microsoft Word ou LibreOffice est installé sur le poste.
- **Suivi de l'affichage** : importé, affichable (d'après le menu « Actes affichables » de Dém'Act), affiché (date et mode) ; propositions de statut d'après les documents et l'export CSV de Dém'Act.
- **PDF combiné en un clic** : l'acte, ses pièces jointes (ou leur version signée) et ses documents de suivi dans un seul PDF, avec page de garde, sommaire et signets.
- **Base locale SQLite**, sauvegardée automatiquement à chaque ouverture ; un fichier `acte.json` dans chaque dossier d'acte permet de la reconstruire.

À venir : PDF combiné d'une séance, contrôle d'intégrité du dossier, sauvegarde complète.

## Installation

Téléchargez `organact-windows-amd64.zip` dans les [releases](../../releases), décompressez-le dans un dossier dédié et lancez `organact.exe`. Voir [LISEZMOI.txt](LISEZMOI.txt).

## Technique

| Rôle | Choix |
|------|-------|
| Moteur | Go |
| Application de bureau | [Wails v2](https://wails.io) (WebView2) |
| Interface | Svelte 5, TypeScript, Tailwind CSS 4 |
| Lecture des PDF | [ledongthuc/pdf](https://github.com/ledongthuc/pdf) (BSD) |
| Base de données | SQLite via [modernc.org/sqlite](https://gitlab.com/cznic/sqlite) (Go pur, BSD) |
| Affichage des PDF | [PDF.js](https://mozilla.github.io/pdf.js/) (Apache 2.0) |
| Modification des PDF | [pdf-lib](https://pdf-lib.js.org/) (MIT) |
| Fusion des PDF | [pdfcpu](https://pdfcpu.io/) (Apache 2.0), page de garde avec [gofpdf](https://github.com/phpdave11/gofpdf) (MIT) |

Structure :

```
main.go                 point d'entrée (fenêtre Wails)
internal/pdftext/       extraction du texte des PDF, ligne par ligne
internal/demact/        reconnaissance des documents Dém'Act et de l'export CSV
internal/classement/    proposition de catégorie
internal/store/         base SQLite (schéma, migrations, sauvegardes, verrou)
internal/ged/           rangement des documents dans le dossier de stockage
internal/pdfgen/        PDF combiné (fusion, images, page de garde, signets)
internal/conversion/    conversion Word → PDF (Microsoft Word ou LibreOffice)
internal/app/           services exposés à l'interface
frontend/               interface Svelte
```

## Développement

Prérequis : Go 1.25 et Node.js 20 ou plus. Le Makefile appelle la CLI Wails dans la version du projet (v2.16) via `go run`.

```sh
make install-deps   # dépendances Go et npm
make dev            # lancement avec rechargement à chaud
make test           # tests Go
make check          # vérification des types de l'interface
make build          # compilation locale

# Publication : un tag v* déclenche la compilation Windows et la release GitHub.
git tag v0.1.0 && git push origin v0.1.0
```

Les tests n'utilisent que des **données fictives**. Un test complémentaire lit des documents réels placés dans `donnees_test/` : ce dossier n'est jamais publié, et le test est ignoré en son absence.

## Licence

[MIT](LICENSE)

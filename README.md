# Organ'act

Logiciel de bureau pour **ranger et suivre les actes administratifs** des établissements scolaires (EPLE) issus de **Dém'Act**, l'application de l'Éducation nationale de dématérialisation des actes.

- **Hors ligne** : aucune connexion à internet, aucune donnée ne quitte le poste.
- **Windows 10 et 11**, version portable : un seul `.exe`, sans installation ni droits administrateur.
- **Licence MIT.**

> Projet en cours de développement. Seule la reconnaissance des documents est disponible pour l'instant.

## Ce que fait Organ'act

- **Lit les PDF téléchargés depuis Dém'Act** et reconnaît :
  - les actes du conseil d'administration, de la commission permanente et du chef d'établissement (objet, numéro, année scolaire, séance, vote, nombre de pièces jointes) ;
  - les récépissés de transmission, les accusés de réception et les bordereaux d'instruction, rattachés automatiquement à leur acte.
- **Propose une catégorie** pour chaque acte (Budget et Finances, Conventions, Voyages scolaires…), que l'utilisateur confirme ou corrige.
- **Ajout en masse** : on dépose plusieurs PDF ou un dossier entier, et un tableau récapitule ce qui a été reconnu.

À venir : enregistrement dans une base locale, demande et rangement des pièces jointes, suivi de l'affichage des actes, signature et annotation des PDF, PDF combiné de l'acte et de ses pièces, recherche plein texte, sauvegardes.

## Technique

| Rôle | Choix |
|------|-------|
| Moteur | Go |
| Application de bureau | [Wails v2](https://wails.io) (WebView2) |
| Interface | Svelte 5, TypeScript, Tailwind CSS 4 |
| Lecture des PDF | [ledongthuc/pdf](https://github.com/ledongthuc/pdf) (BSD) |

Structure :

```
main.go                 point d'entrée (fenêtre Wails)
internal/pdftext/       extraction du texte des PDF, ligne par ligne
internal/demact/        reconnaissance des documents Dém'Act et de l'export CSV
internal/classement/    proposition de catégorie
internal/app/           services exposés à l'interface
frontend/               interface Svelte
```

## Développement

Prérequis : Go 1.25, Node.js 20 ou plus, CLI Wails v2.16 (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.16.0`).

```sh
make install-deps   # dépendances Go et npm
make dev            # lancement avec rechargement à chaud
make test           # tests Go
make check          # vérification des types de l'interface
make build          # compilation
```

Les tests n'utilisent que des **données fictives**. Un test complémentaire lit des documents réels placés dans `donnees_test/` : ce dossier n'est jamais publié, et le test est ignoré en son absence.

## Licence

[MIT](LICENSE)

// Package app expose à l'interface (Svelte, via Wails) les services
// d'Organ'act. Chaque méthode publique de App devient une fonction
// JavaScript ; les types renvoyés deviennent des classes TypeScript.
package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"

	"organact/internal/classement"
	"organact/internal/conversion"
	"organact/internal/demact"
	"organact/internal/ged"
	"organact/internal/pdftext"
	"organact/internal/store"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Version de l'application. La compilation d'une release la remplace par
// le numéro du tag : -ldflags "-X organact/internal/app.Version=1.2.2".
var Version = "1.0.0-dev"

// App est le service unique lié à l'interface.
type App struct {
	ctx        context.Context
	baseDir    string
	classement classement.Config
	st         *store.Store
	ged        *ged.GED
	erreur     string // erreur d'ouverture de la base, affichée par l'interface
	conv       conversion.Convertisseur
	integrite  *ged.RapportIntegrite // dernier contrôle d'intégrité
	pub        publication           // mise à jour des dossiers publics
	ocr        reconnaissance        // reconnaissance du texte des documents scannés
	// aConvertir : format de la base d'une version précédente, pas encore
	// ouverte (0 : rien à convertir) ; l'interface propose une sauvegarde
	// complète avant la conversion.
	aConvertir int
	// Version installée : fichier de configuration qui retient le dossier
	// des données ("" : version portable).
	config string
	// Mode découverte : dossier des actes fictifs ("" : hors découverte) et
	// dossier des vraies données, rouvert en quittant la découverte.
	decouverte, baseReelle string
}

// New crée le service. baseDir est le dossier de stockage.
func New(baseDir string) *App {
	return &App{baseDir: baseDir, classement: classement.Defaut(), pub: publication{signal: make(chan struct{}, 1)}}
}

// Startup est appelé par Wails à l'ouverture de la fenêtre : ouverture de la
// base (verrou, contrôle d'intégrité, sauvegarde automatique).
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	go a.publicationEnContinu()
	go a.publicationQuotidienne()
	if a.ouvrirAuDemarrage() {
		go a.controleDemarrage()
		a.aReconnaitre()
	}
}

// ouvrirAuDemarrage ouvre la base du dossier de stockage, sauf si elle reste
// à choisir ou à convertir. Renvoie vrai si la base est ouverte.
func (a *App) ouvrirAuDemarrage() bool {
	if a.baseDir == "" {
		return false // version installée : dossier des données à choisir
	}
	if v, err := store.VersionSchema(a.baseDir); err == nil && v > 0 && v < store.SchemaActuel() {
		// Base d'une version précédente : rien n'est touché avant l'accord
		// de l'utilisateur (voir ConvertirBase).
		a.aConvertir = v
		log.Printf("Base au format %d, conversion au format %d proposée", v, store.SchemaActuel())
		return false
	}
	if err := a.ouvrir(); err != nil {
		a.erreur = err.Error()
		log.Printf("Ouverture de la base impossible : %v", err)
		return false
	}
	return true
}

func (a *App) ouvrir() error {
	st, err := store.Open(a.baseDir)
	if err != nil {
		return err
	}
	g, err := ged.New(st, a.classement)
	if err != nil {
		st.Close()
		return err
	}
	// Conversion des documents Word avec Word ou LibreOffice, s'ils sont
	// installés ; profil LibreOffice dans le dossier technique.
	a.conv = conversion.Convertisseur{ProfilLibreOffice: filepath.Join(a.baseDir, store.DataDir, "libreoffice")}
	g.SetConvertisseur(a.conv.VersPDF)
	a.st, a.ged = st, g
	a.ocr.base++ // les résultats de reconnaissance en cours sont périmés
	return nil
}

// Shutdown est appelé par Wails à la fermeture : la base est fermée et le
// verrou libéré.
func (a *App) Shutdown(context.Context) {
	a.ocr.travail.Lock()
	defer a.ocr.travail.Unlock()
	if a.st != nil {
		a.st.Close()
	}
	if a.decouverte != "" {
		_ = os.RemoveAll(a.decouverte)
	}
}

// AppInfo décrit l'application pour l'écran « À propos » et la barre latérale.
type AppInfo struct {
	Version  string `json:"version"`
	Stockage string `json:"stockage"`
	Erreur   string `json:"erreur"` // base inaccessible : l'interface l'affiche à la place des pages
	// Installee : version installée (dossier des données choisi par l'utilisateur).
	Installee bool `json:"installee"`
	// AChoisir : version installée dont le dossier des données reste à choisir.
	AChoisir bool `json:"aChoisir"`
	// Decouverte : mode découverte (actes fictifs) ; Stockage est alors le
	// dossier des vraies données.
	Decouverte bool `json:"decouverte"`
	// AConvertir : base d'une version précédente, à convertir avant de
	// l'ouvrir (format actuel de la base, 0 : rien à convertir).
	AConvertir int `json:"aConvertir"`
}

// GetAppInfo renvoie la version, le dossier de stockage et l'éventuelle erreur d'ouverture.
func (a *App) GetAppInfo() AppInfo {
	info := AppInfo{Version: Version, Stockage: a.baseDir, Erreur: a.erreur, Installee: a.config != "", Decouverte: a.decouverte != ""}
	if info.Decouverte {
		info.Stockage = a.baseReelle
	}
	info.AChoisir = info.Installee && info.Stockage == "" && !info.Decouverte
	if a.st == nil && !info.Decouverte {
		info.AConvertir = a.aConvertir
	}
	return info
}

var errBase = errors.New("base de données indisponible")

// GetCategories renvoie les catégories thématiques.
func (a *App) GetCategories() ([]store.Categorie, error) {
	if a.st == nil {
		return nil, errBase
	}
	return store.Categories(a.st.DB())
}

// GetAnnees renvoie les années scolaires présentes, de la plus récente à la plus ancienne.
func (a *App) GetAnnees() ([]string, error) {
	if a.st == nil {
		return nil, errBase
	}
	return store.Annees(a.st.DB())
}

// Quit ferme l'application.
func (a *App) Quit() { wruntime.Quit(a.ctx) }

// ChoisirFichiers ouvre la boîte de dialogue Windows de sélection de PDF.
func (a *App) ChoisirFichiers() ([]string, error) {
	return wruntime.OpenMultipleFilesDialog(a.ctx, wruntime.OpenDialogOptions{
		Title: "Ajouter des actes",
		Filters: []wruntime.FileFilter{
			{DisplayName: "Documents Dém'Act (*.pdf, *.csv)", Pattern: "*.pdf;*.PDF;*.csv;*.CSV"},
		},
	})
}

// ChoisirDossier ouvre la boîte de dialogue de sélection d'un dossier.
func (a *App) ChoisirDossier() (string, error) {
	return wruntime.OpenDirectoryDialog(a.ctx, wruntime.OpenDialogOptions{Title: "Ajouter un dossier d'actes"})
}

// Analyse est le résultat de la lecture d'un fichier, pour le tableau de
// l'ajout en masse.
type Analyse struct {
	Chemin        string   `json:"chemin"`
	NomFichier    string   `json:"nomFichier"`
	Type          string   `json:"type"` // acte, recepisse, accuse_reception, bordereau, ou vide
	TypeLibelle   string   `json:"typeLibelle"`
	Cle           string   `json:"cle"` // UAI/année/numéro
	Annee         string   `json:"annee"`
	Numero        string   `json:"numero"`
	UAI           string   `json:"uai"`
	Etablissement string   `json:"etablissement"`
	Emetteur      string   `json:"emetteur"`
	Categorie     string   `json:"categorie"` // TR / NTR
	Objet         string   `json:"objet"`
	Seance        int      `json:"seance"`
	DateSeance    string   `json:"dateSeance"` // JJ/MM/AAAA
	PiecesJointes int      `json:"piecesJointes"`
	Remplace      string   `json:"remplace"`
	Decision      string   `json:"decision"` // bordereaux
	Theme         string   `json:"theme"`    // catégorie thématique proposée
	ThemeRaison   string   `json:"themeRaison"`
	Empreinte     string   `json:"empreinte"` // SHA-256 du fichier
	Doublon       bool     `json:"doublon"`   // copie identique d'un fichier déjà présent dans la sélection
	Alertes       []string `json:"alertes"`
	Erreur        string   `json:"erreur"`
	// Pièce jointe (fichier qui n'est pas un document Dém'Act) : Acte est la
	// clé de l'acte auquel la rattacher, proposé s'il est le seul du même
	// dossier (vide : en attente) ; Association en dit la raison ;
	// ActesDossier liste les actes du même dossier (ce lot et déjà rangés).
	Acte         string      `json:"acte"`
	Association  string      `json:"association"`
	ActesDossier []ChoixActe `json:"actesDossier"`
}

// TypePieceJointe : fichier rangé comme pièce jointe à l'ajout.
const TypePieceJointe = "piece_jointe"

// ChoixActe est un acte proposé pour une pièce jointe à l'ajout.
type ChoixActe struct {
	Cle     string `json:"cle"` // UAI/année/numéro
	Libelle string `json:"libelle"`
}

var typeLibelles = map[demact.Kind]string{
	demact.KindActe:      "Acte",
	demact.KindRecepisse: "Récépissé de transmission",
	demact.KindAccuse:    "Accusé de réception",
	demact.KindBordereau: "Bordereau d'instruction",
	demact.KindInconnu:   "Autre document",
}

// rangType ordonne les lignes de l'ajout : actes, suivi, pièces jointes.
func rangType(t string) int {
	switch t {
	case string(demact.KindActe):
		return 0
	case TypePieceJointe:
		return 2
	case "":
		return 3
	}
	return 1
}

// AnalyserFichiers lit les fichiers et dossiers donnés (les dossiers sont
// parcourus) et renvoie ce qui a été reconnu, trié par établissement, année
// et numéro. Les fichiers qui ne viennent pas de Dém'Act sont des pièces
// jointes : celle qui partage son dossier avec un seul acte lui est
// proposée. Rien n'est encore enregistré.
func (a *App) AnalyserFichiers(chemins []string) []Analyse {
	files := expandFichiers(chemins, false)
	out := make([]Analyse, len(files))

	var wg sync.WaitGroup
	jobs := make(chan int)
	for range max(1, runtime.NumCPU()) {
		wg.Go(func() {
			for i := range jobs {
				out[i] = a.analyser(files[i])
			}
		})
	}
	for i := range files {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	sort.SliceStable(out, func(i, j int) bool {
		x, y := out[i], out[j]
		// Pièces jointes à la fin, groupées par dossier.
		if rx, ry := rangType(x.Type), rangType(y.Type); rx >= 2 || ry >= 2 {
			if rx != ry {
				return rx < ry
			}
			return x.Chemin < y.Chemin
		}
		if x.UAI != y.UAI {
			return x.UAI < y.UAI
		}
		if x.Annee != y.Annee {
			return x.Annee < y.Annee
		}
		if nx, ny := numeroTri(x.Numero), numeroTri(y.Numero); nx != ny {
			return nx < ny
		}
		if x.Type != y.Type {
			return x.Type < y.Type
		}
		return x.NomFichier < y.NomFichier
	})
	seen := map[string]bool{}
	for i := range out {
		if h := out[i].Empreinte; h != "" {
			out[i].Doublon = seen[h]
			seen[h] = true
		}
	}
	a.preassocier(out)
	return out
}

// preassocier propose à chaque pièce jointe l'acte de son dossier : actes de
// ce lot, puis actes déjà rangés importés du même dossier.
func (a *App) preassocier(out []Analyse) {
	parDossier := map[string][]ChoixActe{}
	ajouter := func(dir string, c ChoixActe) {
		for _, x := range parDossier[dir] {
			if x.Cle == c.Cle {
				return
			}
		}
		parDossier[dir] = append(parDossier[dir], c)
	}
	for _, r := range out {
		if r.Type == string(demact.KindActe) && !r.Doublon && r.Cle != "" {
			ajouter(filepath.Dir(r.Chemin), ChoixActe{r.Cle, "n° " + r.Numero + " · " + r.Annee + " · " + r.Objet})
		}
	}
	for i := range out {
		r := &out[i]
		if r.Type != TypePieceJointe {
			continue
		}
		dir := filepath.Dir(r.Chemin)
		if _, vu := parDossier[dir]; !vu && a.ged != nil && a.st != nil {
			for _, id := range a.ged.ActesDuDossier(dir) {
				if ac, err := store.ActeParID(a.st.DB(), id); err == nil && ac != nil {
					ajouter(dir, ChoixActe{ac.UAI + "/" + ac.Annee + "/" + ac.Numero, "n° " + ac.Numero + " · " + ac.Annee + " · " + ac.Objet + " (déjà rangé)"})
				}
			}
			if _, vu := parDossier[dir]; !vu {
				parDossier[dir] = nil
			}
		}
		r.ActesDossier = parDossier[dir]
		if r.ActesDossier == nil {
			r.ActesDossier = []ChoixActe{}
		}
		switch n := len(r.ActesDossier); {
		case n == 1:
			c := r.ActesDossier[0]
			r.Acte = c.Cle
			r.Association = "même dossier que l'acte " + strings.SplitN(c.Libelle, " · ", 2)[0]
		case n > 1:
			r.Association = fmt.Sprintf("même dossier que %d actes : en attente, proposée à ces actes", n)
		default:
			r.Association = "aucun acte dans le même dossier : en attente"
		}
	}
}

func (a *App) analyser(path string) Analyse {
	res := Analyse{Chemin: path, NomFichier: filepath.Base(path), PiecesJointes: -1, Alertes: []string{}}
	data, err := os.ReadFile(path)
	if err != nil {
		res.Erreur = err.Error()
		return res
	}
	sum := sha256.Sum256(data)
	res.Empreinte = hex.EncodeToString(sum[:])
	pieceJointe := func() Analyse {
		res.Type, res.TypeLibelle, res.Alertes = TypePieceJointe, "Pièce jointe", []string{}
		res.Objet = strings.TrimSuffix(res.NomFichier, filepath.Ext(res.NomFichier))
		return res
	}
	if !strings.EqualFold(filepath.Ext(path), ".pdf") {
		return pieceJointe()
	}
	pages, err := pdftext.PagesFromBytes(data)
	var lines []string
	for _, p := range pages {
		lines = append(lines, p...)
	}
	if err != nil {
		return pieceJointe() // PDF illisible (scan…) : pas un document Dém'Act
	}
	doc := demact.Parse(lines, path)
	res.Type = string(doc.Kind)
	res.TypeLibelle = typeLibelles[doc.Kind]
	res.Alertes = append(res.Alertes, doc.Alertes...)
	if doc.Kind == demact.KindInconnu {
		return pieceJointe()
	}
	res.Cle = doc.Ref.Key()
	res.Annee, res.Numero, res.UAI = doc.Ref.AnneeScolaire, doc.Ref.Numero, doc.Ref.UAI

	switch {
	case doc.Acte != nil:
		ac := doc.Acte
		res.Etablissement = ac.Etablissement.Nom
		res.Emetteur = string(ac.Emetteur)
		res.Categorie = string(ac.Categorie)
		res.Objet = ac.Objet
		res.PiecesJointes = ac.PiecesJointes
		res.Remplace = ac.Remplace
		if ac.Seance != nil {
			res.Seance = ac.Seance.Numero
			if !ac.Seance.ReunieLe.IsZero() {
				res.DateSeance = ac.Seance.ReunieLe.Format("02/01/2006")
			}
		}
		cfg := a.classement
		if a.ged != nil {
			cfg = a.ged.Classement() // règles enregistrées dans les paramètres
		}
		r := cfg.Classer(ac.Objet, ac.Deliberation)
		res.Theme, res.ThemeRaison = r.Categorie, r.Raison
	case doc.Recepisse != nil:
		res.Objet = doc.Recepisse.Objet
		res.Emetteur = string(doc.Recepisse.Emetteur)
	case doc.Accuse != nil:
		res.Objet = doc.Accuse.Objet
		res.Emetteur = string(doc.Accuse.Emetteur)
		res.TypeLibelle += " (" + autoriteLibelle(doc.Accuse.Autorite) + ")"
	case doc.Bordereau != nil:
		res.Objet = doc.Bordereau.Objet
		res.Seance = doc.Bordereau.NumeroSeance
		res.Decision = doc.Bordereau.Decision
		res.TypeLibelle += " (" + autoriteLibelle(doc.Bordereau.Autorite) + ")"
	}
	return res
}

func autoriteLibelle(a demact.Autorite) string {
	switch a {
	case demact.AutoriteEN:
		return "autorité académique"
	case demact.AutoriteCT:
		return "collectivité"
	}
	return "autorité inconnue"
}

// numeroTri ordonne « 4 » < « 4-1 » < « 5 » < « 10 ».
func numeroTri(n string) int {
	base, version, _ := strings.Cut(n, "-")
	b, _ := strconv.Atoi(base)
	v, _ := strconv.Atoi(version)
	return b*1000 + v
}

// expandFichiers remplace chaque dossier par les fichiers qu'il contient
// (sous-dossiers compris) et élimine les chemins en double. pdfSeuls : seuls
// les PDF sont gardés. Les fichiers système et temporaires (cachés, « ~$ »
// de Word, Thumbs.db…) et les exports CSV (traités à part) sont écartés.
func expandFichiers(chemins []string, pdfSeuls bool) []string {
	var out []string
	seen := map[string]bool{}
	garder := func(p string) bool {
		nom := strings.ToLower(filepath.Base(p))
		ext := filepath.Ext(nom)
		switch {
		case pdfSeuls:
			return ext == ".pdf"
		case strings.HasPrefix(nom, ".") || strings.HasPrefix(nom, "~"),
			nom == "thumbs.db" || nom == "desktop.ini",
			ext == ".csv" || ext == ".tmp" || ext == ".lnk" || ext == ".url" || ext == ".ini":
			return false
		}
		return true
	}
	add := func(p string) {
		if !seen[p] && garder(p) {
			seen[p] = true
			out = append(out, p)
		}
	}
	for _, c := range chemins {
		info, err := os.Stat(c)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			add(c)
			continue
		}
		_ = filepath.WalkDir(c, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				add(p)
			}
			return nil
		})
	}
	return out
}

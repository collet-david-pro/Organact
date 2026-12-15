// Package ged range les documents dans le dossier de stockage et tient la
// base à jour : import des actes et de leurs documents de suivi, pièces
// jointes, changement de catégorie, manifeste de chaque acte.
//
// Règles :
//   - les fichiers d'origine ne sont jamais modifiés : Organ'act en range une
//     copie, mise en lecture seule ;
//   - chaque acte a son dossier : Actes/<année>/<catégorie>/<numéro> - <titre>/
//     (précédé de l'UAI quand plusieurs établissements sont gérés) ;
//   - un document de suivi dont l'acte n'est pas encore là attend dans
//     Actes/<année>/_En attente/ et rejoint l'acte dès son import.
package ged

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"organact/internal/classement"
	"organact/internal/conversion"
	"organact/internal/demact"
	"organact/internal/pdftext"
	"organact/internal/store"
)

// RacineActes est le dossier des documents rangés, dans le dossier de stockage.
const RacineActes = "Actes"

const dossierAttente = "_En attente"

// Analyseur lit un fichier et renvoie ce que Dém'Act permet d'en savoir.
// Remplaçable dans les tests.
type Analyseur func(path string, data []byte) (*demact.Document, error)

// AnalyseurPDF est l'analyseur réel : extraction du texte puis reconnaissance.
func AnalyseurPDF(path string, data []byte) (*demact.Document, error) {
	pages, err := pdftext.PagesFromBytes(data)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, p := range pages {
		lines = append(lines, p...)
	}
	return demact.Parse(lines, path), nil
}

// GED relie la base et le dossier de stockage.
type GED struct {
	st         *store.Store
	root       string
	classement classement.Config // règles en vigueur (catégories de la base)
	defaut     classement.Config // règles d'origine
	analyser   Analyseur
	convertir  Convertisseur // nil : pas de conversion des documents Word
}

// New crée la GED et pose les catégories par défaut d'une base neuve.
func New(st *store.Store, cfg classement.Config) (*GED, error) {
	if err := store.InitCategories(st.DB(), cfg.Categories); err != nil {
		return nil, err
	}
	g := &GED{st: st, root: st.Root(), defaut: cfg, analyser: AnalyseurPDF}
	if err := g.chargerClassement(); err != nil {
		return nil, err
	}
	return g, nil
}

// Statuts d'un résultat d'import.
const (
	ResAjoute      = "ajoute"     // acte enregistré
	ResRattache    = "rattache"   // document de suivi rangé avec son acte
	ResEnAttente   = "en_attente" // document de suivi dont l'acte n'est pas encore là
	ResPJ          = "piece_jointe"
	ResDejaPresent = "deja_present"
	ResIgnore      = "ignore"
	ResErreur      = "erreur"
)

// Demande est un fichier à importer, avec la catégorie choisie par
// l'utilisateur (actes seulement ; vide = proposition automatique).
type Demande struct {
	Chemin    string `json:"chemin"`
	Categorie string `json:"categorie"`
	// PieceJointe : fichier qui n'est pas un document Dém'Act, rangé comme
	// pièce jointe. Acte : clé (UAI/année/numéro) de l'acte auquel le
	// rattacher, choisie à l'ajout ; vide, la pièce part en attente.
	PieceJointe bool   `json:"pieceJointe"`
	Acte        string `json:"acte"`
}

// Resultat rend compte de l'import d'un fichier.
type Resultat struct {
	Chemin  string `json:"chemin"`
	Statut  string `json:"statut"`
	Message string `json:"message"`
	ActeID  int64  `json:"acteId"`
}

type analyse struct {
	Demande
	data []byte
	sha  string
	doc  *demact.Document
}

// Importer range les fichiers demandés : les actes d'abord, puis les
// documents de suivi, pour que ceux-ci trouvent leur acte dans le même lot,
// enfin les pièces jointes (fichiers qui ne viennent pas de Dém'Act) :
// rattachées à l'acte choisi, ou mises en attente, avec pour indice les
// actes importés du même dossier.
func (g *GED) Importer(demandes []Demande) []Resultat {
	res := make([]Resultat, len(demandes))
	var items []*analyse
	index := map[*analyse]int{}
	var pjs []int
	for i, d := range demandes {
		res[i] = Resultat{Chemin: d.Chemin}
		if d.PieceJointe {
			pjs = append(pjs, i)
			continue
		}
		data, err := os.ReadFile(d.Chemin)
		if err != nil {
			res[i].Statut, res[i].Message = ResErreur, err.Error()
			continue
		}
		doc, err := g.analyser(d.Chemin, data)
		if err != nil || doc.Kind == demact.KindInconnu {
			pjs = append(pjs, i) // pas un document Dém'Act : pièce jointe
			continue
		}
		sum := sha256.Sum256(data)
		a := &analyse{Demande: d, data: data, sha: hex.EncodeToString(sum[:]), doc: doc}
		items = append(items, a)
		index[a] = i
	}
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].doc.Kind == demact.KindActe && items[j].doc.Kind != demact.KindActe
	})
	touches := map[int64]bool{}
	for _, a := range items {
		var r Resultat
		var err error
		if a.doc.Kind == demact.KindActe {
			r, err = g.importerActe(a)
		} else {
			r, err = g.importerSuivi(a)
		}
		if err != nil {
			r = Resultat{Statut: ResErreur, Message: err.Error()}
		}
		r.Chemin = a.Chemin
		res[index[a]] = r
		if r.ActeID != 0 {
			touches[r.ActeID] = true
		}
	}

	// Pièces jointes : actes du même dossier (ce lot et imports précédents).
	parDossier := map[string][]int64{}
	for _, a := range items {
		if r := res[index[a]]; a.doc.Kind == demact.KindActe && r.ActeID != 0 {
			dir := filepath.Dir(a.Chemin)
			parDossier[dir] = append(parDossier[dir], r.ActeID)
		}
	}
	for _, i := range pjs {
		d := demandes[i]
		dir := filepath.Dir(d.Chemin)
		dossier := parDossier[dir]
		for _, id := range g.ActesDuDossier(dir) {
			if !slices.Contains(dossier, id) {
				dossier = append(dossier, id)
			}
		}
		var r Resultat
		if acte := g.acteParCle(d.Acte); acte != nil {
			r = g.ajouterPJ(acte, d.Chemin, 0)
			if r.Statut == ResPJ {
				r.Message = fmt.Sprintf("%s (acte n° %s)", r.Message, acte.Numero)
				_ = g.EcrireManifeste(acte.ID)
			}
		} else {
			r = g.MettreEnAttente(d.Chemin, dossier)
		}
		r.Chemin = d.Chemin
		res[i] = r
	}
	for id := range touches {
		_ = g.EcrireManifeste(id)
	}
	return res
}

// acteParCle retrouve un acte par sa clé « UAI/année/numéro » (nil si
// inconnu ou clé vide).
func (g *GED) acteParCle(cle string) *store.Acte {
	uai, reste, ok := strings.Cut(cle, "/")
	if !ok {
		return nil
	}
	annee, numero, ok := strings.Cut(reste, "/")
	if !ok {
		return nil
	}
	a, err := store.ActeParRef(g.st.DB(), uai, annee, numero)
	if err != nil {
		return nil
	}
	return a
}

// dejaPresent cherche un document identique déjà rangé.
func (g *GED) dejaPresent(sha string, acteID int64) (*store.Document, error) {
	docs, err := store.DocumentsParEmpreinte(g.st.DB(), sha)
	if err != nil {
		return nil, err
	}
	for _, d := range docs {
		if acteID == 0 || d.ActeID == acteID {
			return &d, nil
		}
	}
	return nil, nil
}

func (g *GED) importerActe(a *analyse) (Resultat, error) {
	ac := a.doc.Acte
	if ac.UAI == "" || ac.AnneeScolaire == "" || ac.Numero == "" {
		return Resultat{Statut: ResErreur, Message: "référence de l'acte incomplète (établissement, année ou numéro)"}, nil
	}
	if d, err := g.dejaPresent(a.sha, 0); err != nil || d != nil {
		return Resultat{Statut: ResDejaPresent, Message: "ce fichier est déjà rangé", ActeID: acteDe(d)}, err
	}
	q := g.st.DB()
	existant, err := store.ActeParRef(q, ac.UAI, ac.AnneeScolaire, ac.Numero)
	if err != nil {
		return Resultat{}, err
	}
	if existant != nil {
		docs, err := store.DocumentsActe(q, existant.ID)
		if err != nil {
			return Resultat{}, err
		}
		for _, d := range docs {
			if d.Role == store.RoleActe {
				return Resultat{Statut: ResDejaPresent, ActeID: existant.ID,
					Message: fmt.Sprintf("l'acte n° %s de %s est déjà rangé (autre fichier)", ac.Numero, ac.AnneeScolaire)}, nil
			}
		}
	}

	categorie := strings.TrimSpace(a.Categorie)
	if categorie == "" {
		categorie = g.classement.Classer(ac.Objet, ac.Deliberation).Categorie
	}
	multi, err := g.plusieursEtablissements(ac.UAI)
	if err != nil {
		return Resultat{}, err
	}
	dossier := g.dossierActe(ac.UAI, ac.AnneeScolaire, categorie, ac.Numero, titreCourt(ac.Objet, ac.Deliberation, g.classement.EstGenerique(ac.Objet)), multi)
	if existant != nil && existant.Dossier != "" {
		dossier = existant.Dossier
	}
	nom := fmt.Sprintf("%s_%s_%s.pdf", ac.AnneeScolaire, ac.Numero, ac.UAI)
	dest, err := g.copier(a.data, filepath.Join(dossier, nom))
	if err != nil {
		return Resultat{}, err
	}

	acte := existant
	if acte == nil {
		acte = &store.Acte{UAI: ac.UAI, Annee: ac.AnneeScolaire, Numero: ac.Numero}
	}
	remplirActe(acte, ac)
	acte.Dossier = dossier
	err = g.st.Tx(func(q store.Q) error {
		if err := store.UpsertEtablissement(q, store.Etablissement{UAI: ac.UAI, Nom: ac.Etablissement.Nom,
			Academie: ac.Etablissement.Academie, Adresse: strings.Join(ac.Etablissement.Adresse, "\n")}); err != nil {
			return err
		}
		if ac.Seance != nil && ac.Seance.Numero > 0 {
			id, err := store.UpsertSeance(q, store.Seance{UAI: ac.UAI, Annee: ac.AnneeScolaire, Emetteur: string(ac.Emetteur),
				Numero: ac.Seance.Numero, ReunieLe: dateISO(ac.Seance.ReunieLe), ConvoqueeLe: dateISO(ac.Seance.ConvoqueLe),
				Presidence: ac.Seance.Presidence})
			if err != nil {
				return err
			}
			acte.SeanceID = id
		}
		catID, err := store.CategorieID(q, categorie)
		if err != nil {
			return err
		}
		acte.CategorieID = catID
		reunieLe := ""
		if ac.Seance != nil {
			reunieLe = dateISO(ac.Seance.ReunieLe)
		}
		g.afficherAuDepot(q, acte, reunieLe)
		if acte.ID == 0 {
			err = store.InsertActe(q, acte)
		} else {
			err = store.UpdateActe(q, acte)
		}
		if err != nil {
			return err
		}
		origine, _ := json.Marshal(detailsAttente{DossierOrigine: filepath.Dir(a.Chemin)})
		if _, err := g.insererDocument(q, acte.ID, store.RoleActe, "Acte", 0, dest, filepath.Base(a.Chemin), a.sha, string(origine), a.doc.Texte); err != nil {
			return err
		}
		return store.Journaliser(q, "import", acte.ID, "acte importé depuis "+a.Chemin)
	})
	if err != nil {
		os.Remove(dest)
		return Resultat{}, err
	}

	msg := fmt.Sprintf("acte n° %s rangé dans « %s »", ac.Numero, categorie)
	if n, err := g.rattacherEnAttente(acte); err == nil && n > 0 {
		msg += fmt.Sprintf(", %d document(s) de suivi rattaché(s)", n)
		_ = g.recalculerAffichage(acte.ID)
	}
	if a, err := store.ActeParID(g.st.DB(), acte.ID); err == nil && a != nil {
		switch {
		case a.ArchiveLe != "":
			msg += " ; " + a.ArchiveMotif
		case a.AfficheLe != "":
			msg += " ; affiché le " + dateFr(a.AfficheLe)
		}
	}
	return Resultat{Statut: ResAjoute, ActeID: acte.ID, Message: msg}, nil
}

func (g *GED) importerSuivi(a *analyse) (Resultat, error) {
	ref := a.doc.Ref
	if ref.UAI == "" || ref.AnneeScolaire == "" || ref.Numero == "" {
		return Resultat{Statut: ResErreur, Message: "référence de l'acte incomplète"}, nil
	}
	if d, err := g.dejaPresent(a.sha, 0); err != nil || d != nil {
		return Resultat{Statut: ResDejaPresent, Message: "ce fichier est déjà rangé", ActeID: acteDe(d)}, err
	}
	role, libelle, details := descriptionSuivi(a.doc)
	acte, err := store.ActeParRef(g.st.DB(), ref.UAI, ref.AnneeScolaire, ref.Numero)
	if err != nil {
		return Resultat{}, err
	}
	nom := nomSur(strings.TrimSuffix(filepath.Base(a.Chemin), filepath.Ext(a.Chemin))) + ".pdf"
	var dossier string
	var acteID int64
	if acte != nil {
		dossier, acteID = acte.Dossier, acte.ID
	} else {
		dossier = filepath.Join(RacineActes, ref.AnneeScolaire, dossierAttente)
	}
	dest, err := g.copier(a.data, filepath.Join(dossier, nom))
	if err != nil {
		return Resultat{}, err
	}
	err = g.st.Tx(func(q store.Q) error {
		d := &store.Document{ActeID: acteID, Ref: ref.Key(), Role: role, Libelle: libelle}
		if err := g.completerDocument(d, dest, filepath.Base(a.Chemin), a.sha, details); err != nil {
			return err
		}
		if err := store.InsertDocument(q, d, a.doc.Texte); err != nil {
			return err
		}
		return store.Journaliser(q, "import", acteID, libelle+" importé depuis "+a.Chemin)
	})
	if err != nil {
		os.Remove(dest)
		return Resultat{}, err
	}
	if acte == nil {
		return Resultat{Statut: ResEnAttente,
			Message: fmt.Sprintf("%s : l'acte n° %s de %s n'est pas encore importé, le document l'attend", libelle, ref.Numero, ref.AnneeScolaire)}, nil
	}
	if role == store.RoleRecepisse {
		_ = g.recalculerAffichage(acte.ID)
	}
	return Resultat{Statut: ResRattache, ActeID: acte.ID, Message: libelle + " rangé avec l'acte n° " + ref.Numero}, nil
}

// rattacherEnAttente déplace vers le dossier de l'acte les documents de
// suivi qui l'attendaient.
func (g *GED) rattacherEnAttente(acte *store.Acte) (int, error) {
	ref := demact.Ref{AnneeScolaire: acte.Annee, Numero: acte.Numero, UAI: acte.UAI}.Key()
	docs, err := store.DocumentsEnAttente(g.st.DB(), ref)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, d := range docs {
		dest := cheminLibre(filepath.Join(g.root, acte.Dossier, filepath.Base(d.Chemin)))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return n, err
		}
		if err := os.Rename(filepath.Join(g.root, d.Chemin), dest); err != nil {
			return n, err
		}
		rel, _ := filepath.Rel(g.root, dest)
		if err := store.DeplacerDocument(g.st.DB(), d.ID, acte.ID, filepath.ToSlash(rel)); err != nil {
			os.Rename(dest, filepath.Join(g.root, d.Chemin))
			return n, err
		}
		n++
	}
	return n, nil
}

// AjouterPiecesJointes range des fichiers comme pièces jointes d'un acte,
// dans son dossier, à la suite des pièces déjà présentes. Tout format est
// accepté (GED) ; le texte des PDF est indexé pour la recherche.
func (g *GED) AjouterPiecesJointes(acteID int64, chemins []string) []Resultat {
	res := make([]Resultat, len(chemins))
	acte, err := store.ActeParID(g.st.DB(), acteID)
	if err != nil || acte == nil {
		for i, c := range chemins {
			res[i] = Resultat{Chemin: c, Statut: ResErreur, Message: "acte introuvable"}
		}
		return res
	}
	for i, c := range chemins {
		res[i] = g.ajouterPJ(acte, c, 0)
		res[i].Chemin = c
	}
	_ = g.EcrireManifeste(acteID)
	return res
}

// ajouterPJ range une pièce jointe. ordre vaut 0 pour la mettre à la suite,
// ou le rang d'une pièce remplacée.
func (g *GED) ajouterPJ(acte *store.Acte, chemin string, ordre int) Resultat {
	data, err := os.ReadFile(chemin)
	if err != nil {
		return Resultat{Statut: ResErreur, Message: err.Error()}
	}
	sum := sha256.Sum256(data)
	sha := hex.EncodeToString(sum[:])
	docs, err := store.DocumentsActe(g.st.DB(), acte.ID)
	if err != nil {
		return Resultat{Statut: ResErreur, Message: err.Error()}
	}
	for _, d := range docs {
		if d.SHA256 == sha {
			return Resultat{Statut: ResDejaPresent, ActeID: acte.ID, Message: "ce fichier est déjà rangé avec cet acte"}
		}
	}
	if ordre == 0 {
		for _, d := range docs {
			if d.Role == store.RolePieceJointe && d.Ordre >= ordre {
				ordre = d.Ordre + 1
			}
		}
		ordre = max(ordre, 1)
	}
	// Pièce déjà rangée avec un autre acte : rattachée sans copie.
	if autres, err := store.DocumentsParEmpreinte(g.st.DB(), sha); err == nil {
		for _, d := range autres {
			if d.ActeID != 0 && d.ActeID != acte.ID && d.Role == store.RolePieceJointe {
				return g.lierPJ(acte, &d, ordre)
			}
		}
	}
	ext := strings.ToLower(filepath.Ext(chemin))
	libelle := strings.TrimSuffix(filepath.Base(chemin), filepath.Ext(chemin))
	nom := fmt.Sprintf("PJ %d - %s%s", ordre, nomSur(libelle), ext)
	dest, err := g.copier(data, filepath.Join(acte.Dossier, nom))
	if err != nil {
		return Resultat{Statut: ResErreur, Message: err.Error()}
	}
	texte := ""
	if ext == ".pdf" {
		if pages, err := pdftext.PagesFromBytes(data); err == nil {
			var lines []string
			for _, p := range pages {
				lines = append(lines, p...)
			}
			texte = strings.Join(lines, "\n")
		}
	}
	var pjID int64
	err = g.st.Tx(func(q store.Q) error {
		var err error
		if pjID, err = g.insererDocument(q, acte.ID, store.RolePieceJointe, libelle, ordre, dest, filepath.Base(chemin), sha, "{}", texte); err != nil {
			return err
		}
		return store.Journaliser(q, "piece_jointe", acte.ID, "pièce jointe ajoutée : "+filepath.Base(chemin))
	})
	if err != nil {
		os.Remove(dest)
		return Resultat{Statut: ResErreur, Message: err.Error()}
	}
	msg := "pièce jointe n° " + fmt.Sprint(ordre) + " ajoutée"
	if conversion.Convertible(chemin) {
		// Le document est conservé tel quel (GED) ; sa version PDF, rangée à
		// côté, est celle qui entre dans les PDF générés.
		switch _, moteur, err := g.ConvertirDocument(pjID); {
		case err == nil:
			msg += ", convertie en PDF avec " + moteur
		case g.convertir == nil || errors.Is(err, conversion.ErrIndisponible):
			msg += " ; document Word : convertissez-le en PDF pour l'intégrer aux PDF générés"
		default:
			msg += " ; conversion en PDF impossible (" + err.Error() + ")"
		}
	}
	return Resultat{Statut: ResPJ, ActeID: acte.ID, Message: msg}
}

// ChangerCategorie change la catégorie d'un acte et déplace son dossier.
func (g *GED) ChangerCategorie(acteID int64, categorie string) error {
	q := g.st.DB()
	acte, err := store.ActeParID(q, acteID)
	if err != nil || acte == nil {
		return errors.Join(errors.New("acte introuvable"), err)
	}
	multi, err := g.plusieursEtablissements(acte.UAI)
	if err != nil {
		return err
	}
	ancien := acte.Dossier
	titre := strings.TrimPrefix(path.Base(ancien), numeroDossier(acte.Numero)+" - ")
	nouveau := g.dossierActe(acte.UAI, acte.Annee, categorie, acte.Numero, titre, multi)
	if dejaLa := strings.EqualFold(filepath.Clean(ancien), filepath.Clean(nouveau)); !dejaLa {
		absNouveau := cheminLibre(filepath.Join(g.root, nouveau))
		if err := os.MkdirAll(filepath.Dir(absNouveau), 0o755); err != nil {
			return err
		}
		if err := os.Rename(filepath.Join(g.root, ancien), absNouveau); err != nil {
			return fmt.Errorf("déplacement du dossier impossible (un fichier est-il ouvert ?) : %w", err)
		}
		rel, _ := filepath.Rel(g.root, absNouveau)
		nouveau = filepath.ToSlash(rel)
	}
	docs, err := store.DocumentsActe(q, acteID)
	if err != nil {
		return err
	}
	err = g.st.Tx(func(q store.Q) error {
		catID, err := store.CategorieID(q, categorie)
		if err != nil {
			return err
		}
		acte.CategorieID = catID
		acte.Dossier = nouveau
		if err := store.UpdateActe(q, acte); err != nil {
			return err
		}
		for _, d := range docs {
			if rest, ok := strings.CutPrefix(d.Chemin, ancien+"/"); ok {
				if err := store.DeplacerDocument(q, d.ID, acteID, nouveau+"/"+rest); err != nil {
					return err
				}
			}
		}
		return store.Journaliser(q, "categorie", acteID, "catégorie : "+categorie)
	})
	if err != nil {
		os.Rename(filepath.Join(g.root, nouveau), filepath.Join(g.root, ancien))
		return err
	}
	supprimerDossiersVides(filepath.Join(g.root, filepath.Dir(ancien)), filepath.Join(g.root, RacineActes))
	return g.EcrireManifeste(acteID)
}

// ---------------------------------------------------------------------------
// Outils

func acteDe(d *store.Document) int64 {
	if d == nil {
		return 0
	}
	return d.ActeID
}

func (g *GED) plusieursEtablissements(uai string) (bool, error) {
	etabs, err := store.Etablissements(g.st.DB())
	if err != nil {
		return false, err
	}
	for _, e := range etabs {
		if e.UAI != uai {
			return true, nil
		}
	}
	return false, nil
}

// dossierActe renvoie le dossier d'un acte, relatif au dossier de stockage,
// avec des « / » (indépendant du système).
func (g *GED) dossierActe(uai, annee, categorie, numero, titre string, multi bool) string {
	parts := []string{RacineActes}
	if multi {
		parts = append(parts, uai)
	}
	if categorie == "" {
		categorie = classement.ARanger
	}
	parts = append(parts, annee, nomSur(categorie), nomSur(numeroDossier(numero)+" - "+titre))
	return strings.Join(parts, "/")
}

// copier écrit data à l'emplacement rel (relatif au dossier de stockage, un
// suffixe est ajouté si le nom est pris), vérifie la copie et la met en
// lecture seule. Renvoie le chemin absolu.
func (g *GED) copier(data []byte, rel string) (string, error) {
	dest := cheminLibre(filepath.Join(g.root, filepath.FromSlash(rel)))
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(dest, data, 0o644); err != nil {
		return "", err
	}
	check, err := os.ReadFile(dest)
	if err != nil || len(check) != len(data) || sha256.Sum256(check) != sha256.Sum256(data) {
		os.Remove(dest)
		return "", fmt.Errorf("copie incorrecte de %s", filepath.Base(dest))
	}
	_ = os.Chmod(dest, 0o444)
	return dest, nil
}

func (g *GED) completerDocument(d *store.Document, abs, nomOrigine, sha, details string) error {
	info, err := os.Stat(abs)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(g.root, abs)
	if err != nil {
		return err
	}
	d.Chemin = filepath.ToSlash(rel)
	d.NomOrigine = nomOrigine
	d.SHA256 = sha
	d.Taille = info.Size()
	d.FichierModifieLe = info.ModTime().Format("2006-01-02 15:04:05")
	d.Details = details
	return nil
}

func (g *GED) insererDocument(q store.Q, acteID int64, role, libelle string, ordre int, abs, nomOrigine, sha, details, texte string) (int64, error) {
	d := &store.Document{ActeID: acteID, Role: role, Libelle: libelle, Ordre: ordre}
	if err := g.completerDocument(d, abs, nomOrigine, sha, details); err != nil {
		return 0, err
	}
	err := store.InsertDocument(q, d, texte)
	return d.ID, err
}

func remplirActe(a *store.Acte, ac *demact.Acte) {
	a.Emetteur = string(ac.Emetteur)
	a.Transmissible = ac.Categorie == demact.CategorieTR
	a.Objet = ac.Objet
	a.Remplace = ac.Remplace
	a.PJAttendues = ac.PiecesJointes
	a.Deliberation = ac.Deliberation
	details := map[string]any{"competenceExclusive": ac.CompetenceExclusive}
	if ac.Vote != nil {
		details["vote"] = ac.Vote
	}
	if len(ac.Champs) > 0 {
		details["champs"] = ac.Champs
	}
	if ac.Seance != nil {
		details["quorum"] = map[string]int{"membres": ac.Seance.Membres, "quorum": ac.Seance.Quorum, "presents": ac.Seance.Presents}
	}
	b, _ := json.Marshal(details)
	a.Details = string(b)
}

// descriptionSuivi renvoie le rôle, le libellé et les détails d'un document de suivi.
func descriptionSuivi(doc *demact.Document) (role, libelle, details string) {
	var d any
	switch {
	case doc.Recepisse != nil:
		role, libelle = store.RoleRecepisse, "Récépissé de transmission"
		d = map[string]any{"dateTransmission": doc.Recepisse.DateTransmission.Format("2006-01-02 15:04:05"),
			"dateValidation": dateISO(doc.Recepisse.DateValidation), "destinataires": doc.Recepisse.Destinataires}
	case doc.Accuse != nil:
		role, libelle = store.RoleAccuse, "Accusé de réception "+autorite(doc.Accuse.Autorite)
		d = map[string]any{"identifiant": doc.Accuse.Identifiant, "autorite": doc.Accuse.Autorite,
			"dateReception": doc.Accuse.DateReception.Format("2006-01-02 15:04:05"), "destinataires": doc.Accuse.Destinataires}
	case doc.Bordereau != nil:
		b := doc.Bordereau
		role, libelle = store.RoleBordereau, "Bordereau d'instruction "+autorite(b.Autorite)
		d = map[string]any{"autorite": b.Autorite, "autoriteNom": b.AutoriteNom, "decision": b.Decision,
			"commentaire": b.Commentaire, "observations": b.Observations}
	}
	out, _ := json.Marshal(d)
	return role, libelle, string(out)
}

func autorite(a demact.Autorite) string {
	switch a {
	case demact.AutoriteEN:
		return "(autorité académique)"
	case demact.AutoriteCT:
		return "(collectivité)"
	}
	return ""
}

func dateISO(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02")
}

// supprimerDossiersVides remonte depuis dir et supprime les dossiers vides,
// sans dépasser stop.
func supprimerDossiersVides(dir, stop string) {
	for dir != stop && strings.HasPrefix(dir, stop) {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) > 0 {
			return
		}
		if os.Remove(dir) != nil {
			return
		}
		dir = filepath.Dir(dir)
	}
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func bgCtx() context.Context { return context.Background() }

// CheminAbsolu renvoie l'emplacement sur le disque d'un document rangé
// (chemin relatif au dossier de stockage, tel qu'enregistré dans la base).
func (g *GED) CheminAbsolu(rel string) string {
	return filepath.Join(g.root, filepath.FromSlash(rel))
}

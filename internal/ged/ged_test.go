package ged

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"organact/internal/classement"
	"organact/internal/demact"
	"organact/internal/store"
)

// Données fictives. Le faux analyseur reconnaît les fichiers par leur nom.
const uai = "0999999Z"

func acteDoc(numero, objet, delib string, pj int) *demact.Document {
	ref := demact.Ref{AnneeScolaire: "2025-2026", Numero: numero, UAI: uai}
	return &demact.Document{Kind: demact.KindActe, Ref: ref, Texte: objet + "\n" + delib, Acte: &demact.Acte{
		Ref: ref, Categorie: demact.CategorieTR, Emetteur: demact.EmetteurCA, Objet: objet, Deliberation: delib,
		PiecesJointes: pj, Etablissement: demact.Etablissement{UAI: uai, Nom: "COLLEGE DES TESTS"},
		Seance: &demact.Seance{Numero: 4, ReunieLe: time.Date(2026, 4, 9, 0, 0, 0, 0, time.UTC)},
		Vote:   &demact.Vote{Exprimes: 10, Pour: 10},
	}}
}

func recepisseDoc(numero string) *demact.Document {
	ref := demact.Ref{AnneeScolaire: "2025-2026", Numero: numero, UAI: uai}
	return &demact.Document{Kind: demact.KindRecepisse, Ref: ref, Texte: "Récépissé",
		Recepisse: &demact.Transmission{Ref: ref, Destinataires: []string{"RECTORAT"}}}
}

func bordereauDoc(numero string) *demact.Document {
	ref := demact.Ref{AnneeScolaire: "2025-2026", Numero: numero, UAI: uai}
	return &demact.Document{Kind: demact.KindBordereau, Ref: ref, Texte: "Bordereau",
		Bordereau: &demact.Bordereau{Ref: ref, Autorite: demact.AutoriteEN, Decision: "Validation"}}
}

type env struct {
	t   *testing.T
	g   *GED
	st  *store.Store
	src string
	doc map[string]*demact.Document
}

func newEnv(t *testing.T) *env {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	g, err := New(st, classement.Defaut())
	if err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, g: g, st: st, src: t.TempDir(), doc: map[string]*demact.Document{}}
	g.analyser = func(path string, data []byte) (*demact.Document, error) {
		if d, ok := e.doc[filepath.Base(path)]; ok {
			return d, nil
		}
		return &demact.Document{}, nil
	}
	return e
}

// fichier crée un fichier source (contenu unique) et associe son document.
func (e *env) fichier(nom string, doc *demact.Document) string {
	p := filepath.Join(e.src, nom)
	if err := os.WriteFile(p, []byte("contenu de "+nom), 0o644); err != nil {
		e.t.Fatal(err)
	}
	if doc != nil {
		e.doc[nom] = doc
	}
	return p
}

func (e *env) importer(chemins ...string) []Resultat {
	var d []Demande
	for _, c := range chemins {
		d = append(d, Demande{Chemin: c})
	}
	return e.g.Importer(d)
}

func (e *env) existe(rel string) bool {
	_, err := os.Stat(filepath.Join(e.st.Root(), filepath.FromSlash(rel)))
	return err == nil
}

func statuts(res []Resultat) string {
	var s []string
	for _, r := range res {
		s = append(s, r.Statut)
	}
	return strings.Join(s, ",")
}

func TestImportActeEtSuiviMemeLot(t *testing.T) {
	e := newEnv(t)
	rt := e.fichier("RT_2025-2026_39_0999999Z.pdf", recepisseDoc("39"))
	acte := e.fichier("2025-2026_39_0999999Z.pdf", acteDoc("39", "Budget initial", "", 1))
	autre := e.fichier("devis.pdf", nil)

	res := e.importer(rt, acte, autre)
	// Le fichier qui ne vient pas de Dém'Act part en attente comme pièce jointe.
	if statuts(res) != "rattache,ajoute,pj_en_attente" {
		t.Fatalf("statuts = %s (%v)", statuts(res), res)
	}
	a, _ := store.ActeParRef(e.st.DB(), uai, "2025-2026", "39")
	if a == nil || a.Dossier != "Actes/2025-2026/Budget et Finances/039 - Budget initial" || a.PJAttendues != 1 || a.SeanceID == 0 {
		t.Fatalf("acte = %+v", a)
	}
	docs, _ := store.DocumentsActe(e.st.DB(), a.ID)
	if len(docs) != 2 {
		t.Fatalf("documents = %+v", docs)
	}
	for _, d := range docs {
		if !e.existe(d.Chemin) || !strings.HasPrefix(d.Chemin, a.Dossier+"/") {
			t.Errorf("document mal rangé : %s", d.Chemin)
		}
		info, _ := os.Stat(filepath.Join(e.st.Root(), d.Chemin))
		if info.Mode().Perm()&0o200 != 0 {
			t.Errorf("%s doit être en lecture seule", d.Chemin)
		}
	}
	var m Manifeste
	data, err := os.ReadFile(filepath.Join(e.st.Root(), a.Dossier, NomManifeste))
	if err != nil || json.Unmarshal(data, &m) != nil || len(m.Documents) != 2 || m.Acte.Categorie != "Budget et Finances" {
		t.Errorf("manifeste = %s (%v)", data, err)
	}

	// Réimport du même fichier, puis d'un autre fichier du même acte.
	if res := e.importer(acte); res[0].Statut != ResDejaPresent {
		t.Errorf("réimport : %v", res)
	}
	copie := e.fichier("2025-2026_39_0999999Z-1.pdf", acteDoc("39", "Budget initial", "", 1))
	if res := e.importer(copie); res[0].Statut != ResDejaPresent {
		t.Errorf("autre fichier du même acte : %v", res)
	}
}

func TestSuiviAvantActe(t *testing.T) {
	e := newEnv(t)
	bi := e.fichier("BIEN_20252026_16_0999999Z_251204130421.pdf", bordereauDoc("16"))
	if res := e.importer(bi); res[0].Statut != ResEnAttente {
		t.Fatalf("bordereau sans acte : %v", res)
	}
	if !e.existe("Actes/2025-2026/_En attente/BIEN_20252026_16_0999999Z_251204130421.pdf") {
		t.Fatal("le bordereau doit attendre dans _En attente")
	}
	acte := e.fichier("2025-2026_16_0999999Z.pdf", acteDoc("16", "Passation de conventions, de contrats et de marchés",
		"Sur proposition du chef d'établissement\nConvention d'occupation du gymnase", 0))
	res := e.importer(acte)
	if res[0].Statut != ResAjoute || !strings.Contains(res[0].Message, "1 document(s) de suivi") {
		t.Fatalf("import de l'acte : %v", res)
	}
	a, _ := store.ActeParRef(e.st.DB(), uai, "2025-2026", "16")
	if a.Dossier != "Actes/2025-2026/Conventions/016 - Convention d'occupation du gymnase" {
		t.Errorf("dossier = %s", a.Dossier)
	}
	docs, _ := store.DocumentsActe(e.st.DB(), a.ID)
	if len(docs) != 2 || e.existe("Actes/2025-2026/_En attente/BIEN_20252026_16_0999999Z_251204130421.pdf") {
		t.Errorf("le bordereau doit avoir rejoint l'acte : %+v", docs)
	}
	for _, d := range docs {
		if !e.existe(d.Chemin) {
			t.Errorf("fichier absent : %s", d.Chemin)
		}
	}
}

func TestPiecesJointesEtCategorie(t *testing.T) {
	e := newEnv(t)
	acte := e.fichier("2025-2026_7_0999999Z.pdf", acteDoc("7", "Protocole d'urgence", "", 2))
	res := e.importer(acte)
	a, _ := store.ActeParRef(e.st.DB(), uai, "2025-2026", "7")
	if res[0].Statut != ResAjoute || a.Dossier != "Actes/2025-2026/Protocoles et Projets/007 - Protocole d'urgence" {
		t.Fatalf("%v / %+v", res, a)
	}

	pdf := e.fichier("Protocole signé.pdf", nil)
	word := e.fichier("Annexe.docx", nil)
	res = e.g.AjouterPiecesJointes(a.ID, []string{pdf, word, pdf})
	if statuts(res) != "piece_jointe,piece_jointe,deja_present" || !strings.Contains(res[1].Message, "Word") {
		t.Fatalf("pièces jointes : %v", res)
	}
	for _, rel := range []string{a.Dossier + "/PJ 1 - Protocole signé.pdf", a.Dossier + "/PJ 2 - Annexe.docx"} {
		if !e.existe(rel) {
			t.Errorf("absent : %s", rel)
		}
	}
	liste, _ := store.ListeActes(e.st.DB(), store.FiltreActes{})
	if len(liste) != 1 || liste[0].PJPresentes != 2 || liste[0].PJAttendues != 2 {
		t.Errorf("liste = %+v", liste)
	}

	// Changement de catégorie : le dossier suit, l'ancien disparaît.
	if err := e.g.ChangerCategorie(a.ID, "Délégations de signature"); err != nil {
		t.Fatal(err)
	}
	a, _ = store.ActeParID(e.st.DB(), a.ID)
	if a.Dossier != "Actes/2025-2026/Délégations de signature/007 - Protocole d'urgence" {
		t.Errorf("nouveau dossier = %s", a.Dossier)
	}
	docs, _ := store.DocumentsActe(e.st.DB(), a.ID)
	for _, d := range docs {
		if !strings.HasPrefix(d.Chemin, a.Dossier+"/") || !e.existe(d.Chemin) {
			t.Errorf("document non suivi : %s", d.Chemin)
		}
	}
	if e.existe("Actes/2025-2026/Protocoles et Projets") {
		t.Error("l'ancien dossier de catégorie vide doit être supprimé")
	}
	if !e.existe(a.Dossier + "/" + NomManifeste) {
		t.Error("manifeste absent après déplacement")
	}
}

func TestPlusieursEtablissements(t *testing.T) {
	e := newEnv(t)
	e.importer(e.fichier("2025-2026_1_0999999Z.pdf", acteDoc("1", "Budget initial", "", 0)))
	lycee := acteDoc("1", "Budget initial", "", 0)
	lycee.Acte.UAI, lycee.Ref.UAI, lycee.Acte.Etablissement.UAI = "0999998Y", "0999998Y", "0999998Y"
	e.importer(e.fichier("2025-2026_1_0999998Y.pdf", lycee))
	a, _ := store.ActeParRef(e.st.DB(), "0999998Y", "2025-2026", "1")
	if a == nil || a.Dossier != "Actes/0999998Y/2025-2026/Budget et Finances/001 - Budget initial" {
		t.Errorf("acte du second établissement : %+v", a)
	}
}

func TestNomSur(t *testing.T) {
	cases := map[string]string{
		`Convention : "COP" / B6?`: "Convention COP B6",
		"  CON ":                   "_CON",
		"fin...":                   "fin",
		"":                         "sans titre",
		strings.Repeat("mot ", 30): strings.TrimSpace(strings.Repeat("mot ", 17)),
	}
	for in, want := range cases {
		if got := nomSur(in); got != want {
			t.Errorf("nomSur(%q) = %q, attendu %q", in, got, want)
		}
	}
	if numeroDossier("4-1") != "004-1" || numeroDossier("123") != "123" {
		t.Error("numeroDossier")
	}
}

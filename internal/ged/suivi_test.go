package ged

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"organact/internal/demact"
	"organact/internal/store"
)

func TestCalculAffichage(t *testing.T) {
	cases := []struct {
		nom                string
		acte               store.Acte
		seance, validation string
		date               string
		ok                 bool
	}{
		{"non transmis", store.Acte{Objet: "Sorties pédagogiques"}, "2026-04-09", "", "2026-04-09", true},
		{"transmis", store.Acte{Objet: "Convention", Transmissible: true}, "2026-04-09", "", "2026-04-24", true},
		{"budget initial", store.Acte{Objet: "Budget initial", Transmissible: true}, "2025-11-25", "", "2025-12-25", true},
		{"budget initial, majuscules", store.Acte{Objet: "BUDGET INITIAL 2026", Transmissible: true}, "2025-11-25", "", "2025-12-25", true},
		{"chef d'établissement, récépissé", store.Acte{Objet: "Délégation", Transmissible: true}, "", "2026-09-01", "2026-09-16", true},
		{"aucune date", store.Acte{Objet: "Délégation"}, "", "", "", false},
	}
	for _, c := range cases {
		d, raison, ok := calculAffichage(&c.acte, c.seance, c.validation)
		if d != c.date || ok != c.ok || (ok && raison == "") {
			t.Errorf("%s : %q %q %v, attendu %q %v", c.nom, d, raison, ok, c.date, c.ok)
		}
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestAffichageAuDepot(t *testing.T) {
	e := newEnv(t)
	rejete := acteDoc("20", "Adhésion à une association", "", 0)
	rejete.Acte.Vote = &demact.Vote{Exprimes: 10, Pour: 3, Contre: 7}
	ce := acteDoc("21", "Délégation de signature", "", 0)
	ce.Acte.Emetteur, ce.Acte.Seance = demact.EmetteurCE, nil
	e.importer(e.fichier("2025-2026_16_0999999Z.pdf", acteDoc("16", "Budget initial", "", 0)),
		e.fichier("2025-2026_17_0999999Z.pdf", acteDoc("17", "Convention de partenariat", "", 0)),
		e.fichier("2025-2026_20_0999999Z.pdf", rejete),
		e.fichier("2025-2026_21_0999999Z.pdf", ce))
	acte := func(n string) *store.Acte {
		a, _ := store.ActeParRef(e.st.DB(), uai, "2025-2026", n)
		return a
	}
	// Séance du 09/04/2026 : + 30 jours (budget initial), + 15 jours (transmis).
	if a := acte("16"); a.Statut != store.StatutAffiche || a.AfficheLe != "2026-05-09" || a.AfficheCalcul == "" || a.AfficheMode != "affichage" {
		t.Errorf("budget initial : %+v", a)
	}
	if a := acte("17"); a.AfficheLe != "2026-04-24" {
		t.Errorf("acte transmis : %q", a.AfficheLe)
	}
	if a := acte("20"); a.ArchiveLe == "" || !strings.HasPrefix(a.ArchiveMotif, MotifSansSuite) || a.AfficheLe != "" {
		t.Errorf("acte rejeté : %+v", a)
	}
	// Acte du chef d'établissement sans date : date d'import, puis date de
	// validation quand le récépissé arrive.
	a21 := acte("21")
	if a21.AfficheLe != time.Now().Format(iso) || a21.AfficheCalcul == "" {
		t.Errorf("acte du chef d'établissement : %+v", a21)
	}
	rec := recepisseDoc("21")
	rec.Recepisse.DateValidation = time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	e.importer(e.fichier("RT_2025-2026_21_0999999Z.pdf", rec))
	if a := acte("21"); a.AfficheLe != "2026-09-16" {
		t.Errorf("après le récépissé : %q (%s)", a.AfficheLe, a.AfficheCalcul)
	}

	// Remis en vigueur, l'acte rejeté reçoit sa date d'affichage.
	if err := e.g.ArchiverActe(acte("20").ID, false, ""); err != nil {
		t.Fatal(err)
	}
	if a := acte("20"); a.ArchiveLe != "" || a.AfficheLe != "2026-04-24" {
		t.Errorf("remis en vigueur : %+v", a)
	}

	// Calcul coupé : date d'import.
	if err := e.g.DefinirCalculAffichage(false); err != nil {
		t.Fatal(err)
	}
	e.importer(e.fichier("2025-2026_30_0999999Z.pdf", acteDoc("30", "Convention", "", 0)))
	if a := acte("30"); a.AfficheLe != time.Now().Format(iso) || a.AfficheCalcul != "" {
		t.Errorf("calcul coupé : %+v", a)
	}
}

func TestChangerStatutEtExport(t *testing.T) {
	e := newEnv(t)
	e.importer(e.fichier("2025-2026_16_0999999Z.pdf", acteDoc("16", "Budget initial", "", 0)),
		e.fichier("2025-2026_33_0999999Z.pdf", acteDoc("33", "Budget initial", "", 0)))
	a16, _ := store.ActeParRef(e.st.DB(), uai, "2025-2026", "16")
	a33, _ := store.ActeParRef(e.st.DB(), uai, "2025-2026", "33")

	if err := e.g.ChangerStatut(ChangeStatut{Actes: []int64{a16.ID}, Mode: "publication", Date: "2026-04-20"}); err != nil {
		t.Fatal(err)
	}
	a, _ := store.ActeParID(e.st.DB(), a16.ID)
	if a.Statut != store.StatutAffiche || a.AfficheLe != "2026-04-20" || a.AfficheMode != "publication" || a.AfficheCalcul != "" {
		t.Errorf("date saisie = %+v", a)
	}
	if err := e.g.ChangerStatut(ChangeStatut{Actes: []int64{a33.ID}, Mode: "télépathie"}); err == nil {
		t.Error("mode inconnu accepté")
	}
	if err := e.g.ChangerStatut(ChangeStatut{Actes: []int64{a33.ID}, Statut: store.StatutSansSuite}); err == nil {
		t.Error("statut « sans suite » accepté : c'est un motif d'archivage")
	}
	// Recalcul : la date saisie est remplacée, le mode gardé.
	if err := e.g.ChangerStatut(ChangeStatut{Actes: []int64{a16.ID}, Calculer: true}); err != nil {
		t.Fatal(err)
	}
	if a, _ := store.ActeParID(e.st.DB(), a16.ID); a.AfficheLe != "2026-05-09" || a.AfficheCalcul == "" || a.AfficheMode != "publication" {
		t.Errorf("recalcul = %+v", a)
	}

	csv := "\xEF\xBB\xBF\"N°séance\",\"N°enregistrement\",\"Date\",\"Objet de l'acte\",\"Type\",\"Etat\"\n" +
		"\"1\",\"16\",\"06/11/2025\",\"Budget initial\",\"TR\",\"Validé\"\n" +
		"\"1\",\"33\",\"06/11/2025\",\"Budget initial\",\"TR\",\"Classé sans suite\"\n" +
		"\"5\",\"49\",\"09/07/2026\",\"Décision budgétaire modificative\",\"TR\",\"Exécutoire sans délai ou délai écoulé\"\n"
	p := filepath.Join(e.src, "Export.csv")
	_ = os.WriteFile(p, []byte(csv), 0o644)
	r, err := e.g.ImporterExport(p)
	if err != nil {
		t.Fatal(err)
	}
	if r.Lignes != 3 || r.MisAJour != 2 || r.SansSuite != 1 || len(r.Absents) != 1 || r.Absents[0].Numero != "49" || r.Absents[0].Annee != "2025-2026" {
		t.Errorf("rapport = %+v", r)
	}
	a, _ = store.ActeParID(e.st.DB(), a16.ID)
	if a.EtatDemact != "Validé" || a.ArchiveLe != "" {
		t.Errorf("acte 16 après l'export = %+v", a)
	}
	if a, _ := store.ActeParID(e.st.DB(), a33.ID); a.ArchiveLe == "" || !strings.HasPrefix(a.ArchiveMotif, MotifSansSuite) {
		t.Errorf("acte classé sans suite dans Dém'Act : %+v", a)
	}
}

func TestAnneeScolaire(t *testing.T) {
	for d, want := range map[time.Time]string{
		time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC):  "2025-2026",
		time.Date(2026, 8, 31, 0, 0, 0, 0, time.UTC): "2025-2026",
		{}: "",
	} {
		if got := AnneeScolaire(d); got != want {
			t.Errorf("%v : %q", d, got)
		}
	}
}

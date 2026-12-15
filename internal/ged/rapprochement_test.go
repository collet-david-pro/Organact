package ged

import (
	"strings"
	"testing"

	"organact/internal/classement"
	"organact/internal/store"
)

func TestRapprochementPJ(t *testing.T) {
	dir := t.TempDir()
	if err := CreerDecouverte(dir); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	g, err := New(st, classement.Defaut())
	if err != nil {
		t.Fatal(err)
	}
	numeros := func(l []ActeACompleter) (out []string) {
		for _, a := range l {
			out = append(out, a.Numero)
		}
		return out
	}
	tous, err := g.ActesACompleter()
	if err != nil || len(tous) != 2 {
		t.Fatalf("actes à compléter : %v, %v", numeros(tous), err)
	}

	cas := []struct{ texte, nom, attendu string }{
		{"CONVENTION D'UTILISATION DU GYMNASE MUNICIPAL\nEntre la commune et le collège, pour les cours d'EPS.", "scan0001.jpg", "12"},
		{"Devis transport : séjour linguistique à Edimbourg, élèves de 4e, autocar et traversée.", "IMG_2044.png", "15"},
		{"", "Convention gymnase municipal signée.pdf", "12"},
	}
	for _, c := range cas {
		l, err := g.ProposerActes(c.texte, c.nom, 5)
		if err != nil {
			t.Fatal(err)
		}
		if len(l) == 0 || l[0].Numero != c.attendu {
			t.Errorf("%q : propositions %v, attendu d'abord l'acte %s", c.nom, numeros(l), c.attendu)
			continue
		}
		if len(l[0].MotsCommuns) == 0 {
			t.Errorf("%q : mots communs non indiqués", c.nom)
		}
	}
	if l, _ := g.ProposerActes("Facture de cantine du mois de mars", "facture.jpg", 5); len(l) != 0 {
		t.Errorf("aucun rapprochement attendu, obtenu %v", numeros(l))
	}

	// Pièces signalées non disponibles : l'acte n'est plus à compléter.
	var a12 int64
	for _, a := range tous {
		if a.Numero == "12" {
			a12 = a.ID
		}
	}
	if err := g.DefinirPJIndisponible(a12, true); err != nil {
		t.Fatal(err)
	}
	if l, _ := g.ActesACompleter(); len(l) != 1 || l[0].Numero != "15" {
		t.Errorf("après « non disponible » : %v", numeros(l))
	}
	if l, _ := store.ListeActes(st.DB(), store.FiltreActes{PJManquantes: true}); len(l) != 1 {
		t.Errorf("filtre « PJ manquantes » : %d acte(s)", len(l))
	}
	if a, _ := store.ActeParID(st.DB(), a12); a == nil || !a.PJIndisponible {
		t.Error("choix non enregistré")
	}
	_ = g.DefinirPJIndisponible(a12, false)
	if l, _ := g.ActesACompleter(); len(l) != 2 {
		t.Errorf("de nouveau attendues : %v", numeros(l))
	}

	// L'acte classé sans suite des données fictives est remis en vigueur :
	// les décomptes qui suivent partent d'aucun acte archivé.
	if l, _ := store.ListeActes(st.DB(), store.FiltreActes{Archives: store.ArchivesSeuls}); len(l) > 0 {
		var deja []int64
		for _, a := range l {
			deja = append(deja, a.ID)
		}
		if err := g.ArchiverActes(deja, false, ""); err != nil {
			t.Fatal(err)
		}
	}

	// Acte archivé : plus à compléter, plus dans la liste.
	if err := g.ArchiverActe(a12, true, ""); err == nil {
		t.Error("archivage sans motif accepté")
	}
	if err := g.ArchiverActe(a12, true, "remplacé par l'acte n° 30"); err != nil {
		t.Fatal(err)
	}
	if l, _ := g.ActesACompleter(); len(l) != 1 {
		t.Errorf("acte archivé encore à compléter : %v", numeros(l))
	}
	tousActes, _ := store.ListeActes(st.DB(), store.FiltreActes{})
	archives, _ := store.ListeActes(st.DB(), store.FiltreActes{Archives: store.ArchivesSeuls})
	avec, _ := store.ListeActes(st.DB(), store.FiltreActes{Archives: store.ArchivesTous})
	if len(archives) != 1 || archives[0].ID != a12 || archives[0].ArchiveLe == "" || len(avec) != len(tousActes)+1 {
		t.Errorf("filtre des archives : %d archivé(s), %d en vigueur, %d en tout", len(archives), len(tousActes), len(avec))
	}
	if a, _ := store.ActeParID(st.DB(), a12); a != nil {
		if ok, raison := publiable(a, nil); ok || !strings.Contains(raison, "archivé") {
			t.Errorf("acte archivé publiable : %v %s", ok, raison)
		}
	}
	_ = g.ArchiverActe(a12, false, "")
	if l, _ := store.ListeActes(st.DB(), store.FiltreActes{Archives: store.ArchivesSeuls}); len(l) != 0 {
		t.Error("acte remis en vigueur encore archivé")
	}

	// Par lot : tout ou rien ; un acte déjà archivé garde sa date et son motif.
	var ids []int64
	for _, a := range tousActes[:3] {
		ids = append(ids, a.ID)
	}
	_ = g.ArchiverActe(ids[0], true, "premier motif")
	if err := g.ArchiverActes(append(ids, 999999), true, "lot"); err == nil {
		t.Error("lot avec un acte inconnu accepté")
	}
	if l, _ := store.ListeActes(st.DB(), store.FiltreActes{Archives: store.ArchivesSeuls}); len(l) != 1 {
		t.Errorf("lot refusé mais %d acte(s) archivé(s)", len(l))
	}
	if err := g.ArchiverActes(ids, true, "lot"); err != nil {
		t.Fatal(err)
	}
	if l, _ := store.ListeActes(st.DB(), store.FiltreActes{Archives: store.ArchivesSeuls}); len(l) != 3 {
		t.Errorf("lot archivé : %d acte(s)", len(l))
	}
	if a, _ := store.ActeParID(st.DB(), ids[0]); a.ArchiveMotif != "premier motif" {
		t.Errorf("motif d'un acte déjà archivé remplacé : %q", a.ArchiveMotif)
	}
	if err := g.ArchiverActes(ids, false, ""); err != nil {
		t.Fatal(err)
	}
	if l, _ := store.ListeActes(st.DB(), store.FiltreActes{Archives: store.ArchivesSeuls}); len(l) != 0 {
		t.Errorf("lot remis en vigueur : %d encore archivé(s)", len(l))
	}
}

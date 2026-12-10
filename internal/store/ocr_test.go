package store

import "testing"

func TestOCR(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	q := st.DB()
	doc := func(chemin, texte string) int64 {
		d := &Document{Role: RolePieceJointe, Chemin: chemin, NomOrigine: chemin, SHA256: chemin}
		if err := InsertDocument(q, d, texte); err != nil {
			t.Fatal(err)
		}
		return d.ID
	}
	scan := doc("Actes/scan.PDF", "")
	court := doc("Actes/tampon.pdf", "Page 1")
	doc("Actes/natif.pdf", "Convention de partenariat entre le collège et la commune, signée le 3 mars.")
	photo := doc("Actes/photo.jpg", "")
	doc("Actes/devis.docx", "")
	doc("Actes/tableau.xlsx", "")

	l, err := DocumentsAReconnaitre(q, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(l) != 3 || l[0].ID != photo || l[1].ID != court || l[2].ID != scan {
		t.Fatalf("à reconnaître : PDF et images sans texte, les plus récents d'abord, %+v", l)
	}
	if l, _ := DocumentsAReconnaitre(q, 1); len(l) != 1 || l[0].ID != photo {
		t.Fatalf("limite : %+v", l)
	}

	if err := EnregistrerOCR(q, scan, OCRReconnu, "", "Délibération relative au voyage scolaire à Rome"); err != nil {
		t.Fatal(err)
	}
	if err := EnregistrerOCR(q, court, OCRReconnu, "", "Facture de transport en autocar, montant 1 250 euros"); err != nil {
		t.Fatal(err)
	}
	if err := EnregistrerOCR(q, photo, OCREchec, "image illisible", ""); err != nil {
		t.Fatal(err)
	}
	if txt, _ := TexteDocument(q, court); txt != "Facture de transport en autocar, montant 1 250 euros" {
		t.Errorf("le texte reconnu remplace le texte trop court : %q", txt)
	}
	var n int
	q.QueryRowContext(bg, "SELECT count(*) FROM documents_texte WHERE documents_texte MATCH 'voyage'").Scan(&n)
	if n != 1 {
		t.Error("le texte reconnu doit être trouvé par la recherche")
	}

	b, err := CompterOCR(q)
	if err != nil {
		t.Fatal(err)
	}
	if b != (BilanOCR{AReconnaitre: 0, Reconnus: 2, Echecs: 1}) {
		t.Fatalf("bilan : %+v", b)
	}
	if err := OublierEchecsOCR(q); err != nil {
		t.Fatal(err)
	}
	if b, _ := CompterOCR(q); b.AReconnaitre != 1 || b.Echecs != 0 {
		t.Fatalf("échecs remis dans la file : %+v", b)
	}

	// Document supprimé : son état de reconnaissance disparaît avec lui.
	if _, err := q.ExecContext(bg, "DELETE FROM documents WHERE id = ?", scan); err != nil {
		t.Fatal(err)
	}
	q.QueryRowContext(bg, "SELECT count(*) FROM ocr WHERE document_id = ?", scan).Scan(&n)
	if n != 0 {
		t.Error("l'état de reconnaissance suit la suppression du document")
	}
}

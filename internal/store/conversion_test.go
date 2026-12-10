package store

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// creerBaseAncienne crée dans root la base d'une version précédente
// d'Organ'act, au format donné, avec un acte, une pièce jointe publique et
// sa copie signée.
func creerBaseAncienne(t *testing.T, root string, format int) string {
	t.Helper()
	dir := filepath.Join(root, DataDir)
	if err := os.MkdirAll(filepath.Join(dir, BackupDir), 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, DBFile)
	if err := CreerBaseAuFormat(p, format); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", p)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// Un acte, une pièce jointe publique et sa copie signée, avec les
	// colonnes de ce format.
	if _, err := db.Exec(`INSERT INTO actes (id, uai, annee, numero, objet, pj_attendues, cree_le, modifie_le)
		VALUES (1, '0999999Z', '2025-2026', '7', 'Budget initial', 2, '2026-01-01', '2026-01-01')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO documents (id, acte_id, role, chemin, sha256, taille, fichier_modifie_le, importe_le, publique)
		VALUES (1, 1, 'piece_jointe', 'Actes/pj1.pdf', 'a', 1, '', '', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO documents (id, acte_id, role, chemin, sha256, taille, fichier_modifie_le, importe_le, details)
		VALUES (2, 1, 'derive', 'Actes/pj1 - signé.pdf', 'b', 1, '', '', '{"source": 1}')`); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestConversionBaseAncienne(t *testing.T) {
	root := t.TempDir()
	creerBaseAncienne(t, root, 8)
	if v, err := VersionSchema(root); err != nil || v != 8 {
		t.Fatalf("format lu : %d, %v", v, err)
	}

	// Ouverture sans conversion : la base reste au format 8.
	brut, err := OuvrirSansConversion(root)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	if err := brut.DB().QueryRowContext(bg, "SELECT count(*) FROM actes").Scan(&n); err != nil || n != 1 {
		t.Fatalf("lecture sans conversion : %d, %v", n, err)
	}
	brut.Close()
	if v, _ := VersionSchema(root); v != 8 {
		t.Fatalf("base convertie sans le demander (format %d)", v)
	}

	// Ouverture normale : copie gardée, puis conversion.
	st, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	c := st.Conversion
	if c == nil || c.De != 8 || c.Vers != SchemaActuel() || !strings.Contains(filepath.Base(c.Copie), "avant-mise-a-jour-") {
		t.Fatalf("conversion : %+v", c)
	}
	if v, err := versionSchemaFichier(c.Copie); err != nil || v != 8 {
		t.Errorf("la copie doit rester au format 8 : %d, %v", v, err)
	}
	a, err := ActeParID(st.DB(), 1)
	if err != nil || a == nil || a.Objet != "Budget initial" || a.PJIndisponible || a.ArchiveLe != "" {
		t.Fatalf("acte après conversion : %+v, %v", a, err)
	}
	if d, _ := DocumentParID(st.DB(), 2); d == nil || !d.Publique {
		t.Error("la copie signée doit rester la version publiée")
	}
	st.Close()

	// Réouverture : plus rien à convertir ; la copie n'est pas effacée par
	// la rotation des copies d'ouverture.
	for range backupsToKeep + 2 {
		st, err := Open(root)
		if err != nil {
			t.Fatal(err)
		}
		if st.Conversion != nil {
			t.Fatal("conversion refaite")
		}
		st.Close()
	}
	if _, err := os.Stat(c.Copie); err != nil {
		t.Error("copie d'avant la mise à jour effacée par la rotation")
	}
}

func TestBaseRecenteRefusee(t *testing.T) {
	root := t.TempDir()
	p := creerBaseAncienne(t, root, SchemaActuel())
	db, _ := sql.Open("sqlite", p)
	if _, err := db.Exec("INSERT INTO schema_version VALUES (?, 'future', '')", SchemaActuel()+1); err != nil {
		t.Fatal(err)
	}
	db.Close()
	avant, _ := os.ReadFile(p)
	if _, err := Open(root); !errors.Is(err, ErrBaseRecente) {
		t.Fatalf("base d'une version plus récente : %v", err)
	}
	if apres, _ := os.ReadFile(p); string(apres) != string(avant) {
		t.Error("la base d'une version plus récente a été modifiée")
	}
}

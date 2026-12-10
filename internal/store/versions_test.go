package store

import (
	"fmt"
	"testing"
)

// Reprise des bases existantes : une pièce publique ayant une copie signée
// était publiée dans sa version signée ; la coche passe sur cette version.
func TestReprisePiecesPubliques(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	q := st.DB()
	n := 0
	doc := func(role string, source int64, publique bool) int64 {
		n++
		d := &Document{Role: role, Chemin: fmt.Sprintf("Actes/%d.pdf", n), SHA256: "x", Publique: publique, Details: "{}"}
		if source != 0 {
			d.Details = fmt.Sprintf(`{"source": %d}`, source)
		}
		if err := InsertDocument(q, d, ""); err != nil {
			t.Fatal(err)
		}
		return d.ID
	}
	seule := doc(RolePieceJointe, 0, true)  // sans copie : inchangée
	signee := doc(RolePieceJointe, 0, true) // copie signée, puis copie de la copie
	copie1 := doc(RoleDerive, signee, false)
	copie2 := doc(RoleDerive, copie1, false)
	privee := doc(RolePieceJointe, 0, false) // non publique : inchangée
	copiePrivee := doc(RoleDerive, privee, false)

	if v, err := DerniereVersion(q, signee); err != nil || v != copie2 {
		t.Fatalf("dernière version : %d, %v (attendu %d)", v, err, copie2)
	}
	tx, err := st.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if err := publierVersionsChoisies(tx); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	attendu := map[int64]bool{seule: true, signee: false, copie1: false, copie2: true, privee: false, copiePrivee: false}
	for id, publique := range attendu {
		d, _ := DocumentParID(q, id)
		if d == nil || d.Publique != publique {
			t.Errorf("document %d : publique = %v, attendu %v", id, d != nil && d.Publique, publique)
		}
	}
}

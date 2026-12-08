package conversion

import (
	"errors"
	"testing"
)

func TestConvertible(t *testing.T) {
	for nom, want := range map[string]bool{"a.docx": true, "B.DOC": true, "c.odt": true, "d.pdf": false, "e.xlsx": false} {
		if Convertible(nom) != want {
			t.Errorf("Convertible(%s) != %v", nom, want)
		}
	}
	if fileURL(`C:\Organ act\profil`) == "" {
		t.Error("fileURL")
	}
}

// Sans moteur installé (cas des machines d'intégration continue), la
// conversion doit échouer proprement.
func TestSansMoteur(t *testing.T) {
	c := Convertisseur{ProfilLibreOffice: t.TempDir()}
	if c.Moteur() != "" {
		t.Skip("un moteur de conversion est installé : test sans objet")
	}
	if _, _, err := c.VersPDF("absent.docx"); !errors.Is(err, ErrIndisponible) {
		t.Errorf("erreur = %v, attendu ErrIndisponible", err)
	}
}

package ocr

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/phpdave11/gofpdf"
)

// Le binaire de test sert aussi de processus enfant, comme l'exécutable
// d'Organ'act (voir main.go).
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && strings.HasPrefix(os.Args[1], ArgOCR) {
		os.Exit(Commande(os.Args[1:], os.Stdout))
	}
	os.Exit(m.Run())
}

func TestReconnaissable(t *testing.T) {
	for chemin, ok := range map[string]bool{"a.PDF": true, "b.jpeg": true, "c.tif": true, "d.docx": false, "e.xlsx": false, "f": false} {
		if Reconnaissable(chemin) != ok {
			t.Errorf("%s : %v attendu", chemin, ok)
		}
	}
}

// pdfTexte crée un PDF d'une page portant les lignes données.
func pdfTexte(t *testing.T, lignes ...string) string {
	t.Helper()
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Helvetica", "", 20)
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	for _, l := range lignes {
		pdf.Cell(0, 14, tr(l))
		pdf.Ln(14)
	}
	p := filepath.Join(t.TempDir(), "scan.pdf")
	if err := pdf.OutputFileAndClose(p); err != nil {
		t.Fatal(err)
	}
	return p
}

// Le moteur de Windows lit le rendu de la page : un PDF dont le texte est
// dessiné suffit à vérifier toute la chaîne (rendu, décodage, reconnaissance).
func TestReconnaitre(t *testing.T) {
	ctx := context.Background()
	p := pdfTexte(t, "CONVENTION DE PARTENARIAT", "Voyage scolaire a Rome", "Montant : 1250 euros")
	l, err := Langue(ctx)
	if runtime.GOOS != "windows" {
		if !errors.Is(err, ErrIndisponible) {
			t.Fatalf("hors Windows : ErrIndisponible attendu, %v", err)
		}
		if _, err := Reconnaitre(ctx, p); !errors.Is(err, ErrIndisponible) {
			t.Fatalf("hors Windows : ErrIndisponible attendu, %v", err)
		}
		return
	}
	if errors.Is(err, ErrIndisponible) || errors.Is(err, ErrLangue) {
		t.Skipf("moteur de reconnaissance absent de ce Windows : %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("langue de reconnaissance : %s", l)

	texte, err := Reconnaitre(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("texte reconnu : %q", texte)
	bas := strings.ToLower(texte)
	for _, mot := range []string{"convention", "partenariat", "rome", "1250"} {
		if !strings.Contains(bas, mot) {
			t.Errorf("%q absent du texte reconnu", mot)
		}
	}

	// Fichier illisible : erreur, sans arrêter l'appelant.
	faux := filepath.Join(t.TempDir(), "faux.pdf")
	os.WriteFile(faux, []byte("ceci n'est pas un PDF"), 0o644)
	if _, err := Reconnaitre(ctx, faux); err == nil {
		t.Error("un PDF illisible doit renvoyer une erreur")
	}
}

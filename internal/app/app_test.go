package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestNumeroTri(t *testing.T) {
	nums := []string{"10", "4-1", "5", "4", "4-2"}
	slices.SortFunc(nums, func(a, b string) int { return numeroTri(a) - numeroTri(b) })
	if want := []string{"4", "4-1", "4-2", "5", "10"}; !slices.Equal(nums, want) {
		t.Errorf("tri = %v, attendu %v", nums, want)
	}
}

func TestExpandFichiers(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sous-dossier")
	_ = os.Mkdir(sub, 0o755)
	for _, f := range []string{filepath.Join(dir, "a.pdf"), filepath.Join(sub, "b.PDF"), filepath.Join(dir, "c.docx"),
		filepath.Join(dir, ".DS_Store"), filepath.Join(dir, "~$c.docx"), filepath.Join(sub, "Thumbs.db"), filepath.Join(dir, "Export.csv")} {
		if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tous := expandFichiers([]string{dir, filepath.Join(dir, "a.pdf"), filepath.Join(dir, "absent.pdf")}, false)
	if len(tous) != 3 {
		t.Errorf("expandFichiers = %v, attendu a.pdf, b.PDF et c.docx une seule fois", tous)
	}
	if pdf := expandFichiers([]string{dir}, true); len(pdf) != 2 {
		t.Errorf("PDF seuls = %v", pdf)
	}
}

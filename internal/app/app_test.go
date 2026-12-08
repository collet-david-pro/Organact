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

func TestExpandPDFs(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sous-dossier")
	_ = os.Mkdir(sub, 0o755)
	for _, f := range []string{filepath.Join(dir, "a.pdf"), filepath.Join(sub, "b.PDF"), filepath.Join(dir, "c.docx")} {
		if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := expandPDFs([]string{dir, filepath.Join(dir, "a.pdf"), filepath.Join(dir, "absent.pdf")})
	if len(got) != 2 {
		t.Errorf("expandPDFs = %v, attendu a.pdf et b.PDF une seule fois", got)
	}
}

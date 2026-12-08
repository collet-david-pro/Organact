package classement_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"organact/internal/classement"
	"organact/internal/demact"
	"organact/internal/pdftext"
)

// TestCorpusAccord mesure l'accord entre la catégorie proposée et le dossier
// dans lequel l'utilisateur avait rangé chaque acte (donnees_test/Actes/<année>/<catégorie>/…).
// Ce rangement manuel n'est pas une vérité : le test informe, il n'échoue pas.
func TestCorpusAccord(t *testing.T) {
	root := os.Getenv("ORGANACT_CORPUS")
	if root == "" {
		root = filepath.Join("..", "..", "donnees_test")
	}
	root = filepath.Join(root, "Actes")
	if _, err := os.Stat(root); err != nil {
		t.Skip("pas de corpus de documents réels")
	}
	c := classement.Defaut()
	known := map[string]bool{}
	for _, cat := range c.Categories {
		known[cat] = true
	}
	var total, accord int
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".pdf") {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		parts := strings.Split(rel, string(filepath.Separator))
		if len(parts) < 3 || !known[parts[1]] {
			return nil // acte non rangé ou dossier hors catégories
		}
		lines, err := pdftext.Lines(path)
		if err != nil {
			return nil
		}
		doc := demact.Parse(lines, d.Name())
		if doc.Kind != demact.KindActe {
			return nil
		}
		total++
		r := c.Classer(doc.Acte.Objet, doc.Acte.Deliberation)
		if r.Categorie == parts[1] {
			accord++
		} else {
			t.Logf("rangé dans %-24s proposé %-24s (%s) : %s", parts[1], r.Categorie, r.Raison, doc.Acte.Objet)
		}
		return nil
	})
	if total > 0 {
		t.Logf("accord avec le rangement manuel : %d/%d (%d %%)", accord, total, accord*100/total)
	}
}

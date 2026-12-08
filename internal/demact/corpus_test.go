package demact_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"organact/internal/demact"
	"organact/internal/pdftext"
)

// TestCorpus lit tous les PDF d'un dossier de documents réels et vérifie
// que chaque fichier nommé comme un document Dém'Act est reconnu.
//
// Le dossier n'est jamais publié : par défaut donnees_test/ à la racine du
// projet (exclu par .gitignore), ou celui de la variable ORGANACT_CORPUS.
// Sans lui, le test est ignoré.
func TestCorpus(t *testing.T) {
	root := os.Getenv("ORGANACT_CORPUS")
	if root == "" {
		root = filepath.Join("..", "..", "donnees_test")
	}
	if _, err := os.Stat(root); err != nil {
		t.Skipf("pas de corpus de documents réels (%s)", root)
	}

	start := time.Now()
	kinds := map[demact.Kind]int{}
	var unreadable, sansTexte int
	refs := map[string]int{}
	var alertes []string

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".pdf") {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		lines, err := pdftext.Lines(path)
		if err != nil {
			unreadable++
			t.Logf("illisible : %s (%v)", rel, err)
			return nil
		}
		if len(lines) == 0 {
			sansTexte++
		}
		doc := demact.Parse(lines, d.Name())
		kinds[doc.Kind]++
		if doc.Kind != demact.KindInconnu {
			refs[string(doc.Kind)+" "+doc.Ref.Key()]++
		}
		for _, a := range doc.Alertes {
			alertes = append(alertes, rel+" : "+a)
		}
		if fn, ok := demact.ParseFileName(d.Name()); ok && fn.Kind != doc.Kind {
			t.Errorf("%s : nommé comme %q mais reconnu comme %q", rel, fn.Kind, doc.Kind)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	sort.Strings(alertes)
	for _, a := range alertes {
		t.Log("alerte : " + a)
	}
	var doublons int
	for _, n := range refs {
		if n > 1 {
			doublons += n - 1
		}
	}
	t.Logf("actes : %d, récépissés : %d, accusés : %d, bordereaux : %d, autres : %d",
		kinds[demact.KindActe], kinds[demact.KindRecepisse], kinds[demact.KindAccuse],
		kinds[demact.KindBordereau], kinds[demact.KindInconnu])
	t.Logf("documents Dém'Act distincts : %d (copies en double : %d)", len(refs), doublons)
	t.Logf("PDF sans texte (scans) : %d, illisibles : %d, alertes : %d, durée : %s",
		sansTexte, unreadable, len(alertes), time.Since(start).Round(time.Millisecond))
}

package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"organact/internal/ged"
	"organact/internal/store"
)

func nbActes(t *testing.T, a *App) int {
	t.Helper()
	l, err := a.ListeActes(store.FiltreActes{})
	if err != nil {
		t.Fatal(err)
	}
	return len(l)
}

func TestModeDecouverte(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	dir := t.TempDir()
	a := New(dir)
	if err := a.ouvrir(); err != nil {
		t.Fatal(err)
	}
	defer a.Shutdown(context.Background())
	if nbActes(t, a) != 0 {
		t.Fatal("base neuve attendue")
	}

	if err := a.DemarrerDecouverte(); err != nil {
		t.Fatal(err)
	}
	info := a.GetAppInfo()
	if !info.Decouverte || info.Stockage != dir || info.AChoisir {
		t.Errorf("infos en découverte : %+v", info)
	}
	if nbActes(t, a) == 0 {
		t.Error("aucun acte fictif")
	}
	if _, err := a.DefinirDossierPublic("0999999Z", t.TempDir()); err == nil {
		t.Error("dossier public accepté en mode découverte")
	}
	if _, err := os.Stat(filepath.Join(dir, "Actes")); err == nil {
		t.Error("des actes fictifs ont été rangés dans le vrai dossier")
	}

	demo := a.decouverte
	if err := a.QuitterDecouverte(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(demo); !os.IsNotExist(err) {
		t.Error("dossier de découverte non supprimé")
	}
	if a.GetAppInfo().Decouverte || nbActes(t, a) != 0 || a.baseDir != dir {
		t.Error("vraies données non rouvertes")
	}
}

func TestVersionInstallee(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	config := filepath.Join(t.TempDir(), "Organ'act", "configuration.json")
	a := NewInstallee(config)
	defer a.Shutdown(context.Background())
	if info := a.GetAppInfo(); !info.Installee || !info.AChoisir {
		t.Fatalf("premier lancement : %+v", info)
	}

	// Découverte possible avant d'avoir choisi le dossier.
	if err := a.DemarrerDecouverte(); err != nil {
		t.Fatal(err)
	}
	if a.GetAppInfo().AChoisir {
		t.Error("choix du dossier demandé en pleine découverte")
	}
	if _, err := a.DefinirStockage(t.TempDir()); err == nil {
		t.Error("changement de dossier accepté en mode découverte")
	}
	if err := a.QuitterDecouverte(); err != nil {
		t.Fatal(err)
	}
	if !a.GetAppInfo().AChoisir {
		t.Error("dossier à choisir après la découverte")
	}

	// Un dossier occupé par d'autres fichiers reçoit un sous-dossier.
	occupe := t.TempDir()
	_ = os.WriteFile(filepath.Join(occupe, "notes.txt"), []byte("x"), 0o644)
	got, err := a.DefinirStockage(occupe)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(occupe, "Organ'act"); got != want {
		t.Errorf("dossier retenu %s, attendu %s", got, want)
	}
	if LireConfiguration(config) != got || a.GetAppInfo().AChoisir || a.st == nil {
		t.Error("choix non retenu ou base non ouverte")
	}

	// Un dossier Organ'act existant (version portable) est repris tel quel.
	portable := t.TempDir()
	st, err := store.Open(portable)
	if err != nil {
		t.Fatal(err)
	}
	st.Close()
	_ = os.WriteFile(filepath.Join(portable, "organact.exe"), []byte("x"), 0o644)
	if got, err := a.DefinirStockage(portable); err != nil || got != portable {
		t.Errorf("dossier portable : %s, %v", got, err)
	}

	// Relancement : le dossier retenu est rouvert.
	a.Shutdown(context.Background())
	b := NewInstallee(config)
	if b.baseDir != portable || b.GetAppInfo().AChoisir {
		t.Errorf("relancement : %q", b.baseDir)
	}

	// La version portable refuse le changement de dossier.
	if _, err := New(t.TempDir()).DefinirStockage(t.TempDir()); err == nil {
		t.Error("changement de dossier accepté en version portable")
	}
}

func TestDeplacerStockage(t *testing.T) {
	for _, autreDisque := range []bool{false, true} {
		t.Run(map[bool]string{false: "même disque", true: "autre disque"}[autreDisque], func(t *testing.T) {
			if autreDisque {
				avant := renommer
				renommer = func(string, string) error { return errors.New("autre disque") }
				defer func() { renommer = avant }()
			}
			t.Setenv("TMPDIR", t.TempDir())
			config := filepath.Join(t.TempDir(), "configuration.json")
			src := filepath.Join(t.TempDir(), "Organ'act")
			if err := ged.CreerDecouverte(src); err != nil {
				t.Fatal(err)
			}
			notes := filepath.Join(src, "notes.txt") // fichier de l'utilisateur : il reste
			_ = os.WriteFile(notes, []byte("x"), 0o644)
			a := NewInstallee(config)
			defer a.Shutdown(context.Background())
			if _, err := a.DefinirStockage(src); err != nil {
				t.Fatal(err)
			}
			n := nbActes(t, a)
			if n == 0 {
				t.Fatal("aucun acte")
			}

			// Refus : dans le dossier actuel, ou vers des données existantes.
			if _, err := a.DeplacerStockage(filepath.Join(src, "Actes", "x")); err == nil {
				t.Error("déplacement dans le dossier actuel accepté")
			}
			existant := t.TempDir()
			st, err := store.Open(existant)
			if err != nil {
				t.Fatal(err)
			}
			st.Close()
			if _, err := a.DeplacerStockage(existant); err == nil {
				t.Error("déplacement vers des données existantes accepté")
			}
			if a.st == nil || nbActes(t, a) != n {
				t.Fatal("base non rouverte après un refus")
			}

			// Dossier occupé : sous-dossier « Organ'act ».
			occupe := t.TempDir()
			_ = os.WriteFile(filepath.Join(occupe, "autre.txt"), []byte("x"), 0o644)
			res, err := a.DeplacerStockage(occupe)
			if err != nil {
				t.Fatal(err)
			}
			dst := filepath.Join(occupe, "Organ'act")
			if res.Dossier != dst || res.Reste != "" {
				t.Errorf("résultat %+v", res)
			}
			if LireConfiguration(config) != dst || a.baseDir != dst || nbActes(t, a) != n {
				t.Error("données non rouvertes dans le nouveau dossier")
			}
			for _, nom := range []string{store.DataDir, ged.RacineActes} {
				if _, err := os.Stat(filepath.Join(dst, nom)); err != nil {
					t.Errorf("%s absent du nouveau dossier", nom)
				}
				if _, err := os.Stat(filepath.Join(src, nom)); !os.IsNotExist(err) {
					t.Errorf("%s encore dans l'ancien dossier", nom)
				}
			}
			if _, err := os.Stat(notes); err != nil {
				t.Error("fichier de l'utilisateur déplacé ou supprimé")
			}
			r, err := a.ged.VerifierIntegrite(true)
			if err != nil || len(r.Anomalies) > 0 || r.Fichiers == 0 {
				t.Errorf("contrôle après déplacement : %+v, %v", r, err)
			}
		})
	}
}

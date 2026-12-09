package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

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

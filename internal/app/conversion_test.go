package app

import (
	"archive/zip"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"organact/internal/ged"
	"organact/internal/store"
)

func TestConversionAuDemarrage(t *testing.T) {
	dir := t.TempDir()
	data := filepath.Join(dir, store.DataDir)
	_ = os.MkdirAll(data, 0o755)
	if err := store.CreerBaseAuFormat(filepath.Join(data, store.DBFile), 8); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Join(dir, ged.RacineActes, "2025-2026"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, ged.RacineActes, "2025-2026", "acte.pdf"), []byte("%PDF-1.4"), 0o644)

	a := New(dir)
	defer a.Shutdown(context.Background())
	if a.ouvrirAuDemarrage() || a.st != nil {
		t.Fatal("base d'une version précédente ouverte sans accord")
	}
	if info := a.GetAppInfo(); info.AConvertir != 8 || info.Erreur != "" {
		t.Fatalf("infos : %+v", info)
	}

	// Sauvegarde complète au format d'origine, puis conversion.
	zip := filepath.Join(t.TempDir(), "avant")
	m, err := a.SauvegarderAvantConversion(zip)
	if err != nil {
		t.Fatal(err)
	}
	if m.Schema != 8 {
		t.Errorf("format noté dans la sauvegarde : %d", m.Schema)
	}
	if v, _ := store.VersionSchema(dir); v != 8 {
		t.Fatalf("la sauvegarde a converti la base (format %d)", v)
	}
	lu, err := a.LireSauvegarde(zip + ".zip")
	if err != nil || lu.Schema != 8 || !lu.AConvertir {
		t.Fatalf("lecture de la sauvegarde : %+v, %v", lu, err)
	}

	c, err := a.ConvertirBase()
	if err != nil || c == nil || c.De != 8 || c.Vers != store.SchemaActuel() {
		t.Fatalf("conversion : %+v, %v", c, err)
	}
	if a.st == nil || a.GetAppInfo().AConvertir != 0 {
		t.Fatal("base non ouverte après conversion")
	}
	if _, err := a.ConvertirBase(); err == nil {
		t.Error("deuxième conversion acceptée")
	}

	// La sauvegarde d'avant (format 8) se restaure : elle est convertie à
	// son tour, après une copie gardée.
	if err := a.RestaurerSauvegarde(zip + ".zip"); err != nil {
		t.Fatal(err)
	}
	if v, _ := store.VersionSchema(dir); v != store.SchemaActuel() || a.st == nil || a.st.Conversion == nil {
		t.Fatalf("restauration d'une sauvegarde ancienne : format %d, conversion %+v", v, a.st.Conversion)
	}
	if _, err := os.Stat(filepath.Join(dir, ged.RacineActes, "2025-2026", "acte.pdf")); err != nil {
		t.Error("documents perdus à la restauration")
	}
}

func TestSauvegardeRecenteRefusee(t *testing.T) {
	dir := t.TempDir()
	a := New(dir)
	if err := a.ouvrir(); err != nil {
		t.Fatal(err)
	}
	defer a.Shutdown(context.Background())
	_ = os.MkdirAll(filepath.Join(dir, ged.RacineActes), 0o755)
	temoin := filepath.Join(dir, ged.RacineActes, "témoin.pdf")
	_ = os.WriteFile(temoin, []byte("%PDF-1.4"), 0o644)

	// Archive d'une version plus récente : base au format suivant.
	tmp := t.TempDir()
	base := filepath.Join(tmp, store.DBFile)
	if err := store.CreerBaseAuFormat(base, store.SchemaActuel()); err != nil {
		t.Fatal(err)
	}
	st, _ := sql.Open("sqlite", base)
	_, _ = st.Exec("INSERT INTO schema_version VALUES (?, 'future', '')", store.SchemaActuel()+1)
	st.Close()
	zipPath := filepath.Join(tmp, "future.zip")
	f, _ := os.Create(zipPath)
	zw := zip.NewWriter(f)
	w, _ := zw.Create("organact-sauvegarde.json")
	_, _ = w.Write([]byte(`{"format": 1, "version": "9.0.0"}`))
	w, _ = zw.Create(store.DBFile)
	data, _ := os.ReadFile(base)
	_, _ = w.Write(data)
	zw.Close()
	f.Close()

	if _, err := a.LireSauvegarde(zipPath); err == nil {
		t.Error("sauvegarde d'une version plus récente acceptée")
	}
	if err := a.RestaurerSauvegarde(zipPath); err == nil {
		t.Error("restauration d'une version plus récente acceptée")
	}
	if _, err := a.ImporterSauvegarde(zipPath); err == nil {
		t.Error("import d'une version plus récente accepté")
	}
	if _, err := os.Stat(temoin); err != nil || a.st == nil {
		t.Error("données touchées par une sauvegarde refusée")
	}
}

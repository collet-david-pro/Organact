package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"organact/internal/ged"
	"organact/internal/store"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Dossier de stockage.
//
// Version portable (ZIP) : les données sont rangées à côté de l'exécutable.
// Version installée : l'exécutable est dans un dossier de programmes ; le
// dossier des données est choisi au premier lancement et retenu dans un
// petit fichier de configuration du profil Windows.
//
// Mode découverte : un dossier temporaire rempli d'actes fictifs remplace le
// temps d'un essai le dossier de stockage, qui n'est pas touché.

// Configuration de la version installée.
type configuration struct {
	Stockage string `json:"stockage"`
}

// LireConfiguration renvoie le dossier des données retenu par la version
// installée ("" : pas encore choisi).
func LireConfiguration(fichierConfig string) string {
	var c configuration
	if data, err := os.ReadFile(fichierConfig); err == nil {
		_ = json.Unmarshal(data, &c)
	}
	return c.Stockage
}

// NewInstallee crée le service de la version installée : le dossier des
// données est lu dans le fichier de configuration (vide : à choisir au
// démarrage).
func NewInstallee(fichierConfig string) *App {
	a := New(LireConfiguration(fichierConfig))
	a.config = fichierConfig
	return a
}

// changerBase ferme la base ouverte et ouvre celle du dossier donné. La mise
// à jour des dossiers publics est suspendue pendant la bascule.
func (a *App) changerBase(dir string) error {
	a.pub.travail.Lock()
	a.ocr.travail.Lock()
	defer a.ocr.travail.Unlock()
	if a.st != nil {
		a.st.Close()
	}
	a.st, a.ged, a.erreur = nil, nil, ""
	integriteMu.Lock()
	a.integrite = nil
	integriteMu.Unlock()
	a.pub.mu.Lock()
	a.pub.etats = nil
	a.pub.mu.Unlock()
	a.baseDir = dir
	err := a.ouvrir()
	if err != nil {
		a.erreur = err.Error()
	}
	a.pub.travail.Unlock()
	if err == nil {
		go a.controleDemarrage()
		a.aReconnaitre()
	}
	return err
}

// StockageParDefaut renvoie le dossier des données proposé au premier
// lancement de la version installée : « Organ'act » dans Documents.
func (a *App) StockageParDefaut() string {
	return filepath.Join(dossierDocuments(), "Organ'act")
}

// ChoisirDossierStockage ouvre la sélection d'un dossier (rien n'est enregistré).
func (a *App) ChoisirDossierStockage() (string, error) {
	return wruntime.OpenDirectoryDialog(a.ctx, wruntime.OpenDialogOptions{
		Title:                "Dossier des données d'Organ'act",
		DefaultDirectory:     dossierDocuments(),
		CanCreateDirectories: true,
	})
}

// estDossierOrganact indique si le dossier contient déjà des données d'Organ'act.
func estDossierOrganact(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, store.DataDir, store.DBFile))
	return err == nil
}

// DefinirStockage retient le dossier des données de la version installée et
// l'ouvre. Un dossier qui contient déjà des données d'Organ'act (par exemple
// celui d'une version portable) est repris tel quel ; un dossier occupé par
// d'autres fichiers reçoit un sous-dossier « Organ'act ». Renvoie le dossier
// retenu.
func (a *App) DefinirStockage(dir string) (string, error) {
	if a.config == "" {
		return "", errors.New("le dossier des données de la version portable est celui du logiciel")
	}
	if a.decouverte != "" {
		return "", errors.New("quittez d'abord le mode découverte")
	}
	dir = strings.TrimSpace(dir)
	if dir == "" || !filepath.IsAbs(dir) {
		return "", errors.New("choisissez un dossier")
	}
	dir = filepath.Clean(dir)
	// La désinstallation vide le dossier du programme : pas de données dedans.
	if exe, err := os.Executable(); err == nil {
		prog := filepath.Dir(exe)
		if rel, err := filepath.Rel(prog, dir); err == nil && (rel == "." || !strings.HasPrefix(rel, "..")) {
			return "", errors.New("choisissez un dossier en dehors du dossier du programme")
		}
	}
	if entrees, err := os.ReadDir(dir); err == nil && len(entrees) > 0 && !estDossierOrganact(dir) {
		dir = filepath.Join(dir, "Organ'act")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("dossier impossible à créer : %w", err)
	}
	data, _ := json.MarshalIndent(configuration{Stockage: dir}, "", "  ")
	if err := os.MkdirAll(filepath.Dir(a.config), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(a.config, data, 0o644); err != nil {
		return "", fmt.Errorf("choix impossible à enregistrer : %w", err)
	}
	log.Printf("Dossier de stockage : %s", dir)
	return dir, a.changerBase(dir)
}

// dossierDecouverte est le dossier temporaire du mode découverte.
func dossierDecouverte() string {
	return filepath.Join(os.TempDir(), "organact-decouverte")
}

// DemarrerDecouverte remplace le temps d'un essai les données par des actes
// fictifs, créés dans un dossier temporaire. Les vrais actes ne sont pas
// touchés.
func (a *App) DemarrerDecouverte() error {
	if a.decouverte != "" {
		return nil
	}
	dir := dossierDecouverte()
	_ = os.RemoveAll(dir) // reste d'un essai précédent
	if err := ged.CreerDecouverte(dir); err != nil {
		_ = os.RemoveAll(dir)
		return fmt.Errorf("données d'exemple impossibles à créer : %w", err)
	}
	a.baseReelle, a.decouverte = a.baseDir, dir
	if err := a.changerBase(dir); err != nil {
		_ = a.QuitterDecouverte()
		return err
	}
	return nil
}

// QuitterDecouverte supprime les actes fictifs et rouvre les vraies données.
func (a *App) QuitterDecouverte() error {
	if a.decouverte == "" {
		return nil
	}
	dir := a.decouverte
	a.decouverte = ""
	var err error
	if a.baseReelle != "" {
		err = a.changerBase(a.baseReelle)
	} else {
		// Version installée dont le dossier n'est pas encore choisi.
		a.pub.travail.Lock()
		if a.st != nil {
			a.st.Close()
		}
		a.st, a.ged, a.baseDir = nil, nil, ""
		a.pub.travail.Unlock()
	}
	_ = os.RemoveAll(dir)
	return err
}

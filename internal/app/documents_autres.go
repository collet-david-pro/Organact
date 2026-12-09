//go:build !windows

package app

import (
	"os"
	"path/filepath"
)

// dossierDocuments renvoie le dossier Documents de l'utilisateur.
func dossierDocuments() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Documents")
}

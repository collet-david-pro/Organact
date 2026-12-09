package app

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// dossierDocuments renvoie le dossier Documents de l'utilisateur, même
// redirigé (OneDrive, serveur).
func dossierDocuments() string {
	if p, err := windows.KnownFolderPath(windows.FOLDERID_Documents, 0); err == nil && p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Documents")
}

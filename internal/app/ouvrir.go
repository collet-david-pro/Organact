package app

import (
	"os/exec"
	"runtime"
)

// ouvrirFichier ouvre un fichier avec l'application associée du système.
func ouvrirFichier(path string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", path).Start()
	case "darwin":
		return exec.Command("open", path).Start()
	default:
		return exec.Command("xdg-open", path).Start()
	}
}

// montrerDansExplorateur ouvre le dossier qui contient path, fichier sélectionné.
func montrerDansExplorateur(path string, estDossier bool) error {
	switch runtime.GOOS {
	case "windows":
		if estDossier {
			return exec.Command("explorer", path).Start()
		}
		return exec.Command("explorer", "/select,", path).Start()
	case "darwin":
		if estDossier {
			return exec.Command("open", path).Start()
		}
		return exec.Command("open", "-R", path).Start()
	default:
		return exec.Command("xdg-open", path).Start()
	}
}

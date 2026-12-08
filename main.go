// Organ'act : rangement et suivi des actes administratifs issus de Dém'Act.
//
// Point d'entrée : détermine le dossier de stockage (par défaut celui de
// l'exécutable, fonctionnement portable), puis ouvre la fenêtre Wails.
// L'interface (frontend/, Svelte) est compilée dans frontend/dist et
// embarquée dans l'exécutable : rien à installer, aucun accès réseau.
package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"strings"

	"organact/internal/app"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

// bindingsOnly vaut vrai quand le binaire est compilé avec le tag « bindings »
// (génération des liaisons JavaScript, voir main_bindings.go).
var bindingsOnly bool

func main() {
	if bindingsOnly {
		_ = wails.Run(&options.App{Bind: []any{app.New("")}})
		return
	}
	baseDir := resolveBaseDir()
	log.Printf("Organ'act %s, dossier de stockage : %s", app.Version, baseDir)

	service := app.New(baseDir)
	err := wails.Run(&options.App{
		Title:     "Organ'act",
		Width:     1360,
		Height:    860,
		MinWidth:  1024,
		MinHeight: 680,
		// Middleware : les documents et images de signature sont servis à
		// l'interface par identifiant (voir app.PrefixeFichiers).
		AssetServer:      &assetserver.Options{Assets: assets, Middleware: app.Middleware(service)},
		BackgroundColour: &options.RGBA{R: 245, G: 246, B: 250, A: 1},
		OnStartup:        service.Startup,
		OnShutdown:       service.Shutdown,
		Bind:             []any{service},
		// Glisser-déposer de fichiers depuis l'Explorateur.
		DragAndDrop: &options.DragAndDrop{EnableFileDrop: true, DisableWebViewDrop: true},
		// Une seule fenêtre par poste : relancer l'application ramène la
		// fenêtre existante au premier plan.
		SingleInstanceLock: &options.SingleInstanceLock{UniqueId: "organact.desktop"},
		Windows: &windows.Options{
			Theme: windows.SystemDefault,
			// Données de WebView2 dans le dossier de stockage, et non dans le
			// profil Windows : rien n'est écrit ailleurs (postes restreints).
			WebviewUserDataPath: filepath.Join(baseDir, "organact_donnees", "webview"),
		},
	})
	if err != nil {
		log.Fatalf("Erreur de l'interface : %v", err)
	}
}

// resolveBaseDir renvoie le dossier de stockage par défaut : celui de
// l'exécutable, pour que le logiciel et ses données se déplacent ensemble.
//
// Avec `go run`, l'exécutable est compilé dans un dossier temporaire : on
// retombe alors sur le répertoire courant. Sur macOS (développement),
// l'exécutable est dans le paquet .app : on remonte au dossier qui le contient.
func resolveBaseDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	if strings.Contains(exe, "go-build") || strings.Contains(exe, `AppData\Local\Temp`) {
		if cwd, err := os.Getwd(); err == nil {
			return cwd
		}
	}
	if i := strings.Index(exe, ".app/Contents/MacOS/"); i >= 0 {
		return filepath.Dir(exe[:i+len(".app")])
	}
	return filepath.Dir(exe)
}

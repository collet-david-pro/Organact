package app

import (
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"organact/internal/store"
)

// PrefixeFichiers est l'adresse interne par laquelle l'interface lit les
// documents (affichage et édition des PDF) et les images de signature.
// Seuls les fichiers connus de la base sont servis, par leur identifiant :
// aucun chemin n'est accepté.
const PrefixeFichiers = "/organact-fichiers/"

// Middleware intercepte les adresses de PrefixeFichiers avant les fichiers
// de l'interface (en développement comme dans l'exécutable). C'est une
// fonction et non une méthode : Wails exposerait une méthode à l'interface.
func Middleware(a *App) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler { return a.middleware(next) }
}

func (a *App) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rest, ok := strings.CutPrefix(r.URL.Path, PrefixeFichiers)
		if !ok {
			next.ServeHTTP(w, r)
			return
		}
		if a.st == nil || r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		kind, idStr, _ := strings.Cut(rest, "/")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		var chemin string
		switch kind {
		case "doc":
			d, err := store.DocumentParID(a.st.DB(), id)
			if err != nil || d == nil {
				http.NotFound(w, r)
				return
			}
			chemin = d.Chemin
		case "signature":
			s, err := a.signataire(id)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			chemin = s.Fichier
		default:
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFile(w, r, filepath.Join(a.baseDir, filepath.FromSlash(chemin)))
	})
}

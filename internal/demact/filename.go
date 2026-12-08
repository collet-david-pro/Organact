package demact

import (
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// FileName est ce que le nom d'un fichier Dém'Act permet de savoir.
type FileName struct {
	Kind     Kind
	Ref      Ref
	Autorite Autorite  // accusés de réception et bordereaux
	Horodate time.Time // bordereaux : date et heure de génération
}

// Motifs des noms de fichiers produits par Dém'Act. Un suffixe ajouté par
// l'utilisateur ou par le navigateur (« -1 », « - Copie », « - objet ») est
// toléré : il suit toujours l'UAI.
var (
	uaiPattern = `(\d{7}[A-Z])`
	numPattern = `(\d+(?:-\d+)?)`
	reNameActe = regexp.MustCompile(`^(\d{4}-\d{4})_` + numPattern + `_` + uaiPattern)
	reNameRT   = regexp.MustCompile(`^RT_(\d{4}-\d{4})_` + numPattern + `_` + uaiPattern)
	reNameAR   = regexp.MustCompile(`^AR_(EN|CT)_(\d{4}-\d{4})_` + numPattern + `_` + uaiPattern)
	reNameBI   = regexp.MustCompile(`^BI(EN|CT)_(\d{4})(\d{4})_` + numPattern + `_` + uaiPattern + `(?:_(\d{12}))?`)
)

// ParseFileName reconnaît le nom d'un fichier Dém'Act. Le chemin peut être
// complet ; seul le nom compte. ok vaut faux si le nom ne suit aucune
// convention connue.
func ParseFileName(path string) (fn FileName, ok bool) {
	// Séparateurs Windows et Unix acceptés quel que soit le système : les
	// tests tournent aussi hors de Windows.
	name := path[strings.LastIndexAny(path, `/\`)+1:]
	name = strings.TrimSuffix(name, filepath.Ext(name))
	if m := reNameRT.FindStringSubmatch(name); m != nil {
		return FileName{Kind: KindRecepisse, Ref: Ref{m[1], m[2], m[3]}}, true
	}
	if m := reNameAR.FindStringSubmatch(name); m != nil {
		return FileName{Kind: KindAccuse, Autorite: Autorite(m[1]), Ref: Ref{m[2], m[3], m[4]}}, true
	}
	if m := reNameBI.FindStringSubmatch(name); m != nil {
		fn := FileName{
			Kind:     KindBordereau,
			Autorite: Autorite(m[1]),
			Ref:      Ref{m[2] + "-" + m[3], m[4], m[5]},
		}
		if m[6] != "" {
			if t, err := time.Parse("060102150405", m[6]); err == nil {
				fn.Horodate = t
			}
		}
		return fn, true
	}
	if m := reNameActe.FindStringSubmatch(name); m != nil {
		return FileName{Kind: KindActe, Ref: Ref{m[1], m[2], m[3]}}, true
	}
	return FileName{}, false
}

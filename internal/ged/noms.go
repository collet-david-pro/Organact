package ged

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// maxNom limite la longueur d'un nom de dossier ou de fichier : les chemins
// Windows sont limités à 260 caractères au total.
const maxNom = 70

var reserves = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true, "COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true, "LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
}

// nomSur rend un texte utilisable comme nom de fichier ou de dossier sous
// Windows : caractères interdits remplacés, espaces regroupées, longueur
// limitée (coupure à un mot), pas de point ni d'espace final.
func nomSur(s string) string {
	var b strings.Builder
	space := false
	for _, r := range s {
		switch {
		case strings.ContainsRune(`<>:"/\|?*`, r), unicode.IsControl(r):
			r = ' '
		case r == '’':
			r = '\''
		}
		if unicode.IsSpace(r) {
			if !space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			space = true
			continue
		}
		space = false
		b.WriteRune(r)
	}
	out := strings.TrimSpace(b.String())
	if r := []rune(out); len(r) > maxNom {
		out = string(r[:maxNom])
		if i := strings.LastIndex(out, " "); i > maxNom/2 {
			out = out[:i]
		}
	}
	out = strings.TrimRight(out, ". ")
	if out == "" {
		out = "sans titre"
	}
	if base, _, _ := strings.Cut(out, "."); reserves[strings.ToUpper(base)] {
		out = "_" + out
	}
	return out
}

// numeroDossier rend un numéro d'acte triable dans l'Explorateur :
// « 4 » devient « 004 », « 4-1 » devient « 004-1 ».
func numeroDossier(n string) string {
	base, version, found := strings.Cut(n, "-")
	if len(base) < 3 && base != "" {
		base = strings.Repeat("0", 3-len(base)) + base
	}
	if found {
		return base + "-" + version
	}
	return base
}

// cheminLibre renvoie un chemin qui n'existe pas encore, en ajoutant
// « (2) », « (3) »… avant l'extension si nécessaire.
func cheminLibre(p string) string {
	if _, err := os.Stat(p); os.IsNotExist(err) {
		return p
	}
	ext := filepath.Ext(p)
	base := strings.TrimSuffix(p, ext)
	for i := 2; ; i++ {
		c := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if _, err := os.Stat(c); os.IsNotExist(err) {
			return c
		}
	}
}

// titreCourt choisit le titre du dossier d'un acte : l'objet, ou, pour un
// objet générique, la première ligne utile de la délibération.
func titreCourt(objet, deliberation string, generique bool) string {
	if generique {
		for _, l := range strings.Split(deliberation, "\n") {
			l = strings.TrimSpace(l)
			k := strings.ToLower(l)
			if l == "" || strings.HasPrefix(k, "sur le rapport") || strings.HasPrefix(k, "sur proposition") {
				continue
			}
			return l
		}
	}
	return objet
}

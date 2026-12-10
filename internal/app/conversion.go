package app

import (
	"errors"
	"log"
	"strings"

	"organact/internal/ged"
	"organact/internal/store"
)

// Mise à jour du logiciel : une base créée par une version précédente n'est
// pas convertie d'office. Au premier lancement, l'interface explique la
// conversion et propose d'abord une sauvegarde complète (archive ZIP, au
// format d'origine) ; la conversion garde de plus une copie de la base
// d'avant dans le dossier des sauvegardes.

var errRienAConvertir = errors.New("la base n'a pas à être convertie")

// SauvegarderAvantConversion écrit la sauvegarde complète des données, base
// d'origine non convertie, dans dest (archive ZIP).
func (a *App) SauvegarderAvantConversion(dest string) (*ged.ManifesteSauvegarde, error) {
	if a.aConvertir == 0 || a.st != nil {
		return nil, errRienAConvertir
	}
	if !strings.HasSuffix(strings.ToLower(dest), ".zip") {
		dest += ".zip"
	}
	st, err := store.OuvrirSansConversion(a.baseDir)
	if err != nil {
		return nil, err
	}
	defer st.Close()
	m, err := ged.SauvegardeAvantConversion(st, dest, Version)
	if err == nil {
		log.Printf("Sauvegarde complète avant conversion : %s", dest)
	}
	return m, err
}

// ConvertirBase convertit la base au format de cette version et l'ouvre.
// Renvoie la conversion faite (avec la copie de la base d'avant).
func (a *App) ConvertirBase() (*store.Conversion, error) {
	if a.aConvertir == 0 || a.st != nil {
		return nil, errRienAConvertir
	}
	if err := a.changerBase(a.baseDir); err != nil {
		return nil, err
	}
	a.aConvertir = 0
	log.Printf("Base convertie : %+v", a.st.Conversion)
	return a.st.Conversion, nil
}

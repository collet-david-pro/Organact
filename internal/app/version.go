package app

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"organact/internal/store"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Nouvelle version : à l'ouverture, Organ'act demande à GitHub la dernière
// version publiée (une seule requête de lecture, sans aucune donnée de
// l'établissement ni des actes) et la signale avec un lien. Rien n'est
// téléchargé ni installé. C'est la seule connexion à internet d'Organ'act ;
// elle se coupe dans les Paramètres. Sans réseau, rien ne s'affiche.

// AdresseReleases est la page des versions publiées.
const AdresseReleases = "https://github.com/collet-david-pro/Organact/releases"

// adresseDerniere est l'API GitHub de la dernière version publiée (hors
// préversions et brouillons). Variable pour les tests.
var adresseDerniere = "https://api.github.com/repos/collet-david-pro/Organact/releases/latest"

const cleVerifierVersion = "verifier_version"

// NouvelleVersion décrit une version plus récente que celle installée.
type NouvelleVersion struct {
	Version string `json:"version"` // « 1.2.3 »
	Adresse string `json:"adresse"` // page de la version sur GitHub
}

// GetVerificationVersion dit si la nouvelle version est cherchée à
// l'ouverture (actif par défaut, et tant que la base n'est pas ouverte).
func (a *App) GetVerificationVersion() bool {
	if a.st == nil {
		return true
	}
	v, _ := store.Parametre(a.st.DB(), cleVerifierVersion, "1")
	return v != "0"
}

// DefinirVerificationVersion active ou coupe la recherche d'une nouvelle
// version à l'ouverture.
func (a *App) DefinirVerificationVersion(actif bool) error {
	if a.st == nil {
		return errBase
	}
	v := "0"
	if actif {
		v = "1"
	}
	return store.SetParametre(a.st.DB(), cleVerifierVersion, v)
}

// ChercherNouvelleVersion renvoie la dernière version publiée si elle est
// plus récente que celle installée, sinon nil (aussi sans réseau, en
// développement, ou si la recherche est coupée).
func (a *App) ChercherNouvelleVersion() *NouvelleVersion {
	if !a.GetVerificationVersion() || strings.Contains(Version, "-dev") {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	n, err := derniereVersion(ctx)
	if err != nil || n == nil || !plusRecente(n.Version, Version) {
		return nil
	}
	return n
}

// OuvrirNouvelleVersion ouvre la page de la version dans le navigateur.
func (a *App) OuvrirNouvelleVersion(adresse string) {
	if !strings.HasPrefix(adresse, AdresseReleases) {
		adresse = AdresseReleases
	}
	wruntime.BrowserOpenURL(a.ctx, adresse)
}

func derniereVersion(ctx context.Context) (*NouvelleVersion, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, adresseDerniere, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Organact")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, nil
	}
	var r struct {
		Tag     string `json:"tag_name"`
		Adresse string `json:"html_url"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 1<<20)).Decode(&r); err != nil {
		return nil, err
	}
	if !strings.HasPrefix(r.Adresse, AdresseReleases) {
		r.Adresse = AdresseReleases
	}
	return &NouvelleVersion{Version: strings.TrimPrefix(r.Tag, "v"), Adresse: r.Adresse}, nil
}

// plusRecente compare deux numéros « 1.2.10 » et « 1.2.9 » (une préversion
// « 1.3.0-beta.1 » est plus ancienne que « 1.3.0 »).
func plusRecente(nouvelle, actuelle string) bool {
	n, nPre := decouperVersion(nouvelle)
	c, cPre := decouperVersion(actuelle)
	if n == nil || c == nil {
		return false
	}
	for i := range 3 {
		if n[i] != c[i] {
			return n[i] > c[i]
		}
	}
	return !nPre && cPre
}

func decouperVersion(v string) ([]int, bool) {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	base, pre, _ := strings.Cut(v, "-")
	parts := strings.Split(base, ".")
	if len(parts) != 3 {
		return nil, false
	}
	out := make([]int, 3)
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil, false
		}
		out[i] = n
	}
	return out, pre != ""
}

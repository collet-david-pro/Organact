package ged

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"organact/internal/store"
)

// Contrôle d'intégrité : la base est comparée au dossier Actes/. Organ'act
// ne peut pas empêcher une modification faite dans l'Explorateur ; il la
// détecte, la signale et propose une réparation.

// Types d'anomalie.
const (
	AnoAbsent  = "absent"  // fichier rangé introuvable
	AnoDeplace = "deplace" // même contenu retrouvé ailleurs dans Actes/
	AnoModifie = "modifie" // contenu changé
	AnoInconnu = "inconnu" // fichier présent dans Actes/ mais inconnu de la base
)

const cleIgnores = "integrite_ignores"

// Anomalie est un écart entre la base et le disque.
type Anomalie struct {
	Type          string `json:"type"`
	DocumentID    int64  `json:"documentId"`
	ActeID        int64  `json:"acteId"`
	Acte          string `json:"acte"` // « n° 18 · 2026-2027 »
	Libelle       string `json:"libelle"`
	Chemin        string `json:"chemin"`        // chemin connu (ou du fichier inconnu)
	NouveauChemin string `json:"nouveauChemin"` // pour un fichier déplacé
	Signe         bool   `json:"signe"`         // PDF Dém'Act : une modification invalide sa signature
}

// RapportIntegrite est le résultat d'un contrôle.
type RapportIntegrite struct {
	Date      string     `json:"date"`
	Complet   bool       `json:"complet"` // empreintes recalculées pour tous les fichiers
	Fichiers  int        `json:"fichiers"`
	Duree     string     `json:"duree"`
	Anomalies []Anomalie `json:"anomalies"`
}

// VerifierIntegrite compare la base au disque. En contrôle rapide, seuls les
// fichiers dont la taille ou la date a changé sont relus ; en contrôle
// complet, toutes les empreintes sont recalculées.
func (g *GED) VerifierIntegrite(complet bool) (*RapportIntegrite, error) {
	debut := time.Now()
	q := g.st.DB()
	docs, err := store.TousDocuments(q)
	if err != nil {
		return nil, err
	}
	actes, _ := store.TousActes(q)
	refs := map[int64]string{}
	for _, a := range actes {
		refs[a.ID] = "n° " + a.Numero + " · " + a.Annee
	}
	ignores := g.ignores()

	connus := map[string]bool{}
	for _, d := range docs {
		connus[d.Chemin] = true
	}
	// Fichiers inconnus de la base, avec leur empreinte (pour retrouver les
	// fichiers déplacés).
	inconnus := map[string]string{} // chemin → empreinte
	racine := filepath.Join(g.root, RacineActes)
	_ = filepath.WalkDir(racine, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || ignorable(e.Name()) || e.Name() == NomManifeste {
			return nil
		}
		rel, _ := filepath.Rel(g.root, p)
		rel = filepath.ToSlash(rel)
		if !connus[rel] {
			inconnus[rel] = ""
		}
		return nil
	})
	for p := range inconnus {
		inconnus[p], _ = empreinte(filepath.Join(g.root, filepath.FromSlash(p)))
	}
	retrouves := map[string]bool{}

	r := &RapportIntegrite{Date: time.Now().Format("2006-01-02 15:04"), Complet: complet, Fichiers: len(docs), Anomalies: []Anomalie{}}
	for _, d := range docs {
		a := Anomalie{DocumentID: d.ID, ActeID: d.ActeID, Acte: refs[d.ActeID], Libelle: libelleDocument(d), Chemin: d.Chemin,
			Signe: d.Role == store.RoleActe || d.Role == store.RoleRecepisse || d.Role == store.RoleAccuse || d.Role == store.RoleBordereau}
		abs := filepath.Join(g.root, filepath.FromSlash(d.Chemin))
		info, err := os.Stat(abs)
		if err != nil {
			a.Type = AnoAbsent
			for p, h := range inconnus {
				if h == d.SHA256 && !retrouves[p] {
					a.Type, a.NouveauChemin = AnoDeplace, p
					retrouves[p] = true
					break
				}
			}
			r.Anomalies = append(r.Anomalies, a)
			continue
		}
		change := info.Size() != d.Taille || info.ModTime().Format("2006-01-02 15:04:05") != d.FichierModifieLe
		if complet || change {
			if h, err := empreinte(abs); err == nil && h != d.SHA256 {
				a.Type = AnoModifie
				r.Anomalies = append(r.Anomalies, a)
			}
		}
	}
	for p := range inconnus {
		if !retrouves[p] && !slices.Contains(ignores, p) {
			r.Anomalies = append(r.Anomalies, Anomalie{Type: AnoInconnu, Chemin: p, Libelle: path.Base(p), ActeID: g.acteDuChemin(actes, p),
				Acte: refs[g.acteDuChemin(actes, p)]})
		}
	}
	slices.SortFunc(r.Anomalies, func(x, y Anomalie) int { return strings.Compare(x.Type+x.Chemin, y.Type+y.Chemin) })
	r.Duree = time.Since(debut).Round(time.Millisecond).String()
	return r, nil
}

// acteDuChemin renvoie l'acte dont le dossier contient p, ou 0.
func (g *GED) acteDuChemin(actes []*store.Acte, p string) int64 {
	for _, a := range actes {
		if a.Dossier != "" && strings.HasPrefix(p, a.Dossier+"/") {
			return a.ID
		}
	}
	return 0
}

func empreinte(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func (g *GED) ignores() []string {
	var l []string
	v, _ := store.Parametre(g.st.DB(), cleIgnores, "")
	_ = json.Unmarshal([]byte(v), &l)
	return l
}

// Actions de réparation proposées pour une anomalie.
const (
	ReparerConfirmerSuppression = "confirmer_suppression" // absent : retirer de la base
	ReparerRemettre             = "remettre"              // déplacé : remettre à sa place
	ReparerAccepterEmplacement  = "accepter_emplacement"  // déplacé : garder le nouvel emplacement
	ReparerAccepterVersion      = "accepter_version"      // modifié : garder la nouvelle version
	ReparerAjouterPJ            = "ajouter_pj"            // inconnu : pièce jointe de l'acte du dossier
	ReparerIgnorer              = "ignorer"               // inconnu : ne plus signaler
)

// Reparer applique une action à une anomalie.
func (g *GED) Reparer(a Anomalie, action string) error {
	q := g.st.DB()
	journal := func(detail string) { _ = store.Journaliser(q, "integrite", a.ActeID, detail) }
	switch action {
	case ReparerConfirmerSuppression:
		if a.Type != AnoAbsent {
			return errors.New("action impossible pour cette anomalie")
		}
		if err := store.SupprimerDocument(q, a.DocumentID); err != nil {
			return err
		}
		journal("suppression confirmée : " + a.Chemin)
	case ReparerRemettre:
		if a.Type != AnoDeplace {
			return errors.New("action impossible pour cette anomalie")
		}
		dest := filepath.Join(g.root, filepath.FromSlash(a.Chemin))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := os.Rename(filepath.Join(g.root, filepath.FromSlash(a.NouveauChemin)), dest); err != nil {
			return err
		}
		journal("fichier remis en place : " + a.Chemin)
	case ReparerAccepterEmplacement, ReparerAccepterVersion:
		chemin := a.Chemin
		if action == ReparerAccepterEmplacement {
			if a.Type != AnoDeplace {
				return errors.New("action impossible pour cette anomalie")
			}
			chemin = a.NouveauChemin
		} else if a.Type != AnoModifie {
			return errors.New("action impossible pour cette anomalie")
		}
		abs := filepath.Join(g.root, filepath.FromSlash(chemin))
		info, err := os.Stat(abs)
		if err != nil {
			return err
		}
		h, err := empreinte(abs)
		if err != nil {
			return err
		}
		if err := store.MettreAJourFichier(q, a.DocumentID, chemin, h, info.Size(), info.ModTime().Format("2006-01-02 15:04:05")); err != nil {
			return err
		}
		journal(fmt.Sprintf("%s accepté : %s", map[string]string{ReparerAccepterEmplacement: "nouvel emplacement", ReparerAccepterVersion: "nouvelle version"}[action], chemin))
	case ReparerAjouterPJ:
		if a.Type != AnoInconnu || a.ActeID == 0 {
			return errors.New("ce fichier n'est dans le dossier d'aucun acte : ajoutez-le depuis la fiche de l'acte voulu")
		}
		abs := filepath.Join(g.root, filepath.FromSlash(a.Chemin))
		tmp, err := os.MkdirTemp("", "organact-pj-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		// Le fichier est rangé comme une pièce jointe (renommé « PJ n - … ») :
		// on part d'une copie temporaire, puis l'original est retiré.
		copie := filepath.Join(tmp, filepath.Base(abs))
		data, err := os.ReadFile(abs)
		if err != nil {
			return err
		}
		if err := os.WriteFile(copie, data, 0o644); err != nil {
			return err
		}
		res := g.AjouterPiecesJointes(a.ActeID, []string{copie})
		if res[0].Statut == ResErreur {
			return errors.New(res[0].Message)
		}
		_ = os.Chmod(abs, 0o644)
		_ = os.Remove(abs)
	case ReparerIgnorer:
		if a.Type != AnoInconnu {
			return errors.New("action impossible pour cette anomalie")
		}
		l := append(g.ignores(), a.Chemin)
		data, _ := json.Marshal(l)
		return store.SetParametre(q, cleIgnores, string(data))
	default:
		return fmt.Errorf("action inconnue : %s", action)
	}
	if a.ActeID != 0 {
		_ = g.EcrireManifeste(a.ActeID)
	}
	return nil
}

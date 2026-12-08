package store

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Signataire est une personne dont l'image de signature peut être apposée.
type Signataire struct {
	ID               int64  `json:"id"`
	Nom              string `json:"nom"`
	Fonction         string `json:"fonction"`
	Fichier          string `json:"fichier"` // relatif au dossier de stockage
	UAI              string `json:"uai"`     // vide : tous les établissements
	ActeDelegationID int64  `json:"acteDelegationId"`
	ValideDu         string `json:"valideDu"` // AAAA-MM-JJ, vide : sans limite
	ValideAu         string `json:"valideAu"`
	CreeLe           string `json:"creeLe"`
	Type             string `json:"type"` // « signature » ou « tampon » (cachet de l'établissement)
}

func Signataires(q Q) ([]Signataire, error) {
	rows, err := q.QueryContext(bg, `SELECT id, nom, fonction, fichier, uai, COALESCE(acte_delegation_id, 0), valide_du, valide_au, cree_le, type
		FROM signataires ORDER BY type DESC, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Signataire{}
	for rows.Next() {
		var s Signataire
		if err := rows.Scan(&s.ID, &s.Nom, &s.Fonction, &s.Fichier, &s.UAI, &s.ActeDelegationID, &s.ValideDu, &s.ValideAu, &s.CreeLe, &s.Type); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// InsertSignataire enregistre un signataire (Fichier peut être complété
// ensuite avec SetFichierSignataire, une fois l'identifiant connu).
func InsertSignataire(q Q, s *Signataire) error {
	s.CreeLe = now()
	if s.Type != "tampon" {
		s.Type = "signature"
	}
	res, err := q.ExecContext(bg, `INSERT INTO signataires (nom, fonction, fichier, uai, acte_delegation_id, valide_du, valide_au, cree_le, type)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, s.Nom, s.Fonction, s.Fichier, s.UAI, nullID(s.ActeDelegationID), s.ValideDu, s.ValideAu, s.CreeLe, s.Type)
	if err != nil {
		return err
	}
	s.ID, err = res.LastInsertId()
	return err
}

func SetFichierSignataire(q Q, id int64, fichier string) error {
	_, err := q.ExecContext(bg, "UPDATE signataires SET fichier = ? WHERE id = ?", fichier, id)
	return err
}

func SupprimerSignataire(q Q, id int64) error {
	_, err := q.ExecContext(bg, "DELETE FROM signataires WHERE id = ?", id)
	return err
}

// SupprimerDocument retire un document de la base (et de l'index de recherche).
func SupprimerDocument(q Q, id int64) error {
	if _, err := q.ExecContext(bg, "DELETE FROM documents_texte WHERE rowid = ?", id); err != nil {
		return err
	}
	_, err := q.ExecContext(bg, "DELETE FROM documents WHERE id = ?", id)
	return err
}

// ---------------------------------------------------------------------------
// Mot de passe des signatures : exigé pour ajouter ou supprimer une
// signature, pas pour l'apposer. Seule son empreinte est conservée
// (PBKDF2-SHA256, sel aléatoire).

const (
	cleMotDePasse = "signatures_mot_de_passe"
	iterations    = 600_000
)

// ErrMotDePasse signale un mot de passe incorrect.
var ErrMotDePasse = errors.New("mot de passe incorrect")

// MotDePasseDefini indique si le mot de passe des signatures existe.
func MotDePasseDefini(q Q) (bool, error) {
	v, err := Parametre(q, cleMotDePasse, "")
	return v != "", err
}

// DefinirMotDePasse fixe le mot de passe. S'il en existe déjà un, l'ancien
// doit être fourni.
func DefinirMotDePasse(q Q, ancien, nouveau string) error {
	if len([]rune(nouveau)) < 6 {
		return errors.New("le mot de passe doit faire au moins 6 caractères")
	}
	if defini, err := MotDePasseDefini(q); err != nil {
		return err
	} else if defini {
		if err := VerifierMotDePasse(q, ancien); err != nil {
			return err
		}
	}
	sel := make([]byte, 16)
	if _, err := rand.Read(sel); err != nil {
		return err
	}
	h, err := pbkdf2.Key(sha256.New, nouveau, sel, iterations, 32)
	if err != nil {
		return err
	}
	return SetParametre(q, cleMotDePasse, fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", iterations, hex.EncodeToString(sel), hex.EncodeToString(h)))
}

// VerifierMotDePasse renvoie ErrMotDePasse si le mot de passe ne correspond pas.
func VerifierMotDePasse(q Q, mdp string) error {
	v, err := Parametre(q, cleMotDePasse, "")
	if err != nil {
		return err
	}
	parts := strings.Split(v, "$")
	if len(parts) != 4 {
		return errors.New("aucun mot de passe n'est défini pour les signatures")
	}
	iter, _ := strconv.Atoi(parts[1])
	sel, _ := hex.DecodeString(parts[2])
	attendu, _ := hex.DecodeString(parts[3])
	h, err := pbkdf2.Key(sha256.New, mdp, sel, iter, len(attendu))
	if err != nil {
		return err
	}
	if subtle.ConstantTimeCompare(h, attendu) != 1 {
		return ErrMotDePasse
	}
	return nil
}

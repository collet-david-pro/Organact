package store

import (
	"strconv"
	"strings"
)

// Reconnaissance du texte des documents scannés (OCR).

// États de la reconnaissance d'un document.
const (
	OCRReconnu = "reconnu" // texte reconnu, ajouté à la recherche
	OCRVide    = "vide"    // aucun texte lisible (photo, page blanche…)
	OCREchec   = "echec"   // le moteur n'a pas pu lire le document
)

// SeuilTexteOCR : en dessous de ce nombre de caractères, un document est
// considéré comme sans texte (PDF scanné) et proposé à la reconnaissance.
const SeuilTexteOCR = 40

// extensionsOCR : formats lus par le moteur de reconnaissance.
var extensionsOCR = []string{".pdf", ".jpg", ".jpeg", ".png", ".tif", ".tiff", ".bmp"}

// conditionAReconnaitre sélectionne les documents d'un format lisible, sans
// texte et pas encore passés par la reconnaissance.
func conditionAReconnaitre() string {
	var ext []string
	for _, e := range extensionsOCR {
		ext = append(ext, "lower(d.chemin) LIKE '%"+e+"'")
	}
	return `d.id NOT IN (SELECT document_id FROM ocr)
		AND (` + strings.Join(ext, " OR ") + `)
		AND COALESCE((SELECT length(trim(t.texte)) FROM documents_texte t WHERE t.rowid = d.id), 0) < ` + strconv.Itoa(SeuilTexteOCR)
}

// DocumentsAReconnaitre renvoie les documents à passer par la
// reconnaissance, les plus récents d'abord.
func DocumentsAReconnaitre(q Q, limite int) ([]Document, error) {
	return scanDocuments(q.QueryContext(bg, "SELECT "+documentCols+" FROM documents WHERE id IN (SELECT d.id FROM documents d WHERE "+
		conditionAReconnaitre()+" ORDER BY d.id DESC LIMIT ?) ORDER BY id DESC", limite))
}

// EnregistrerOCR note le résultat de la reconnaissance d'un document ; le
// texte reconnu remplace l'éventuel texte trop court.
func EnregistrerOCR(q Q, documentID int64, etat, message, texte string) error {
	if strings.TrimSpace(texte) != "" {
		if _, err := q.ExecContext(bg, "DELETE FROM documents_texte WHERE rowid = ?", documentID); err != nil {
			return err
		}
		if _, err := q.ExecContext(bg, "INSERT INTO documents_texte (rowid, texte) VALUES (?, ?)", documentID, texte); err != nil {
			return err
		}
	}
	_, err := q.ExecContext(bg, `INSERT INTO ocr (document_id, etat, message, traite_le) VALUES (?, ?, ?, ?)
		ON CONFLICT(document_id) DO UPDATE SET etat = excluded.etat, message = excluded.message, traite_le = excluded.traite_le`,
		documentID, etat, message, now())
	return err
}

// BilanOCR compte les documents par état de reconnaissance.
type BilanOCR struct {
	AReconnaitre int `json:"aReconnaitre"`
	Reconnus     int `json:"reconnus"`
	Vides        int `json:"vides"`
	Echecs       int `json:"echecs"`
}

// CompterOCR renvoie le bilan de la reconnaissance.
func CompterOCR(q Q) (BilanOCR, error) {
	var b BilanOCR
	if err := q.QueryRowContext(bg, "SELECT count(*) FROM documents d WHERE "+conditionAReconnaitre()).Scan(&b.AReconnaitre); err != nil {
		return b, err
	}
	err := q.QueryRowContext(bg, `SELECT
		COALESCE(sum(etat = ?), 0), COALESCE(sum(etat = ?), 0), COALESCE(sum(etat = ?), 0) FROM ocr`,
		OCRReconnu, OCRVide, OCREchec).Scan(&b.Reconnus, &b.Vides, &b.Echecs)
	return b, err
}

// OublierEchecsOCR remet les documents en échec dans la file de reconnaissance.
func OublierEchecsOCR(q Q) error {
	_, err := q.ExecContext(bg, "DELETE FROM ocr WHERE etat = ?", OCREchec)
	return err
}

// Package demact reconnaît les documents produits par l'application Dém'Act
// (actes des EPLE, récépissés de transmission, accusés de réception,
// bordereaux d'instruction, export CSV) et en extrait les informations.
//
// Le package travaille sur du texte déjà extrait (voir internal/pdftext) :
// il ne lit pas les fichiers lui-même, ce qui le rend simple à tester avec
// des données fictives.
package demact

import "time"

// Kind est la nature d'un document Dém'Act.
type Kind string

const (
	KindInconnu   Kind = ""
	KindActe      Kind = "acte"
	KindRecepisse Kind = "recepisse"        // récépissé de transmission (RT_)
	KindAccuse    Kind = "accuse_reception" // accusé de réception, actes budgétaires (AR_EN_, AR_CT_)
	KindBordereau Kind = "bordereau"        // bordereau d'instruction (BIEN_, BICT_)
)

// Emetteur est l'auteur d'un acte.
type Emetteur string

const (
	EmetteurCA Emetteur = "CA" // conseil d'administration
	EmetteurCP Emetteur = "CP" // commission permanente
	EmetteurCE Emetteur = "CE" // chef d'établissement
)

// Categorie indique si l'acte est transmis aux autorités de contrôle.
type Categorie string

const (
	CategorieTR  Categorie = "TR"  // transmissible
	CategorieNTR Categorie = "NTR" // non transmissible
)

// Autorite désigne une autorité de contrôle (ACL).
type Autorite string

const (
	AutoriteEN Autorite = "EN" // autorité académique (rectorat, DSDEN)
	AutoriteCT Autorite = "CT" // collectivité territoriale de rattachement
)

// Ref identifie un acte de façon unique : année scolaire, numéro
// d'enregistrement et UAI de l'établissement.
type Ref struct {
	AnneeScolaire string // « 2025-2026 »
	Numero        string // « 39 », ou « 4-1 » pour un acte rectificatif
	UAI           string // « 0999999Z »
}

// Key renvoie une clé stable, par exemple « 0999999Z/2025-2026/39 ».
func (r Ref) Key() string {
	return r.UAI + "/" + r.AnneeScolaire + "/" + r.Numero
}

// IsZero indique qu'aucune partie de la référence n'est connue.
func (r Ref) IsZero() bool {
	return r.AnneeScolaire == "" && r.Numero == "" && r.UAI == ""
}

// Etablissement reprend l'en-tête d'un acte.
type Etablissement struct {
	UAI      string
	Academie string
	Nom      string
	Adresse  []string
}

// Seance décrit la séance du CA ou de la CP au cours de laquelle l'acte a été
// voté. Les dates sont des dates civiles (heure à zéro, fuseau UTC).
type Seance struct {
	Numero     int
	ConvoqueLe time.Time
	ReunieLe   time.Time
	Presidence string
	Membres    int
	Quorum     int
	Presents   int
}

// Vote reprend les résultats du vote d'un acte du CA ou de la CP.
type Vote struct {
	Exprimes, Pour, Contre, Abstentions, Blancs, Nuls int
}

// Acte est un acte (ou un avis) tel qu'imprimé par Dém'Act.
type Acte struct {
	Ref
	Etablissement       Etablissement
	Categorie           Categorie
	Emetteur            Emetteur
	CompetenceExclusive bool
	Objet               string
	Seance              *Seance // nil pour un acte du chef d'établissement
	Remplace            string  // numéro de l'acte annulé et remplacé (rectificatif)
	// PiecesJointes vaut -1 quand le nombre n'a pas pu être lu.
	PiecesJointes int
	Deliberation  string
	Vote          *Vote
	// Champs regroupe les autres couples « libellé : valeur » propres au
	// modèle d'acte (Exercice, Numéro de la DBM, Nom du délégataire…).
	Champs map[string]string
}

// Transmission regroupe les données communes au récépissé de transmission et
// à l'accusé de réception.
type Transmission struct {
	Ref
	Objet            string
	Emetteur         Emetteur
	Etablissement    string
	DateValidation   time.Time
	Signataire       string
	DateTransmission time.Time // date et heure, telles qu'affichées
	Transmetteur     string
	Destinataires    []string
}

// Accuse est un accusé de réception d'acte budgétaire.
type Accuse struct {
	Transmission
	Identifiant   string
	Autorite      Autorite
	DateReception time.Time
}

// Bordereau est un bordereau d'instruction rédigé par une autorité de contrôle.
type Bordereau struct {
	Ref
	Autorite        Autorite
	AutoriteNom     string // « RECTORAT ACADEMIE D'EXEMPLE », « CONSEIL DEPARTEMENTAL FICTIF »
	Objet           string
	NumeroSeance    int
	Decision        string // « Validation avec observations »…
	Commentaire     string
	PiecesJointes   bool
	Observations    []string
	DateInstruction time.Time // lue dans le nom du fichier quand il est d'origine
}

// Document est le résultat de la reconnaissance d'un fichier.
type Document struct {
	Kind Kind
	// Ref est la référence de l'acte concerné, lue dans le texte, ou à défaut
	// dans le nom du fichier.
	Ref Ref

	Acte      *Acte
	Recepisse *Transmission
	Accuse    *Accuse
	Bordereau *Bordereau

	// Alertes signale les incohérences relevées (référence du nom de fichier
	// différente de celle du texte, champ attendu introuvable…).
	Alertes []string
	// Texte est le texte intégral reconnu, pour la recherche plein texte.
	Texte string
}

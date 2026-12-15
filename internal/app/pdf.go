package app

import (
	"encoding/base64"
	"errors"
)

// EnregistrerCopieModifiee range la copie signée ou annotée d'un document,
// produite par l'éditeur de l'interface (contenu PDF encodé en base64).
func (a *App) EnregistrerCopieModifiee(sourceID int64, contenuBase64, description string) (int64, error) {
	defer a.aPublier()
	if a.ged == nil {
		return 0, errBase
	}
	data, err := base64.StdEncoding.DecodeString(contenuBase64)
	if err != nil {
		return 0, errors.New("contenu reçu illisible")
	}
	return a.ged.EnregistrerDerive(sourceID, data, description)
}

// CombinerActe produit le PDF combiné d'un acte (documents dans l'ordre
// donné) et renvoie l'identifiant du document créé.
func (a *App) CombinerActe(acteID int64, documents []int64, pageDeGarde bool) (int64, error) {
	defer a.aPublier()
	if a.ged == nil {
		return 0, errBase
	}
	return a.ged.Combiner(acteID, documents, pageDeGarde)
}

// GetMoteurConversion renvoie le logiciel utilisé pour convertir les
// documents Word en PDF (« Microsoft Word », « LibreOffice »), ou "".
func (a *App) GetMoteurConversion() string { return a.conv.Moteur() }

// ConvertirDocument convertit un document Word rangé en PDF.
func (a *App) ConvertirDocument(id int64) (int64, error) {
	defer a.aPublier()
	if a.ged == nil {
		return 0, errBase
	}
	pdf, _, err := a.ged.ConvertirDocument(id)
	return pdf, err
}

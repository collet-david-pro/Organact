package ged

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"organact/internal/pdfgen"
	"organact/internal/pdftext"
	"organact/internal/store"
)

// RoleCombine est le rôle du PDF combiné d'un acte (une copie de travail,
// remplacée à chaque nouvelle génération).
const RoleCombine = "combine"

// EnregistrerDerive range une copie modifiée (signée, annotée) d'un document
// à côté de l'original, qui n'est pas touché. description résume les
// modifications (« signature de Camille Martin, texte »).
func (g *GED) EnregistrerDerive(sourceID int64, data []byte, description string) (int64, error) {
	src, err := store.DocumentParID(g.st.DB(), sourceID)
	if err != nil || src == nil {
		return 0, errors.Join(errors.New("document d'origine introuvable"), err)
	}
	return g.rangerDerive(src, data, " - signé", " (signé)", description, "")
}

// rangerDerive range un PDF tiré d'un document (copie signée, conversion
// d'un document Word) à côté de lui, avec un nom et un libellé suffixés.
func (g *GED) rangerDerive(src *store.Document, data []byte, suffixeNom, suffixeLibelle, description, texte string) (int64, error) {
	if len(data) < 5 || string(data[:5]) != "%PDF-" {
		return 0, errors.New("le document produit n'est pas un PDF")
	}
	if src.ActeID == 0 {
		return 0, errors.New("le document d'origine n'est rattaché à aucun acte")
	}
	base := strings.TrimSuffix(path.Base(src.Chemin), path.Ext(src.Chemin))
	dest, err := g.copier(data, path.Join(path.Dir(src.Chemin), base+suffixeNom+".pdf"))
	if err != nil {
		return 0, err
	}
	sum := sha256.Sum256(data)
	details, _ := json.Marshal(map[string]any{"source": src.ID, "modifications": description})
	libelle := src.Libelle
	if libelle == "" || src.Role == store.RoleActe {
		libelle = base
	}
	var id int64
	err = g.st.Tx(func(q store.Q) error {
		// Une version publiée passe la main à sa nouvelle copie (signée,
		// version PDF), qui sera publiée à sa place ; l'utilisateur peut
		// cocher de nouveau l'originale pour publier les deux.
		d := &store.Document{ActeID: src.ActeID, Role: store.RoleDerive, Libelle: libelle + suffixeLibelle, Ordre: src.Ordre, Publique: src.Publique}
		if err := g.completerDocument(d, dest, path.Base(src.Chemin), hex.EncodeToString(sum[:]), string(details)); err != nil {
			return err
		}
		if err := store.InsertDocument(q, d, texte); err != nil {
			return err
		}
		if src.Publique {
			if err := store.DefinirPublique(q, src.ID, false); err != nil {
				return err
			}
		}
		id = d.ID
		return store.Journaliser(q, "derive", src.ActeID, fmt.Sprintf("%s tiré de %s : %s", path.Base(dest), path.Base(src.Chemin), description))
	})
	if err != nil {
		os.Remove(dest)
		return 0, err
	}
	_ = g.EcrireManifeste(src.ActeID)
	return id, nil
}

// Convertisseur transforme un document bureautique en PDF (voir le
// paquet conversion) ; il renvoie le PDF et le moteur utilisé.
type Convertisseur func(chemin string) (pdf []byte, moteur string, err error)

// SetConvertisseur active la conversion automatique des documents Word.
func (g *GED) SetConvertisseur(c Convertisseur) { g.convertir = c }

// ConvertirDocument convertit en PDF un document bureautique rangé et range
// le PDF à côté. Renvoie l'identifiant du PDF.
func (g *GED) ConvertirDocument(docID int64) (int64, string, error) {
	if g.convertir == nil {
		return 0, "", errors.New("conversion indisponible")
	}
	src, err := store.DocumentParID(g.st.DB(), docID)
	if err != nil || src == nil {
		return 0, "", errors.Join(errors.New("document introuvable"), err)
	}
	data, moteur, err := g.convertir(filepath.Join(g.root, filepath.FromSlash(src.Chemin)))
	if err != nil {
		return 0, moteur, err
	}
	texte := ""
	if pages, err := pdftext.PagesFromBytes(data); err == nil {
		var lines []string
		for _, p := range pages {
			lines = append(lines, p...)
		}
		texte = strings.Join(lines, "\n")
	}
	id, err := g.rangerDerive(src, data, "", " (PDF)", "conversion avec "+moteur, texte)
	return id, moteur, err
}

// Combiner produit le PDF combiné d'un acte à partir des documents choisis,
// dans l'ordre donné, avec ou sans page de garde. Le précédent PDF combiné
// de l'acte est remplacé. Les pièces jointes qu'il contient passent en
// « publique » (dans la version choisie) : le PDF combiné rejoint le
// dossier public avec l'acte. Renvoie l'identifiant du document produit.
func (g *GED) Combiner(acteID int64, docIDs []int64, garde bool) (int64, error) {
	q := g.st.DB()
	acte, err := store.ActeParID(q, acteID)
	if err != nil || acte == nil {
		return 0, errors.Join(errors.New("acte introuvable"), err)
	}
	docs, err := store.DocumentsActe(q, acteID)
	if err != nil {
		return 0, err
	}
	parID := map[int64]store.Document{}
	for _, d := range docs {
		parID[d.ID] = d
	}
	var sources []pdfgen.Source
	var sommaire []string
	for _, id := range docIDs {
		d, ok := parID[id]
		if !ok {
			return 0, fmt.Errorf("document %d étranger à l'acte", id)
		}
		abs := filepath.Join(g.root, filepath.FromSlash(d.Chemin))
		if !pdfgen.Integrable(abs) {
			return 0, fmt.Errorf("%s : %w", path.Base(d.Chemin), pdfgen.ErrFormat)
		}
		titre := d.Libelle
		if titre == "" {
			titre = path.Base(d.Chemin)
		}
		if d.Role == store.RolePieceJointe {
			titre = fmt.Sprintf("Pièce jointe %d : %s", d.Ordre, titre)
		}
		sources = append(sources, pdfgen.Source{Chemin: abs, Titre: titre})
		sommaire = append(sommaire, titre)
	}

	var pg *pdfgen.PageGarde
	if garde {
		pg, err = g.pageGarde(acte, sommaire)
		if err != nil {
			return 0, err
		}
	}
	nom := fmt.Sprintf("Acte %s - %s - dossier complet.pdf", numeroDossier(acte.Numero), acte.Annee)
	rel := path.Join(acte.Dossier, nom)
	tmp := filepath.Join(g.root, filepath.FromSlash(rel)+".nouveau")
	if err := pdfgen.Combiner(sources, pg, tmp); err != nil {
		return 0, err
	}
	data, err := os.ReadFile(tmp)
	os.Remove(tmp)
	if err != nil {
		return 0, err
	}

	// Remplacement de l'ancien PDF combiné.
	for _, d := range docs {
		if d.Role == RoleCombine {
			abs := filepath.Join(g.root, filepath.FromSlash(d.Chemin))
			_ = os.Chmod(abs, 0o644)
			_ = os.Remove(abs)
			if err := store.SupprimerDocument(q, d.ID); err != nil {
				return 0, err
			}
		}
	}
	dest, err := g.copier(data, rel)
	if err != nil {
		return 0, err
	}
	sum := sha256.Sum256(data)
	details, _ := json.Marshal(map[string]any{"documents": docIDs, "pageDeGarde": garde, "genereLe": time.Now().Format("2006-01-02 15:04")})
	var id int64
	err = g.st.Tx(func(q store.Q) error {
		d := &store.Document{ActeID: acteID, Role: RoleCombine, Libelle: "Dossier complet (PDF combiné)"}
		if err := g.completerDocument(d, dest, nom, hex.EncodeToString(sum[:]), string(details)); err != nil {
			return err
		}
		if err := store.InsertDocument(q, d, ""); err != nil {
			return err
		}
		id = d.ID
		if err := store.Journaliser(q, "combine", acteID, fmt.Sprintf("PDF combiné de %d document(s)", len(sources))); err != nil {
			return err
		}
		// Les pièces jointes du PDF combiné deviennent publiques.
		for _, docID := range docIDs {
			v := parID[docID]
			if v.Publique || racineDocument(v, parID).Role != store.RolePieceJointe {
				continue
			}
			if err := store.DefinirPublique(q, docID, true); err != nil {
				return err
			}
			if err := store.Journaliser(q, "publication", acteID, libelleDocument(v)+" : publique (contenue dans le PDF combiné)"); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		os.Remove(dest)
		return 0, err
	}
	_ = g.EcrireManifeste(acteID)
	return id, nil
}

func (g *GED) pageGarde(acte *store.Acte, sommaire []string) (*pdfgen.PageGarde, error) {
	q := g.st.DB()
	pg := &pdfgen.PageGarde{Titre: fmt.Sprintf("Acte n° %s · %s", acte.Numero, acte.Annee), SousTitre: acte.Objet, Sommaire: sommaire}
	etabs, err := store.Etablissements(q)
	if err != nil {
		return nil, err
	}
	for _, e := range etabs {
		if e.UAI == acte.UAI {
			pg.Etablissement = e.Nom
		}
	}
	emetteurs := map[string]string{"CA": "Conseil d'administration", "CP": "Commission permanente", "CE": "Chef d'établissement"}
	ligne := emetteurs[acte.Emetteur]
	if acte.Transmissible {
		ligne += " · acte transmissible"
	} else {
		ligne += " · acte non transmissible"
	}
	pg.Lignes = append(pg.Lignes, ligne)
	if acte.SeanceID != 0 {
		if s, _ := store.SeanceParID(q, acte.SeanceID); s != nil {
			l := fmt.Sprintf("Séance n° %d", s.Numero)
			if t, err := time.Parse("2006-01-02", s.ReunieLe); err == nil {
				l += " du " + t.Format("02/01/2006")
			}
			pg.Lignes = append(pg.Lignes, l)
		}
	}
	if acte.Remplace != "" {
		pg.Lignes = append(pg.Lignes, "Annule et remplace l'acte n° "+acte.Remplace)
	}
	return pg, nil
}

// racineDocument remonte d'une copie (signée, version PDF) au document
// d'origine, parmi les documents de l'acte.
func racineDocument(d store.Document, parID map[int64]store.Document) store.Document {
	for i := 0; d.Role == store.RoleDerive && i < 10; i++ {
		src, ok := parID[sourceDe(d)]
		if !ok {
			break
		}
		d = src
	}
	return d
}

// combinePubliable dit si le PDF combiné d'un acte peut rejoindre le dossier
// public : il ne doit contenir que l'acte et des pièces jointes publiques.
// Sinon, il dit pourquoi.
func combinePubliable(c store.Document, parID map[int64]store.Document) (bool, string) {
	var info struct {
		Documents []int64 `json:"documents"`
	}
	_ = json.Unmarshal([]byte(c.Details), &info)
	if len(info.Documents) == 0 {
		return false, "contenu du PDF combiné inconnu : générez-le de nouveau"
	}
	for _, id := range info.Documents {
		d, ok := parID[id]
		if !ok {
			return false, "un document du PDF combiné a été retiré de l'acte : générez-le de nouveau"
		}
		switch racineDocument(d, parID).Role {
		case store.RoleActe:
		case store.RolePieceJointe:
			if !d.Publique {
				return false, "la pièce « " + libelleDocument(d) + " » n'est plus publique : le PDF combiné est retiré du dossier public jusqu'à sa prochaine génération"
			}
		default:
			return false, "« " + libelleDocument(d) + " » n'est ni l'acte ni une pièce jointe : le PDF combiné n'est pas publié"
		}
	}
	return true, ""
}

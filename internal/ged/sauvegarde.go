package ged

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"organact/internal/store"
)

// Sauvegarde complète : une archive ZIP de la base, des documents rangés et
// des images de signature. Disposition de l'archive :
//
//	organact-sauvegarde.json   manifeste (date, version, actes, établissements)
//	organact.db                la base
//	Actes/…                    les documents rangés
//	signatures/…               les images de signature

const (
	nomManifesteSauvegarde = "organact-sauvegarde.json"
	cleDerniereSauvegarde  = "derniere_sauvegarde_complete"
)

// ManifesteSauvegarde décrit une archive de sauvegarde.
type ManifesteSauvegarde struct {
	Format         int                   `json:"format"`
	Date           string                `json:"date"`
	Version        string                `json:"version"`
	Actes          int                   `json:"actes"`
	Documents      int                   `json:"documents"`
	Etablissements []store.Etablissement `json:"etablissements"`
	// Schema : format de la base de l'archive (lu dans la base elle-même, les
	// archives des premières versions ne le notant pas).
	Schema int `json:"schema"`
	// AConvertir : archive d'une version précédente, dont la base sera
	// convertie au format de cette version (restauration ou import).
	AConvertir bool `json:"aConvertir"`
}

// SauvegardeComplete écrit l'archive dans dest (fichier .zip). version est
// celle du logiciel, notée dans le manifeste.
func (g *GED) SauvegardeComplete(dest, version string) (*ManifesteSauvegarde, error) {
	q := g.st.DB()
	actes, _ := store.TousActes(q)
	docs, _ := store.TousDocuments(q)
	etabs, _ := store.Etablissements(q)
	m := &ManifesteSauvegarde{Format: 1, Date: time.Now().Format("2006-01-02 15:04"), Version: version,
		Actes: len(actes), Documents: len(docs), Etablissements: etabs, Schema: store.SchemaActuel()}
	return m, ecrireSauvegarde(q, g.root, dest, m)
}

// SauvegardeAvantConversion fait la sauvegarde complète d'une base d'une
// version précédente, ouverte sans conversion (store.OuvrirSansConversion) :
// seules des lectures communes à tous les formats sont faites.
func SauvegardeAvantConversion(st *store.Store, dest, version string) (*ManifesteSauvegarde, error) {
	q := st.DB()
	schema, err := store.VersionSchema(st.Root())
	if err != nil {
		return nil, err
	}
	m := &ManifesteSauvegarde{Format: 1, Date: time.Now().Format("2006-01-02 15:04"), Version: version,
		Etablissements: []store.Etablissement{}, Schema: schema}
	_ = q.QueryRowContext(bgCtx(), "SELECT count(*) FROM actes").Scan(&m.Actes)
	_ = q.QueryRowContext(bgCtx(), "SELECT count(*) FROM documents").Scan(&m.Documents)
	if rows, err := q.QueryContext(bgCtx(), "SELECT uai, nom, academie, adresse FROM etablissements ORDER BY uai"); err == nil {
		for rows.Next() {
			var e store.Etablissement
			if rows.Scan(&e.UAI, &e.Nom, &e.Academie, &e.Adresse) == nil {
				m.Etablissements = append(m.Etablissements, e)
			}
		}
		rows.Close()
	}
	return m, ecrireSauvegarde(q, st.Root(), dest, m)
}

// ecrireSauvegarde écrit l'archive : manifeste, copie de la base, documents
// et images de signature.
func ecrireSauvegarde(q store.Q, root, dest string, m *ManifesteSauvegarde) error {
	tmpDir, err := os.MkdirTemp("", "organact-sauvegarde-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)
	dbCopie := filepath.Join(tmpDir, store.DBFile)
	if _, err := q.ExecContext(bgCtx(), "VACUUM INTO ?", dbCopie); err != nil {
		return fmt.Errorf("copie de la base impossible : %w", err)
	}

	tmp := dest + ".partiel"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(f)
	ajouter := func(nom, source string, compresser bool) error {
		info, err := os.Stat(source)
		if err != nil {
			return err
		}
		h, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		h.Name = nom
		h.Method = zip.Store // PDF et images sont déjà compressés
		if compresser {
			h.Method = zip.Deflate
		}
		w, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		r, err := os.Open(source)
		if err != nil {
			return err
		}
		defer r.Close()
		_, err = io.Copy(w, r)
		return err
	}
	err = func() error {
		mw, err := zw.Create(nomManifesteSauvegarde)
		if err != nil {
			return err
		}
		if err := json.NewEncoder(mw).Encode(m); err != nil {
			return err
		}
		if err := ajouter(store.DBFile, dbCopie, true); err != nil {
			return err
		}
		for _, racine := range []struct{ dir, prefixe string }{
			{filepath.Join(root, RacineActes), RacineActes},
			{filepath.Join(root, store.DataDir, "signatures"), "signatures"},
		} {
			err := filepath.WalkDir(racine.dir, func(p string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() || ignorable(d.Name()) {
					return err
				}
				rel, _ := filepath.Rel(racine.dir, p)
				return ajouter(path.Join(racine.prefixe, filepath.ToSlash(rel)), p, strings.HasSuffix(p, ".json"))
			})
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
		return zw.Close()
	}()
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, dest); err != nil {
		return err
	}
	// Tables présentes dans tous les formats de la base.
	_ = store.SetParametre(q, cleDerniereSauvegarde, time.Now().Format("2006-01-02"))
	_ = store.Journaliser(q, "sauvegarde", 0, "sauvegarde complète : "+dest)
	return nil
}

// DerniereSauvegardeComplete renvoie la date (AAAA-MM-JJ) de la dernière
// sauvegarde complète, ou "".
func (g *GED) DerniereSauvegardeComplete() string {
	v, _ := store.Parametre(g.st.DB(), cleDerniereSauvegarde, "")
	return v
}

// ignorable écarte les fichiers techniques des systèmes et les temporaires.
func ignorable(nom string) bool {
	switch strings.ToLower(nom) {
	case ".ds_store", "thumbs.db", "desktop.ini":
		return true
	}
	return strings.HasSuffix(nom, ".tmp") || strings.HasPrefix(nom, "~$") || strings.HasPrefix(nom, "._")
}

// LireSauvegarde lit le manifeste d'une archive, pour la présenter avant
// restauration ou import.
func LireSauvegarde(zipPath string) (*ManifesteSauvegarde, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, errors.New("ce fichier n'est pas une sauvegarde Organ'act (archive illisible)")
	}
	defer zr.Close()
	var m *ManifesteSauvegarde
	var base *zip.File
	for _, f := range zr.File {
		switch f.Name {
		case nomManifesteSauvegarde:
			r, err := f.Open()
			if err != nil {
				return nil, err
			}
			m = &ManifesteSauvegarde{}
			err = json.NewDecoder(r).Decode(m)
			r.Close()
			if err != nil {
				return nil, err
			}
		case store.DBFile:
			base = f
		}
	}
	if m == nil || base == nil {
		return nil, errors.New("ce fichier n'est pas une sauvegarde Organ'act")
	}
	// Format de la base de l'archive : une sauvegarde d'une version plus
	// récente est refusée avant toute modification.
	schema, err := schemaArchive(base)
	if err != nil {
		return nil, fmt.Errorf("base de la sauvegarde illisible : %w", err)
	}
	if schema > store.SchemaActuel() {
		return nil, fmt.Errorf("cette sauvegarde a été faite avec une version plus récente d'Organ'act (%s) : mettez le logiciel à jour pour la restaurer ou l'importer", m.Version)
	}
	m.Schema, m.AConvertir = schema, schema < store.SchemaActuel()
	return m, nil
}

// schemaArchive lit le format de la base contenue dans une archive.
func schemaArchive(f *zip.File) (int, error) {
	tmp, err := os.MkdirTemp("", "organact-format-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(tmp)
	dir := filepath.Join(tmp, store.DataDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, err
	}
	r, err := f.Open()
	if err != nil {
		return 0, err
	}
	defer r.Close()
	w, err := os.Create(filepath.Join(dir, store.DBFile))
	if err != nil {
		return 0, err
	}
	_, err = io.Copy(w, r)
	if cerr := w.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return 0, err
	}
	return store.VersionSchema(tmp)
}

// ExtraireSauvegarde extrait une archive dans root selon la disposition d'un
// dossier de stockage : base dans organact_donnees/, documents dans Actes/,
// signatures dans organact_donnees/signatures/. Tout chemin qui sortirait de
// root est refusé.
func ExtraireSauvegarde(zipPath, root string) error {
	if _, err := LireSauvegarde(zipPath); err != nil {
		return err
	}
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		nom := path.Clean(strings.ReplaceAll(f.Name, `\`, "/"))
		if nom == ".." || strings.HasPrefix(nom, "../") || path.IsAbs(nom) {
			return fmt.Errorf("archive refusée : chemin suspect %q", f.Name)
		}
		var rel string
		switch {
		case nom == nomManifesteSauvegarde || f.FileInfo().IsDir():
			continue
		case nom == store.DBFile:
			rel = path.Join(store.DataDir, store.DBFile)
		case strings.HasPrefix(nom, RacineActes+"/"):
			rel = nom
		case strings.HasPrefix(nom, "signatures/"):
			rel = path.Join(store.DataDir, nom)
		default:
			continue
		}
		dest := filepath.Join(root, filepath.FromSlash(rel))
		if !strings.HasPrefix(dest, filepath.Clean(root)+string(filepath.Separator)) || strings.Contains(nom, "..") {
			return fmt.Errorf("archive refusée : chemin suspect %q", f.Name)
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		w, err := os.Create(dest)
		if err != nil {
			r.Close()
			return err
		}
		_, err = io.Copy(w, r)
		r.Close()
		if cerr := w.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
		_ = os.Chtimes(dest, f.Modified, f.Modified)
		if strings.HasPrefix(rel, RacineActes+"/") && !strings.HasSuffix(rel, NomManifeste) {
			_ = os.Chmod(dest, 0o444)
		}
	}
	return nil
}

// RapportImport rend compte de l'import des actes d'une sauvegarde.
type RapportImport struct {
	Actes     int      `json:"actes"`     // actes ajoutés
	Ignores   int      `json:"ignores"`   // déjà présents
	Documents int      `json:"documents"` // fichiers copiés
	Dossiers  int      `json:"dossiers"`  // dossiers thématiques créés ou complétés
	Problemes []string `json:"problemes"` // fichiers absents de l'archive…
}

// ImporterSauvegarde ajoute à la base les actes d'une archive (un autre
// établissement d'une cité scolaire, un poste précédent…) : établissements,
// catégories, séances, actes absents et leurs documents, pièces partagées,
// dossiers thématiques. Les actes déjà présents (même établissement, année
// et numéro) sont laissés tels quels. Les signatures ne sont pas importées.
func (g *GED) ImporterSauvegarde(zipPath string) (*RapportImport, error) {
	tmp, err := os.MkdirTemp("", "organact-import-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	if err := ExtraireSauvegarde(zipPath, tmp); err != nil {
		return nil, err
	}
	src, err := store.OuvrirArchive(filepath.Join(tmp, store.DataDir))
	if err != nil {
		return nil, fmt.Errorf("base de la sauvegarde illisible : %w", err)
	}
	defer src.Close()
	sq := src.DB()
	q := g.st.DB()
	r := &RapportImport{Problemes: []string{}}

	etabs, err := store.Etablissements(sq)
	if err != nil {
		return nil, err
	}
	for _, e := range etabs {
		if err := store.UpsertEtablissement(q, e); err != nil {
			return nil, err
		}
	}
	catNoms := map[int64]string{}
	cats, _ := store.Categories(sq)
	for _, c := range cats {
		catNoms[c.ID] = c.Nom
	}
	seances := map[int64]int64{}
	ss, _ := store.ToutesSeances(sq)
	for _, s := range ss {
		id, err := store.UpsertSeance(q, s)
		if err != nil {
			return nil, err
		}
		seances[s.ID] = id
	}
	multi := len(etabs) > 1
	if !multi {
		if l, _ := store.Etablissements(q); len(l) > 1 {
			multi = true
		}
	}

	docsSrc, err := store.TousDocuments(sq)
	if err != nil {
		return nil, err
	}
	parActe := map[int64][]store.Document{}
	for _, d := range docsSrc {
		parActe[d.ActeID] = append(parActe[d.ActeID], d)
	}
	actesMap := map[int64]int64{} // id dans l'archive → id ici
	docsMap := map[int64]int64{}
	actes, err := store.TousActes(sq)
	if err != nil {
		return nil, err
	}
	for _, a := range actes {
		if existant, _ := store.ActeParRef(q, a.UAI, a.Annee, a.Numero); existant != nil {
			actesMap[a.ID] = existant.ID
			r.Ignores++
			continue
		}
		categorie := catNoms[a.CategorieID]
		titre := strings.TrimPrefix(path.Base(a.Dossier), numeroDossier(a.Numero)+" - ")
		dossier := g.dossierActe(a.UAI, a.Annee, categorie, a.Numero, titre, multi)
		ancienID, ancienDossier := a.ID, a.Dossier
		nouveau := *a
		nouveau.ID, nouveau.Dossier, nouveau.SeanceID = 0, dossier, seances[a.SeanceID]
		err := g.st.Tx(func(q store.Q) error {
			catID, err := store.CategorieID(q, categorie)
			if err != nil {
				return err
			}
			nouveau.CategorieID = catID
			if err := store.InsertActe(q, &nouveau); err != nil {
				return err
			}
			for _, d := range parActe[ancienID] {
				id, err := g.copierDocumentArchive(q, sq, tmp, d, nouveau.ID, 0, ancienDossier, dossier, r)
				if err != nil {
					return err
				}
				if id != 0 {
					docsMap[d.ID] = id
				}
			}
			return store.Journaliser(q, "import_sauvegarde", nouveau.ID, "acte importé depuis "+filepath.Base(zipPath))
		})
		if err != nil {
			return r, err
		}
		actesMap[a.ID] = nouveau.ID
		r.Actes++
	}

	// Documents sans acte : procès-verbaux de séance, suivi et pièces
	// jointes en attente.
	for _, d := range parActe[0] {
		if d.SeanceID == 0 && d.Ref == "" && d.Role != store.RolePieceJointe {
			continue
		}
		if deja, _ := store.DocumentsParEmpreinte(q, d.SHA256); len(deja) > 0 {
			continue
		}
		err := g.st.Tx(func(q store.Q) error {
			id, err := g.copierDocumentArchive(q, sq, tmp, d, 0, seances[d.SeanceID], "", path.Dir(d.Chemin), r)
			if id != 0 {
				docsMap[d.ID] = id
			}
			return err
		})
		if err != nil {
			return r, err
		}
	}

	// Pièces partagées et dossiers thématiques.
	liens, _ := store.LiensDocuments(sq)
	for _, l := range liens {
		if doc, ok := docsMap[l[0]]; ok {
			if acte, ok := actesMap[l[1]]; ok {
				_ = store.LierDocument(q, doc, acte, int(l[2]))
			}
		}
	}
	dossiers, _ := store.Dossiers(sq)
	membres, _ := store.ActesParDossier(sq)
	ici, _ := store.Dossiers(q)
	for _, d := range dossiers {
		var id int64
		for _, x := range ici {
			if x.Nom == d.Nom {
				id = x.ID
			}
		}
		if id == 0 {
			if id, err = store.CreerDossier(q, d.Nom, d.Description); err != nil {
				continue
			}
		}
		for _, a := range membres[d.ID] {
			if n, ok := actesMap[a]; ok {
				_ = store.AjouterActeDossier(q, id, n)
			}
		}
		r.Dossiers++
	}

	if err := g.chargerClassement(); err != nil {
		return r, err
	}
	for _, id := range actesMap {
		_ = g.EcrireManifeste(id)
	}
	return r, nil
}

// copierDocumentArchive copie un document de l'archive extraite (tmp) dans
// le dossier de stockage et l'enregistre. Le chemin est transposé de
// ancienDossier vers dossier.
func (g *GED) copierDocumentArchive(q store.Q, sq store.Q, tmp string, d store.Document, acteID, seanceID int64, ancienDossier, dossier string, r *RapportImport) (int64, error) {
	src := filepath.Join(tmp, filepath.FromSlash(d.Chemin))
	data, err := os.ReadFile(src)
	if err != nil {
		r.Problemes = append(r.Problemes, "absent de l'archive : "+d.Chemin)
		return 0, nil
	}
	rel := path.Join(dossier, path.Base(d.Chemin))
	if ancienDossier != "" {
		if reste, ok := strings.CutPrefix(d.Chemin, ancienDossier+"/"); ok {
			rel = path.Join(dossier, reste)
		}
	}
	dest, err := g.copier(data, rel)
	if err != nil {
		return 0, err
	}
	texte, _ := store.TexteDocument(sq, d.ID)
	nd := d
	nd.ID, nd.ActeID, nd.SeanceID, nd.Lie = 0, acteID, seanceID, false
	if err := g.completerDocument(&nd, dest, d.NomOrigine, d.SHA256, d.Details); err != nil {
		return 0, err
	}
	if err := store.InsertDocument(q, &nd, texte); err != nil {
		os.Remove(dest)
		return 0, err
	}
	r.Documents++
	return nd.ID, nil
}

package ged

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"organact/internal/classement"
	"organact/internal/pdfgen"
	"organact/internal/store"
)

// Dossier public : chaque établissement peut désigner un dossier (par
// exemple synchronisé avec Nuage et partagé en lecture seule) qui reçoit une
// copie des actes affichés et des pièces jointes cochées « publique ».
// Organ'act garde ses propres documents ; le dossier public n'est qu'un
// reflet, sans manifeste ni fichier technique. Seuls les fichiers qu'Organ'act
// y a placés sont mis à jour ou retirés.

// NomRegistrePublic est le sommaire placé à la racine du dossier public.
const NomRegistrePublic = "Registre des actes publiés.pdf"

// RapportPublication résume une mise à jour du dossier public.
type RapportPublication struct {
	UAI       string   `json:"uai"`
	Dossier   string   `json:"dossier"`
	Date      string   `json:"date"`
	Actes     int      `json:"actes"`    // actes publiés
	Fichiers  int      `json:"fichiers"` // fichiers placés par Organ'act
	Ajoutes   int      `json:"ajoutes"`
	MisAJour  int      `json:"misAJour"`
	Retires   int      `json:"retires"`
	Problemes []string `json:"problemes"`
}

// fichierPublic est un fichier attendu dans le dossier public.
type fichierPublic struct {
	rel     string                 // chemin relatif, avec « / »
	source  string                 // empreinte de ce qui doit être publié
	src     string                 // document à copier (chemin absolu)
	generer func() ([]byte, error) // ou contenu produit (registre)
}

// PublicationActe dit si un acte figure dans le dossier public, et pourquoi.
type PublicationActe struct {
	Active  bool   `json:"active"`  // l'établissement a un dossier public
	Publie  bool   `json:"publie"`  // l'acte y figure
	Raison  string `json:"raison"`  // explication, quand il n'y figure pas
	Dossier string `json:"dossier"` // dossier de l'acte dans le dossier public
	// Combine : le PDF combiné de l'acte est publié avec lui ; sinon
	// CombineRaison dit pourquoi ("" : pas de PDF combiné).
	Combine       bool   `json:"combine"`
	CombineRaison string `json:"combineRaison"`
}

// NomCombinePublic est le nom du PDF combiné dans le dossier public de l'acte.
func nomCombinePublic(a *store.Acte) string {
	return numeroDossier(a.Numero) + " - Dossier complet"
}

// DefinirDossierPublic enregistre le dossier public d'un établissement, puis
// le remplit. dossier vide : la publication s'arrête (les fichiers déjà
// publiés restent en place).
func (g *GED) DefinirDossierPublic(uai, dossier string) (*RapportPublication, error) {
	dossier = strings.TrimSpace(dossier)
	if dossier != "" {
		abs, err := filepath.Abs(dossier)
		if err != nil {
			return nil, err
		}
		dossier = abs
		if info, err := os.Stat(dossier); err != nil || !info.IsDir() {
			return nil, fmt.Errorf("dossier introuvable : %s", dossier)
		}
		if contient(g.root, dossier) || contient(dossier, g.root) {
			return nil, errors.New("le dossier public doit être en dehors du dossier de stockage d'Organ'act (et ne pas le contenir)")
		}
		if g.chevaucheDepot(dossier) {
			return nil, errors.New("ce dossier est lié au dossier de dépôt des téléchargements : choisissez un autre dossier")
		}
		etabs, err := store.Etablissements(g.st.DB())
		if err != nil {
			return nil, err
		}
		for _, e := range etabs {
			if e.UAI != uai && e.DossierPublic != "" && (contient(e.DossierPublic, dossier) || contient(dossier, e.DossierPublic)) {
				return nil, fmt.Errorf("ce dossier est déjà le dossier public de %s : choisissez un dossier par établissement", e.Nom)
			}
		}
	}
	err := g.st.Tx(func(q store.Q) error {
		if err := store.DefinirDossierPublic(q, uai, dossier); err != nil {
			return err
		}
		detail := "dossier public : " + dossier
		if dossier == "" {
			detail = "publication arrêtée"
		}
		return store.Journaliser(q, "publication", 0, detail+" ("+uai+")")
	})
	if err != nil || dossier == "" {
		return nil, err
	}
	return g.Publier(uai)
}

// contient dit si le dossier b est a ou se trouve dans a.
func contient(a, b string) bool {
	rel, err := filepath.Rel(filepath.Clean(a), filepath.Clean(b))
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// DefinirPiecePublique coche ou décoche « publique » sur une version d'une
// pièce jointe : la pièce d'origine ou l'une de ses copies (signée, version
// PDF). Chaque version cochée est publiée.
func (g *GED) DefinirPiecePublique(acteID, documentID int64, publique bool) error {
	q := g.st.DB()
	d, err := store.DocumentParID(q, documentID)
	if err != nil || d == nil {
		return errors.Join(errors.New("document introuvable"), err)
	}
	racine := d
	for i := 0; racine.Role == store.RoleDerive && i < 10; i++ {
		src, err := store.DocumentParID(q, sourceDe(*racine))
		if err != nil || src == nil {
			break
		}
		racine = src
	}
	if racine.Role != store.RolePieceJointe {
		return errors.New("seules les pièces jointes se cochent : l'acte affiché est toujours publié")
	}
	err = g.st.Tx(func(q store.Q) error {
		if err := store.DefinirPublique(q, documentID, publique); err != nil {
			return err
		}
		etat := "publique"
		if !publique {
			etat = "non publique"
		}
		return store.Journaliser(q, "publication", acteID, fmt.Sprintf("%s : %s", libelleDocument(*d), etat))
	})
	if err != nil {
		return err
	}
	_ = g.EcrireManifeste(d.ActeID)
	return nil
}

// PublierNotifie publie (ou non) dans le dossier public un acte notifié à
// l'intéressé, qui ne l'est jamais sans ce choix explicite.
func (g *GED) PublierNotifie(acteID int64, publier bool) error {
	err := g.st.Tx(func(q store.Q) error {
		a, err := store.ActeParID(q, acteID)
		if err != nil || a == nil {
			return errors.Join(errors.New("acte introuvable"), err)
		}
		if publier && (a.Statut != store.StatutAffiche || a.AfficheMode != ModeNotification) {
			return errors.New("seul un acte notifié à l'intéressé se publie de cette façon : les autres actes affichés sont toujours publiés")
		}
		a.PublierNotifie = publier
		if err := store.UpdateActe(q, a); err != nil {
			return err
		}
		detail := "acte notifié : publié dans le dossier public à la demande"
		if !publier {
			detail = "acte notifié : retiré du dossier public"
		}
		return store.Journaliser(q, "publication", acteID, detail)
	})
	if err == nil {
		_ = g.EcrireManifeste(acteID)
	}
	return err
}

// actesRemplaces renvoie, par année, les numéros d'actes annulés et remplacés
// par un acte affiché : ils sont retirés du dossier public. Un rectificatif
// dont la date d'affichage n'est pas arrivée ne remplace encore rien.
func actesRemplaces(actes []*store.Acte) map[string]string {
	out := map[string]string{}
	maintenant := time.Now()
	for _, a := range actes {
		if a.Remplace != "" && a.AfficheLe != "" && !AVenir(a, maintenant) {
			out[a.Annee+"/"+a.Remplace] = a.Numero
		}
	}
	return out
}

// publiable dit si un acte affiché va dans le dossier public ; sinon, pourquoi.
func publiable(a *store.Acte, remplaces map[string]string) (bool, string) {
	switch {
	case a.ArchiveLe != "":
		return false, "acte archivé (" + a.ArchiveMotif + ") : il n'est plus publié"
	case a.Statut != store.StatutAffiche || a.AfficheLe == "":
		return false, "l'acte n'est pas encore affiché"
	case AVenir(a, time.Now()):
		return false, "affiché à partir du " + dateFr(a.AfficheLe) + " : il sera publié ce jour-là, à l'ouverture d'Organ'act"
	case a.AfficheMode == ModeNotification && !a.PublierNotifie:
		return false, "acte notifié à l'intéressé : il n'est publié que si vous le demandez"
	}
	if par, ok := remplaces[a.Annee+"/"+a.Numero]; ok {
		return false, "annulé et remplacé par l'acte n° " + par
	}
	return true, ""
}

// dossierPublicActe renvoie le dossier d'un acte dans le dossier public :
// « <année>/<catégorie>/<n° - titre> », comme dans le dossier Actes.
func dossierPublicActe(a *store.Acte, categorie string) string {
	parts := strings.Split(a.Dossier, "/")
	if len(parts) >= 3 {
		return strings.Join(parts[len(parts)-3:], "/")
	}
	if categorie == "" {
		categorie = classement.ARanger
	}
	return path.Join(a.Annee, nomSur(categorie), nomSur(numeroDossier(a.Numero)+" - "+a.Objet))
}

// copiesParSource regroupe les copies (signées, versions PDF) d'un acte par
// document d'origine, dans l'ordre des documents.
func copiesParSource(docs []store.Document) map[int64][]store.Document {
	out := map[int64][]store.Document{}
	for _, d := range docs {
		if d.Role == store.RoleDerive {
			if s := sourceDe(d); s != 0 {
				out[s] = append(out[s], d)
			}
		}
	}
	return out
}

// versionPubliee renvoie la version la plus récente d'un document : sa
// dernière copie (signée, version PDF), en suivant les copies de copies.
func versionPubliee(d store.Document, copies map[int64][]store.Document) store.Document {
	for range 10 {
		c := copies[d.ID]
		if len(c) == 0 {
			break
		}
		d = c[len(c)-1]
	}
	return d
}

// versions renvoie un document suivi de toutes ses copies (copies de
// copies comprises).
func versions(d store.Document, copies map[int64][]store.Document) []store.Document {
	out := []store.Document{d}
	vu := map[int64]bool{d.ID: true}
	for i := 0; i < len(out) && len(out) < 50; i++ {
		for _, c := range copies[out[i].ID] {
			if !vu[c.ID] {
				vu[c.ID] = true
				out = append(out, c)
			}
		}
	}
	return out
}

// planPublication calcule le contenu attendu du dossier public.
func (g *GED) planPublication(etab *store.Etablissement) ([]fichierPublic, int, error) {
	q := g.st.DB()
	actes, err := store.ActesAffiches(q, etab.UAI)
	if err != nil {
		return nil, 0, err
	}
	cats := map[int64]string{}
	if cs, err := store.Categories(q); err == nil {
		for _, c := range cs {
			cats[c.ID] = c.Nom
		}
	}
	remplaces := actesRemplaces(actes)
	var plan []fichierPublic
	pris := map[string]bool{}
	ajouter := func(f fichierPublic) {
		// Deux documents du même nom : suffixe « (2) », « (3) »…
		ext := path.Ext(f.rel)
		base := strings.TrimSuffix(f.rel, ext)
		for i := 2; pris[strings.ToLower(f.rel)]; i++ {
			f.rel = fmt.Sprintf("%s (%d)%s", base, i, ext)
		}
		pris[strings.ToLower(f.rel)] = true
		plan = append(plan, f)
	}

	var publies []*store.Acte
	piecesParActe := map[int64]int{}
	for _, a := range actes {
		if ok, _ := publiable(a, remplaces); !ok {
			continue
		}
		docs, err := store.DocumentsActe(q, a.ID)
		if err != nil {
			return nil, 0, err
		}
		copies := copiesParSource(docs)
		parID := map[int64]store.Document{}
		for _, d := range docs {
			parID[d.ID] = d
		}
		dossier := dossierPublicActe(a, cats[a.CategorieID])
		titre := path.Base(dossier)
		n := 0
		publier := func(v store.Document, nom string) {
			ajouter(fichierPublic{
				rel:    path.Join(dossier, nom+strings.ToLower(path.Ext(v.Chemin))),
				source: v.SHA256,
				src:    filepath.Join(g.root, filepath.FromSlash(v.Chemin)),
			})
			n++
		}
		for _, d := range docs {
			switch d.Role {
			case store.RoleActe:
				// L'acte est publié dans sa version la plus récente (signée).
				publier(versionPubliee(d, copies), titre)
			case store.RolePieceJointe:
				// Chaque version cochée de la pièce est publiée.
				var choisies []store.Document
				for _, v := range versions(d, copies) {
					if v.Publique {
						choisies = append(choisies, v)
					}
				}
				if len(choisies) == 0 {
					continue
				}
				piecesParActe[a.ID]++
				base := fmt.Sprintf("%s - PJ %d - %s", numeroDossier(a.Numero), d.Ordre, nomSur(d.Libelle))
				for i, v := range choisies {
					nom := base
					if len(choisies) > 1 && v.ID != d.ID {
						// Plusieurs versions : « … (signé) », « … (PDF) ».
						if suffixe := strings.TrimSpace(strings.TrimPrefix(v.Libelle, d.Libelle)); suffixe != "" && suffixe != strings.TrimSpace(v.Libelle) {
							nom += " " + nomSur(suffixe)
						} else {
							nom += fmt.Sprintf(" (version %d)", i+1)
						}
					}
					publier(v, nom)
				}
			}
		}
		// PDF combiné : publié s'il ne contient que l'acte et des pièces
		// publiques ; il garde le même nom d'une génération à l'autre.
		for _, d := range docs {
			if d.Role == RoleCombine {
				if ok, _ := combinePubliable(d, parID); ok {
					publier(d, nomCombinePublic(a))
				}
			}
		}
		if n > 0 {
			publies = append(publies, a)
		}
	}

	// Registre des actes publiés, à la racine : régénéré seulement quand son
	// contenu change (l'empreinte porte sur le tableau, pas sur le PDF).
	tableau := pdfgen.Tableau{
		Titre:     "Actes publiés · " + etab.Nom,
		SousTitre: fmt.Sprintf("%d acte(s) ; les documents sont rangés par année, puis par catégorie", len(publies)),
		Colonnes:  []string{"N°", "Année", "Émetteur", "Objet", "Catégorie", "Affiché le", "PJ publiées"},
		Largeurs:  []float64{16, 22, 22, 112, 45, 26, 24},
	}
	sort.SliceStable(publies, func(i, j int) bool { return publies[i].Annee > publies[j].Annee })
	for _, a := range publies {
		objet := a.Objet
		if t := titreActe(a); t != "" && t != a.Objet {
			objet = t + " (" + a.Objet + ")"
		}
		if a.Remplace != "" {
			objet += " ; annule et remplace l'acte n° " + a.Remplace
		}
		affiche := ""
		if t, err := time.Parse("2006-01-02", a.AfficheLe); err == nil {
			affiche = t.Format("02/01/2006")
		}
		tableau.Lignes = append(tableau.Lignes, []string{a.Numero, a.Annee, a.Emetteur, objet, cats[a.CategorieID], affiche,
			fmt.Sprint(piecesParActe[a.ID])})
	}
	empreinte, _ := json.Marshal(tableau)
	sum := sha256.Sum256(empreinte)
	ajouter(fichierPublic{
		rel:     NomRegistrePublic,
		source:  "registre:" + hex.EncodeToString(sum[:]),
		generer: func() ([]byte, error) { return pdfgen.RegistrePDF(tableau) },
	})
	return plan, len(publies), nil
}

// Publier met le dossier public d'un établissement en accord avec les actes :
// ajoute ce qui manque, remplace ce qui a changé, retire ce qui n'a plus à y
// être. Renvoie nil si l'établissement n'a pas de dossier public.
func (g *GED) Publier(uai string) (*RapportPublication, error) {
	q := g.st.DB()
	etab, err := store.EtablissementParUAI(q, uai)
	if err != nil || etab == nil || etab.DossierPublic == "" {
		return nil, err
	}
	racine := etab.DossierPublic
	r := &RapportPublication{UAI: uai, Dossier: racine, Date: time.Now().Format("2006-01-02 15:04"), Problemes: []string{}}
	if info, err := os.Stat(racine); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("dossier public introuvable : %s (clé USB ou lecteur réseau absent ? dossier déplacé ?)", racine)
	}
	plan, nActes, err := g.planPublication(etab)
	if err != nil {
		return nil, err
	}
	r.Actes = nActes
	suivis, err := store.Publications(q, uai)
	if err != nil {
		return nil, err
	}

	attendus := map[string]bool{}
	for _, f := range plan {
		attendus[f.rel] = true
		abs := filepath.Join(racine, filepath.FromSlash(f.rel))
		suivi, connu := suivis[f.rel]
		info, errStat := os.Stat(abs)
		if connu && suivi.Source == f.source && errStat == nil && info.Size() == suivi.Taille {
			r.Fichiers++
			continue
		}
		if !connu && errStat == nil {
			r.Problemes = append(r.Problemes, f.rel+" : un fichier de ce nom, qu'Organ'act n'a pas placé, existe déjà ; il est laissé tel quel")
			continue
		}
		var data []byte
		if f.generer != nil {
			data, err = f.generer()
		} else {
			data, err = os.ReadFile(f.src)
		}
		if err == nil {
			err = ecrireAtomique(abs, data)
		}
		if err != nil {
			r.Problemes = append(r.Problemes, f.rel+" : "+err.Error())
			continue
		}
		sum := sha256.Sum256(data)
		if err := store.EnregistrerPublication(q, store.Publication{UAI: uai, Chemin: f.rel, Source: f.source,
			SHA256: hex.EncodeToString(sum[:]), Taille: int64(len(data))}); err != nil {
			return nil, err
		}
		r.Fichiers++
		if connu {
			r.MisAJour++
		} else {
			r.Ajoutes++
		}
	}

	// Fichiers placés autrefois qui n'ont plus à y être.
	for rel, suivi := range suivis {
		if attendus[rel] {
			continue
		}
		abs := filepath.Join(racine, filepath.FromSlash(rel))
		switch sha, err := empreinteFichier(abs); {
		case errors.Is(err, os.ErrNotExist):
		case err != nil:
			r.Problemes = append(r.Problemes, rel+" : "+err.Error())
			continue
		case sha != suivi.SHA256:
			r.Problemes = append(r.Problemes, rel+" : modifié hors d'Organ'act, il n'est pas retiré")
		default:
			if err := os.Remove(abs); err != nil {
				r.Problemes = append(r.Problemes, rel+" : "+err.Error())
				continue
			}
			r.Retires++
			supprimerDossiersVides(filepath.Dir(abs), racine)
		}
		if err := store.OublierPublication(q, uai, rel); err != nil {
			return nil, err
		}
	}

	if r.Ajoutes+r.MisAJour+r.Retires > 0 {
		_ = store.Journaliser(q, "publication", 0, fmt.Sprintf("dossier public de %s : %d ajouté(s), %d mis à jour, %d retiré(s)",
			etab.Nom, r.Ajoutes, r.MisAJour, r.Retires))
	}
	return r, nil
}

// StatutPublication dit si un acte figure dans le dossier public de son
// établissement.
func (g *GED) StatutPublication(acteID int64) (*PublicationActe, error) {
	q := g.st.DB()
	a, err := store.ActeParID(q, acteID)
	if err != nil || a == nil {
		return nil, errors.Join(errors.New("acte introuvable"), err)
	}
	etab, err := store.EtablissementParUAI(q, a.UAI)
	if err != nil {
		return nil, err
	}
	p := &PublicationActe{Active: etab != nil && etab.DossierPublic != ""}
	actes, err := store.ActesAffiches(q, a.UAI)
	if err != nil {
		return nil, err
	}
	p.Publie, p.Raison = publiable(a, actesRemplaces(actes))
	if docs, err := store.DocumentsActe(q, acteID); err == nil {
		parID := map[int64]store.Document{}
		for _, d := range docs {
			parID[d.ID] = d
		}
		for _, d := range docs {
			if d.Role == RoleCombine {
				p.Combine, p.CombineRaison = combinePubliable(d, parID)
				if p.Combine && !p.Publie {
					p.Combine, p.CombineRaison = false, "il sera publié avec l'acte"
				}
			}
		}
	}
	if p.Publie {
		categorie := ""
		if c, _ := store.CategorieParID(q, a.CategorieID); c != nil {
			categorie = c.Nom
		}
		p.Dossier = dossierPublicActe(a, categorie)
	}
	return p, nil
}

// ecrireAtomique écrit un fichier sans jamais laisser de version à moitié
// écrite : un fichier temporaire est renommé. Son nom (« ~….tmp ») fait
// partie de ceux que les clients de synchronisation ignorent.
func ecrireAtomique(dest string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp := filepath.Join(filepath.Dir(dest), "~organact-"+fmt.Sprint(time.Now().UnixNano())+".tmp")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, dest); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

func empreinteFichier(p string) (string, error) {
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

// ---------------------------------------------------------------------------
// Affiche et QR code

// AffichePublique produit l'affiche à QR code du dossier public (dossier
// Exports) et renvoie son chemin.
func (g *GED) AffichePublique(uai string) (string, error) {
	etab, err := g.etablissementAvecLien(uai)
	if err != nil {
		return "", err
	}
	dest, err := g.cheminExport(g.nomExportPublic("Affiche - actes en ligne", etab) + ".pdf")
	if err != nil {
		return "", err
	}
	return dest, pdfgen.EcrireAffiche(pdfgen.Affiche{Etablissement: etab.Nom, Academie: etab.Academie, Lien: etab.LienPublic}, dest)
}

// QRCodePublic enregistre le QR code du lien public en image PNG (dossier
// Exports), pour l'insérer dans un autre document, et renvoie son chemin.
func (g *GED) QRCodePublic(uai string) (string, error) {
	etab, err := g.etablissementAvecLien(uai)
	if err != nil {
		return "", err
	}
	png, err := pdfgen.QRCode(etab.LienPublic, 1200)
	if err != nil {
		return "", err
	}
	dest, err := g.cheminExport(g.nomExportPublic("QR code - actes en ligne", etab) + ".png")
	if err != nil {
		return "", err
	}
	return dest, ecrireAtomique(dest, png)
}

func (g *GED) etablissementAvecLien(uai string) (*store.Etablissement, error) {
	etab, err := store.EtablissementParUAI(g.st.DB(), uai)
	if err != nil || etab == nil {
		return nil, errors.Join(errors.New("établissement inconnu"), err)
	}
	if etab.LienPublic == "" {
		return nil, errors.New("collez d'abord le lien public dans Paramètres › Publication")
	}
	return etab, nil
}

// nomExportPublic ajoute l'UAI au nom quand il y a plusieurs établissements.
func (g *GED) nomExportPublic(base string, etab *store.Etablissement) string {
	if etabs, _ := store.Etablissements(g.st.DB()); len(etabs) > 1 {
		return base + " - " + etab.UAI
	}
	return base
}

// DefinirLienPublic enregistre l'adresse du partage public.
func (g *GED) DefinirLienPublic(uai, lien string) error {
	lien = strings.TrimSpace(lien)
	if lien != "" && !strings.HasPrefix(lien, "https://") && !strings.HasPrefix(lien, "http://") {
		return errors.New("le lien doit commencer par https://")
	}
	return store.DefinirLienPublic(g.st.DB(), uai, lien)
}

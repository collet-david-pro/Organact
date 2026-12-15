package ged

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"organact/internal/store"
)

// Rapprochement d'une pièce jointe reçue à part et des actes : plutôt que de
// compter les mots communs (un texte long ressemble à tout), Organ'act
// cherche des caractéristiques communes :
//   - même dossier d'origine que l'acte (import d'un dossier) ;
//   - numéro de l'acte cité dans la pièce ;
//   - même montant, même date ;
//   - même nom propre ou mot rare (entreprise, destination, association…),
//     présent dans l'objet ou la délibération de l'acte ;
//   - même catégorie (règles de classement appliquées à la pièce).
// Une caractéristique partagée avec beaucoup d'actes pèse peu, et ne compte
// pas comme « indice sûr ». Un acte de la même catégorie est proposé dès un
// indice sûr ; un acte d'une autre catégorie à partir de deux, et il est
// signalé. Les mots ordinaires ne font que départager.

// indicesTexte regroupe ce qu'on lit dans un texte pour le rapprocher.
type indicesTexte struct {
	numeros  map[string]bool   // « 12 », « 2025-2026/12 »
	montants map[string]string // « 1250.00 » → « 1 250,00 € »
	dates    map[string]string // « 2026-11-12 » → « 12/11/2026 »
	mots     map[string]string // mot simplifié → forme d'origine
	// propres : mots écrits avec une majuscule en milieu de phrase (noms
	// propres, sigles), pas en début de ligne ou de phrase.
	propres map[string]bool
}

var (
	reMontant = regexp.MustCompile(`(?i)(\d{1,3}(?:[ \x{00A0}\x{202F}.]\d{3})+(?:,\d{1,2})?|\d+(?:,\d{1,2})?)\s*(?:€|euros?\b|eur\b)`)
	reDate    = regexp.MustCompile(`\b(\d{1,2})[/.](\d{1,2})[/.](\d{4})\b`)
	reDateFr  = regexp.MustCompile(`(?i)\b(1er|\d{1,2})\s+(janvier|f[ée]vrier|mars|avril|mai|juin|juillet|ao[uû]t|septembre|octobre|novembre|d[ée]cembre)\s+(\d{4})\b`)
	reNumero  = regexp.MustCompile(`(?i)\b(?:actes?|d[ée]lib[ée]rations?|d[ée]cisions?)\s*(?:n\s*[°o]\.?|num[ée]ro|n°)?\s*:?\s*(\d{1,3}(?:-\d{1,2})?)\b`)
	reEnreg   = regexp.MustCompile(`(?i)enregistrement\s*:?\s*(\d{1,3}(?:-\d{1,2})?)\b`)
	reDemact  = regexp.MustCompile(`\b(\d{4}-\d{4})_(\d{1,3}(?:-\d{1,2})?)_[0-9A-Za-z]{8}\b`)
	reMot     = regexp.MustCompile(`[\p{L}][\p{L}-]*[\p{L}]`)
)

var moisFr = map[string]int{"janvier": 1, "fevrier": 2, "mars": 3, "avril": 4, "mai": 5, "juin": 6, "juillet": 7,
	"aout": 8, "septembre": 9, "octobre": 10, "novembre": 11, "decembre": 12}

func extraireIndices(texte string) indicesTexte {
	ind := indicesTexte{numeros: map[string]bool{}, montants: map[string]string{}, dates: map[string]string{}, mots: map[string]string{}, propres: map[string]bool{}}
	for _, m := range reMontant.FindAllStringSubmatch(texte, -1) {
		brut := strings.NewReplacer(" ", "", " ", "", " ", "", ".", "").Replace(m[1])
		v, err := strconv.ParseFloat(strings.Replace(brut, ",", ".", 1), 64)
		if err != nil || v < 10 {
			continue
		}
		ind.montants[fmt.Sprintf("%.2f", v)] = montantFr(v)
	}
	ajouterDate := func(j, mo, a int) {
		t := time.Date(a, time.Month(mo), j, 0, 0, 0, 0, time.UTC)
		if a < 1990 || a > 2100 || t.Day() != j || int(t.Month()) != mo {
			return
		}
		ind.dates[t.Format(iso)] = t.Format("02/01/2006")
	}
	for _, m := range reDate.FindAllStringSubmatch(texte, -1) {
		j, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		a, _ := strconv.Atoi(m[3])
		ajouterDate(j, mo, a)
	}
	for _, m := range reDateFr.FindAllStringSubmatch(texte, -1) {
		j := 1
		if !strings.EqualFold(m[1], "1er") {
			j, _ = strconv.Atoi(m[1])
		}
		a, _ := strconv.Atoi(m[3])
		ajouterDate(j, moisFr[sansAccent(strings.ToLower(m[2]))], a)
	}
	for _, re := range []*regexp.Regexp{reNumero, reEnreg} {
		for _, m := range re.FindAllStringSubmatch(texte, -1) {
			ind.numeros[m[1]] = true
		}
	}
	for _, m := range reDemact.FindAllStringSubmatch(texte, -1) {
		ind.numeros[m[2]] = true
		ind.numeros[m[1]+"/"+m[2]] = true
	}
	for _, loc := range reMot.FindAllStringIndex(texte, -1) {
		w := texte[loc[0]:loc[1]]
		k := sansAccent(strings.ToLower(w))
		if len([]rune(k)) < 4 || motsVides[k] || motsCourants[k] {
			continue
		}
		if _, ok := ind.mots[k]; !ok {
			ind.mots[k] = w
		}
		// Sigle (« EAFC », « OFAJ ») où qu'il soit, ou majuscule en milieu de phrase.
		if r := []rune(w); unicode.IsUpper(r[0]) && (sigle(w) || !debutDePhrase(texte[:loc[0]])) {
			ind.propres[k] = true
		}
	}
	return ind
}

// montantFr écrit 1250 en « 1 250 € » (centimes s'il y en a).
func montantFr(v float64) string {
	entier := int64(v)
	s := strconv.FormatInt(entier, 10)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteRune(' ')
		}
		b.WriteRune(r)
	}
	if c := int64(math.Round((v - float64(entier)) * 100)); c > 0 {
		fmt.Fprintf(&b, ",%02d", c)
	}
	return b.String() + " €"
}

// PieceARapprocher décrit une pièce jointe à rapprocher des actes.
type PieceARapprocher struct {
	Texte string
	Nom   string // nom du fichier
	// ActesDossier : actes rangés dans le même dossier d'origine que la pièce.
	ActesDossier []int64
}

// candidat est un acte susceptible de recevoir la pièce, avec ses indices.
type candidat struct {
	r         ActeACompleter
	categorie string
	desc      indicesTexte // objet, délibération, champs, titre
	complet   indicesTexte // desc + texte du PDF de l'acte
	dossier   bool
}

// caracteristique est un point commun entre la pièce et un acte.
type caracteristique struct {
	libelle string
	poids   float64
	sur     bool   // indice sûr : partagé avec peu d'actes
	sorte   string // dossier, numéro, montant, date, nom : les indices sûrs se comptent par sorte
}

// Seuils du rapprochement.
const (
	// partageMax : au-delà, une caractéristique commune à plusieurs actes
	// n'est plus un indice sûr.
	partageMax                                                                   = 3
	poidsDossier, poidsNumero, poidsMontant, poidsDate, poidsNom, poidsCategorie = 5.0, 6.0, 3.0, 1.5, 2.0, 2.0
)

// candidats renvoie les actes à compléter, plus ceux du même dossier
// d'origine que la pièce, avec leurs indices.
func (g *GED) candidats(dossier []int64) ([]*candidat, error) {
	base, err := g.ActesACompleter()
	if err != nil {
		return nil, err
	}
	q := g.st.DB()
	vus := map[int64]bool{}
	for _, r := range base {
		vus[r.ID] = true
	}
	for _, id := range dossier {
		if vus[id] {
			continue
		}
		a, err := store.ActeParID(q, id)
		if err != nil || a == nil || a.ArchiveLe != "" {
			continue
		}
		vus[id] = true
		base = append(base, ActeACompleter{ID: a.ID, Numero: a.Numero, Annee: a.Annee, Objet: a.Objet, Titre: titreActe(a), MotsCommuns: []string{}})
	}
	cats := map[int64]string{}
	if cs, err := store.Categories(q); err == nil {
		for _, c := range cs {
			cats[c.ID] = c.Nom
		}
	}
	dans := map[int64]bool{}
	for _, id := range dossier {
		dans[id] = true
	}
	out := make([]*candidat, 0, len(base))
	for _, r := range base {
		a, err := store.ActeParID(q, r.ID)
		if err != nil || a == nil {
			continue
		}
		desc := a.Objet + "\n" + titreActe(a) + "\n" + a.Deliberation + "\n" + valeursDetails(a.Details)
		complet := desc
		if docs, err := store.DocumentsActe(q, a.ID); err == nil {
			for _, d := range docs {
				if d.Role == store.RoleActe {
					if t, err := store.TexteDocument(q, d.ID); err == nil {
						complet += "\n" + t
					}
				}
			}
		}
		c := &candidat{r: r, categorie: cats[a.CategorieID], desc: extraireIndices(desc), complet: extraireIndices(complet), dossier: dans[a.ID]}
		if s := dateSeance(q, a); s != "" {
			c.complet.dates[s] = dateFr(s)
		}
		c.r.Categorie = c.categorie
		out = append(out, c)
	}
	return out, nil
}

// ProposerActes classe les actes à compléter selon leur ressemblance avec
// le texte d'un fichier et son nom, du plus probable au moins probable.
func (g *GED) ProposerActes(texte, nomFichier string, limite int) ([]ActeACompleter, error) {
	return g.Proposer(PieceARapprocher{Texte: texte, Nom: nomFichier}, limite)
}

// Proposer rapproche une pièce des actes (voir le début du fichier).
func (g *GED) Proposer(p PieceARapprocher, limite int) ([]ActeACompleter, error) {
	cands, err := g.candidats(p.ActesDossier)
	if err != nil || len(cands) == 0 {
		return []ActeACompleter{}, err
	}
	titre := strings.TrimSuffix(p.Nom, pathExt(p.Nom))
	debut := p.Texte
	if r := []rune(debut); len(r) > 300 {
		debut = string(r[:300])
	}
	catPiece := g.Classement().ClasserTexte(titre+"\n"+debut, p.Texte).Categorie
	piece := extraireIndices(strings.ReplaceAll(titre, "_", " ") + "\n" + p.Texte)
	for _, m := range reDemact.FindAllStringSubmatch(p.Nom, -1) {
		piece.numeros[m[2]], piece.numeros[m[1]+"/"+m[2]] = true, true
	}

	// Fréquence de chaque caractéristique parmi les actes candidats.
	df := map[string]int{}
	for _, c := range cands {
		for k := range c.complet.montants {
			df["m:"+k]++
		}
		for k := range c.complet.dates {
			df["d:"+k]++
		}
		for k := range c.complet.mots {
			df["w:"+k]++
		}
		df["n:"+c.r.Numero]++
	}
	n := float64(len(cands))
	rarete := func(cle string) float64 { // 1 pour un seul acte, vers 0 pour tous
		if n <= 1 {
			return 1
		}
		return math.Log(1+n/float64(max(df[cle], 1))) / math.Log(1+n)
	}

	var out []ActeACompleter
	for _, c := range cands {
		var cs []caracteristique
		if c.dossier {
			cs = append(cs, caracteristique{"même dossier que l'acte", poidsDossier, true, "dossier"})
		}
		switch {
		case piece.numeros[c.r.Annee+"/"+c.r.Numero]:
			cs = append(cs, caracteristique{"acte n° " + c.r.Numero + " de " + c.r.Annee + " cité", poidsNumero, true, "numero"})
		case piece.numeros[c.r.Numero]:
			cs = append(cs, caracteristique{"acte n° " + c.r.Numero + " cité", poidsNumero / 2, df["n:"+c.r.Numero] <= 1, "numero"})
		}
		cs = append(cs, communs(piece.montants, c.complet.montants, "m:", "montant ", poidsMontant, 2, df, rarete)...)
		cs = append(cs, communs(piece.dates, c.complet.dates, "d:", "date ", poidsDate, 2, df, rarete)...)
		// Noms propres et mots rares : présents dans l'objet ou la délibération.
		var noms []caracteristique
		for k := range piece.mots {
			if orig, ok := c.desc.mots[k]; ok && df["w:"+k] <= partageMax && motDistinctif(c.desc.propres[k], orig) {
				noms = append(noms, caracteristique{"« " + orig + " »", poidsNom * rarete("w:"+k), true, "nom"})
			}
		}
		sort.Slice(noms, func(i, j int) bool {
			if noms[i].poids != noms[j].poids {
				return noms[i].poids > noms[j].poids
			}
			return noms[i].libelle < noms[j].libelle
		})
		cs = append(cs, noms[:min(len(noms), 3)]...)

		// Plusieurs mots d'une même expression (« association des parents
		// d'élèves ») ne font qu'un indice : on compte les sortes d'indices.
		sortes := map[string]bool{}
		for _, x := range cs {
			if x.sur {
				sortes[x.sorte] = true
			}
		}
		surs := len(sortes)
		memeCat := catPiece != "" && catPiece == c.categorie
		autre := catPiece != "" && !memeCat
		switch {
		case surs == 0, autre && surs < 2:
			continue
		}
		if memeCat {
			cs = append(cs, caracteristique{"même catégorie (" + c.categorie + ")", poidsCategorie, false, "categorie"})
		}

		// Mots ordinaires : départagent, sans jamais suffire.
		var communsOrd []string
		var sOrd, sTot float64
		for k := range piece.mots {
			r := rarete("w:" + k)
			sTot += r
			if _, ok := c.complet.mots[k]; ok {
				sOrd += r
				communsOrd = append(communsOrd, k)
			}
		}
		r := c.r
		for _, x := range cs {
			r.Score += x.poids
			r.Raisons = append(r.Raisons, x.libelle)
		}
		if sTot > 0 {
			r.Score += sOrd / sTot
		}
		sort.Slice(communsOrd, func(i, j int) bool {
			ri, rj := rarete("w:"+communsOrd[i]), rarete("w:"+communsOrd[j])
			if ri != rj {
				return ri > rj
			}
			return communsOrd[i] < communsOrd[j]
		})
		r.MotsCommuns = communsOrd[:min(len(communsOrd), 6)]
		r.AutreCategorie = autre
		out = append(out, r)
	}
	sort.SliceStable(out, func(x, y int) bool { return out[x].Score > out[y].Score })
	if limite > 0 && len(out) > limite {
		out = out[:limite]
	}
	if out == nil {
		out = []ActeACompleter{}
	}
	return out, nil
}

// motDistinctif écarte les mots courants d'une ressemblance par « nom » :
// le mot doit être écrit avec une majuscule en milieu de phrase (nom propre,
// sigle) dans l'objet ou la délibération de l'acte, ou être long
// (« photocopieurs », « linguistique »). La majuscule d'un mot de la pièce
// ne compte pas : elle peut venir d'un titre en capitales.
func motDistinctif(propre bool, dansActe string) bool {
	return propre || len([]rune(dansActe)) >= 7
}

// sigle reconnaît un mot court tout en capitales (« EAFC », « UGAP »).
func sigle(w string) bool {
	n := 0
	for _, r := range w {
		if !unicode.IsUpper(r) {
			return false
		}
		n++
	}
	return n >= 2 && n <= 6
}

// debutDePhrase dit si un mot précédé de ce texte commence une ligne ou une
// phrase (sa majuscule ne dit alors rien).
func debutDePhrase(avant string) bool {
	t := strings.TrimRight(avant, " \t\u00a0")
	if t == "" || strings.HasSuffix(avant, "\n") || strings.HasSuffix(t, "\n") {
		return true
	}
	switch t[len(t)-1] {
	case '.', '!', '?', ':', ';', '\n', '\r', '-', '(', '"', '«', ')':
		return true
	}
	return strings.HasSuffix(t, "«") || strings.HasSuffix(t, "•")
}

// motsCourants : mots trop généraux pour désigner un acte, en plus des mots
// vides du rapprochement par mots.
var motsCourants = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`montant montants total totale totaux prix pris prendre produits produit classe classes
		departement departemental departementale participation participations financier financiers financiere financieres
		bilan bilans euros eleve eleves annee annees mois jours semaine cours service services commune communes dossier dossiers
		demande demandes objet objets present presente presentes suivant suivante suivants ensemble cadre charge charges
		comme aussi ainsi avoir faire etre peut doit sera seront leurs notre votre selon apres avant pendant depuis durant
		chaque autre autres meme memes tres plus moins page pages date dates numero total sous-total madame monsieur
		college lycee etablissement etablissements academie conseil administration administratif administrative`) {
		motsCourants[w] = true
	}
}

// communs renvoie les valeurs (montants, dates) communes à la pièce et à
// l'acte, les plus rares d'abord (au plus n).
func communs(piece, acte map[string]string, prefixe, libelle string, poids float64, n int, df map[string]int, rarete func(string) float64) []caracteristique {
	var out []caracteristique
	for k, v := range piece {
		if _, ok := acte[k]; ok {
			out = append(out, caracteristique{libelle + v, poids * rarete(prefixe+k), df[prefixe+k] <= partageMax, strings.TrimSpace(libelle)})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].poids != out[j].poids {
			return out[i].poids > out[j].poids
		}
		return out[i].libelle < out[j].libelle
	})
	return out[:min(len(out), n)]
}

func pathExt(nom string) string {
	i := strings.LastIndexByte(nom, '.')
	if i < 0 || strings.ContainsAny(nom[i:], `/\`) {
		return ""
	}
	return nom[i:]
}

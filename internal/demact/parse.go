package demact

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Parse reconnaît un document Dém'Act à partir des lignes de son texte et,
// facultativement, du nom du fichier (chaîne vide si inconnu).
//
// Le texte fait foi : le nom du fichier ne sert qu'à compléter ce que le texte
// ne dit pas (autorité d'un accusé de réception, date d'un bordereau) et à
// signaler les incohérences. Un document non reconnu renvoie Kind vide, sans
// erreur : c'est simplement une pièce de la GED.
func Parse(lines []string, fileName string) *Document {
	lines = normalizeLines(lines)
	doc := &Document{Texte: strings.Join(lines, "\n")}
	fn, fnOK := ParseFileName(fileName)

	switch {
	case findActeHeader(lines) >= 0:
		doc.Kind = KindActe
		doc.Acte = parseActe(lines, doc)
		doc.Ref = doc.Acte.Ref
	case hasLinePrefix(lines, "récépissé de transmission"):
		doc.Kind = KindRecepisse
		doc.Recepisse = parseTransmission(lines, doc)
		doc.Ref = doc.Recepisse.Ref
	case hasLinePrefix(lines, "accusé de réception d'un acte"):
		doc.Kind = KindAccuse
		doc.Accuse = parseAccuse(lines, doc, fn)
		doc.Ref = doc.Accuse.Ref
	case hasLinePrefix(lines, "bordereau d'instruction"):
		doc.Kind = KindBordereau
		doc.Bordereau = parseBordereau(lines, doc, fn)
		doc.Ref = doc.Bordereau.Ref
	default:
		return doc
	}

	if fnOK {
		checkFileName(doc, fn)
	}
	return doc
}

// checkFileName complète la référence par le nom du fichier et signale les
// écarts entre les deux.
func checkFileName(doc *Document, fn FileName) {
	if fn.Kind != doc.Kind {
		doc.alert("le nom du fichier évoque un autre type de document (%s)", fn.Kind)
	}
	r := &doc.Ref
	fill := func(dst *string, src, label string) {
		switch {
		case *dst == "":
			*dst = src
		case src != "" && *dst != src:
			doc.alert("%s différent entre le texte (%s) et le nom du fichier (%s)", label, *dst, src)
		}
	}
	fill(&r.AnneeScolaire, fn.Ref.AnneeScolaire, "année scolaire")
	fill(&r.Numero, fn.Ref.Numero, "numéro d'enregistrement")
	fill(&r.UAI, fn.Ref.UAI, "UAI")
	switch {
	case doc.Acte != nil:
		doc.Acte.Ref = *r
	case doc.Recepisse != nil:
		doc.Recepisse.Ref = *r
	case doc.Accuse != nil:
		doc.Accuse.Ref = *r
	case doc.Bordereau != nil:
		doc.Bordereau.Ref = *r
	}
}

func (d *Document) alert(format string, args ...any) {
	d.Alertes = append(d.Alertes, fmt.Sprintf(format, args...))
}

// ---------------------------------------------------------------------------
// Normalisation et petits outils

var (
	reSpaces  = regexp.MustCompile(`[ \t\x{00A0}\x{202F}]+`)
	quoteRepl = strings.NewReplacer("’", "'", "‘", "'", "`", "'")
	keyRepl   = strings.NewReplacer(
		"é", "e", "è", "e", "ê", "e", "ë", "e", "É", "e", "È", "e",
		"à", "a", "â", "a", "À", "a", "î", "i", "ï", "i", "ô", "o", "Ô", "o",
		"û", "u", "ù", "u", "ç", "c", "Ç", "c",
	)
	reKV  = regexp.MustCompile(`^([^:]{1,80}?)\s*:\s*(.*)$`)
	reUAI = regexp.MustCompile(`^\d{7}[A-Z]$`)
)

func normalizeLines(in []string) []string {
	out := make([]string, 0, len(in))
	for _, l := range in {
		l = strings.TrimSpace(reSpaces.ReplaceAllString(quoteRepl.Replace(l), " "))
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

// normKey simplifie un libellé pour la comparaison : minuscules, sans accents.
func normKey(s string) string {
	return keyRepl.Replace(strings.ToLower(strings.TrimSpace(s)))
}

func hasLinePrefix(lines []string, prefix string) bool {
	p := normKey(prefix)
	for _, l := range lines {
		if strings.HasPrefix(normKey(l), p) {
			return true
		}
	}
	return false
}

// splitKV découpe une ligne « libellé : valeur ».
func splitKV(line string) (key, value string, ok bool) {
	m := reKV.FindStringSubmatch(line)
	if m == nil {
		return "", "", false
	}
	return normKey(m[1]), strings.TrimSpace(m[2]), true
}

func isFooter(line string) bool {
	return strings.HasPrefix(normKey(line), "ce document est au format electronique")
}

func atoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return n
}

// parseDate lit « 09/04/2026 » ou « 2026-04-09 17:12:43 ».
func parseDate(s string) time.Time {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"02/01/2006", "2006-01-02 15:04:05", "2006-01-02", "02/01/2006 15:04:05"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

func parseEmetteur(s string) Emetteur {
	k := normKey(s)
	switch {
	case strings.Contains(k, "conseil d'administration"):
		return EmetteurCA
	case strings.Contains(k, "commission permanente"):
		return EmetteurCP
	case strings.Contains(k, "chef d'etablissement"):
		return EmetteurCE
	}
	return ""
}

// autoriteFromName devine le type d'autorité à partir de son nom.
func autoriteFromName(s string) Autorite {
	k := normKey(s)
	switch {
	case strings.Contains(k, "rectorat"), strings.Contains(k, "dsden"), strings.Contains(k, "academi"):
		return AutoriteEN
	case strings.Contains(k, "conseil"), strings.Contains(k, "region"), strings.Contains(k, "metropole"),
		strings.Contains(k, "departement"), strings.Contains(k, "collectivite"):
		return AutoriteCT
	}
	return ""
}

// ---------------------------------------------------------------------------
// Actes

var (
	reActeHeader = regexp.MustCompile(`^(?:ACTE|AVIS)( NON)? TRANSMISSIBLE (?:DU|DE LA) (.+)$`)
	reRemplace   = regexp.MustCompile(`(?i)annule et remplace l'acte n°\s*([\d-]+)`)
	// Case « Non » absente dans certains modèles : « [X] Oui Nombre: 1 ».
	rePJ = regexp.MustCompile(`(?:\[\s*X?\s*\]\s*(?:Oui|Non)\s*)+Nombre\s*:\s*(\d+)`)
)

func findActeHeader(lines []string) int {
	for i, l := range lines {
		if reActeHeader.MatchString(strings.ToUpper(l)) {
			return i
		}
	}
	return -1
}

func parseActe(lines []string, doc *Document) *Acte {
	a := &Acte{PiecesJointes: -1, Champs: map[string]string{}}
	h := findActeHeader(lines)

	// En-tête de l'établissement : UAI, académie, nom, adresse, téléphone.
	for i := range h {
		l := lines[i]
		switch {
		case reUAI.MatchString(l) && a.Etablissement.UAI == "":
			a.Etablissement.UAI = l
		case strings.HasPrefix(normKey(l), "academie"):
			a.Etablissement.Academie = l
		case strings.HasPrefix(normKey(l), "tel"):
		case a.Etablissement.Academie != "" && a.Etablissement.Nom == "":
			a.Etablissement.Nom = l
		case a.Etablissement.Nom != "":
			a.Etablissement.Adresse = append(a.Etablissement.Adresse, l)
		}
	}
	a.UAI = a.Etablissement.UAI

	m := reActeHeader.FindStringSubmatch(strings.ToUpper(lines[h]))
	a.Categorie = CategorieTR
	if m[1] != "" {
		a.Categorie = CategorieNTR
	}
	a.Emetteur = parseEmetteur(m[2])
	if a.Emetteur == "" {
		doc.alert("émetteur non reconnu : %q", m[2])
	}

	seance := &Seance{}
	hasSeance := false
	vote := &Vote{}
	inVote := false
	var delib []string
	inDelib := false

	for i := h + 1; i < len(lines); i++ {
		l := lines[i]
		if isFooter(l) {
			break
		}
		k := normKey(l)
		if k == "competence exclusive" {
			a.CompetenceExclusive = true
			continue
		}
		if mm := reRemplace.FindStringSubmatch(l); mm != nil {
			a.Remplace = mm[1]
			continue
		}
		if mm := rePJ.FindStringSubmatch(l); mm != nil {
			a.PiecesJointes = atoi(mm[1])
			continue
		}
		if strings.HasPrefix(k, "resultats du vote") {
			inDelib, inVote = false, true
			continue
		}
		key, val, isKV := splitKV(l)
		if strings.HasPrefix(k, "libelle de la deliberation") {
			inDelib = true
			if val != "" {
				delib = append(delib, val)
			}
			continue
		}
		if inDelib {
			delib = append(delib, l)
			continue
		}
		if !isKV {
			continue
		}
		if inVote {
			switch key {
			case "suffrages exprimes":
				vote.Exprimes = atoi(val)
			case "pour":
				vote.Pour = atoi(val)
			case "contre":
				vote.Contre = atoi(val)
			case "abstentions":
				vote.Abstentions = atoi(val)
			case "blancs":
				vote.Blancs = atoi(val)
			case "nuls":
				vote.Nuls = atoi(val)
			}
			continue
		}
		switch {
		case key == "objet":
			a.Objet = val
		case key == "numero d'enregistrement":
			a.Numero = val
		case key == "annee scolaire":
			a.AnneeScolaire = val
		case key == "numero de seance":
			seance.Numero, hasSeance = atoi(val), true
		case strings.HasPrefix(key, "nombre de membres"):
			seance.Membres, hasSeance = atoi(val), true
		case key == "quorum":
			seance.Quorum = atoi(val)
		case key == "nombre de presents":
			seance.Presents = atoi(val)
		case strings.HasPrefix(key, "convoque"):
			seance.ConvoqueLe, hasSeance = parseDate(val), true
		case strings.HasPrefix(key, "reuni"):
			seance.ReunieLe, hasSeance = parseDate(val), true
		case key == "sous la presidence de":
			seance.Presidence = val
		case val != "":
			a.Champs[strings.TrimSpace(strings.SplitN(l, ":", 2)[0])] = val
		}
	}

	if hasSeance {
		a.Seance = seance
	}
	if inVote {
		a.Vote = vote
	}
	a.Deliberation = strings.Join(delib, "\n")

	if a.Numero == "" {
		doc.alert("numéro d'enregistrement introuvable dans le texte")
	}
	if a.AnneeScolaire == "" {
		doc.alert("année scolaire introuvable dans le texte")
	}
	if a.Objet == "" {
		doc.alert("objet introuvable dans le texte")
	}
	if a.PiecesJointes < 0 {
		doc.alert("nombre de pièces jointes introuvable")
	}
	if (a.Emetteur == EmetteurCA || a.Emetteur == EmetteurCP) && a.Seance == nil {
		doc.alert("acte du %s sans séance", a.Emetteur)
	}
	if a.Remplace != "" && !strings.HasPrefix(a.Numero, a.Remplace+"-") {
		doc.alert("acte rectificatif n° %s qui remplace l'acte n° %s : numérotation inattendue", a.Numero, a.Remplace)
	}
	return a
}

// ---------------------------------------------------------------------------
// Récépissés et accusés de réception

func parseTransmission(lines []string, doc *Document) *Transmission {
	t := &Transmission{}
	inDest := false
	for _, l := range lines {
		if isFooter(l) {
			break
		}
		key, val, ok := splitKV(l)
		if inDest && !ok {
			t.Destinataires = append(t.Destinataires, l)
			continue
		}
		if !ok {
			continue
		}
		inDest = false
		switch key {
		case "annee scolaire":
			t.AnneeScolaire = val
		case "n° acte":
			t.Numero = val
		case "objet":
			t.Objet = val
		case "n° eple":
			t.UAI = val
		case "emetteur":
			t.Emetteur = parseEmetteur(val)
		case "etablissement":
			t.Etablissement = val
		case "date de validation":
			t.DateValidation = parseDate(val)
		case "signataire":
			t.Signataire = val
		case "date de transmission":
			t.DateTransmission = parseDate(val)
		case "transmetteur":
			t.Transmetteur = val
		case "destinataire(s)", "destinataire":
			inDest = true
			if val != "" {
				t.Destinataires = append(t.Destinataires, val)
			}
		}
	}
	if t.Numero == "" || t.AnneeScolaire == "" || t.UAI == "" {
		doc.alert("référence de l'acte incomplète dans le texte")
	}
	return t
}

func parseAccuse(lines []string, doc *Document, fn FileName) *Accuse {
	a := &Accuse{Transmission: *parseTransmission(lines, doc)}
	for _, l := range lines {
		key, val, ok := splitKV(l)
		if !ok {
			continue
		}
		switch {
		case key == "identifiant":
			a.Identifiant = val
		case strings.HasPrefix(key, "date de reception"):
			a.DateReception = parseDate(val)
		}
	}
	a.Autorite = fn.Autorite
	if a.Autorite == "" && len(a.Destinataires) > 0 {
		a.Autorite = autoriteFromName(a.Destinataires[0])
	}
	return a
}

// ---------------------------------------------------------------------------
// Bordereaux d'instruction

var reObservation = regexp.MustCompile(`(?i)^observation n°\s*\d+\s*:\s*(.*)$`)

func parseBordereau(lines []string, doc *Document, fn FileName) *Bordereau {
	b := &Bordereau{Autorite: fn.Autorite, DateInstruction: fn.Horodate}
	header := -1
	for i, l := range lines {
		if strings.HasPrefix(normKey(l), "bordereau d'instruction") {
			header = i
			break
		}
	}
	// En-tête de l'autorité : la ligne qui suit « ACADEMIE … ».
	for i := 0; i < header; i++ {
		if strings.HasPrefix(normKey(lines[i]), "academie") && i+1 < header {
			b.AutoriteNom = lines[i+1]
			break
		}
	}
	if b.Autorite == "" {
		b.Autorite = autoriteFromName(b.AutoriteNom)
	}

	inObs := false
	for i := header + 1; i < len(lines); i++ {
		l := lines[i]
		if isFooter(l) || normKey(l) == "signature numerique" {
			break
		}
		if inObs {
			if m := reObservation.FindStringSubmatch(l); m != nil {
				b.Observations = append(b.Observations, m[1])
			} else if n := len(b.Observations); n > 0 {
				b.Observations[n-1] += " " + l
			} else {
				b.Observations = append(b.Observations, l)
			}
			continue
		}
		key, val, ok := splitKV(l)
		if !ok {
			continue
		}
		switch key {
		case "objet de l'acte":
			b.Objet = val
		case "etablissement emetteur de l'acte":
			if j := strings.LastIndex(val, "-"); j >= 0 && reUAI.MatchString(val[j+1:]) {
				b.UAI = val[j+1:]
			}
		case "numero de seance":
			b.NumeroSeance = atoi(val)
		case "numero d'enregistrement de l'acte":
			b.Numero = val
		case "annee scolaire":
			b.AnneeScolaire = val
		case "decision":
			b.Decision = val
		case "commentaire":
			b.Commentaire = val
		case "piece(s) jointe(s)":
			b.PiecesJointes = normKey(val) == "oui"
		case "observations":
			inObs = true
			if val != "" {
				b.Observations = append(b.Observations, val)
			}
		}
	}
	if b.Decision == "" {
		doc.alert("décision introuvable dans le bordereau")
	}
	if b.Numero == "" || b.AnneeScolaire == "" || b.UAI == "" {
		doc.alert("référence de l'acte incomplète dans le bordereau")
	}
	return b
}

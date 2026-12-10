// Package ocr reconnaît le texte des documents scannés (PDF sans texte,
// images) avec le moteur de reconnaissance intégré à Windows 10 et 11
// (Windows.Media.Ocr) : rien n'est installé ni téléchargé, aucun accès réseau.
// Le texte reconnu sert à la recherche ; le document n'est jamais modifié.
//
// La reconnaissance tourne dans un processus séparé : l'exécutable d'Organ'act
// relancé avec l'argument ArgOCR. Une erreur du moteur de Windows n'atteint
// ainsi jamais la fenêtre de l'application.
package ocr

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Arguments de la commande de reconnaissance (processus enfant).
const (
	ArgOCR    = "--ocr"        // --ocr <fichier> : écrit le texte reconnu
	ArgLangue = "--ocr-langue" // écrit la langue de reconnaissance utilisée
)

// MaxPages est le nombre maximal de pages lues dans un PDF.
const MaxPages = 100

// Delai est la durée maximale de la reconnaissance d'un document.
const Delai = 10 * time.Minute

// ErrIndisponible : pas de moteur de reconnaissance sur ce système.
var ErrIndisponible = errors.New("reconnaissance de texte disponible uniquement sous Windows 10 ou 11")

// ErrLangue : aucune langue de reconnaissance installée dans Windows.
var ErrLangue = errors.New("aucune langue de reconnaissance de texte n'est installée dans Windows (Paramètres › Heure et langue › Langue)")

// Reconnaissable indique si le format du fichier peut être lu par le moteur.
func Reconnaissable(chemin string) bool {
	switch strings.ToLower(filepath.Ext(chemin)) {
	case ".pdf", ".jpg", ".jpeg", ".png", ".tif", ".tiff", ".bmp":
		return true
	}
	return false
}

// Commande exécute la commande du processus enfant (args : ArgOCR et le
// fichier, ou ArgLangue) et renvoie le code de sortie : 0 succès, 2 moteur
// ou langue indisponible, 1 autre erreur (message sur la sortie d'erreur).
func Commande(args []string, sortie io.Writer) int {
	var (
		texte string
		err   error
	)
	switch {
	case len(args) == 2 && args[0] == ArgOCR:
		texte, err = reconnaitre(args[1])
	case len(args) == 1 && args[0] == ArgLangue:
		texte, err = langue()
	default:
		err = fmt.Errorf("usage : %s <fichier> | %s", ArgOCR, ArgLangue)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		if errors.Is(err, ErrIndisponible) || errors.Is(err, ErrLangue) {
			return 2
		}
		return 1
	}
	_, _ = io.WriteString(sortie, texte)
	return 0
}

// Reconnaitre renvoie le texte du document, lu par un processus enfant.
func Reconnaitre(ctx context.Context, chemin string) (string, error) {
	ctx, annuler := context.WithTimeout(ctx, Delai)
	defer annuler()
	return executer(ctx, ArgOCR, chemin)
}

// Langue renvoie la langue de reconnaissance (« fr-FR »…), ou l'erreur qui
// rend la reconnaissance indisponible.
func Langue(ctx context.Context) (string, error) {
	ctx, annuler := context.WithTimeout(ctx, time.Minute)
	defer annuler()
	l, err := executer(ctx, ArgLangue)
	return strings.TrimSpace(l), err
}

func executer(ctx context.Context, args ...string) (string, error) {
	if !disponible {
		return "", ErrIndisponible
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, exe, args...)
	preparer(cmd)
	var out, msg bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &msg
	if err := cmd.Run(); err != nil {
		m := strings.TrimSpace(msg.String())
		if ctx.Err() != nil {
			return "", errors.New("reconnaissance trop longue, interrompue")
		}
		if code := cmd.ProcessState; code != nil && code.ExitCode() == 2 {
			if strings.Contains(m, ErrLangue.Error()) {
				return "", ErrLangue
			}
			return "", ErrIndisponible
		}
		if m == "" {
			m = err.Error()
		}
		if i := strings.IndexByte(m, '\n'); i > 0 {
			m = m[:i]
		}
		return "", errors.New(m)
	}
	return out.String(), nil
}

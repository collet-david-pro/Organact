// Package conversion transforme les documents bureautiques (Word,
// OpenDocument, RTF) en PDF, en local, avec ce qui est installé sur le
// poste : Microsoft Word (Windows) ou, à défaut, LibreOffice. Rien n'est
// installé ni téléchargé ; sans l'un ni l'autre, la conversion est
// simplement indisponible.
package conversion

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Moteurs de conversion.
const (
	Word        = "Microsoft Word"
	LibreOffice = "LibreOffice"
)

// Delai est la durée maximale d'une conversion.
const Delai = 2 * time.Minute

// ErrIndisponible signale qu'aucun moteur de conversion n'est installé.
var ErrIndisponible = errors.New("ni Microsoft Word ni LibreOffice n'est installé sur ce poste")

// Convertible indique si un fichier est un document bureautique convertible.
func Convertible(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".doc", ".docx", ".odt", ".rtf":
		return true
	}
	return false
}

// Convertisseur convertit avec le premier moteur disponible.
type Convertisseur struct {
	// ProfilLibreOffice est le dossier du profil temporaire de LibreOffice
	// (dans le dossier du logiciel : rien n'est écrit dans le profil Windows).
	ProfilLibreOffice string
}

// Moteur renvoie le moteur utilisable, ou "" s'il n'y en a aucun.
func (c Convertisseur) Moteur() string {
	if wordDisponible() {
		return Word
	}
	if soffice() != "" {
		return LibreOffice
	}
	return ""
}

// VersPDF convertit in en PDF et renvoie le contenu du PDF. Le fichier
// d'origine n'est pas modifié.
func (c Convertisseur) VersPDF(in string) ([]byte, string, error) {
	tmp, err := os.MkdirTemp("", "organact-conversion-")
	if err != nil {
		return nil, "", err
	}
	defer os.RemoveAll(tmp)
	out := filepath.Join(tmp, strings.TrimSuffix(filepath.Base(in), filepath.Ext(in))+".pdf")

	moteur := ""
	if wordDisponible() {
		moteur = Word
		err = avecDelai(func() error { return convertirAvecWord(in, out) })
	}
	if moteur == "" || err != nil {
		if s := soffice(); s != "" {
			moteur = LibreOffice
			err = c.convertirAvecLibreOffice(s, in, tmp)
		} else if moteur == "" {
			return nil, "", ErrIndisponible
		}
	}
	if err != nil {
		return nil, moteur, fmt.Errorf("conversion avec %s impossible : %w", moteur, err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		return nil, moteur, fmt.Errorf("conversion avec %s : aucun PDF produit", moteur)
	}
	return data, moteur, nil
}

func avecDelai(f func() error) error {
	done := make(chan error, 1)
	go func() { done <- f() }()
	select {
	case err := <-done:
		return err
	case <-time.After(Delai):
		return errors.New("délai dépassé")
	}
}

func (c Convertisseur) convertirAvecLibreOffice(soffice, in, outDir string) error {
	ctx, cancel := context.WithTimeout(context.Background(), Delai)
	defer cancel()
	args := []string{"--headless", "--norestore", "--nolockcheck", "--convert-to", "pdf", "--outdir", outDir, in}
	if c.ProfilLibreOffice != "" {
		_ = os.MkdirAll(c.ProfilLibreOffice, 0o755)
		args = append([]string{"-env:UserInstallation=" + fileURL(c.ProfilLibreOffice)}, args...)
	}
	cmd := exec.CommandContext(ctx, soffice, args...)
	masquerFenetre(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%w : %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// soffice renvoie le chemin de LibreOffice, ou "".
func soffice() string {
	var candidats []string
	switch runtime.GOOS {
	case "windows":
		for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "ProgramW6432"} {
			if d := os.Getenv(env); d != "" {
				candidats = append(candidats, filepath.Join(d, "LibreOffice", "program", "soffice.exe"))
			}
		}
	case "darwin":
		candidats = append(candidats, "/Applications/LibreOffice.app/Contents/MacOS/soffice")
	}
	for _, c := range candidats {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	for _, nom := range []string{"soffice", "libreoffice"} {
		if p, err := exec.LookPath(nom); err == nil {
			return p
		}
	}
	return ""
}

// fileURL écrit un chemin sous la forme file:/// attendue par LibreOffice.
func fileURL(p string) string {
	p = filepath.ToSlash(p)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return "file://" + strings.ReplaceAll(p, " ", "%20")
}

package app

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"time"

	"organact/internal/ged"
	"organact/internal/store"
)

// Déplacement du dossier des données : seuls les éléments d'Organ'act sont
// déplacés (base et fichiers techniques, actes, exports) ; ce que
// l'utilisateur a pu ranger d'autre dans le dossier reste en place.

// elementsStockage : ce qu'Organ'act range dans le dossier des données.
var elementsStockage = []string{store.DataDir, ged.RacineActes, ged.DossierExports}

type deplacementDonnees struct {
	src, dst string
	renommes []string // déplacés d'un bloc (même disque)
	copies   []string // copiés (autre disque) : l'original est encore là
	creeDst  bool     // dossier de destination créé par le déplacement
}

// deplacerDonnees déplace les éléments d'Organ'act de src vers dst. Sur le
// même disque, chaque élément est renommé d'un bloc ; sinon il est copié, et
// l'original n'est supprimé que par terminer. En cas d'échec, tout est remis
// en place.
func deplacerDonnees(src, dst string) (*deplacementDonnees, error) {
	d := &deplacementDonnees{src: src, dst: dst}
	if _, err := os.Stat(dst); errors.Is(err, fs.ErrNotExist) {
		d.creeDst = true
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return nil, fmt.Errorf("dossier impossible à créer : %w", err)
	}
	for _, nom := range elementsStockage {
		de, vers := filepath.Join(src, nom), filepath.Join(dst, nom)
		if _, err := os.Lstat(de); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if renommer(de, vers) == nil {
			d.renommes = append(d.renommes, nom)
			continue
		}
		if err := copierArbre(de, vers); err != nil {
			_ = os.RemoveAll(vers)
			d.annuler()
			return nil, fmt.Errorf("copie impossible (place disponible ? droits d'écriture ?) : %w", err)
		}
		d.copies = append(d.copies, nom)
	}
	return d, nil
}

// renommer déplace un élément sur le même disque. Un fichier brièvement
// ouvert (antivirus, indexation) peut bloquer le renommage : quelques essais.
// (Variable : les tests simulent un autre disque.)
var renommer = func(de, vers string) error {
	var err error
	for i := 0; i < 3; i++ {
		if err = os.Rename(de, vers); err == nil || filepath.VolumeName(de) != filepath.VolumeName(vers) {
			return err
		}
		time.Sleep(500 * time.Millisecond)
	}
	return err
}

// annuler remet les données dans le dossier d'origine.
func (d *deplacementDonnees) annuler() {
	for _, nom := range d.renommes {
		if err := os.Rename(filepath.Join(d.dst, nom), filepath.Join(d.src, nom)); err != nil {
			log.Printf("Remise en place impossible de %s : %v", nom, err)
		}
	}
	for _, nom := range d.copies {
		_ = os.RemoveAll(filepath.Join(d.dst, nom))
	}
	d.renommes, d.copies = nil, nil
	if d.creeDst {
		_ = os.Remove(d.dst) // seulement s'il est vide
	}
}

// terminer supprime les originaux copiés, puis l'ancien dossier s'il est
// vide. Renvoie faux si des fichiers d'Organ'act n'ont pas pu être supprimés.
func (d *deplacementDonnees) terminer() bool {
	ok := true
	for _, nom := range d.copies {
		if err := os.RemoveAll(filepath.Join(d.src, nom)); err != nil {
			log.Printf("Ancien dossier incomplètement vidé (%s) : %v", nom, err)
			ok = false
		}
	}
	_ = os.Remove(d.src) // seulement s'il est vide
	return ok
}

// copierArbre copie le dossier (ou le fichier) de en vers, dates comprises.
func copierArbre(de, vers string) error {
	return filepath.WalkDir(de, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(de, p)
		if err != nil {
			return err
		}
		cible := filepath.Join(vers, rel)
		switch {
		case e.IsDir():
			return os.MkdirAll(cible, 0o755)
		case e.Type().IsRegular():
			return copierFichier(p, cible)
		default:
			return nil // liens et fichiers spéciaux : Organ'act n'en crée pas
		}
	})
}

func copierFichier(de, vers string) error {
	src, err := os.Open(de)
	if err != nil {
		return err
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(vers), 0o755); err != nil {
		return err
	}
	dst, err := os.OpenFile(vers, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	n, err := io.Copy(dst, src)
	if err == nil {
		err = dst.Sync()
	}
	if errFermeture := dst.Close(); err == nil {
		err = errFermeture
	}
	if err == nil && n != info.Size() {
		err = fmt.Errorf("%s : copie incomplète", de)
	}
	if err != nil {
		return err
	}
	return os.Chtimes(vers, info.ModTime(), info.ModTime())
}

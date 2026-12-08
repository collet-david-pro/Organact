// Package store est la base de données d'Organ'act : un fichier SQLite qui
// sert d'index à la GED (actes, documents, séances, catégories, journal).
// Les documents eux-mêmes restent des fichiers dans le dossier de stockage.
//
// Le pilote modernc.org/sqlite est du Go pur : rien à installer, compilation
// croisée vers Windows sans outillage C.
package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// Noms des dossiers et fichiers techniques, relatifs au dossier de stockage.
const (
	DataDir       = "organact_donnees"
	DBFile        = "organact.db"
	BackupDir     = "sauvegardes"
	LockFile      = "verrou"
	backupsToKeep = 10
)

// Store est la base ouverte.
type Store struct {
	db      *sql.DB
	root    string // dossier de stockage
	lock    string
	release func()
}

// ErrVerrou signale une base déjà ouverte depuis un autre poste.
var ErrVerrou = errors.New("dossier de stockage déjà ouvert sur un autre poste")

// Open ouvre (ou crée) la base du dossier de stockage root : verrou, contrôle
// d'intégrité, sauvegarde automatique, migrations.
func Open(root string) (*Store, error) {
	dataDir := filepath.Join(root, DataDir)
	if err := os.MkdirAll(filepath.Join(dataDir, BackupDir), 0o755); err != nil {
		return nil, fmt.Errorf("dossier de données impossible à créer (%s) : %w", dataDir, err)
	}
	hideOnWindows(dataDir)

	release, err := acquireLock(filepath.Join(dataDir, LockFile))
	if err != nil {
		return nil, err
	}
	s, err := open(root, filepath.Join(dataDir, DBFile), true)
	if err != nil {
		release()
		return nil, err
	}
	s.release = release
	return s, nil
}

func open(root, dbPath string, sauvegarde bool) (*Store, error) {
	existed := fileExists(dbPath)
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	// Une seule connexion : SQLite n'a qu'un écrivain, et cela évite les
	// « database is locked » internes. Aucune requête ne doit donc être
	// imbriquée dans une transaction ouverte.
	db.SetMaxOpenConns(1)
	for _, p := range []string{
		"PRAGMA foreign_keys = ON",
		"PRAGMA journal_mode = WAL",
		"PRAGMA synchronous = NORMAL",
		"PRAGMA busy_timeout = 5000",
	} {
		if _, err := db.Exec(p); err != nil {
			db.Close()
			return nil, fmt.Errorf("%s : %w", p, err)
		}
	}
	s := &Store{db: db, root: root}
	if existed {
		if err := s.checkIntegrity(); err != nil {
			db.Close()
			return nil, err
		}
		if sauvegarde {
			if _, err := s.Backup(); err != nil {
				db.Close()
				return nil, fmt.Errorf("sauvegarde automatique impossible : %w", err)
			}
		}
	}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close ferme la base et libère le verrou.
func (s *Store) Close() error {
	err := s.db.Close()
	if s.release != nil {
		s.release()
	}
	return err
}

// Root renvoie le dossier de stockage.
func (s *Store) Root() string { return s.root }

func (s *Store) checkIntegrity() error {
	var res string
	if err := s.db.QueryRow("PRAGMA quick_check").Scan(&res); err != nil {
		return fmt.Errorf("contrôle d'intégrité de la base impossible : %w", err)
	}
	if res != "ok" {
		return fmt.Errorf("la base de données est endommagée (%s) : restaurez une sauvegarde", res)
	}
	return nil
}

// Backup copie la base dans le dossier des sauvegardes (copie cohérente même
// base ouverte, grâce à VACUUM INTO) et ne garde que les plus récentes.
// Renvoie le chemin de la copie.
func (s *Store) Backup() (string, error) {
	dir := filepath.Join(s.root, DataDir, BackupDir)
	name := "organact-" + time.Now().Format("20060102-150405") + ".db"
	dest := filepath.Join(dir, name)
	for i := 2; fileExists(dest); i++ {
		dest = filepath.Join(dir, strings.TrimSuffix(name, ".db")+fmt.Sprintf("-%d.db", i))
	}
	if _, err := s.db.Exec("VACUUM INTO ?", dest); err != nil {
		return "", err
	}
	entries, _ := filepath.Glob(filepath.Join(dir, "organact-*.db"))
	sort.Strings(entries)
	for len(entries) > backupsToKeep {
		_ = os.Remove(entries[0])
		entries = entries[1:]
	}
	return dest, nil
}

// acquireLock pose un fichier de verrou contenant le nom du poste. Un verrou
// laissé par ce même poste (fermeture brutale) est repris : une seule
// instance tourne par poste (Wails SingleInstanceLock). Un verrou d'un autre
// poste bloque l'ouverture, pour éviter deux écrivains sur un partage réseau.
func acquireLock(path string) (release func(), err error) {
	host, _ := os.Hostname()
	if data, err := os.ReadFile(path); err == nil {
		owner := strings.TrimSpace(strings.SplitN(string(data), "\n", 2)[0])
		if owner != "" && owner != host {
			return nil, fmt.Errorf("%w (%s). Fermez Organ'act sur ce poste, ou supprimez le fichier %s s'il n'est plus utilisé", ErrVerrou, owner, path)
		}
	}
	content := host + "\n" + time.Now().Format(time.RFC3339) + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return nil, fmt.Errorf("verrou impossible à poser : %w", err)
	}
	return func() { _ = os.Remove(path) }, nil
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

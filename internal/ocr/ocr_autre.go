//go:build !windows

package ocr

import "os/exec"

// Hors Windows : pas de moteur de reconnaissance.
const disponible = false

func preparer(*exec.Cmd) {}

func reconnaitre(string) (string, error) { return "", ErrIndisponible }

func langue() (string, error) { return "", ErrIndisponible }

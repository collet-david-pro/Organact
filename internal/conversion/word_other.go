//go:build !windows

package conversion

import (
	"errors"
	"os/exec"
)

// Microsoft Word n'est piloté que sous Windows.
func wordDisponible() bool { return false }

func convertirAvecWord(string, string) error {
	return errors.New("Word n'est piloté que sous Windows")
}

func masquerFenetre(*exec.Cmd) {}

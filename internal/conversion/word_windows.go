//go:build windows

package conversion

import (
	"errors"
	"os/exec"
	"runtime"
	"syscall"

	ole "github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

const wdExportFormatPDF = 17

func initCOM() (func(), error) {
	runtime.LockOSThread()
	if err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED); err != nil {
		var oe *ole.OleError
		// S_FALSE (1) : COM déjà initialisé sur ce thread, ce n'est pas une erreur.
		if !errors.As(err, &oe) || oe.Code() != 1 {
			runtime.UnlockOSThread()
			return nil, err
		}
	}
	return func() {
		ole.CoUninitialize()
		runtime.UnlockOSThread()
	}, nil
}

// wordDisponible indique si Word est enregistré sur le poste, sans le lancer.
func wordDisponible() bool {
	fin, err := initCOM()
	if err != nil {
		return false
	}
	defer fin()
	_, err = ole.CLSIDFromProgID("Word.Application")
	return err == nil
}

// convertirAvecWord pilote Word, invisible, pour enregistrer in en PDF.
// Word n'est fermé que s'il n'a plus aucun document ouvert : un Word déjà
// utilisé par la personne n'est jamais fermé.
func convertirAvecWord(in, out string) error {
	fin, err := initCOM()
	if err != nil {
		return err
	}
	defer fin()

	unknown, err := oleutil.CreateObject("Word.Application")
	if err != nil {
		return err
	}
	defer unknown.Release()
	word, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return err
	}
	defer word.Release()
	defer func() {
		if v, err := oleutil.GetProperty(word, "Documents"); err == nil {
			docs := v.ToIDispatch()
			if n, err := oleutil.GetProperty(docs, "Count"); err == nil && n.Val == 0 {
				_, _ = oleutil.CallMethod(word, "Quit", false)
			}
			docs.Release()
		}
	}()
	_, _ = oleutil.PutProperty(word, "Visible", false)
	_, _ = oleutil.PutProperty(word, "DisplayAlerts", 0) // wdAlertsNone

	v, err := oleutil.GetProperty(word, "Documents")
	if err != nil {
		return err
	}
	docs := v.ToIDispatch()
	defer docs.Release()
	// Open(FileName, ConfirmConversions, ReadOnly, AddToRecentFiles)
	d, err := oleutil.CallMethod(docs, "Open", in, false, true, false)
	if err != nil {
		return err
	}
	doc := d.ToIDispatch()
	defer doc.Release()
	defer func() { _, _ = oleutil.CallMethod(doc, "Close", false) }()
	_, err = oleutil.CallMethod(doc, "ExportAsFixedFormat", out, wdExportFormatPDF)
	return err
}

// masquerFenetre évite l'apparition d'une console pendant la conversion.
func masquerFenetre(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

//go:build windows

package ocr

// Moteur de Windows, appelé par ses interfaces WinRT (sans PowerShell ni
// composant à installer) :
//   - Windows.Data.Pdf : rendu de chaque page d'un PDF en image ;
//   - Windows.Graphics.Imaging : décodage de l'image ;
//   - Windows.Media.Ocr : reconnaissance du texte.
//
// Les numéros de méthodes sont leur rang dans la table virtuelle de
// l'interface : 0 à 5 pour IUnknown et IInspectable, puis les méthodes dans
// l'ordre de leur déclaration (métadonnées Windows, vérifiées avec les
// liaisons officielles windows-rs).

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	ole "github.com/go-ole/go-ole"
)

const disponible = true

// preparer : pas de console, et priorité basse (la reconnaissance tourne en
// arrière-plan pendant que l'on travaille).
func preparer(cmd *exec.Cmd) {
	const belowNormalPriorityClass = 0x00004000
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: belowNormalPriorityClass}
}

var (
	iidAsyncInfo                     = ole.NewGUID("{00000036-0000-0000-C000-000000000046}")
	iidRandomAccessStream            = ole.NewGUID("{905A0FE1-BC53-11DF-8C49-001E4FC686DA}")
	iidPdfDocumentStatics            = ole.NewGUID("{433A0B5F-C007-4788-90F2-08143D922599}")
	iidPdfPageRenderOptions          = ole.NewGUID("{3C98056F-B7CF-4C29-9A04-52D90267F425}")
	iidBitmapDecoderStatics          = ole.NewGUID("{438CCB26-BCEF-4E95-BAD6-23A822E58D01}")
	iidBitmapFrameWithSoftwareBitmap = ole.NewGUID("{FE287C9A-420C-4963-87AD-691436E08383}")
	iidOcrEngineStatics              = ole.NewGUID("{5BFFA85A-3384-3540-9940-699120D428A8}")
	iidLanguageFactory               = ole.NewGUID("{9B0252AC-0C27-44F8-B792-9793FB66C63E}")

	procFluxFichier = syscall.NewLazyDLL("shcore.dll").NewProc("CreateRandomAccessStreamOnFile")
)

// Rang des méthodes utilisées dans les tables virtuelles.
const (
	mQueryInterface = 0
	mRelease        = 2

	mAsyncStatus    = 7 // IAsyncInfo.Status
	mAsyncErrorCode = 8 // IAsyncInfo.ErrorCode
	mAsyncCancel    = 9 // IAsyncInfo.Cancel
	mGetResults     = 8 // IAsyncOperation<T>.GetResults, IAsyncAction.GetResults

	mStreamSeek = 11 // IRandomAccessStream.Seek

	mPdfLoadFromStreamAsync = 8  // IPdfDocumentStatics.LoadFromStreamAsync
	mPdfGetPage             = 6  // IPdfDocument.GetPage
	mPdfPageCount           = 7  // IPdfDocument.PageCount
	mPdfRenderWithOptions   = 7  // IPdfPage.RenderWithOptionsToStreamAsync
	mPdfPageSize            = 10 // IPdfPage.Size
	mPdfSetDestinationWidth = 9  // IPdfPageRenderOptions.SetDestinationWidth

	mDecoderCreateAsync   = 14 // IBitmapDecoderStatics.CreateAsync
	mFrameBitmapConverted = 7  // IBitmapFrameWithSoftwareBitmap.GetSoftwareBitmapConvertedAsync

	mOcrMaxImageDimension      = 6  // IOcrEngineStatics.MaxImageDimension
	mOcrTryCreateFromLanguage  = 9  // IOcrEngineStatics.TryCreateFromLanguage
	mOcrTryCreateFromProfile   = 10 // IOcrEngineStatics.TryCreateFromUserProfileLanguages
	mOcrRecognizeAsync         = 6  // IOcrEngine.RecognizeAsync
	mOcrRecognizerLanguage     = 7  // IOcrEngine.RecognizerLanguage
	mOcrResultText             = 8  // IOcrResult.Text
	mLanguageFactoryCreate     = 6  // ILanguageFactory.CreateLanguage
	mLanguageTag               = 6  // ILanguage.LanguageTag
	bitmapPixelFormatBgra8     = 87 // BitmapPixelFormat.Bgra8
	bitmapAlphaModePremultiply = 0  // BitmapAlphaMode.Premultiplied
)

// Résolution du rendu des pages de PDF : 300 points par pouce, au plus
// tailleMax pixels de côté.
const (
	dpiRendu  = 300.0
	tailleMax = 6000.0
)

// iface est un pointeur d'interface COM/WinRT.
type iface = unsafe.Pointer

// methode renvoie l'adresse de la méthode de rang n de l'interface o.
func methode(o iface, n int) uintptr {
	vtbl := *(*unsafe.Pointer)(o)
	return *(*uintptr)(unsafe.Add(vtbl, n*int(unsafe.Sizeof(uintptr(0)))))
}

func hresult(r uintptr) error {
	if int32(r) < 0 {
		return ole.NewError(r)
	}
	return nil
}

func liberer(o iface) {
	if o != nil {
		syscall.SyscallN(methode(o, mRelease), uintptr(o))
	}
}

func interroger(o iface, iid *ole.GUID) (iface, error) {
	var out iface
	fn := methode(o, mQueryInterface)
	r, _, _ := syscall.SyscallN(fn, uintptr(o), uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	return out, hresult(r)
}

// appel0, appel1 et appel2 appellent une méthode qui renvoie une interface
// par son dernier paramètre. Les arguments a et b sont des valeurs ou des
// pointeurs d'interface, jamais de la mémoire Go.
func appel0(o iface, n int) (iface, error) {
	var out iface
	fn := methode(o, n)
	r, _, _ := syscall.SyscallN(fn, uintptr(o), uintptr(unsafe.Pointer(&out)))
	return out, hresult(r)
}

func appel1(o iface, n int, a uintptr) (iface, error) {
	var out iface
	fn := methode(o, n)
	r, _, _ := syscall.SyscallN(fn, uintptr(o), a, uintptr(unsafe.Pointer(&out)))
	return out, hresult(r)
}

func appel2(o iface, n int, a, b uintptr) (iface, error) {
	var out iface
	fn := methode(o, n)
	r, _, _ := syscall.SyscallN(fn, uintptr(o), a, b, uintptr(unsafe.Pointer(&out)))
	return out, hresult(r)
}

// chaine lit une propriété de type texte (HSTRING).
func chaine(o iface, n int) (string, error) {
	var h ole.HString
	fn := methode(o, n)
	r, _, _ := syscall.SyscallN(fn, uintptr(o), uintptr(unsafe.Pointer(&h)))
	if err := hresult(r); err != nil {
		return "", err
	}
	defer ole.DeleteHString(h)
	return h.String(), nil
}

func entier(o iface, n int) (uint32, error) {
	var v uint32
	fn := methode(o, n)
	r, _, _ := syscall.SyscallN(fn, uintptr(o), uintptr(unsafe.Pointer(&v)))
	return v, hresult(r)
}

// attendre attend la fin d'une opération asynchrone de Windows.
func attendre(op iface) error {
	info, err := interroger(op, iidAsyncInfo)
	if err != nil {
		return err
	}
	defer liberer(info)
	debut := time.Now()
	for {
		var statut int32
		fn := methode(info, mAsyncStatus)
		r, _, _ := syscall.SyscallN(fn, uintptr(info), uintptr(unsafe.Pointer(&statut)))
		if err := hresult(r); err != nil {
			return err
		}
		switch statut {
		case 1: // Completed
			return nil
		case 2: // Canceled
			return errors.New("opération annulée par Windows")
		case 3: // Error
			var code int32
			fn := methode(info, mAsyncErrorCode)
			syscall.SyscallN(fn, uintptr(info), uintptr(unsafe.Pointer(&code)))
			return ole.NewError(uintptr(uint32(code)))
		}
		if time.Since(debut) > 3*time.Minute {
			syscall.SyscallN(methode(info, mAsyncCancel), uintptr(info))
			return errors.New("délai dépassé")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// resultat attend une opération IAsyncOperation<T>, la libère et renvoie son
// résultat.
func resultat(op iface, err error) (iface, error) {
	if err != nil {
		return nil, err
	}
	defer liberer(op)
	if err := attendre(op); err != nil {
		return nil, err
	}
	out, err := appel0(op, mGetResults)
	if err == nil && out == nil {
		err = errors.New("résultat vide")
	}
	return out, err
}

// action attend une opération IAsyncAction et la libère.
func action(op iface, err error) error {
	if err != nil {
		return err
	}
	defer liberer(op)
	if err := attendre(op); err != nil {
		return err
	}
	r, _, _ := syscall.SyscallN(methode(op, mGetResults), uintptr(op))
	return hresult(r)
}

func fabrique(classe string, iid *ole.GUID) (iface, error) {
	f, err := ole.RoGetActivationFactory(classe, iid)
	if err != nil {
		return nil, fmt.Errorf("%s : %w", classe, err)
	}
	return iface(unsafe.Pointer(f)), nil
}

func instance(classe string, iid *ole.GUID) (iface, error) {
	i, err := ole.RoActivateInstance(classe)
	if err != nil {
		return nil, fmt.Errorf("%s : %w", classe, err)
	}
	o := iface(unsafe.Pointer(i))
	defer liberer(o)
	return interroger(o, iid)
}

// initialiser prépare Windows Runtime sur ce thread (appartement
// multithread : les opérations asynchrones se terminent sans boucle de
// messages).
func initialiser() error {
	runtime.LockOSThread()
	if err := ole.RoInitialize(1); err != nil { // RO_INIT_MULTITHREADED
		var oe *ole.OleError
		if !errors.As(err, &oe) || oe.Code() != 1 { // S_FALSE : déjà initialisé
			return fmt.Errorf("%w (%v)", ErrIndisponible, err)
		}
	}
	return nil
}

// moteurOCR crée le moteur de reconnaissance : en français s'il est
// installé, sinon dans les langues du profil Windows.
func moteurOCR() (iface, error) {
	statics, err := fabrique("Windows.Media.Ocr.OcrEngine", iidOcrEngineStatics)
	if err != nil {
		return nil, fmt.Errorf("%w (%v)", ErrIndisponible, err)
	}
	defer liberer(statics)
	if l, err := langueWindows("fr-FR"); err == nil {
		m, err := appel1(statics, mOcrTryCreateFromLanguage, uintptr(l))
		liberer(l)
		if err == nil && m != nil {
			return m, nil
		}
	}
	m, err := appel0(statics, mOcrTryCreateFromProfile)
	if err != nil || m == nil {
		return nil, ErrLangue
	}
	return m, nil
}

func langueWindows(tag string) (iface, error) {
	f, err := fabrique("Windows.Globalization.Language", iidLanguageFactory)
	if err != nil {
		return nil, err
	}
	defer liberer(f)
	h, err := ole.NewHString(tag)
	if err != nil {
		return nil, err
	}
	defer ole.DeleteHString(h)
	l, err := appel1(f, mLanguageFactoryCreate, uintptr(h))
	if err == nil && l == nil {
		err = errors.New("langue inconnue : " + tag)
	}
	return l, err
}

// langue renvoie la langue de reconnaissance du moteur (« fr-FR »…).
func langue() (string, error) {
	if err := initialiser(); err != nil {
		return "", err
	}
	m, err := moteurOCR()
	if err != nil {
		return "", err
	}
	defer liberer(m)
	l, err := appel0(m, mOcrRecognizerLanguage)
	if err != nil || l == nil {
		return "", errors.Join(errors.New("langue de reconnaissance illisible"), err)
	}
	defer liberer(l)
	return chaine(l, mLanguageTag)
}

// reconnaitre renvoie le texte d'un PDF (MaxPages premières pages) ou d'une image.
func reconnaitre(chemin string) (string, error) {
	if !Reconnaissable(chemin) {
		return "", fmt.Errorf("format non pris en charge : %s", filepath.Ext(chemin))
	}
	if err := initialiser(); err != nil {
		return "", err
	}
	m, err := moteurOCR()
	if err != nil {
		return "", err
	}
	defer liberer(m)
	flux, err := ouvrirFichier(chemin)
	if err != nil {
		return "", err
	}
	defer liberer(flux)
	if strings.EqualFold(filepath.Ext(chemin), ".pdf") {
		return reconnaitrePDF(m, flux)
	}
	return reconnaitreImage(m, flux)
}

// ouvrirFichier ouvre le fichier en lecture comme flux Windows Runtime.
func ouvrirFichier(chemin string) (iface, error) {
	if err := procFluxFichier.Find(); err != nil {
		return nil, fmt.Errorf("%w (%v)", ErrIndisponible, err)
	}
	p, err := syscall.UTF16PtrFromString(chemin)
	if err != nil {
		return nil, err
	}
	var out iface
	r, _, _ := procFluxFichier.Call(uintptr(unsafe.Pointer(p)), 0 /* FileAccessMode.Read */, uintptr(unsafe.Pointer(iidRandomAccessStream)), uintptr(unsafe.Pointer(&out)))
	if err := hresult(r); err != nil {
		return nil, fmt.Errorf("ouverture du fichier : %w", err)
	}
	return out, nil
}

func reconnaitrePDF(m, flux iface) (string, error) {
	statics, err := fabrique("Windows.Data.Pdf.PdfDocument", iidPdfDocumentStatics)
	if err != nil {
		return "", fmt.Errorf("%w (%v)", ErrIndisponible, err)
	}
	defer liberer(statics)
	doc, err := resultat(appel1(statics, mPdfLoadFromStreamAsync, uintptr(flux)))
	if err != nil {
		return "", fmt.Errorf("PDF illisible (protégé par un mot de passe ?) : %w", err)
	}
	defer liberer(doc)
	n, err := entier(doc, mPdfPageCount)
	if err != nil {
		return "", err
	}
	var pages []string
	var premiere error
	for i := range min(n, MaxPages) {
		t, err := reconnaitrePage(m, doc, i)
		if err != nil {
			if premiere == nil {
				premiere = fmt.Errorf("page %d : %w", i+1, err)
			}
			continue
		}
		pages = append(pages, t)
	}
	if len(pages) == 0 && premiere != nil {
		return "", premiere
	}
	return strings.Join(pages, "\n\n"), nil
}

func reconnaitrePage(m, doc iface, i uint32) (string, error) {
	page, err := appel1(doc, mPdfGetPage, uintptr(i))
	if err != nil {
		return "", err
	}
	defer liberer(page)
	var taille struct{ Largeur, Hauteur float32 } // en pixels à 96 points par pouce
	fn := methode(page, mPdfPageSize)
	r, _, _ := syscall.SyscallN(fn, uintptr(page), uintptr(unsafe.Pointer(&taille)))
	if err := hresult(r); err != nil {
		return "", err
	}
	options, err := instance("Windows.Data.Pdf.PdfPageRenderOptions", iidPdfPageRenderOptions)
	if err != nil {
		return "", err
	}
	defer liberer(options)
	r, _, _ = syscall.SyscallN(methode(options, mPdfSetDestinationWidth), uintptr(options), uintptr(largeurRendu(taille.Largeur, taille.Hauteur)))
	if err := hresult(r); err != nil {
		return "", err
	}
	image, err := instance("Windows.Storage.Streams.InMemoryRandomAccessStream", iidRandomAccessStream)
	if err != nil {
		return "", err
	}
	defer liberer(image)
	if err := action(appel2(page, mPdfRenderWithOptions, uintptr(image), uintptr(options))); err != nil {
		return "", fmt.Errorf("rendu de la page : %w", err)
	}
	r, _, _ = syscall.SyscallN(methode(image, mStreamSeek), uintptr(image), 0)
	if err := hresult(r); err != nil {
		return "", err
	}
	return reconnaitreImage(m, image)
}

// largeurRendu renvoie la largeur de l'image d'une page (taille en pixels à
// 96 points par pouce) : 300 points par pouce, au plus tailleMax pixels de côté.
func largeurRendu(largeur, hauteur float32) uint32 {
	if largeur <= 0 || hauteur <= 0 {
		return 2480 // A4 à 300 points par pouce
	}
	echelle := dpiRendu / 96
	if cote := float64(max(largeur, hauteur)) * echelle; cote > tailleMax {
		echelle *= tailleMax / cote
	}
	return uint32(float64(largeur) * echelle)
}

func reconnaitreImage(m, flux iface) (string, error) {
	statics, err := fabrique("Windows.Graphics.Imaging.BitmapDecoder", iidBitmapDecoderStatics)
	if err != nil {
		return "", fmt.Errorf("%w (%v)", ErrIndisponible, err)
	}
	defer liberer(statics)
	decodeur, err := resultat(appel1(statics, mDecoderCreateAsync, uintptr(flux)))
	if err != nil {
		return "", fmt.Errorf("image illisible : %w", err)
	}
	defer liberer(decodeur)
	trame, err := interroger(decodeur, iidBitmapFrameWithSoftwareBitmap)
	if err != nil {
		return "", err
	}
	defer liberer(trame)
	bitmap, err := resultat(appel2(trame, mFrameBitmapConverted, bitmapPixelFormatBgra8, bitmapAlphaModePremultiply))
	if err != nil {
		return "", fmt.Errorf("conversion de l'image : %w", err)
	}
	defer liberer(bitmap)
	res, err := resultat(appel1(m, mOcrRecognizeAsync, uintptr(bitmap)))
	if err != nil {
		return "", fmt.Errorf("reconnaissance : %w", err)
	}
	defer liberer(res)
	return chaine(res, mOcrResultText)
}

package pdftext

import "testing"

func TestFixHeader(t *testing.T) {
	in := []byte("%PDF-1.4 Sharp Scanned ImagePDF\n1 0 obj")
	out := fixHeader(in)
	if string(out) != "%PDF-1.4\n                      \n1 0 obj" {
		t.Errorf("en-tête corrigé = %q", out)
	}
	if string(in[:12]) != "%PDF-1.4 Sha" {
		t.Error("l'original ne doit pas être modifié")
	}
	for _, ok := range []string{"%PDF-1.7\n%âãÏÓ", "%PDF-1.4\r\n", "pas un PDF"} {
		if got := string(fixHeader([]byte(ok))); got != ok {
			t.Errorf("%q modifié en %q", ok, got)
		}
	}
}

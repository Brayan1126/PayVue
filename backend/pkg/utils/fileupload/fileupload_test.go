package fileupload

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// formFile arma un archivo multipart en memoria como lo enviaría el navegador.
func formFile(t *testing.T, name string, content []byte) (multipart.File, *multipart.FileHeader) {
	t.Helper()
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	part, _ := w.CreateFormFile("receipt", name)
	_, _ = part.Write(content)
	_ = w.Close()

	req := httptest.NewRequest("POST", "/", body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	if err := req.ParseMultipartForm(MaxFileSize); err != nil {
		t.Fatal(err)
	}
	f, h, err := req.FormFile("receipt")
	if err != nil {
		t.Fatal(err)
	}
	return f, h
}

func TestUT20_SaveAcceptsAllowedTypesWithSafeName(t *testing.T) {
	dir := t.TempDir()
	s, _ := NewLocalStorage(dir)

	f, h := formFile(t, "../recibo de pago (1).PDF", []byte("%PDF-1.4"))
	name, err := s.Save(f, h)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if strings.ContainsAny(name, `/\ ()`) || !strings.HasSuffix(name, ".pdf") {
		t.Errorf("nombre inseguro: %q", name)
	}
	if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
		t.Errorf("el archivo no se guardó: %v", err)
	}
}

func TestUT21_SaveRejectsDisallowedExtension(t *testing.T) {
	s, _ := NewLocalStorage(t.TempDir())
	f, h := formFile(t, "virus.exe", []byte("MZ"))
	if _, err := s.Save(f, h); err != ErrUnsupportedType {
		t.Errorf("err = %v, se esperaba ErrUnsupportedType", err)
	}
}

func TestUT22_PathBlocksTraversal(t *testing.T) {
	s, _ := NewLocalStorage(t.TempDir())
	for _, bad := range []string{"", "../.env", `..\secret`, "a/b.png"} {
		if p := s.Path(bad); p != "" {
			t.Errorf("Path(%q) = %q, se esperaba vacío", bad, p)
		}
	}
	if s.Path("123_recibo.png") == "" {
		t.Error("un nombre válido debe resolverse")
	}
}

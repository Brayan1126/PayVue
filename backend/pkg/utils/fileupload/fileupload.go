// Package fileupload guarda y sirve los recibos de pago en disco.
package fileupload

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// MaxFileSize es el tamaño máximo de un recibo (10 MB).
const MaxFileSize = 10 << 20

var (
	ErrFileTooLarge       = errors.New("file exceeds 10 MB")
	ErrUnsupportedType    = errors.New("unsupported file type (allowed: jpg, jpeg, png, webp, pdf)")
	allowedExtensions     = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".pdf": true}
	unsafeFilenamePattern = regexp.MustCompile(`[^A-Za-z0-9._-]`)
)

// Storage abstrae dónde se guardan los recibos (disco local, nube...).
type Storage interface {
	Save(file multipart.File, header *multipart.FileHeader) (string, error)
	// Path devuelve la ruta del archivo, o "" si el nombre no es válido.
	Path(filename string) string
	// Delete borra un archivo guardado (p. ej. si el pago fue rechazado).
	Delete(filename string) error
}

// LocalStorage guarda los recibos en una carpeta del servidor.
type LocalStorage struct {
	dir string
	now func() time.Time
}

// NewLocalStorage crea el almacenamiento y su carpeta si no existe.
func NewLocalStorage(dir string) (*LocalStorage, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("creating uploads folder: %w", err)
	}
	return &LocalStorage{dir: dir, now: time.Now}, nil
}

// Save valida tamaño y extensión, y guarda el archivo con un nombre único
// y seguro (sin rutas ni caracteres especiales).
func (s *LocalStorage) Save(file multipart.File, header *multipart.FileHeader) (string, error) {
	if header.Size > MaxFileSize {
		return "", ErrFileTooLarge
	}
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !allowedExtensions[ext] {
		return "", ErrUnsupportedType
	}

	base := strings.TrimSuffix(filepath.Base(header.Filename), filepath.Ext(header.Filename))
	base = unsafeFilenamePattern.ReplaceAllString(base, "_")
	if len(base) > 60 {
		base = base[:60]
	}
	filename := fmt.Sprintf("%d_%s%s", s.now().UnixNano(), base, ext)

	dst, err := os.Create(filepath.Join(s.dir, filename))
	if err != nil {
		return "", fmt.Errorf("creating file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, io.LimitReader(file, MaxFileSize+1)); err != nil {
		return "", fmt.Errorf("copying file: %w", err)
	}
	return filename, nil
}

// Delete borra un recibo. Ignora nombres inválidos o archivos inexistentes.
func (s *LocalStorage) Delete(filename string) error {
	path := s.Path(filename)
	if path == "" {
		return nil
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// Path evita el acceso a rutas fuera de la carpeta (p. ej. "../../.env").
func (s *LocalStorage) Path(filename string) string {
	if filename == "" || filename != filepath.Base(filename) || strings.Contains(filename, "..") {
		return ""
	}
	return filepath.Join(s.dir, filename)
}

package storage

import (
	"io"
	"os"
	"path/filepath"
)

var UploadDir = "uploads"

// SaveFile saves an uploaded file locally (dev). In production use S3/MinIO.
func SaveFile(filename string, r io.Reader) (string, error) {
	if err := os.MkdirAll(UploadDir, 0755); err != nil {
		return "", err
	}
	outPath := filepath.Join(UploadDir, filename)
	f, err := os.Create(outPath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	_, err = io.Copy(f, r)
	if err != nil {
		return "", err
	}
	return outPath, nil
}

func InitLocalStorage() error {
	return os.MkdirAll(UploadDir, 0755)
}

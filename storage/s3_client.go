package storage

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)
type S3Client interface {
	Upload(key string, r io.Reader, size int64, contentType string) (string, error)
	Download(key string) (io.ReadCloser, error)
	Delete(key string) error
}

// LocalS3Client is a simple filesystem-backed implementation for dev.
type LocalS3Client struct {
	BasePath string
}

// NewLocalS3Client returns a local client storing objects under basePath.
func NewLocalS3Client(basePath string) (*LocalS3Client, error) {
	if basePath == "" {
		basePath = "uploads"
	}
	if err := os.MkdirAll(basePath, 0o755); err != nil {
		return nil, err
	}
	return &LocalS3Client{BasePath: basePath}, nil
}

// Upload saves the reader contents to <basepath>/<key> and returns a local URL path.
func (c *LocalS3Client) Upload(key string, r io.Reader, size int64, contentType string) (string, error) {
	outPath := filepath.Join(c.BasePath, filepath.Clean(key))
	dir := filepath.Dir(outPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	f, err := os.Create(outPath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := io.Copy(f, r); err != nil {
		return "", err
	}
	// return a path-like URL for dev usage
	return outPath, nil
}

// Download opens the stored object for reading.
func (c *LocalS3Client) Download(key string) (io.ReadCloser, error) {
	p := filepath.Join(c.BasePath, filepath.Clean(key))
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	return f, nil
}

// Delete removes the object file.
func (c *LocalS3Client) Delete(key string) error {
	p := filepath.Join(c.BasePath, filepath.Clean(key))
	if err := os.Remove(p); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return nil
}

// ErrS3NotConfigured indicates that no production S3 client is configured.
var ErrS3NotConfigured = errors.New("s3 client not configured")

package storage

import (
	"io"
	"os"
)

// OpenFile opens a saved file for reading
func OpenFile(path string) (io.ReadCloser, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	return f, nil
}

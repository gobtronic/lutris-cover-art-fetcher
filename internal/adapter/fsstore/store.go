package fsstore

import (
	"io"
	"os"
)

// FSStore implements port.AssetStore by writing files to the local filesystem.
type FSStore struct{}

// NewFSStore returns a filesystem-backed store instance.
func NewFSStore() *FSStore {
	return &FSStore{}
}

// Store writes the contents of reader to destination, creating or truncating
// the file. The caller retains ownership of reader and should handle closing it
// if applicable.
func (s *FSStore) Store(reader io.Reader, destination string) error {
	out, err := os.Create(destination)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, reader)
	if err != nil {
		return err
	}
	return nil
}

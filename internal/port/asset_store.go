package port

import (
	"io"
)

// AssetStore defines persistence for binary assets (e.g., cover images)
// to a destination path on some storage backend.
type AssetStore interface {
	// Store writes the contents of reader to the destination path, creating
	// or overwriting the file as needed.
	Store(reader io.Reader, destination string) error
}

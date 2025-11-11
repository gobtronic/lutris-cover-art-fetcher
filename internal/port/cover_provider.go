package port

import (
	"io"

	"github.com/gobtronic/lutris-cover-art-fetcher/internal/domain"
)

// CoverProvider retrieves available cover images for a game and provides
// a stream for downloading selected covers.
type CoverProvider interface {
	// FetchCovers returns candidate cover images for the given game.
	FetchCovers(game domain.Game) ([]domain.Cover, error)
	// Download returns a stream of bytes for the given cover image.
	// Callers must Close the returned reader.
	Download(cover domain.Cover) (io.ReadCloser, error)
}

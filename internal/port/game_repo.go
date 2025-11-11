package port

import (
	"database/sql"

	"github.com/gobtronic/lutris-cover-art-fetcher/internal/domain"
)

// GameRepository exposes read access to games stored by an application (e.g., Lutris).
type GameRepository interface {
	// ListGames queries the underlying data store and returns known games.
	// The provided db handle is expected to be a live connection.
	ListGames(db *sql.DB) ([]domain.Game, error)
}

package lutris

import (
	"database/sql"

	"github.com/gobtronic/lutris-cover-art-fetcher/internal/domain"
)

// GameRepository reads Lutris games from a SQLite database.
type GameRepository struct {
	db *sql.DB
}

// NewGameRepository creates a new GameRepository backed by db.
func NewGameRepository(db *sql.DB) *GameRepository {
	return &GameRepository{
		db: db,
	}
}

// ListGames returns all games discovered in the Lutris database.
func (r *GameRepository) ListGames() ([]domain.Game, error) {
	var games []domain.Game
	rows, err := r.db.Query("SELECT slug FROM games")
	if err != nil {
		return games, err
	}
	for rows.Next() {
		var slug string
		rows.Scan(&slug)
		if slug != "" {
			games = append(games, slugToGame(slug))
		}
	}
	return games, nil
}

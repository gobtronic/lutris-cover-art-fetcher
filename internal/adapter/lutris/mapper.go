package lutris

import "github.com/gobtronic/lutris-cover-art-fetcher/internal/domain"

func slugToGame(slug string) domain.Game {
	return domain.Game{
		Slug: slug,
	}
}

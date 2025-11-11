package sgdb

import "github.com/gobtronic/lutris-cover-art-fetcher/internal/domain"

func gridDTOToCover(dto gridDTO) domain.Cover {
	return domain.Cover{
		URL:    dto.URL,
		Mime:   dto.Mime,
		Height: dto.Height,
		Width:  dto.Width,
	}
}

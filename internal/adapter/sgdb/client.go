package sgdb

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"

	"github.com/gobtronic/lutris-cover-art-fetcher/internal/domain"
)

// SGDBClient communicates with the SteamGridDB API to search for games
// and fetch cover assets.
type SGDBClient struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

// NewSGDBClient creates a new SGDBClient configured with the given base URL, API key and HTTP client.
func NewSGDBClient(baseURL string, apiKey string, client *http.Client) *SGDBClient {
	return &SGDBClient{
		baseURL: baseURL,
		client:  client,
	}
}

// FetchCovers returns candidate cover images from SGDB for the given game.
func (c *SGDBClient) FetchCovers(game domain.Game) ([]domain.Cover, error) {
	id, err := c.fetchSDGBGameId(game.Slug)
	if err != nil {
		return []domain.Cover{}, err
	}
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return []domain.Cover{}, err
	}
	u.Path = path.Join(u.Path, "grids/game", fmt.Sprint(id))
	params := url.Values{}
	params.Set("platformdata", "steam")
	u.RawQuery = params.Encode()
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	req.Header.Add("Authorization", "Bearer "+c.apiKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return []domain.Cover{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return []domain.Cover{}, err
	}
	var gridsResp gridsResponseDTO
	err = json.Unmarshal(body, &gridsResp)
	if err != nil {
		return []domain.Cover{}, err
	}
	if len(gridsResp.Grids) == 0 {
		return []domain.Cover{}, errors.New("No grid yet available")
	}

	var covers []domain.Cover
	for _, dto := range gridsResp.Grids {
		covers = append(covers, gridDTOToCover(dto))
	}
	return covers, nil
}

func (c *SGDBClient) fetchSDGBGameId(slug string) (gameID, error) {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return 0, err
	}
	u.Path = path.Join(u.Path, "search/autocomplete", slug)
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	req.Header.Add("Authorization", "Bearer "+c.apiKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}
	var dto searchResponseDTO
	err = json.Unmarshal(body, &dto)
	if err != nil {
		return 0, err
	}
	if len(dto.Games) == 0 {
		return 0, errors.New("no game found")
	}
	return dto.Games[0].Id, nil
}

// Download downloads the given cover and returns a ReadCloser for its bytes.
// The caller is responsible for closing the returned reader.
func (c *SGDBClient) Download(cover domain.Cover) (io.ReadCloser, error) {
	resp, err := http.Get(cover.URL)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

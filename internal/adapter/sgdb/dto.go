package sgdb

type gameID = int

type searchResponseDTO struct {
	Games []gameDataDTO `json:"data"`
}

type gameDataDTO struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type gridsResponseDTO struct {
	Grids []gridDTO `json:"data"`
}

type gridDTO struct {
	URL    string `json:"url"`
	Mime   string `json:"mime"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

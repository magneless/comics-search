package core

type SearchResponse struct {
	Comics []Comics `json:"comics"`
	Total  int      `json:"total"`
}

type Comics struct {
	ID    int    `json:"id"`
	URL   string `json:"url"`
	Score int    `json:"score"`
}

type ComicsImage struct {
	ID    int    `json:"id"`
	Image []byte `json:"image"`
}

type LoginRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

type UpdateStats struct {
	ComicsFetched int `json:"comics_fetched"`
	ComicsTotal   int `json:"comics_total"`
	WordsTotal    int `json:"words_total"`
	WordsUnique   int `json:"words_unique"`
}

type UpdateStatus struct {
	Status string `json:"status"`
}

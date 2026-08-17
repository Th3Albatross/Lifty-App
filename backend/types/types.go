package types

type Artist struct {
	Mbid string `json:"mbid"`
	Name string `json:"name"`
}

type Song struct {
	Mbid   string `json:"mbid"`
	Name   string `json:"name"`
	Artist Artist `json:"artist"`
}

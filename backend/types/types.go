package types

type Artist struct {
	Id int `json:"id"`
	Name string `json:"name"`
}

type Album struct {
	Id int `json:"id"`
	Name string `json:"name"`
}

type Music struct {
	Id int `json:"id"`
	Name string `json:"name"`
	Artist Artist `json:"artist"`
	Album Album `json:"album"`
}

package entity

type Genre struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
}

type Genres []*Genre

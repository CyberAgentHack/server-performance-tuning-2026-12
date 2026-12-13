package entity

type Season struct {
	ID           string `json:"id"`
	DisplayName  string `json:"displayName"`
	ImageURL     string `json:"imageUrl"`
	SeriesID     string `json:"seriesId"`
	DisplayOrder int32  `json:"displayOrder"`
}

type Seasons []*Season

type ListSeasonsResponse struct {
	Seasons Seasons `json:"seasons"`
}

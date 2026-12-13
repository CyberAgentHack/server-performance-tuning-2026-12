package entity

type Series struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Description string `json:"description"`
	ImageURL    string `json:"imageUrl"`
	GenreID     string `json:"genreId"`
}

type SeriesMulti []*Series

type ListSeriesMultiResponse struct {
	SeriesMulti SeriesMulti `json:"series"`
	Genres      Genres      `json:"genres"`
}

func (s SeriesMulti) GenreIDs() []string {
	ret := make([]string, 0, len(s))
	for i := range s {
		ret = append(ret, s[i].GenreID)
	}
	return ret
}

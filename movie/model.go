package movie

type Movie struct {
	Title    string `json:"Title"`
	ID       string `json:"imdbID"`
	Year     string `json:"Year"`
	Type     string `json:"Type"`
	Poster   string `json:"Poster"`
	Response string `json:"Response"`
	Error    string `json:"Error"`
}

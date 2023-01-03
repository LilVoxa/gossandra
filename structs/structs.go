package structs

// Structure des episode d'anime local.
type AnimeEpisode struct {
	Name      string
	Season    int
	Episode   int
	Extension string
}

// Structure représentant une piste dans un fichier MKV.
type Track struct {
	ID          int
	Name        string
	Language    string
	WidthPixel  int
	HeightPixel int
	Type        string
}

type MAL_Response_error struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

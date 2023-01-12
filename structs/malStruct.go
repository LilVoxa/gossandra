package structs

type AnimeSearch struct {
	Data []struct {
		Node struct {
			ID          int    `json:"id"`
			Title       string `json:"title"`
			MainPicture struct {
				Medium string `json:"medium"`
				Large  string `json:"large"`
			} `json:"main_picture"`
		} `json:"node"`
	} `json:"data"`
	Paging struct {
		Next string `json:"next"`
	} `json:"paging"`
}

type AnimeDetail struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	MainPicture struct {
		Medium string `json:"medium"`
		Large  string `json:"large"`
	} `json:"main_picture"`
	AlternativeTitles struct {
		Synonyms []string `json:"synonyms"`
		En       string   `json:"en"`
		Ja       string   `json:"ja"`
	} `json:"alternative_titles"`
	StartDate       string  `json:"start_date"`
	EndDate         string  `json:"end_date"`
	Synopsis        string  `json:"synopsis"`
	Mean            float32 `json:"mean"`
	Rank            int     `json:"rank"`
	Popularity      int     `json:"popularity"`
	NumListUsers    int     `json:"num_list_users"`
	NumScoringUsers int     `json:"num_scoring_users"`
	NSFW            string  `json:"nsfw"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
	MediaType       string  `json:"media_type"`
	Status          string  `json:"status"`
	Genres          []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"genres"`
	MyListStatus struct {
		Status             string `json:"status"`
		Score              int    `json:"score"`
		NumEpisodesWatched int    `json:"num_episodes_watched"`
		IsRewatching       bool   `json:"is_rewatching"`
		UpdatedAt          string `json:"updated_at"`
	} `json:"my_list_status"`
	NumEpisodes int `json:"num_episodes"`
	StartSeason struct {
		Year   int    `json:"year"`
		Season string `json:"season"`
	} `json:"start_season"`
	Broadcast struct {
		DayOfTheWeek string `json:"day_of_the_week"`
		StartTime    string `json:"start_time"`
	} `json:"broadcast"`
	Source                 string `json:"source"`
	AverageEpisodeDuration int    `json:"average_episode_duration"`
	Rating                 string `json:"rating"`
	Pictures               []struct {
		Medium string `json:"medium"`
		Large  string `json:"large"`
	} `json:"pictures"`
	Background   string `json:"background"`
	RelatedAnime []struct {
		Node struct {
			ID          int    `json:"id"`
			Title       string `json:"title"`
			MainPicture struct {
				Medium string `json:"medium"`
				Large  string `json:"large"`
			} `json:"main_picture"`
		} `json:"node"`
		RelationType          string `json:"relation_type"`
		RelationTypeFormatted string `json:"relation_type_formatted"`
	} `json:"related_anime"`
	Recommendations []struct {
		Node struct {
			ID          int    `json:"id"`
			Title       string `json:"title"`
			MainPicture struct {
				Medium string `json:"medium"`
				Large  string `json:"large"`
			} `json:"main_picture"`
		} `json:"node"`
		NumRecommendations int `json:"num_recommendations"`
	} `json:"recommendations"`
	Studios []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"studios"`
	Statistics struct {
		Status struct {
			Watching    string `json:"watching"`
			Completed   string `json:"completed"`
			OnHold      string `json:"on_hold"`
			Dropped     string `json:"dropped"`
			PlanToWatch string `json:"plan_to_watch"`
		} `json:"status"`
		NumListUsers int `json:"num_list_users"`
	} `json:"statistics"`
	Seasons []Season `json:"seasons"`
}

type Season struct {
	Name     string    `json:"name"`
	Synopsis string    `json:"synopsis"`
	Number   int       `json:"season"`
	Episodes []Episode `json:"episodes"`
}

type Episode struct {
	Name     string `json:"name"`
	Number   int    `json:"episode"`
	Subtitle []struct {
		Name     string `json:"name"`
		Language string `json:"language"`
		Cc       bool   `json:"cc"`
		Source   string `json:"source"`
	} `json:"subtitle"`
	Audio []struct {
		Name     string `json:"name"`
		Language string `json:"language"`
		Source   string `json:"source"`
	} `json:"audio"`
	Video []struct {
		WidthPixel  int    `json:"width_pixel"`
		HeightPixel int    `json:"height_pixel"`
		Source      string `json:"source"`
	} `json:"video"`
}

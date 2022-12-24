package Struct

import "encoding/json"

type Result struct {
	Poster_path       string      `json:"poster_path"`
	Adult             bool        `json:"adult"`
	Overview          string      `json:"overview"`
	Release_date      string      `json:"release_date"`
	Original_title    string      `json:"original_title"`
	Original_name     string      `json:"original_name"`
	Genre_ids         []int       `json:"genre_ids"`
	Id                int         `json:"id"`
	Media_type        string      `json:"media_type"`
	Origin_country    []string    `json:"origin_country"`
	First_air_date    string      `json:"first_air_date"`
	Original_language string      `json:"original_language"`
	Title             string      `json:"title"`
	Name              string      `json:"name"`
	Backdrop_path     string      `json:"backdrop_path"`
	Popularity        json.Number `json:"popularity"`
	Vote_count        int         `json:"vote_count"`
	Video             bool        `json:"video"`
	Vote_average      json.Number `json:"vote_average"`
}

type Video struct {
	Page          int      `json:"page"`
	Results       []Result `json:"results"`
	Total_results int      `json:"total_results"`
	Total_pages   int      `json:"total_pages"`
}

type Genre struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type ProductionCompanies struct {
	Id             int    `json:"id"`
	Logo_path      string `json:"logo_path"`
	Name           string `json:"name"`
	Origin_country string `json:"origin_country"`
}

type ProductionCountries struct {
	Iso_3166_1 string `json:"iso_3166_1"`
	Name       string `json:"name"`
}

type SpokenLanguages struct {
	English_name string `json:"english_name"`
	Iso_639_1    string `json:"iso_639_1"`
	Name         string `json:"name"`
}

type CreatedBy struct {
	Id           int    `json:"id"`
	Credit_id    string `json:"credit_id"`
	Name         string `json:"name"`
	Gender       int    `json:"gender"`
	Profile_path string `json:"profile_path"`
}

type EpisodeToAir struct {
	Air_date        string      `json:"air_Date"`
	Episode_number  int         `json:"episode_number"`
	Id              int         `json:"id"`
	Name            string      `json:"name"`
	Overview        string      `json:"overview"`
	Production_code string      `json:"production_code"`
	Season_number   int         `json:"season_number"`
	Still_path      string      `json:"still_path"`
	Vote_average    json.Number `json:"vote_average"`
	Vote_count      int         `json:"vote_count"`
}

type Networks struct {
	Name           string `json:"name"`
	Id             int    `json:"id"`
	Logo_path      string `json:"logo_path"`
	Origin_country string `json:"origin_country"`
}

type Seasons struct {
	Air_date      string `json:"air_Date"`
	Episode_count int    `json:"episode_count"`
	Id            int    `json:"id"`
	Name          string `json:"name"`
	Overview      string `json:"overview"`
	Poster_path   string `json:"poster_path"`
	Season_number int    `json:"season_number"`
}

type Detail struct {
	//movie
	Adult                bool                  `json:"adult"`
	Backdrop_path        string                `json:"backdrop_path"`
	Budget               int                   `json:"budget"`
	Genres               []Genre               `json:"genres"`
	Homepage             string                `json:"homepage"`
	Id                   int                   `json:"id"`
	Imdb_id              string                `json:"imdb_id"`
	Original_language    string                `json:"original_language"`
	Original_title       string                `json:"original_title"`
	Overview             string                `json:"overview"`
	Popularity           json.Number           `json:"popularity"`
	Poster_path          string                `json:"poster_path"`
	Production_companies []ProductionCompanies `json:"production_companies"`
	Production_countries []ProductionCountries `json:"production_countries"`
	Release_date         string                `json:"release_date"`
	Revenue              int                   `json:"revenue"`
	Runtime              int                   `json:"runtime"`
	Spoken_languages     []SpokenLanguages     `json:"spoken_languages"`
	Status               string                `json:"status"`
	Tagline              string                `json:"tagline"`
	Title                string                `json:"title"`
	Video                bool                  `json:"video"`
	Vote_average         json.Number           `json:"vote_average"`
	Vote_count           int                   `json:"vote_count"`
	//tv
	Created_by          []CreatedBy  `json:"created_by"`
	Episode_run_time    []int        `json:"episode_run_time"`
	First_air_date      string       `json:"first_air_date"`
	In_production       bool         `json:"in_production"`
	Languages           []string     `json:"languages"`
	Last_air_date       string       `json:"last_air_date"`
	Last_episode_to_air EpisodeToAir `json:"last_episode_to_air"`
	Name                string       `json:"name"`
	Next_episode_to_air EpisodeToAir `json:"next_episode_to_air"`
	Networks            []Networks   `json:"networks"`
	Number_of_episodes  int          `json:"number_of_episodes"`
	Number_of_seasons   int          `json:"number_of_seasons"`
	Origin_country      []string     `json:"origin_country"`
	Original_name       string       `json:"original_name"`
	Seasons             []Seasons
	Type                string `json:"type"`
}

type Crew struct {
	Department           string      `json:"department"`
	Job                  string      `json:"job"`
	Credit_id            string      `json:"credit_id"`
	Adult                bool        `json:"adult"`
	Gender               int         `json:"gender"`
	Id                   int         `json:"id"`
	Known_for_department string      `json:"known_for_department"`
	Name                 string      `json:"name"`
	Original_name        string      `json:"original_name"`
	Popularity           json.Number `json:"popularity"`
	Profile_path         string      `json:"profile_path"`
}

type GuestStars struct {
	Credit_id            string      `json:"credit_id"`
	Order                int         `json:"order"`
	Character            string      `json:"character"`
	Adult                bool        `json:"adult"`
	Gender               int         `json:"gender"`
	Id                   int         `json:"id"`
	Known_for_department string      `json:"known_for_department"`
	Name                 string      `json:"name"`
	Original_name        string      `json:"original_name"`
	Popularity           json.Number `json:"popularity"`
	Profile_path         string      `json:"profile_path"`
}

type Episode struct {
	Air_date        string       `json:"air_Date"`
	Episode_number  int          `json:"episode_number"`
	Crew            []Crew       `json:"crew"`
	Guest_stars     []GuestStars `json:"guest_stars"`
	Id              int          `json:"id"`
	Name            string       `json:"name"`
	Overview        string       `json:"overview"`
	Production_code string       `json:"production_code"`
	Season_number   int          `json:"season_number"`
	Still_path      string       `json:"still_path"`
	Vote_average    json.Number  `json:"vote_average"`
	Vote_count      int          `json:"vote_count"`
}

type Poster struct {
	Aspect_ratio json.Number `json:"aspect_ratio"`
	File_path    string      `json:"file_path"`
	Height       int         `json:"height"`
	Iso_639_1    string      `json:"iso_639_1"`
	Vote_average json.Number `json:"vote_average"`
	Vote_count   int         `json:"vote_count"`
	Width        int         `json:"width"`
}

type Images struct {
	Id      int      `json:"id"`
	Posters []Poster `json:"posters"`
}

type Result_ struct {
	Iso_639_1    string `json:"iso_639_1"`
	Iso_3166_1   string `json:"iso_3166_1"`
	Name         string `json:"name"`
	Key          string `json:"key"`
	Site         string `json:"site"`
	Size         int    `json:"size"`
	Type         string `json:"type"`
	Official     bool   `json:"official"`
	Published_at string `json:"published_at"`
	Id           string `json:"id"`
}

type Videos struct {
	Id      int       `json:"id"`
	Results []Result_ `json:"results"`
}

type Season struct {
	Air_date      string    `json:"air_Date"`
	Episodes      []Episode `json:"episodes"`
	Name          string    `json:"name"`
	Overview      string    `json:"overview"`
	Id            int       `json:"id"`
	Poster_path   string    `json:"poster_path"`
	Season_number int       `json:"season_number"`
	Images        Images    `json:"images"`
	Videos        Videos    `json:"videos"`
}

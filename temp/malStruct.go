package main

type Items struct {
	Count    int `json:"count"`
	Total    int `json:"total"`
	Per_page int `json:"per_page"`
}

type Pagination struct {
	Last_visible_page int   `json:"last_visible_page"`
	Has_next_page     bool  `json:"has_next_page"`
	Current_page      int   `json:"current_page"`
	Items             Items `json:"items"`
}

type Img struct {
	Image_url       string `json:"image_url"`
	Small_image_url string `json:"small_image_url"`
	Large_image_url string `json:"large_image_url"`
}

type Images struct {
	Jpg  Img `json:"jpg"`
	Webp Img `json:"webp"`
}

type Trailer struct {
	Youtube_id string `json:"youtube_id"`
	Url        string `json:"url"`
	Embed_url  string `json:"embed_url"`
}

type Titles struct {
	Type  string `json:"Type"`
	Title string `json:"title"`
}

type AiredFromTo struct {
	Day   int `json:"day"`
	Month int `json:"month"`
	Year  int `json:"year"`
}

type Prop struct {
	From   AiredFromTo `json:"from"`
	To     AiredFromTo `json:"to"`
	String string      `json:"string"`
}

type Aired struct {
	From string `json:"from"`
	To   string `json:"to"`
	Prop Prop   `json:"prop"`
}

type Data struct {
	Mal_id    int      `json:"mal_id"`
	Url       string   `json:"url"`
	Images    Images   `json:"images"`
	Trailer   Trailer  `json:"trailer"`
	Approved  bool     `json:"approved"`
	Titles    []Titles `json:"titles"`
	Title     string   `json:"title"`
	Type      string   `json:"type"`
	Episodes  int      `json:"episodes"`
	Aired     Aired    `json:"aired"`
	Duration  string   `json:"duration"`
	Rating    string   `json:"rating"`
	Score     float64  `json:"score"`
	Scored_by int      `json:"scored_by"`
	Synopsis  string   `json:"synopsis"`
	Year      int      `json:"year"`
}

type Anime struct {
	Pagination Pagination `json:"pagination"`
	Data       []Data     `json:"data"`
}

package AnimeManager

import "github.com/gocql/gocql"

type Sub struct {
	Path string
	Lang string
}

type Dub struct {
	Path    string
	Lang    string
	Quality int
}

type EpisodeLang struct {
	Lang string
	Type []string
}

type Episode struct {
	Id             gocql.UUID
	Season_number  int
	Episode_number int
	Path           string
	Quality        []int
	Lang           []EpisodeLang
	Subtitles      []Sub
	Dubbing        []Dub
	Mp3            []Sub
}

type Season struct {
	Season_number int
	Path          string
	Episodes      []Episode
}

type Anime struct {
	Id      gocql.UUID
	Title   string
	Path    string
	Lang    []string
	Quality []int
	Seasons []Season
}

type Quality struct {
	Width   string
	Height  string
	Bitrate string
}

type Stream struct {
	Index          int    `json:"index"`
	Codec_name     string `json:"codec_name"`
	Codec_type     string `json:"codec_type"`
	Sample_rate    string `json:"sample_rate"`
	Channel_layout string `json:"channel_layout"`
	Bit_rate       string `json:"bit_rate"`
}

type FFprobeShowStreamJson struct {
	Streams []Stream `json:"streams"`
}

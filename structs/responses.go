package structs

type Token struct {
	Value   string `json:"value"`
	Expires string `json:"expires"`
}

type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type Response_error struct {
	Response
	Error string `json:"error"`
}

type Response_data struct {
	Response
	Data interface{} `json:"data"`
}

type Response_anime_test struct {
	Response
	Animes []string `json:"animes"`
}

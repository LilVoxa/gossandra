package Animes

import "github.com/gocql/gocql"

type Video struct {
	ID               gocql.UUID          `json:"id"`
	Title            string              `json:"title"`
	Language         []map[string]string `json:"language"`
	Local_created_at string              `json:"local_created_at"`
	Data             interface{}         `json:"data"`
}

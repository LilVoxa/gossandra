package Animes

import (
	"github.com/go-chi/chi/v5"
)

func Routes() *chi.Mux {
	router := chi.NewRouter()
	router.Get("/video", getHandler)
	router.Get("/file", getFile)
	router.HandleFunc("/test", tqtHandler)
	//router.Get("/videos", getHandler)
	//router.Post("/addVideo", postHandler)
	//router.Put("/updateVideo", putHandler)
	router.HandleFunc("/", heartbeat)
	return router
}

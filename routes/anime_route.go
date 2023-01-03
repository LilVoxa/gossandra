package routes

import (
	"github.com/cpasneedles/gossandra/controllers"
	"github.com/gin-gonic/gin"
)

const animeRoot = "/anime/"

const (
	TestPath   = animeRoot + "test"
	AnimesPath = animeRoot + "animes"
	AnimePath  = animeRoot + ":id"
)

func AnimeRoute(router *gin.Engine) {
	router.GET(AnimePath, controllers.GetAnime())
	router.GET(TestPath, controllers.GetAnimeMal())
	router.GET(AnimesPath, controllers.GetAnime())
}

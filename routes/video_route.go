package routes

import (
	"github.com/cpasneedles/gossandra/controllers"
	"github.com/gin-gonic/gin"
)

func VideoRoute(router *gin.Engine) {
	router.GET("/file", controllers.GetFile())
	router.GET("/video-html", controllers.GetHMLVideo())
}

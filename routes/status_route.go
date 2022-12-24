package routes

import (
	"github.com/cpasneedles/gossandra/controllers"
	"github.com/gin-gonic/gin"
)

func StatusRoute(router *gin.Engine) {
	router.GET("/", controllers.Heartbeat)
}

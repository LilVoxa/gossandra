package routes

import (
	"github.com/cpasneedles/gossandra/controllers"
	"github.com/gin-gonic/gin"
)

const userRoot = "/user/"

const (
	UsersPath      = userRoot + "users"
	UserPath       = userRoot + ":id"
	IsLoggedInPath = userRoot + "isloggedin"
	RefreshPath    = userRoot + "refresh"
	RegisterPath   = userRoot + "register"
	LoginPath      = userRoot + "login"
	DeleteUserPath = userRoot + ":id/delete"
)

func UserRoute(router *gin.Engine) {
	router.GET(UsersPath, controllers.GetHandler())
	router.GET(UserPath, controllers.GetHandler())
	router.GET(IsLoggedInPath, controllers.IsLoggedIn())
	router.GET(RefreshPath, controllers.Refresh())
	router.POST(RegisterPath, controllers.PostHandler())
	router.POST(LoginPath, controllers.Login())
	router.DELETE(DeleteUserPath, controllers.DeleteUser())
}

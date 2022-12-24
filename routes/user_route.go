package routes

import (
	"github.com/cpasneedles/gossandra/controllers"
	"github.com/gin-gonic/gin"
)

const root = "/user/"

const (
	UsersPath      = root + "users"
	UserPath       = root + ":user"
	DeleteUserPath = root + ":id/delete"
	IsLoggedInPath = root + "isloggedin"
	RefreshPath    = root + "refresh"
	RegisterPath   = root + "register"
	LoginPath      = root + "login"
)

func UserRoute(router *gin.Engine) {
	router.GET(UsersPath, controllers.GetHandler())
	router.GET(UserPath, controllers.GetHandler())
	router.DELETE(DeleteUserPath, controllers.DeleteUser())
	router.GET(IsLoggedInPath, controllers.IsLoggedIn())
	router.GET(RefreshPath, controllers.Refresh())
	router.POST(RegisterPath, controllers.PostHandler())
	router.POST(LoginPath, controllers.Login())
}

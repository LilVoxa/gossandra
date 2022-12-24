package main

import (
	"fmt"
	"io"
	"net/http"
	"os"

	//fm "github.com/cpasneedles/gossandra/FManager"
	"github.com/cpasneedles/gossandra/clean"
	"github.com/cpasneedles/gossandra/configs"
	"github.com/cpasneedles/gossandra/routes"
	"github.com/cpasneedles/gossandra/structs"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

var router *gin.Engine

func notFoundHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.JSON(http.StatusNotFound, structs.Response{Code: http.StatusNotFound, Message: "Not found"})
	}
}

func main() {
	if err := godotenv.Load(); err != nil {
		panic("Error loading .env file")
	}
	fmt.Println(".env file done.")

	if err := clean.AnimeCleanFolder("E:/video_test"); err != nil {
		panic(err)
	}
	fmt.Println("Folder cleaning done.")

	if err := getAnimeDetailTmdb(""); err != nil {
		panic(err)
	}
	fmt.Println("Get anime detail on TMDB done.")

	if err := configs.Init(); err != nil {
		panic(err)
	}
	fmt.Println("Cassandra init done.")

	defer configs.Session.Close()

	router = gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3030"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposeHeaders:    []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))
	router.SetTrustedProxies([]string{})
	router.NoRoute(notFoundHandler())
	routes.UserRoute(router)
	routes.StatusRoute(router)
	router.Run(":3030")
}

const (
	language = "fr-FR"
	baseURL  = "https://api.themoviedb.org/3/"
)

func getAnimeDetailTmdb(name string) error {
	client := &http.Client{}

	request, err := http.NewRequest("GET", baseURL+"search/multi?query="+"One Piece"+"&language="+language+"&api_key="+os.Getenv("TMDB_KEY_V3"), nil)
	if err != nil {
		return err
	}

	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}

	fmt.Println(string(body))

	return nil
}

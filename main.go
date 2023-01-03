package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	//fm "github.com/cpasneedles/gossandra/FManager"
	"github.com/cpasneedles/gossandra/clean"
	"github.com/cpasneedles/gossandra/configs"
	"github.com/cpasneedles/gossandra/routes"
	"github.com/cpasneedles/gossandra/structs"
	"golang.org/x/oauth2"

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

const (
	path_main  = "E:/videos_3"
	path_token = "./token.json"
)

func main() {
	if err := godotenv.Load(); err != nil {
		panic("error: Loading .env file")
	}
	fmt.Println(".env file:", true)

	// Create the OAuth2 configuration.
	config := &oauth2.Config{
		ClientID:     os.Getenv("MAL_CLIENT_ID"),
		ClientSecret: os.Getenv("MAL_CLIENT_SECRET"),
		Scopes:       []string{"profile"},
		Endpoint: oauth2.Endpoint{
			TokenURL: "https://myanimelist.net/v1/oauth2/token",
			AuthURL:  "https://myanimelist.net/v1/oauth2/authorize",
		},
	}

	if err := configs.Init(); err != nil {
		panic(err)
	}
	fmt.Println("Cassandra init:", true)
	defer configs.Session.Close()

	// Charge le token existant à partir d'un fichier.
	existingToken, err := loadExistingToken(path_token)
	if err != nil {
		panic(err)
	}

	// Génère un nouveau token en utilisant le token d'actualisation du token existant.
	newToken, err := generateNewTokenRefresh(config, existingToken.RefreshToken)
	if err != nil {
		panic(err)
	}

	// Ouvrez le fichier en mode écriture. Si le fichier n'existe pas, il sera créé.
	file, err := os.OpenFile(path_token, os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	// Encodez l'objet en JSON.
	encoded, err := json.MarshalIndent(newToken, "", " ")
	if err != nil {
		panic(err)
	}

	// Écrivez l'objet JSON encodé dans le fichier.
	if err := os.WriteFile(path_token, encoded, 0644); err != nil {
		panic(err)
	}
	fmt.Println("New token saved:", true)

	if err := clean.AnimeCleanFolder(path_main); err != nil {
		panic(err)
	}
	fmt.Println("Folder cleaning:", true)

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
	routes.AnimeRoute(router)
	routes.VideoRoute(router)
	routes.UserRoute(router)
	routes.StatusRoute(router)
	router.Run(":3030")
}

// generateNewToken generates a new token using the provided refresh token and oauth2 configuration.
func generateNewTokenRefresh(config *oauth2.Config, refreshToken string) (*oauth2.Token, error) {
	// Use the token source to get an updated token.
	tokenSource := config.TokenSource(context.Background(), &oauth2.Token{RefreshToken: refreshToken})
	return tokenSource.Token()
}

// loadExistingToken loads an existing token from a file.
func loadExistingToken(tokenFilePath string) (*oauth2.Token, error) {
	// Open the token file.
	file, err := os.Open(tokenFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open token file: %v", err)
	}
	defer file.Close()

	// Decode the token from the file.
	var token oauth2.Token
	if err := json.NewDecoder(file).Decode(&token); err != nil {
		return nil, fmt.Errorf("failed to decode token: %v", err)
	}
	return &token, nil
}

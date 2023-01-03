package controllers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/cpasneedles/gossandra/structs"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
)

const malApiUrl = "https://api.myanimelist.net/v2/anime/"

func GetAnime() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var dir = ctx.Query("anime")

		if _, err := os.Open(dir); err != nil {
			ctx.JSON(http.StatusInternalServerError, structs.Response_error{
				Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
				Error:    err.Error(),
			})
			return
		}

		var animes []string
		dirEntry, err := os.ReadDir(dir)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, structs.Response_error{
				Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
				Error:    err.Error(),
			})
			return
		}
		for _, entry := range dirEntry {
			if entry.Name() != "test" {
				resp, err := http.Get(malApiUrl + "?q=one&limit=4")
				if err != nil {
					ctx.JSON(http.StatusInternalServerError, structs.Response_error{
						Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
						Error:    err.Error(),
					})
					return
				}

				fmt.Println(resp)

				animes = append(animes, entry.Name())
			}
		}
		ctx.JSON(http.StatusOK, structs.Response_anime_test{Response: structs.Response{Code: http.StatusOK, Message: "OK!"}, Animes: animes})
	}
}

func GetAnimeMal() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var query = ctx.Query("anime")

		resp, err := http.Get("https://api.myanimelist.net/v2/anime?q=" + query + "&limit=1")
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, structs.Response_error{
				Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
				Error:    err.Error(),
			})
			return
		}

		file, err := os.Open("./token.json")
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, structs.Response_error{
				Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
				Error:    err.Error(),
			})
			return
		}
		defer file.Close()

		// Decode the token from the file.
		var token oauth2.Token
		if err := json.NewDecoder(file).Decode(&token); err != nil {
			ctx.JSON(http.StatusInternalServerError, structs.Response_error{
				Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
				Error:    err.Error(),
			})
			return
		}

		ctx.Header("Authorization", fmt.Sprintf("%s %s", token.TokenType, token.AccessToken))
		ctx.Header("Content-Type", "applicaton/json")

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, structs.Response_error{
				Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
				Error:    err.Error(),
			})
			return
		}

		ctx.JSON(resp.StatusCode, body)
	}
}

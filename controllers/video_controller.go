package controllers

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/cpasneedles/gossandra/structs"
	"github.com/gin-gonic/gin"
)

func GetFile() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Récupérer le nom de l'anime à partir de l'URL
		path, isPath := ctx.GetQuery("path")
		if isPath {
			if _, err := os.Stat("E:/videos_3" + path); os.IsNotExist(err) {
				ctx.JSON(http.StatusFound, structs.Response_error{
					Response: structs.Response{Code: http.StatusNotFound, Message: "File not found"},
					Error:    err.Error(),
				})
				return
			} else if err != nil {
				ctx.JSON(http.StatusInternalServerError, structs.Response_error{
					Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
					Error:    err.Error(),
				})
				return
			}

			http.ServeFile(ctx.Writer, ctx.Request, "E:/videos_3/"+path)
		} else {
			ctx.JSON(http.StatusNotFound, structs.Response{Code: http.StatusNotFound, Message: "Not found"})
			return
		}
	}
}

func GetHMLVideo() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		htmlFile, err := os.Open("C:/Users/garla/Desktop/Gossandra/controllers/videoHTML.html")
		if err != nil {
			http.Error(ctx.Writer, "Error reading file", http.StatusInternalServerError)
			return
		}
		defer htmlFile.Close()

		html, err := io.ReadAll(htmlFile)
		if err != nil {
			http.Error(ctx.Writer, "Error reading file", http.StatusInternalServerError)
			return
		}

		var t = strings.Split(htmlFile.Name(), "/")[len(strings.Split(htmlFile.Name(), "/"))-1]
		extractFileName := strings.Split(t, ".")[len(strings.Split(t, "."))-2]

		sourceValue := "http://localhost:3030/stream" //"http://localhost:3030/stream?path=/test/oui.mkv"
		html = bytes.Replace(html, []byte("{source}"), []byte(sourceValue), -1)
		html = bytes.Replace(html, []byte("{title}"), []byte(extractFileName), 1)

		ctx.Header("Content-Type", "text/html")
		http.ServeContent(ctx.Writer, ctx.Request, "videoHTML.html", time.Now(), bytes.NewReader(html))
	}
}

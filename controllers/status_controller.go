package controllers

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/cpasneedles/gossandra/responses"
	"github.com/gin-gonic/gin"
)

func getUrl(url string) responses.GlobalResponse {
	start := time.Now()
	response, err := http.Get(url)
	if err != nil {
		strErr := fmt.Sprint(err)
		if strings.Contains(strErr, "unsupported protocol scheme") {
			return responses.GlobalResponse{Status: http.StatusInternalServerError, Message: "Url need 'http(s)://'."}
		}
		return responses.GlobalResponse{Status: http.StatusInternalServerError}
	}
	defer response.Body.Close()
	elapsed := fmt.Sprintf("%f", time.Since(start).Seconds())
	return responses.GlobalResponse{Status: http.StatusOK, Message: "http.Get to " + url + " took " + elapsed + " seconds."}
}

func Heartbeat(ctx *gin.Context) {
	urlQuery := ctx.Request.URL.Query().Get("url")
	u, err := url.ParseRequestURI(urlQuery)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, responses.GlobalResponse{Status: http.StatusInternalServerError, Message: "Invalid URL."})
		return
	}
	t := getUrl(u.String())
	ctx.JSON(t.Status, t)
}

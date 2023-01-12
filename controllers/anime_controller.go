package controllers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/cpasneedles/gossandra/structs"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
)

const malApiUrl = "https://api.myanimelist.net/v2/anime"

func GetAnimeMal() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Récupérez le query "anime" de la requête
		query, isQuery := ctx.GetQuery("anime")
		if !isQuery {
			// Si le query est manquant ou invalide, renvoyez une réponse Bad Request
			ctx.JSON(http.StatusBadRequest, structs.Response{
				Code: http.StatusBadRequest, Message: "Bad Request: the query is invalid",
			})
			return
		}

		// Ouvrez le fichier de jeton
		file, err := os.Open("./token.json")
		if err != nil {
			// Si il y a une erreur lors de l'ouverture du fichier, renvoyez une réponse Internal Server Error
			ctx.JSON(http.StatusInternalServerError, structs.Response_error{
				Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
				Error:    err.Error(),
			})
			return
		}
		defer file.Close()

		// Décodez le jeton du fichier
		var token oauth2.Token
		if err := json.NewDecoder(file).Decode(&token); err != nil {
			// Si il y a une erreur lors du décodage du jeton, renvoyez une réponse Internal Server Error
			ctx.JSON(http.StatusInternalServerError, structs.Response_error{
				Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
				Error:    err.Error(),
			})
			return
		}

		dirEntry, err := os.ReadDir(query)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, structs.Response_error{
				Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
				Error:    err.Error(),
			})
			return
		}

		var nodes []structs.AnimeDetail

		for _, entry := range dirEntry {
			if entry.Name() != "test" {
				req, err := http.NewRequest("GET", fmt.Sprintf("%s?q=%s", malApiUrl, entry.Name()), nil)
				if err != nil {
					ctx.JSON(http.StatusInternalServerError, structs.Response_error{
						Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
						Error:    err.Error(),
					})
					return
				}
				req.Header.Add("Authorization", fmt.Sprintf("%s %s", token.TokenType, token.AccessToken))

				client := &http.Client{}
				resp, err := client.Do(req)
				if err != nil {
					ctx.JSON(http.StatusInternalServerError, structs.Response_error{
						Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
						Error:    err.Error(),
					})
					return
				}
				defer resp.Body.Close()

				if resp.StatusCode != http.StatusOK {
					ctx.JSON(resp.StatusCode, structs.Response{
						Code:    resp.StatusCode,
						Message: "Error: the request to the MAL API failed",
					})
					return
				}

				var search structs.AnimeSearch
				if err := json.NewDecoder(resp.Body).Decode(&search); err != nil {
					ctx.JSON(http.StatusInternalServerError, structs.Response_error{
						Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
						Error:    err.Error(),
					})
					return
				}

				animeDirEntry, err := os.ReadDir(fmt.Sprintf("%s/%s", query, entry.Name()))
				if err != nil {
					ctx.JSON(http.StatusInternalServerError, structs.Response_error{
						Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
						Error:    err.Error(),
					})
					return
				}

				var seasons []structs.Season
				for _, seasonEntry := range animeDirEntry {
					var season structs.Season

					season.Number, err = strconv.Atoi(seasonEntry.Name())
					if err != nil {
						ctx.JSON(http.StatusInternalServerError, structs.Response_error{
							Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
							Error:    err.Error(),
						})
						return
					}

					files, err := os.ReadDir(fmt.Sprintf("%s/%s/%s", query, entry.Name(), seasonEntry.Name()))
					if err != nil {
						ctx.JSON(http.StatusInternalServerError, structs.Response_error{
							Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
							Error:    err.Error(),
						})
						return
					}

					for _, file := range files {
						// Ignorez les fichiers qui ne sont pas des fichiers de sous-titres ou de vidéos
						if !strings.HasSuffix(file.Name(), ".vtt") && !strings.HasSuffix(file.Name(), ".mp4") && !strings.HasSuffix(file.Name(), ".aac") {
							continue
						}

						// Séparez le nom du fichier en différentes parties
						parts := strings.Split(file.Name(), "_")
						if len(parts) < 2 {
							// Si le nom du fichier n'a pas la bonne forme, ignorez le fichier
							continue
						}

						// Récupérez le numéro de l'épisode
						number, err := strconv.Atoi(parts[0])
						if err != nil {
							// Si le numéro de l'épisode n'est pas un entier valide, ignorez le fichier
							continue
						}

						// Vérifiez si l'épisode est déjà dans le tableau
						var episode *structs.Episode
						for i, e := range season.Episodes {
							if e.Number == number {
								episode = &season.Episodes[i]
								break
							}
						}

						if episode == nil {
							// Si l'épisode n'est pas encore dans le tableau, ajoutez-le
							episode = &structs.Episode{Number: number}
							season.Episodes = append(season.Episodes, *episode)
						}

						if strings.HasSuffix(file.Name(), "vtt") {
							var lang string
							if len(parts) > 2 {
								lang = strings.TrimSuffix(parts[2], ".vtt")
							}

							var name = strings.TrimSuffix(parts[1], ".vtt")
							name = strings.TrimSuffix(name, "-cc")
							name = strings.ReplaceAll(name, "-", " ")
							if len(name) <= 3 && len(parts) == 2 {
								lang = name
								name = ""
							}

							episode.Subtitle = append(episode.Subtitle, struct {
								Name     string `json:"name"`
								Language string `json:"language"`
								Cc       bool   `json:"cc"`
								Source   string "json:\"source\""
							}{
								Name:     name,
								Language: lang,
								Cc:       strings.Contains(file.Name(), "cc"),
								Source:   file.Name(),
							})
						} else if strings.HasSuffix(file.Name(), "aac") {
							var lang string
							if len(parts) > 2 {
								lang = strings.TrimSuffix(parts[2], ".aac")
							}

							var name = strings.TrimSuffix(parts[1], ".aac")
							if len(name) <= 3 && len(parts) == 2 {
								lang = name
								name = ""
							}

							episode.Audio = append(episode.Audio, struct {
								Name     string "json:\"name\""
								Language string "json:\"language\""
								Source   string "json:\"source\""
							}{
								Name:     name,
								Language: lang,
								Source:   file.Name(),
							},
							)
						} else if strings.HasSuffix(file.Name(), ".mp4") {
							resolution := strings.Split(strings.Split(strings.TrimSuffix(file.Name(), ".mp4"), "_")[1], "x")
							width, _ := strconv.Atoi(resolution[0])
							height, _ := strconv.Atoi(resolution[1])
							episode.Video = append(episode.Video, struct {
								WidthPixel  int    "json:\"width_pixel\""
								HeightPixel int    "json:\"height_pixel\""
								Source      string "json:\"source\""
							}{
								WidthPixel:  width,
								HeightPixel: height,
								Source:      file.Name(),
							},
							)
						}
					}

					seasons = append(seasons, season)
				}

				for _, item := range search.Data {
					if strings.EqualFold(strings.ToLower(item.Node.Title),
						strings.ToLower(strings.ReplaceAll(entry.Name(), "-", " ")),
					) {
						var fields = []string{
							"id", "title", "main_picture", "alternative_titles", "start_date", "end_date", "synopsis", "mean", "rank",
							"popularity", "num_list_users", "num_scoring_users", "nsfw", "created_at", "updated_at", "media_type",
							"status", "genres", "my_list_status", "num_episodes", "start_season", "broadcast", "source", "average_episode_duration",
							"rating", "pictures", "background", "related_anime", "recommendations", "studios", "statistics",
						}

						req, err = http.NewRequest("GET", fmt.Sprintf("%s/%d?fields=%s", malApiUrl, item.Node.ID, strings.Join(fields, ",")), nil)
						if err != nil {
							ctx.JSON(http.StatusInternalServerError, structs.Response_error{
								Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
								Error:    err.Error(),
							})
							return
						}
						req.Header.Add("Authorization", fmt.Sprintf("%s %s", token.TokenType, token.AccessToken))

						client := &http.Client{}
						resp, err := client.Do(req)
						if err != nil {
							ctx.JSON(http.StatusInternalServerError, structs.Response_error{
								Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
								Error:    err.Error(),
							})
							return
						}
						defer resp.Body.Close()

						if resp.StatusCode != http.StatusOK {
							ctx.JSON(resp.StatusCode, structs.Response{
								Code:    resp.StatusCode,
								Message: "Error: the request to the MAL API failed",
							})
							return
						}

						body, err := io.ReadAll(resp.Body)
						if err != nil {
							ctx.JSON(http.StatusInternalServerError, structs.Response_error{
								Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
								Error:    err.Error(),
							})
							return
						}

						var detail structs.AnimeDetail
						if err := json.Unmarshal(body, &detail); err != nil {
							ctx.JSON(http.StatusInternalServerError, structs.Response_error{
								Response: structs.Response{Code: http.StatusInternalServerError, Message: "Internal Server Error"},
								Error:    err.Error(),
							})
							return
						}

						detail.Seasons = append(detail.Seasons, seasons...)

						nodes = append(nodes, detail)
					}

				}
			}
		}

		ctx.JSON(http.StatusOK, nodes)
	}
}

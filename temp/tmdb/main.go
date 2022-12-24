package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/cpasneedles/gossandra/temp/tmdb/Struct"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	path, err := os.Open("E:/videos_test2")
	if err != nil {
		panic(err)
	}

	f, err := path.Stat()
	if err != nil {
		panic(err)
	}

	if f.IsDir() {
		files, err := os.ReadDir(path.Name())
		if err != nil {
			panic(err)
		}
		for _, file := range files {
			path, err := os.Open(path.Name() + "/" + file.Name())
			if err != nil {
				panic(err)
			}

			f, err := path.Stat()
			if err != nil {
				panic(err)

			}

			if f.IsDir() {
				files, err := os.ReadDir(path.Name())
				if err != nil {
					panic(err)

				}

				var isAlreadyReq []string

				for _, file := range files {
					path, err := os.Open(path.Name() + "/" + file.Name())
					if err != nil {
						panic(err)

					}

					f, err := path.Stat()
					if err != nil {
						panic(err)
					}

					if !contains(isAlreadyReq, f.Name()) {
						const key = "0d511b72178f579b9caba923403584ad"

						test := "One Piece"

						req, err := http.Get("https://api.themoviedb.org/3/search/multi?api_key=" + key + "&language=fr&query=" + strings.ReplaceAll(test, " ", "%20"))
						if err != nil {
							panic(err)
						}
						defer req.Body.Close()

						var videos Struct.Video
						err = json.NewDecoder(req.Body).Decode(&videos)
						if err != nil {
							panic(err)
						}
						//"https://image.tmdb.org/t/p/original"
						if len(videos.Results) > 0 {
							var vid []Struct.Result
							for _, v := range videos.Results {
								if v.Title == test || v.Name == test {
									vid = append(vid, v)
								}
							}
							log.Println("Nombre de titre trouvé:", len(vid))

							video := vid[0]
							req, err := http.Get("https://api.themoviedb.org/3/" + video.Media_type + "/" + strconv.Itoa(video.Id) + "?language=fr&api_key=" + key)
							if err != nil {
								panic(err)
							}
							defer req.Body.Close()

							var detail Struct.Detail
							err = json.NewDecoder(req.Body).Decode(&detail)
							if err != nil {
								panic(err)
							}
							//log.Println(detail)

							if video.Media_type == "tv" {
								var seasons []Struct.Season
								var episodes []Struct.Episode
								for _, s := range detail.Seasons {
									var season Struct.Season

									req, err := http.Get("https://api.themoviedb.org/3/" + video.Media_type + "/" + strconv.Itoa(video.Id) + "/season/" + strconv.Itoa(s.Season_number) + "?language=fr&api_key=" + key)
									if err != nil {
										panic(err)
									}
									defer req.Body.Close()
									err = json.NewDecoder(req.Body).Decode(&season)
									if err != nil {
										panic(err)
									}

									req, err = http.Get("https://api.themoviedb.org/3/" + video.Media_type + "/" + strconv.Itoa(video.Id) + "/season/" + strconv.Itoa(s.Season_number) + "/images?language=fr&api_key=" + key)
									if err != nil {
										panic(err)
									}
									defer req.Body.Close()
									err = json.NewDecoder(req.Body).Decode(&season.Images)
									if err != nil {
										panic(err)
									}

									req, err = http.Get("https://api.themoviedb.org/3/" + video.Media_type + "/" + strconv.Itoa(video.Id) + "/season/" + strconv.Itoa(s.Season_number) + "/videos?language=fr&api_key=" + key)
									if err != nil {
										panic(err)
									}
									defer req.Body.Close()
									err = json.NewDecoder(req.Body).Decode(&season.Videos)
									if err != nil {
										panic(err)
									}

									seasons = append(seasons, season)

									//log.Println(detail.Name, season.Videos)

									log.Println("saison numéro", season.Season_number, "images", season.Images, "poster_path", season.Poster_path)

									for _, e := range season.Episodes {
										req, err = http.Get("https://api.themoviedb.org/3/" + video.Media_type + "/" + strconv.Itoa(video.Id) + "/season/" + strconv.Itoa(s.Season_number) + "/episode/" + strconv.Itoa(e.Episode_number) + "?language=fr&api_key=" + key)
										if err != nil {
											panic(err)
										}
										defer req.Body.Close()

										var episode Struct.Episode
										err = json.NewDecoder(req.Body).Decode(&season)
										if err != nil {
											panic(err)
										}
										episodes = append(episodes, episode)
									}
								}
								log.Println(detail.Name, detail.Id, len(seasons), len(episodes))
								//log.Println(seasons[0].Episodes[10].Overview)
								//log.Println(detail.Name, "nombre de saison(s):", len(seasons))
							} else {
								log.Println(video.Title, video.Media_type)
							}
						} else {
							panic("AUCUN titre TROUVÉ SUR TMDB!!!")
						}

						if f.IsDir() {
							files, err := os.ReadDir(path.Name())
							if err != nil {
								panic(err)
							}
							for _, file := range files {
								path, err := os.Open(path.Name() + "/" + file.Name())
								if err != nil {
									panic(err)
								}

								f, err := path.Stat()
								if err != nil {
									panic(err)
								}

								if f.IsDir() {
									new := path.Name()
									if strings.Contains(f.Name(), "Season") {
										new = strings.Replace(path.Name(), strings.Split(path.Name(), "/")[len(strings.Split(path.Name(), "/"))-1], "", 1) + strings.Replace(f.Name(), "Season ", "Saison_", 1)
										err = os.Rename(path.Name(), new)
										if err != nil {
											panic(err)
										}
										log.Println(new + " | Le dossier de 'SAISON' a bien été renommé.")
									}

									files, err := os.ReadDir(new)
									if err != nil {
										panic(err)
									}

									for _, file := range files {
										path, err := os.Open(new + "/" + file.Name())
										if err != nil {
											panic(err)
										}

										f, err := path.Stat()
										if err != nil {
											panic(err)
										}

										if !f.IsDir() {
											t := strings.Replace(path.Name(), strings.Split(path.Name(), "/")[len(strings.Split(path.Name(), "/"))-1], "", 1)

											if strings.HasSuffix(f.Name(), ".ass") {
												new := strings.ReplaceAll(strings.Split(f.Name(), "]")[0]+"]_"+strings.Split(strings.Split(path.Name(), "]")[1], ".")[1], " ", "_") + ".ass"
												log.Println(t + new)

												/*cmd := exec.Command("astisub convert -i " + path.Name() + " -o " + strings.Replace(path.Name(), "ass", "vtt", 1))
												err := cmd.Run()
												if err != nil {
													panic(err)
												}
												log.Println(path.Name(), "converti en VTT gg!")*/
											} else if strings.HasSuffix(f.Name(), ".mp4") {
												path.Close()
												new := strings.ReplaceAll(strings.Split(f.Name(), "]")[0]+"].mp4", " ", "_")
												log.Println(t + new)

												/*err := os.Rename(path.Name(), path.Name())
												if err != nil {
													panic(err)
												}
												log.Println(new + " a bien été renommé.")*/
											} else {
												path.Close()
												err := os.Remove(path.Name())
												if err != nil {
													panic(err)
												} else {
													log.Println(path.Name() + " vient d'être supprimé.")
												}
											}
										} else {
											path.Close()
											err := os.Remove(path.Name())
											if err != nil {
												panic(err)
											} else {
												log.Println(path.Name() + " vient d'être supprimé.")
											}
										}
										path.Close()
									}
								} else {
									log.Println(path.Name() + " est pas un dossier. PAS DE SAISON, MAIS CONTIENT DES FICHIERS")
								}

								path.Close()
							}
						} else {
							log.Println(path.Name() + ", est pas un dossier.")
						}

						path.Close()
						isAlreadyReq = append(isAlreadyReq, f.Name())
					}
				}
			} else {
				log.Println(path.Name() + ", est pas un dossier.")
			}
		}
	} else {
		log.Println(path.Name() + ", est pas un dossier.")
	}

	path.Close()
}

func contains(s []string, str string) bool {
	for _, v := range s {
		if v == str {
			return true
		}
	}

	return false
}

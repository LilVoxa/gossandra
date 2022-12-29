package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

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

// Structure représentant une piste dans un fichier mkv
type Track struct {
	ID       int
	Name     string
	Language string
	Type     string
}

func analyserMkvInfo(mkvInfo string) []Track {
	var tracks []Track
	scanner := bufio.NewScanner(strings.NewReader(mkvInfo))
	regex := regexp.MustCompile(`^\| \+ Piste$`)
	regexNumero := regexp.MustCompile(`^\|  \+ Numéro de la piste: (\d+)`)
	regexNom := regexp.MustCompile(`^\|  \+ Nom: (.+)$`)
	regexLangue := regexp.MustCompile(`^\|  \+ Langue : (.+)$`)
	regexType := regexp.MustCompile(`^\|  \+ Type de piste: (.+)$`)
	var track Track
	for scanner.Scan() {
		line := scanner.Text()
		if regex.MatchString(line) {
			if track.ID > 1 {
				tracks = append(tracks, track)
			}
			track = Track{}
		} else if matches := regexNumero.FindStringSubmatch(line); len(matches) == 2 {
			id, err := strconv.Atoi(matches[1])
			if err != nil {
				panic(fmt.Sprint("L'ID de la piste n'est pas un INT:", err))
			}
			track.ID = id - 1
		} else if matches := regexNom.FindStringSubmatch(line); len(matches) == 2 {
			track.Name = matches[1]
		} else if matches := regexLangue.FindStringSubmatch(line); len(matches) == 2 {
			track.Language = matches[1]
		} else if matches := regexType.FindStringSubmatch(line); len(matches) == 2 {
			track.Type = matches[1]
		}

		fmt.Println("LANG TEST:", regexLangue.FindStringSubmatch(line))
	}
	if track.ID > 1 {
		tracks = append(tracks, track)
	}
	return tracks
}

// Repertoire du fichier MKV
var input = "E:/videos_3/test/test.mkv"

// Output des infos du fichier mkv
var output = strings.Trim(input, ".mkv") + "_info.txt"

func main() {
	cmd := exec.Command("mkvinfo", input)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Println("Error getting stdout pipe:", err)
		os.Exit(1)
	}

	if err := cmd.Start(); err != nil {
		fmt.Println("Error starting mkvinfo:", err)
		os.Exit(1)
	}

	outputFile, err := os.Create(output)
	if err != nil {
		fmt.Println("Error creating output file:", err)
		os.Exit(1)
	}
	defer outputFile.Close()

	// Copier la sortie de la commande vers le fichier de sortie
	_, err = io.Copy(outputFile, stdout)
	if err != nil {
		fmt.Println("Error copying stdout to file:", err)
		os.Exit(1)
	}

	// Attendre la fin de la commande
	err = cmd.Wait()
	if err != nil {
		fmt.Println("Error waiting for command:", err)
		os.Exit(1)
	}

	info, err := os.Open(output)
	if err != nil {
		fmt.Println("Error opening "+output+" :", err)
		os.Exit(1)
	}
	defer info.Close()

	scanner := bufio.NewScanner(info)
	var mkvInfoString string
	for scanner.Scan() {
		mkvInfoString += scanner.Text() + "\n"
	}

	fmt.Println("test", mkvInfoString)

	tracks := analyserMkvInfo(mkvInfoString)
	for _, piste := range tracks {
		fmt.Printf("Piste %d :\n", piste.ID)
		fmt.Printf("  Nom : %s\n", piste.Name)
		fmt.Printf("  Langue : %s\n", piste.Language)
		fmt.Printf("  Type : %s\n", piste.Type)
	}

	// Extraire tous les sous-titres du fichier mkv au format SRT
	// output, err = exec.Command("mkvextract", "tracks", filePath, "2:E:/videos_3/test/en.vtt").Output()
	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }
	// fmt.Println(strings.TrimSpace(string(output)))

	// Convertir les sous-titres au format WebVTT
	// _, err = exec.Command("ffmpeg", "-i", "E:/videos_3/test/subs.ass", "-c:s", "webvtt", "E:/videos_3/test/subs.vtt").Output()
	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }

	// Réfusionner le fichier mkv avec les sous-titres au format WebVTT
	// output, err = exec.Command("ffmpeg", "-i", filePath, "-i", "E:/videos_3/test/subs.vtt", "-c:v", "copy", "-c:a", "copy", "-c:s", "mov_text", "-f", "mp4", "E:/videos_3/test/output.mp4").Output()
	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }

	if err := godotenv.Load(); err != nil {
		panic("Error loading .env file")
	}
	fmt.Println(".env file done.")

	if err := clean.AnimeCleanFolder("E:/video_test"); err != nil {
		panic(err)
	}
	fmt.Println("Folder cleaning done.")

	type Result struct {
		Poster_path       string      `json:"poster_path"`
		Adult             bool        `json:"adult"`
		Overview          string      `json:"overview"`
		Release_date      string      `json:"release_date"`
		Original_title    string      `json:"original_title"`
		Original_name     string      `json:"original_name"`
		Genre_ids         []int       `json:"genre_ids"`
		Id                int         `json:"id"`
		Media_type        string      `json:"media_type"`
		Origin_country    []string    `json:"origin_country"`
		First_air_date    string      `json:"first_air_date"`
		Original_language string      `json:"original_language"`
		Title             string      `json:"title"`
		Name              string      `json:"name"`
		Backdrop_path     string      `json:"backdrop_path"`
		Popularity        json.Number `json:"popularity"`
		Vote_count        int         `json:"vote_count"`
		Video             bool        `json:"video"`
		Vote_average      json.Number `json:"vote_average"`
	}

	type TmdbResponse struct {
		Page         int                      `json:"page"`
		TotalResults int                      `json:"total_results"`
		TotalPages   int                      `json:"total_pages"`
		Results      []map[string]interface{} `json:"results"`
	}

	var result TmdbResponse

	anime, err := getAnime("One Piece")
	if err != nil {
		panic(err)
	}

	if err := json.Unmarshal(anime, &result); err != nil {
		panic(err)
	}
	fmt.Println(result.Results)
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
	routes.VideoRoute(router)
	routes.UserRoute(router)
	routes.StatusRoute(router)
	router.Run(":3030")
}

const (
	language = "fr-FR"
	baseURL  = "https://api.themoviedb.org/3/"
)

func getAnime(name string) ([]byte, error) {
	// Créer une instance de http.Client
	client := &http.Client{
		Timeout: time.Second * 10,
	}

	// Créer une requête HTTP avec l'URL de l'API TMDB et le paramètre d'ID de l'anime
	req, err := http.NewRequest("GET", baseURL+"search/multi?query="+name+"&language="+language, nil)
	if err != nil {
		return nil, err
	}

	// Ajouter l'en-tête d'autorisation avec votre clé API TMDB
	req.Header.Add("Authorization", "Bearer "+os.Getenv("TMDB_KEY_V4"))
	req.Header.Add("Content-Type", "application/json;charset=utf-8")

	// Exécuter la requête HTTP
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	// Vérifier si la réponse a réussi (code HTTP 200)
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error: API returned status code %d", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		panic(err)
	}

	return body, nil
}

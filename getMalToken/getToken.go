package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"golang.org/x/oauth2"
)

type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Birthday string `json:"birthday"`
	Location string `json:"location"`
	JoinedAt string `json:"joined_at"`
	Picture  string `json:"picture"`
}

// getNewCodeVerifier generates a new Code Verifier for the authorization process.
func getNewCodeVerifier() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	b := make([]byte, 128)
	for i := range b {
		b[i] = byte(r.Intn(26) + 'a')
	}
	return string(b)
}

// getAuthorizationURL generates the URL needed to authorize the application.
func getAuthorizationURL(config *oauth2.Config, codeChallenge string) string {
	return config.AuthCodeURL(codeChallenge, oauth2.SetAuthURLParam("code_challenge", codeChallenge))
}

// generateNewToken generates a new token using the provided authorization code and code verifier.
func generateNewToken(config *oauth2.Config, authorizationCode string, codeVerifier string) (*oauth2.Token, error) {
	// Exchange the authorization code for a token.
	token, err := config.Exchange(context.Background(), authorizationCode, oauth2.SetAuthURLParam("code_verifier", codeVerifier))
	if err != nil {
		return nil, err
	}

	// Encodez l'objet en JSON.
	encoded, err := json.MarshalIndent(token, "", " ")
	if err != nil {
		panic(err)
	}

	// Écrivez l'objet JSON encodé dans le fichier.
	if err := os.WriteFile("./token.json", encoded, 0644); err != nil {
		panic(err)
	}

	return token, nil
}

// printUserInfo makes an authenticated request to the API and prints the user's name.
func printUserInfo(accessToken string) {
	client := &http.Client{}

	req, err := http.NewRequest("GET", "https://api.myanimelist.net/v2/users/@me", nil)
	if err != nil {
		log.Fatal(err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))

	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("failed to get user info")
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("failed to get user info: %s", string(data))
	}

	var user User
	err = json.Unmarshal(data, &user)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\n>>> Greetings %s! <<<\n", user.Name)
}

func main() {
	if err := godotenv.Load("./.env"); err != nil {
		panic("error: Loading .env file")
	}
	fmt.Println(".env file: done.")

	// Generate a new code verifier.
	codeVerifier := getNewCodeVerifier()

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

	// Print the authorization URL.
	authURL := getAuthorizationURL(config, codeVerifier)
	fmt.Printf("Authorize your application by clicking here: %s\n", authURL)

	// Wait for the authorization code to be provided.
	fmt.Print("Enter the authorization code: ")
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		log.Fatal("Error de fou furieux")
	}
	authorizationCode := scanner.Text()

	// Use the authorization code to generate a new token.
	token, err := generateNewToken(config, authorizationCode, codeVerifier)
	if err != nil {
		log.Fatal(err)
	}

	// Use the token to make authenticated requests.
	printUserInfo(token.AccessToken)
}

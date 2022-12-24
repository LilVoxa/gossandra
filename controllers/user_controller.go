package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	Database "github.com/cpasneedles/gossandra/configs"
	"github.com/cpasneedles/gossandra/models"
	"github.com/cpasneedles/gossandra/responses"
	"github.com/gin-gonic/gin"
	"github.com/gocql/gocql"
	"github.com/golang-jwt/jwt"
	"github.com/google/uuid"
	"github.com/ivanmrchk/gravatar"
	"golang.org/x/crypto/bcrypt"
)

var (
	user  models.User
	query string
)

func tknExpMin(min int) time.Time {
	expirationTime := time.Now().Add(time.Minute * time.Duration(min))
	return expirationTime
}

var numDefault = 129600
var expirationTime time.Time

type heartbeatResponse struct {
	Status  string `json:"status"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func GetHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var (
			id    gocql.UUID
			user  string
			users []map[string]interface{}
			err   error
		)
		user = ctx.Param("user")
		if len(user) > 0 {
			id, err = gocql.ParseUUID(user)
			if err != nil {
				ctx.JSON(http.StatusBadRequest, heartbeatResponse{Status: "Bad Request", Code: http.StatusBadRequest, Message: "Invalid UUID."})
				return
			}
			users, err = getUserByID(id)
			if err != nil || len(users) < 1 {
				ctx.JSON(http.StatusBadRequest, heartbeatResponse{Status: "Bad Request", Code: http.StatusBadRequest, Message: "User not found."})
				return
			} else {
				ctx.JSON(http.StatusOK, users)
			}
		} else {
			users, err := getUsers()
			if err != nil || len(users) < 1 {
				ctx.JSON(http.StatusInternalServerError, heartbeatResponse{Status: "Internal Server Error", Code: http.StatusInternalServerError, Message: "Users not found."})
				return
			}
			ctx.JSON(http.StatusOK, users)
		}
	}
}

func PostHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Header("Content-Type", "application/json")
		json.NewDecoder(ctx.Request.Body).Decode(&user)
		query = `SELECT id FROM users WHERE email = ? LIMIT 1 ALLOW FILTERING`
		res, _ := Database.Session.Query(query, user.Email).Iter().SliceMap()
		if len(res) > 0 {
			ctx.Writer.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Bad Request", Code: http.StatusBadRequest, Message: "Your email has already been registered."})
			return
		} else {
			if len(user.Username) < 3 {
				ctx.Writer.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Bad Request", Code: http.StatusBadRequest, Message: "Username must contain at least 3 characters."})
				return
			} else {
				isSaved, err := addUser(&user)
				if !isSaved || err != nil {
					ctx.Writer.WriteHeader(http.StatusInternalServerError)
					json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Internal Server Error", Code: http.StatusInternalServerError, Message: fmt.Sprint(err)})
					return
				}

				ctx.Writer.WriteHeader(http.StatusOK)
				json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "OK", Code: http.StatusOK, Message: "Account created."})
			}
		}
	}
}

func DeleteUser() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Header("Content-Type", "application/json")
		var (
			id       gocql.UUID
			idString string
			err      error
			users    []map[string]interface{}
		)
		idString = ctx.Param("id")
		if len(idString) > 0 {
			id, err = gocql.ParseUUID(idString)
			if err != nil {
				ctx.JSON(http.StatusBadRequest, responses.GlobalResponse{Status: http.StatusBadRequest, Message: "Invalid UUID."})
				return
			} else {
				users, err = getUserByID(id)
				if err != nil || len(users) < 1 {
					ctx.JSON(http.StatusBadRequest, responses.GlobalResponse{Status: http.StatusBadRequest, Message: "User not found."})
					return
				}
			}
			query = `DELETE FROM users WHERE id = ?`
			if err := Database.Session.Query(query, id).Exec(); err != nil {
				fmt.Println(err)
				ctx.JSON(http.StatusInternalServerError, responses.GlobalResponse{Status: http.StatusInternalServerError})
				return
			}
			ctx.JSON(http.StatusOK, responses.GlobalResponse{Status: http.StatusOK, Message: "User has been deleted."})
		} else {
			ctx.JSON(http.StatusBadRequest, responses.GlobalResponse{Status: http.StatusBadRequest, Message: "You need to set the ID as params."})
		}
	}
}

var jwtKey = os.Getenv("JWT_KEY")

type Claims struct {
	ID gocql.UUID `json:"id"`
	jwt.StandardClaims
}

type Token struct {
	Value   string `json:"value"`
	Expires string `json:"expires"`
}

var (
	minLoginAttempts = 10
	maxLoginAttempts = 50
	retryInterval    = 10
)

func canLogin(userID gocql.UUID) (bool, int, error) {
	var failedAttempts int

	if err := Database.Session.Query(`SELECT failed_login_attempts FROM login_attempts WHERE id = ?`, userID).Scan(&failedAttempts); err != nil {
		if err == gocql.ErrNotFound {
			if err := Database.Session.Query(`UPDATE login_attempts SET failed_login_attempts += 0 WHERE id = ?`, userID).Exec(); err != nil {
				return false, http.StatusInternalServerError, fmt.Errorf("failed to create new entry in login_attempts table: %v", err)
			}
			return true, http.StatusOK, nil
		}
		return false, http.StatusInternalServerError, fmt.Errorf("failed to retrieve failed login attempts: %v", err)
	}

	if failedAttempts == 20 {
		retryInterval = 20
	} else if failedAttempts == 30 {
		retryInterval = 30
	} else if failedAttempts == maxLoginAttempts {
		retryInterval = 60
	}

	var lastLoginTime time.Time
	if err := Database.Session.Query(`SELECT last_login_time FROM users WHERE id = ?`, userID).Scan(&lastLoginTime); err != nil {
		if err == gocql.ErrNotFound {
			return false, http.StatusNotFound, fmt.Errorf("user not found")
		}
		return false, http.StatusInternalServerError, fmt.Errorf("failed to retrieve last login time: %v", err)
	}

	remainingTime := time.Duration(retryInterval)*time.Minute - time.Since(lastLoginTime)

	if failedAttempts == maxLoginAttempts && time.Since(lastLoginTime) >= time.Duration(retryInterval)*time.Minute {
		if err := Database.Session.Query(`UPDATE login_attempts SET failed_login_attempts -=`+strconv.Itoa(failedAttempts)+` WHERE id = ?`, userID).Exec(); err != nil {
			return false, http.StatusInternalServerError, fmt.Errorf("failed to reset failed login attempts: %v", err)
		}
		return true, http.StatusOK, nil
	}

	if (failedAttempts == minLoginAttempts || failedAttempts == 20 || failedAttempts == 30 || failedAttempts == maxLoginAttempts) && remainingTime > 0*time.Minute &&
		remainingTime < time.Duration(retryInterval)*time.Minute {
		return false, http.StatusUnauthorized, fmt.Errorf("your account connection has been temporarily suspended for %d minutes. %.2f minutes left", retryInterval, remainingTime.Minutes())
	}

	return true, http.StatusOK, nil
}

func Login() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Header("Content-Type", "application/json")

		err := json.NewDecoder(ctx.Request.Body).Decode(&user)
		if err != nil {
			ctx.Writer.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Bad Request", Code: http.StatusBadRequest, Message: "Invalid body."})
			return
		}

		iter, err := Database.Session.Query(`SELECT * FROM users WHERE email = ? LIMIT 1 ALLOW FILTERING`, user.Email).Iter().SliceMap()
		if err != nil {
			ctx.Writer.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Internal Server Error", Code: http.StatusInternalServerError, Message: err.Error()})
			return
		}

		if len(iter) == 0 {
			ctx.Writer.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Bad Request", Code: http.StatusBadRequest, Message: "User not found."})
			return
		}

		id := fmt.Sprint(iter[0]["id"])
		uuid, err := gocql.ParseUUID(id)
		if err != nil {
			ctx.Writer.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Bad Request", Code: http.StatusBadRequest, Message: "Invalid UUID."})
			return
		}

		var status string
		isWaiting, statusCode, err := canLogin(uuid)
		if err != nil {
			if statusCode == http.StatusInternalServerError {
				status = "Internal Server Error"
			} else if statusCode == http.StatusOK {
				status = "OK"
			} else if statusCode == http.StatusUnauthorized {
				status = "Unauthorized"
			}

			ctx.Writer.WriteHeader(statusCode)
			json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: status, Code: statusCode, Message: err.Error()})
			return
		}

		if isWaiting {
			query = "UPDATE users SET last_login_time = ? WHERE id = ?"
			if err := Database.Session.Query(query, time.Now(), id).Exec(); err != nil {
				ctx.Writer.WriteHeader(http.StatusOK)
				json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Internal Server Error", Code: http.StatusInternalServerError, Message: err.Error()})
				return
			}

			hashedPassword := iter[0]["password"].(string)
			err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(user.Password))
			if err != nil {
				query := `UPDATE login_attempts SET failed_login_attempts += 1 WHERE id = ?`
				if err := Database.Session.Query(query, uuid).Exec(); err != nil {
					ctx.Writer.WriteHeader(http.StatusInternalServerError)
					json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Internal Server Error", Code: http.StatusInternalServerError, Message: err.Error()})
					return
				}
				ctx.Writer.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Unauthorized", Code: http.StatusUnauthorized, Message: "Invalid password."})
				return
			}

			n := fmt.Sprint(iter[0]["token_expirein"])
			num, err := strconv.Atoi(n)
			if err != nil {
				num = numDefault
			}
			expirationTime = tknExpMin(num)

			claims := &Claims{
				ID: uuid,
				StandardClaims: jwt.StandardClaims{
					ExpiresAt: expirationTime.Unix(),
				},
			}

			token := jwt.NewWithClaims(jwt.SigningMethodHS512, claims)
			tokenString, err := token.SignedString([]byte(jwtKey))

			if err != nil {
				fmt.Println(err)
				ctx.Writer.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Internal Server Error", Code: http.StatusInternalServerError, Message: err.Error()})
				return
			}

			tkn := Token{Value: tokenString, Expires: expirationTime.String()}

			http.SetCookie(ctx.Writer,
				&http.Cookie{
					Name:    "token",
					Value:   tokenString,
					Expires: expirationTime,
				})

			type heartbeatResponse struct {
				Code   int    `json:"code"`
				Status string `json:"status"`
				Token  `json:"token"`
			}

			ctx.Writer.WriteHeader(http.StatusOK)
			json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "OK", Code: http.StatusOK, Token: tkn})
		} else {
			ctx.Writer.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Internal Server Error", Code: http.StatusInternalServerError, Message: "test"})
			return
		}
	}
}

func IsLoggedIn() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Header("Content-Type", "application/json")

		cookie, err := ctx.Request.Cookie("token")
		if err != nil {
			if err == http.ErrNoCookie {
				ctx.Writer.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Unauthorized", Code: http.StatusUnauthorized, Message: "Cookie not found."})
				return
			}
			ctx.Writer.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Bad Request", Code: http.StatusBadRequest})
			return
		}

		tokenStr := cookie.Value

		claims := &Claims{}

		tkn, err := jwt.ParseWithClaims(tokenStr, claims,
			func(t *jwt.Token) (interface{}, error) {
				return []byte(jwtKey), nil
			})

		if err != nil {
			str := fmt.Sprint(err)

			if err == jwt.ErrSignatureInvalid {
				ctx.Writer.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Unauthorized", Code: http.StatusUnauthorized, Message: "Invalid signature."})
				return
			} else if err == jwt.ErrInvalidKey {
				ctx.Writer.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Unauthorized", Code: http.StatusUnauthorized, Message: "Invalid key."})
				return
			} else if str == "token contains an invalid number of segments" {
				ctx.Writer.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Bad Request", Code: http.StatusBadRequest, Message: "Token contains an invalid number of segments."})
				return
			}

			ctx.Writer.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Bad Request", Code: http.StatusBadRequest})
			return
		}

		if !tkn.Valid {
			ctx.Writer.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Unauthorized", Code: http.StatusUnauthorized, Message: "Invalid token."})
			return
		}

		type heartbeatResponse struct {
			Code   int        `json:"code"`
			Status string     `json:"status"`
			ID     gocql.UUID `json:"id"`
			Token  `json:"token"`
		}

		tokenInfo := Token{Value: tokenStr, Expires: expirationTime.String()}

		ctx.Writer.WriteHeader(http.StatusOK)
		json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "OK", Code: http.StatusOK, ID: claims.ID, Token: tokenInfo})
	}
}

func Refresh() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Header("Content-Type", "application/json")

		cookie, err := ctx.Request.Cookie("token")
		if err != nil {
			if err == http.ErrNoCookie {
				ctx.Writer.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Unauthorized", Code: http.StatusUnauthorized, Message: "Cookie not found."})
				return
			}
			ctx.Writer.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Bad Request", Code: http.StatusBadRequest})
			return
		}

		tokenStr := cookie.Value

		claims := &Claims{}

		tkn, err := jwt.ParseWithClaims(tokenStr, claims,
			func(t *jwt.Token) (interface{}, error) {
				return []byte(jwtKey), nil
			})

		if err != nil {
			if err != nil {
				str := fmt.Sprint(err)

				if err == jwt.ErrSignatureInvalid {
					ctx.Writer.WriteHeader(http.StatusUnauthorized)
					json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Unauthorized", Code: http.StatusUnauthorized, Message: "Invalid signature."})
					return
				} else if err == jwt.ErrInvalidKey {
					ctx.Writer.WriteHeader(http.StatusUnauthorized)
					json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Unauthorized", Code: http.StatusUnauthorized, Message: "Invalid key."})
					return
				} else if str == "token contains an invalid number of segments" {
					ctx.Writer.WriteHeader(http.StatusBadRequest)
					json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Bad Request", Code: http.StatusBadRequest, Message: "Token contains an invalid number of segments."})
					return
				}

				ctx.Writer.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Bad Request", Code: http.StatusBadRequest})
				return
			}

			ctx.Writer.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Bad Request", Code: http.StatusBadRequest})
			return
		}

		if !tkn.Valid {
			ctx.Writer.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Unauthorized", Code: http.StatusUnauthorized, Message: "Invalid token."})
			return
		}

		query := `SELECT * FROM users WHERE email = ? LIMIT 1 ALLOW FILTERING`
		iter, err := Database.Session.Query(query, user.Email).Iter().SliceMap()
		if err != nil {
			fmt.Println(err)
			return
		}

		if len(iter) < 1 {
			ctx.Writer.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Bad Request", Code: http.StatusBadRequest, Message: "Email not found."})
			return
		}

		n := fmt.Sprint(iter[0]["token_expirein"])
		num, err := strconv.Atoi(n)
		if err != nil {
			num = numDefault
		}
		expirationTime = tknExpMin(num)

		claims.ExpiresAt = expirationTime.Unix()

		token := jwt.NewWithClaims(jwt.SigningMethodHS512, claims)
		tokenString, err := token.SignedString([]byte(jwtKey))

		if err != nil {
			ctx.Writer.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "Internal Server Error", Code: http.StatusBadRequest})
			return
		}

		tokenInfo := Token{Value: tokenString, Expires: expirationTime.String()}

		http.SetCookie(ctx.Writer,
			&http.Cookie{
				Name:    "refresh_token",
				Value:   tokenString,
				Expires: expirationTime,
			})

		type heartbeatResponse struct {
			Code   int    `json:"code"`
			Status string `json:"status"`
			Token  `json:"token"`
		}

		ctx.Writer.WriteHeader(http.StatusOK)
		json.NewEncoder(ctx.Writer).Encode(heartbeatResponse{Status: "OK", Code: http.StatusOK, Token: tokenInfo})
	}
}

func HashPassword(password string, saltRounds int) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), saltRounds)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func getUsers() ([]string, error) {
	var user string
	var users []string
	query := `SELECT id FROM users`
	iter := Database.Session.Query(query).Iter()
	for iter.Scan(&user) {
		users = append(users, user)
	}
	if err := iter.Close(); err != nil {
		return nil, err
	}
	return users, nil
}

func getUserByID(userID gocql.UUID) ([]map[string]interface{}, error) {
	query := `SELECT id, username, email, avatar, created_at, last_login_time, verified FROM users WHERE id = ? LIMIT 1 ALLOW FILTERING`
	user, err := Database.Session.Query(query, userID).Iter().SliceMap()
	if err != nil {
		return nil, err
	}
	return user, nil
}

func addUser(user *models.User) (bool, error) {
	avatar := gravatar.GetImg(user.Email)
	password, err := HashPassword(user.Password, 12)
	if err != nil {
		return false, err
	}
	query := `INSERT INTO users(id, username, email, password, avatar, token_expirein, created_at, verified) VALUES (?, ?, ?, ?, ?, 90, ?, false)`
	if err := Database.Session.Query(query).Bind(uuid.New().String(), user.Username, user.Email, password, avatar, time.Now()).Exec(); err != nil {
		return false, err
	}
	return true, nil
}

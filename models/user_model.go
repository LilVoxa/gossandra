package models

import (
	"time"

	"github.com/gocql/gocql"
)

type User struct {
	ID                    gocql.UUID `json:"id"`
	Username              string     `json:"username"`
	Email                 string     `json:"email"`
	Password              string     `json:"password"`
	Avatar                string     `json:"avatar"`
	Created_at            time.Time  `json:"created_at"`
	Token_expirein        int        `json:"token_expirein"`
	Failed_login_attempts int        `json:"failed_login_attempts"`
	Verified              bool       `json:"verified"`
}

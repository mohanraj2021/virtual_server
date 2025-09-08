package token

import (
	"time"
)

type Maker interface {
	CreateToken(username string, email string, role string, duration time.Duration) (string, error)

	VerifyToken(token string) (*Payload, error)
}

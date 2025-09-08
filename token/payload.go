package token

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	ErrTokenInvalid = errors.New("token is invalid")
	ErrTokenExpired = errors.New("token has expired")
)

type Payload struct {
	Id         uuid.UUID
	Username   string
	Email      string
	Role       string
	Created_at time.Time
	Expired_at time.Time
}

// Valid implements jwt.Claims.

func NewPayload(username string, email string, role string, duration time.Duration) (*Payload, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return nil, err
	}
	resp := &Payload{
		Id:         id,
		Username:   username,
		Email:      email,
		Role:       role,
		Created_at: time.Now(),
		Expired_at: time.Now().Add(duration),
	}
	return resp, nil
}

func (p *Payload) Valid() error {
	if time.Now().After(p.Expired_at) {
		return errors.New("toke has expired")
	}
	return nil
}

func (p *Payload) GetExpirationTime() (*jwt.NumericDate, error) {
	return jwt.NewNumericDate(p.Expired_at), nil
}

func (p *Payload) GetIssuedAt() (*jwt.NumericDate, error) {
	return jwt.NewNumericDate(p.Created_at), nil
}

func (p *Payload) GetNotBefore() (*jwt.NumericDate, error) {
	return jwt.NewNumericDate(p.Created_at), nil
}

func (p *Payload) GetIssuer() (string, error) {
	return p.Username, nil
}

func (p *Payload) GetSubject() (string, error) {
	return p.Username, nil
}

func (p *Payload) GetAudience() (jwt.ClaimStrings, error) {
	return []string{p.Username}, nil
}

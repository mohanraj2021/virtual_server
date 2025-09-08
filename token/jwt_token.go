package token

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/virtual_server/logger"
	"go.uber.org/zap"
)

const secreteKeyLen = 32

type JWTMaker struct {
	secretkey string
}

func NewJWTMaker(secretKey string) (Maker, error) {
	if len(secretKey) < secreteKeyLen {
		logger.Log.Error("token error", zap.String("error", "len of error string less than %d"), zap.Int("error", secreteKeyLen))
		return nil, fmt.Errorf("len of error string less than %d", secreteKeyLen)
	}

	return &JWTMaker{secretKey}, nil
}

func (maker *JWTMaker) CreateToken(username string, email string, role string, duration time.Duration) (string, error) {
	payload, err := NewPayload(username, email, role, duration)
	if err != nil {
		logger.Log.Error("token error", zap.String("error", "failed to create payload"), zap.String("error", err.Error()))
		return "", err
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, payload)
	return token.SignedString([]byte(maker.secretkey))
}

func (maker *JWTMaker) VerifyToken(token string) (*Payload, error) {

	keyfunc := func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			logger.Log.Error("token error", zap.String("error", "invalid token method"))
			return nil, ErrTokenInvalid
		}

		return []byte(maker.secretkey), nil
	}
	jwtToken, err := jwt.ParseWithClaims(token, &Payload{}, keyfunc)

	if err != nil {
		if errors.Is(err, ErrTokenExpired) {
			logger.Log.Error("token error", zap.String("error", "token has expired"))
			return nil, ErrTokenExpired
		} else if errors.Is(err, jwt.ErrSignatureInvalid) {
			logger.Log.Error("token error", zap.String("error", "signature is invalid"))
			return nil, ErrTokenInvalid
		} else if errors.Is(err, jwt.ErrTokenMalformed) {
			logger.Log.Error("token error", zap.String("error", "token is malformed"))
			return nil, ErrTokenInvalid
		}
		logger.Log.Error("token error", zap.String("error", err.Error()))
		return nil, ErrTokenInvalid
	}

	payload, ok := jwtToken.Claims.(*Payload)

	if !ok {
		logger.Log.Error("token error", zap.String("error", "failed to convert token to payload"))
		return nil, ErrTokenInvalid
	}

	return payload, nil
}

package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/user/application"
)

var _ application.TokenService = (*jwtTokenService)(nil)

type jwtTokenService struct {
	secret []byte
	expiry time.Duration
}

func NewTokenService(cfg *config.Config) application.TokenService {
	return &jwtTokenService{
		secret: []byte(cfg.Auth.JWTSecret),
		expiry: cfg.Auth.GetTokenExpiry(),
	}
}

func (s *jwtTokenService) Generate(userID string) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.expiry)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

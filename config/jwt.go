package config

import (
	"github.com/golang-jwt/jwt/v5"
)

type JWTClaim struct {
	UserName string
	Id       int
	jwt.RegisteredClaims
}

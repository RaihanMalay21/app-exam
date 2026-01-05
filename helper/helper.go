package helper

import (
	"math/rand"
	"net/http"
	"strings"
	"time"

	"github.com/RaihanMalay21/server-app-exam-system/config"
	"github.com/golang-jwt/jwt/v5"
)

type Helper struct {
	examCharset string
}

func ConstructorHelper() *Helper {
	return &Helper{
		examCharset: "ABCDEFGHJKLMNPQRSTUVWXYZ23456789",
	}
}

func (h *Helper) GenerateJwtToken(username string, id int, expToken time.Time, jwtName string, jwtKey []byte, iss string, sameSite http.SameSite, response map[string]interface{}) (*http.Cookie, error) {
	expCookie := int(time.Until(expToken).Seconds())

	claims := &config.JWTClaim{
		UserName: username,
		Id:       id,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    iss,
			ExpiresAt: jwt.NewNumericDate(expToken),
		},
	}

	tokenAlgo := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	token, err := tokenAlgo.SignedString(jwtKey)
	if err != nil {
		response["error"] = err.Error()
		return nil, err
	}

	cookie := &http.Cookie{
		Name:     jwtName,
		Value:    token,
		HttpOnly: true,
		Secure:   true, // production true
		Path:     "/",
		MaxAge:   expCookie,
		SameSite: sameSite,
	}

	return cookie, nil
}

func (h *Helper) GenerateExamCode() string {
	rand.Seed(time.Now().UnixNano())

	b := make([]byte, 6)
	for i := range b {
		b[i] = h.examCharset[rand.Intn(len(h.examCharset))]
	}

	return "EX-" + strings.ToUpper(string(b))
}

package middlewares

import (
	"net/http"

	"github.com/RaihanMalay21/server-app-exam-system/config"
	"github.com/RaihanMalay21/server-app-exam-system/helper"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type Middlewares struct {
	helper *helper.Helper
}

func ConstructorMiddlewares(helper *helper.Helper) *Middlewares {
	return &Middlewares{
		helper: helper,
	}
}

func (m *Middlewares) CORSMiddleware() echo.MiddlewareFunc {
	return middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"http://localhost:3000"},
		AllowMethods: []string{
			echo.GET,
			echo.POST,
			echo.PUT,
			echo.DELETE,
			echo.OPTIONS,
		},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAuthorization,
		},
		AllowCredentials: true,
	})
}

func (m *Middlewares) LecturerAuthorization() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {

			cookie, err := c.Cookie("lecturer_token")
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]interface{}{
					"error": "Unauthorized: missing token",
				})
			}

			token, err := jwt.ParseWithClaims(
				cookie.Value,
				&config.JWTClaim{},
				func(token *jwt.Token) (interface{}, error) {
					return config.ACCESS_LECTURER_KEY, nil
				},
			)

			if err != nil || !token.Valid {
				return c.JSON(http.StatusUnauthorized, map[string]interface{}{
					"error": "Unauthorized: invalid token",
				})
			}

			claims, ok := token.Claims.(*config.JWTClaim)
			if !ok {
				return c.JSON(http.StatusUnauthorized, map[string]interface{}{
					"error": "Unauthorized: invalid claims",
				})
			}

			c.Set("lecturer_id", claims.Id)
			c.Set("lecturer_username", claims.UserName)

			return next(c)
		}
	}
}

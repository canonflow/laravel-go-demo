package middleware

import (
	"context"
	"net/http"

	"app/internal/shared"
	"app/services"

	"go.laravel.com/web"
)

type AuthMiddleware struct{}

func (AuthMiddleware) Handle(r *web.Request, next web.Next) *web.Response {
	raw, err := r.Cookie("Authorization")
	if err != nil {
		return web.JSON(map[string]string{
			"message": "Not authorized",
		}).WithStatus(http.StatusUnauthorized)
	}

	authService := services.From(r).Auth

	bearerToken := raw.Value
	claims, err := authService.ParseToken(bearerToken)
	if err != nil {
		return web.Fail(err).
			WithStatus(http.StatusUnauthorized)
	}

	userID, err := authService.GetUserID(claims)
	if err != nil {
		return web.Fail(err).
			WithStatus(http.StatusUnauthorized)
	}

	email, err := authService.GetEmail(claims)
	if err != nil {
		return web.Fail(err).
			WithStatus(http.StatusUnauthorized)
	}

	r = r.WithContext(context.WithValue(r.Context(), shared.JwtUserIDKey{}, userID))
	r = r.WithContext(context.WithValue(r.Context(), shared.JwtEmailKey{}, email))

	return next(r)
}

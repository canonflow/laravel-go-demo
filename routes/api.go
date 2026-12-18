package routes

import (
	"app/handlers/posts"
	"app/internal/middleware"
	"app/services"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Prefix("/v1").Group(func(r *routing.Router) {
		r.Middleware(middleware.AuthMiddleware{}).Group(func(r *routing.Router) {
			r.Get("/test-auth-middleware", func(r *web.Request) *web.Response {
				authService := services.From(r).Auth
				userId, _ := authService.GetUserIDFromContext(r.Context())
				email, _ := authService.GetEmailFromContext(r.Context())
				return web.JSON(map[string]any{
					"user_id": userId,
					"email":   email,
				})
			})
		})
		r.Prefix("/posts").Group(func(postRouter *routing.Router) {
			postRouter.Get("/", posts.Index)
			postRouter.Post("/", posts.Create)
			postRouter.Get("/{post}", posts.Show)
			postRouter.Put("/{post}", posts.Update)
			postRouter.Delete("/{post}", posts.Destroy)
		})
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}

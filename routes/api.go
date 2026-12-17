package routes

import (
	"app/handlers/posts"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Prefix("/v1").Group(func(r *routing.Router) {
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

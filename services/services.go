package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Config *internalConfig
	Auth   *authService
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Config: &internalConfig{
			Timezone: env.String("APP_TIMEZONE", "Asia/Jakarta"),
		},
		Auth: newAuthService(
			config.FromEnv(env).App.Key,
			env.String("JWT_SAME_SITE", "Lax"),
			env.String("JWT_PATH", "/"),
			env.String("JWT_DOMAIN", ""),
			env.Bool("JWT_SECURE", false),
			env.Bool("JWT_HTTP_ONLY", true),
		),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

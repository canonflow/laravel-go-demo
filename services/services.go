package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Config internalConfig
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Config: internalConfig{
			Timezone: env.String("APP_TIMEZONE", "Asia/Jakarta"),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

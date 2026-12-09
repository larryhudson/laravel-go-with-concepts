package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/mechanisms/speech"
)

type Services struct {
	Speech *speech.Client
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Speech: &speech.Client{
			URL:       env.String("TTS_URL", ""),
			PublicURL: env.String("TTS_PUBLIC_URL", env.String("TTS_URL", "")),
			Token:     env.String("TTS_TOKEN", ""),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

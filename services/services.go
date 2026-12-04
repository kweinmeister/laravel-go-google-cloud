package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Triager TicketTriager
}

func New(env *config.Env, _ *laravel.App) Services {
	cfg := geminiConfig{
		ProjectID: env.String("GOOGLE_CLOUD_PROJECT", ""),
		Location:  env.String("GOOGLE_CLOUD_LOCATION", "global"),
		Model:     env.String("GEMINI_MODEL", "gemini-4-hydrogen"),
	}

	triager, err := newGeminiTriager(context.Background(), cfg)
	if err != nil {
		return Services{Triager: failingTriager{err: err}}
	}

	return Services{Triager: triager}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

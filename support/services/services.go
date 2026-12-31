package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/ticketing"
)

type Services struct {
	TicketRouting     ticketing.RoutingPolicy
	FindPreviewTicket func(string) (ticketing.PreviewTicket, error)
}

func New(env *config.Env, _ *laravel.App) Services {
	return Services{
		TicketRouting:     ticketing.NewRoutingPolicy(env.String("SUPPORT_DEFAULT_TEAM", "general")),
		FindPreviewTicket: ticketing.FindPreviewTicket,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/tickets"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/tickets", tickets.Index).
		Name("tickets.index").
		Middleware(web.MiddlewareFunc(tickets.ServerTiming))
	route.Get("/tickets/{ticket}", tickets.Show).Name("tickets.show")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

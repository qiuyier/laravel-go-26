package tickets

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
	"app/ticketing"
)

func Show(r *web.Request) *web.Response {
	id := r.PathValue("ticket")
	ticket, err := services.From(r).FindPreviewTicket(id)
	if err != nil {
		if errors.Is(err, ticketing.ErrTicketNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(fmt.Errorf("load preview ticket %q: %w", id, err))
	}

	return inertia.Render("Tickets/Show", inertia.Props{"ticket": ticket})
}

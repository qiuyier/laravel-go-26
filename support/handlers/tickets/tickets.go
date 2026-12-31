package tickets

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
	"app/ticketing"
)

func Index(r *web.Request) *web.Response {
	routing := services.From(r).TicketRouting

	return inertia.Render("Tickets/Index", inertia.Props{
		"heading":         "工单列表",
		"billingTeam":     routing.TeamFor("billing"),
		"otherTeam":       routing.TeamFor("other"),
		"previewTicketID": ticketing.SampleTicketID,
	})
}

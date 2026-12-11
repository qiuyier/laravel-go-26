package tickets

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Index(_ *web.Request) *web.Response {
	return inertia.Render("Tickets/Index", inertia.Props{
		"heading": "工单列表",
	})
}

package routes

import (
	"app/handlers/posts"

	"go.laravel.com/config"
	"go.laravel.com/routing"
)

func Web(route *routing.Router, _ *config.Config) {
	route.View("/posts/create", "posts.create", nil).Name("posts.create")
	route.Post("/posts", posts.Store).Name("posts.store")
	route.Get("/posts/{post}", posts.Show).Name("posts.show")
}

func API(route *routing.Router, _ *config.Config) {
	route.Post("/posts", posts.Store)
}

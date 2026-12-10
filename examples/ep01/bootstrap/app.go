package bootstrap

import (
	"app/database/migrations"
	"app/resources"
	"app/routes"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
)

func Options() laravel.Options {
	return laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Views:      resources.Views,
		Routes: laravel.Routes{
			Web: routes.Web,
			API: routes.API,
		},
	}
}

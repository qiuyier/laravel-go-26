package main

import (
	"app/bootstrap"

	"go.laravel.com"
)

func main() {
	laravel.Run(bootstrap.Options())
}

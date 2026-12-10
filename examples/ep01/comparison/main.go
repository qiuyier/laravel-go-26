package main

import (
	"context"
	"database/sql"
	_ "embed"
	"log"
	"net/http"
	"time"

	"app/comparison/database/sqlc"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	_ "modernc.org/sqlite"
)

//go:embed database/schema.sql
var schema string

func main() {
	db, err := sql.Open("sqlite", "chi.sqlite?_pragma=busy_timeout(5000)")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if _, err := db.ExecContext(context.Background(), schema); err != nil {
		log.Fatal(err)
	}

	posts := &PostHandler{q: sqlc.New(db), validator: validator.New()}
	route := chi.NewRouter()
	route.Post("/posts", posts.Create)
	route.Get("/posts/{post}", posts.Show)

	server := &http.Server{
		Addr:              "127.0.0.1:8001",
		Handler:           route,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("chi 示例运行在 http://%s", server.Addr)
	log.Fatal(server.ListenAndServe())
}

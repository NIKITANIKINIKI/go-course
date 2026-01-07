package httpserver

import (
	"service-courier/internal/handlers"

	"github.com/go-chi/chi/v5"
)

func NewRouter() *chi.Mux{
	r:=chi.NewRouter()
	r.Get("/ping", handlers.Ping)
	r.Head("/healthcheck", handlers.Healthcheck)
	return r
}
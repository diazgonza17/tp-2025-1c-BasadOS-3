package router

import (
	"fmt"
	"github.com/go-chi/chi/v5"
	"log/slog"
	"net/http"
)

func NewRouter(ip string, port int) *Router {
	chiRouter := chi.NewRouter()
	return &Router{
		Mux:  chiRouter,
		ip:   ip,
		port: port,
	}
}

type Router struct {
	Mux  *chi.Mux
	ip   string
	port int
}

func (router *Router) Listen() error {
	slog.Info(fmt.Sprintf("Server listening on http://%s:%d", router.ip, router.port))
	if err := http.ListenAndServe(fmt.Sprintf(":%d", router.port), router.Mux); err != nil {
		return err
	}
	return nil
}

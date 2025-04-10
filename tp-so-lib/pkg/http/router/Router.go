package router

import (
	"github.com/go-chi/chi/v5"
	"net/http"
)

type GenericRouter interface {
	Listen() error
}

func NewRouter(port string) *Router {
	chiRouter := chi.NewRouter()
	return &Router{
		ChiRouter: chiRouter,
		port:      port,
	}
}

type Router struct {
	ChiRouter *chi.Mux
	port      string
}

func (router *Router) Listen() error {
	err := http.ListenAndServe(":"+router.port, router.ChiRouter)
	if err != nil {
		return err
	}
	return nil
}

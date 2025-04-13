package router

import (
	"fmt"
	"github.com/go-chi/chi/v5"
	"net/http"
)

type GenericRouter interface {
	Listen() error
}

func NewRouter(port string) *Router {
	chiRouter := chi.NewRouter() // TODO: Implementar inyeccion de dependencias
	return &Router{
		Mux:  chiRouter,
		port: port,
	}
}

type Router struct {
	Mux  *chi.Mux
	port string
}

func (router *Router) Listen() error {
	// TODO: Add logs
	fmt.Print("Server listening on http://localhost:" + router.port)
	if err := http.ListenAndServe(":"+router.port, router.Mux); err != nil {
		return err
	}
	return nil
}

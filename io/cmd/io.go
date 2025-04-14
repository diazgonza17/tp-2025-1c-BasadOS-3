package main

import (
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-golang/io/internal/controller"
	"log/slog"
)

func main() {
	port := "3000"

	// Setup handler
	r := router.NewRouter(port)
	ioHandler := controller.IoHandlerFactory()
	ioHandler.RegisterRoutes(r)

	if appErr := runWebApp(r); appErr != nil {
		slog.Error("Error running server", appErr)
	}
}

func runWebApp(r *router.Router) error {
	if err := r.Listen(); err != nil {
		return err
	}
	return nil
}

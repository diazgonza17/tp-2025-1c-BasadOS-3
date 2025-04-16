package main

import (
	"log/slog"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-golang/io/internal/controller"
	"github.com/sisotunfrba/tp-golang/io/cmd/shared"
)

func main() {
	// Load and map configs
	if err := shared.InitIoConfig("cpu.config.yml"); err != nil {
		slog.Error("Error mapping config", err)
		return
	}

	// Setup handler
	r := router.NewRouter(shared.GetIoConfig().PortIO)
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

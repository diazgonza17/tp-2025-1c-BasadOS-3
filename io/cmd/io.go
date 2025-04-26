package main

import (
	"log/slog"
	"strconv"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-golang/io/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/io/internal/controller"
)

func main() {
	// Load and map configs
	if err := shared.InitIoConfig("io.config.yml"); err != nil {
		slog.Error("Error mapping config", err)
		return
	}

	// Init logger
	shared.InitLogger("io_logs.log")
	defer shared.Logger().CloseFile()

	shared.Logger().Info("Starting IO", nil)
	shared.Logger().Info("Starting IO2", nil)

	// Setup handler
	r := router.NewRouter(strconv.Itoa(shared.GetIoConfig().PortIo))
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

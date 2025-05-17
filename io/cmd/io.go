package main

import (
	"log/slog"
	"os"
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

	if len(os.Args) < 2 {
		slog.Error("Error: Missing argument. Usage: io <io_name>")
		os.Exit(1)
	}

	ioName := os.Args[1]

	// Setup handler
	r := router.NewRouter(strconv.Itoa(shared.GetIoConfig().PortIo))
	ioHandler := controller.IoHandlerFactory(ioName)
	ioHandler.RegisterRoutes(r)
	defer ioHandler.CloseSemChannel()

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

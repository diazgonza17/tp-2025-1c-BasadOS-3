package main

import (
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller"
	"log/slog"
)

func main() {
	// Load and map configs
	if err := shared.InitMemoryConfig("memory.config.yml"); err != nil {
		slog.Error("Error mapping config", err)
		return
	}

	// Init logger
	shared.InitLogger("memory_logs.log")
	defer shared.Logger().CloseFile()

	// Init real memory
	shared.InitRealMemory()
	shared.InitSwapManager()

	// Setup handler
	memoryIp := shared.GetMemoryConfig().IpMemory
	memoryPort := shared.GetMemoryConfig().PortMemory
	r := router.NewRouter(memoryIp, memoryPort)
	memoriaHandler := controller.MemoryHandlerFactory()
	memoriaHandler.RegisterRoutes(r)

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

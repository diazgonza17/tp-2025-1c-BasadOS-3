package main

import (
	"fmt"
	"log/slog"
	"strconv"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-golang/memoria/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memoria/internal/controller"
)

func main() {

	// Load and map configs
	if err := shared.InitMemoryConfig("memoria.config.yml"); err != nil {
		slog.Error("Error mapping config", err)
		return
	}

	// Setup handler
	r := router.NewRouter(strconv.Itoa(shared.GetMemoryConfig().PortMemory))
	memoriaHandler := controller.MemoriaHandlerFactory()
	memoriaHandler.RegisterRoutes(r)

	if appErr := runWebApp(r); appErr != nil {
		fmt.Print("Error running server")
	}
}

func runWebApp(r *router.Router) error {
	if err := r.Listen(); err != nil {
		return err
	}
	return nil
}

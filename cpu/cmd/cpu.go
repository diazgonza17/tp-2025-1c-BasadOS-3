package main

import (
	"fmt"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller"
	"log/slog"
	"strconv"
)

func main() {
	// Load and map configs
	if err := shared.InitCpuConfig("cpu.config.yml"); err != nil {
		slog.Error("Error mapping config", err)
		return
	}

	// Init logger
	shared.InitLogger("cpu_logs.log")
	defer shared.Logger().CloseFile()

	// Setup handler
	cpuPort := strconv.Itoa(shared.GetCpuConfig().PortCpu)
	r := router.NewRouter(cpuPort)

	cpuHandler := controller.CpuHandlerFactory()
	cpuHandler.RegisterRoutes(r)

	// Init web app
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

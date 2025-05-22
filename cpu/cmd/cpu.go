package main

import (
	"fmt"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller"
	"log/slog"
	"os"
	"strconv"
)

func main() {
	// Load and map configs
	if err := shared.InitCpuConfig("cpu.config.yml"); err != nil {
		slog.Error("Error mapping config", err)
		return
	}

	if len(os.Args) < 2 {
		slog.Error("Error: Missing argument. Usage: cpu <cpu_name>")
		os.Exit(1)
	}

	// Init logger
	cpuName := os.Args[1]
	shared.InitLogger("cpu_" + cpuName + "_logs.log")
	defer shared.Logger().CloseFile()

	shared.GetCpuConfig().CpuName = cpuName

	// Setup handler
	cpuPort := strconv.Itoa(shared.GetCpuConfig().PortCpu)
	r := router.NewRouter(cpuPort)

	cpuHandler := controller.CpuHandlerFactory()
	cpuHandler.RegisterRoutes(r)

	// TODO: Agregar aca instanciacion de repositorio kernel (luego se borra) y hacer el handshake con el kernel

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

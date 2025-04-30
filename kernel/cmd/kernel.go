package main

import (
	"fmt"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/controller"
	"log/slog"
	"os"
	"strconv"
)

func main() {
	// Load and map configs
	if err := shared.InitKernelConfig("kernel.config.yml"); err != nil {
		slog.Error("Error mapping config", err)
		return
	}

	// Init logger
	shared.InitLogger("kernel_logs.log")
	defer shared.Logger().CloseFile()

	// Load program args
	if len(os.Args) < 3 {
		shared.Logger().Error("Missing required arguments: FileName, FileSize")
		return
	}

	//mainFileName := os.Args[1]
	//mainFileSize, _ := strconv.Atoi(os.Args[2])

	// Setup handler
	r := router.NewRouter(strconv.Itoa(shared.GetKernelConfig().PortKernel))
	kernelHandler := controller.KernelHandlerFactory()
	kernelHandler.RegisterRoutes(r)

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

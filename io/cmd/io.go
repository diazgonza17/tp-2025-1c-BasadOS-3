package main

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-golang/io/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/io/internal/controller"
	"github.com/sisoputnfrba/tp-golang/io/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/io/internal/repository"
	"log/slog"
	"os"
)

func main() {
	// Load and map configs
	if err := shared.InitIoConfig("io.config.yml"); err != nil {
		slog.Error("Error mapping config", err)
		return
	}

	if len(os.Args) < 2 {
		slog.Error("Error: Missing argument. Usage: io <io_name>")
		os.Exit(1)
	}

	ioName := os.Args[1]
	shared.GetIoConfig().DeviceName = ioName

	// Init logger
	shared.InitLogger("io_" + ioName + "_logs.log")
	defer shared.Logger().CloseFile()

	// Setup handler
	ioIp := shared.GetIoConfig().IpIo
	ioPort := shared.GetIoConfig().PortIo
	r := router.NewRouter(ioIp, ioPort)
	ioHandler := controller.IoHandlerFactory(ioName)
	ioHandler.RegisterRoutes(r)
	defer ioHandler.CloseSemChannel()

	if err := registerIoWithKernel(); err != nil {
		shared.Logger().ScreenLogger().Error(fmt.Sprintf("error unregistering io device with kernel, error: %s", err))
		return
	}

	if appErr := runWebApp(r); appErr != nil {
		slog.Error("Error running io server", appErr)
		return
	}
}

func runWebApp(r *router.Router) error {
	if err := r.Listen(); err != nil {
		return err
	}
	return nil
}

func registerIoWithKernel() errorhandler.ApiError {
	ctx := context.Background()
	kernelRepository := repository.KernelRepositoryFactory()
	request := contracts.RegisterIoRequest{
		Name: shared.GetIoConfig().DeviceName,
		Ip:   shared.GetIoConfig().IpIo,
		Port: shared.GetIoConfig().PortIo,
	}

	if err := kernelRepository.RegisterWithKernel(ctx, request); err != nil {
		return err
	}
	return nil
}

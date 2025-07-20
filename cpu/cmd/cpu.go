package main

import (
	"context"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/repository"
	"log/slog"
	"os"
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

	// Setup de la cola de interrupciones
	interruptQueue := queue.NewInterruptQueue()

	// Setup handler
	cpuIp := shared.GetCpuConfig().IpCpu
	cpuPort := shared.GetCpuConfig().PortCpu
	cpuRouter := router.NewRouter(cpuIp, cpuPort)
	cpuHandler := controller.CpuHandlerFactory(interruptQueue)
	cpuHandler.RegisterRoutes(cpuRouter)

	if err := registerCpuWithKernel(); err != nil {
		shared.Logger().Error("Error registering cpu with kernel", err)
		return
	}

	// Init web app
	if appErr := runWebApp(cpuRouter); appErr != nil {
		slog.Info("Error running server", appErr)
	}
}

func runWebApp(r *router.Router) error {
	if err := r.Listen(); err != nil {
		return err
	}
	return nil
}

func registerCpuWithKernel() errorhandler.ApiError {
	ctx := context.Background()
	kernelRepository := repository.KernelRepositoryFactory()
	request := &dto.RegisterCpuRequest{
		Ip:   shared.GetCpuConfig().IpCpu,
		Port: shared.GetCpuConfig().PortCpu,
		Name: shared.GetCpuConfig().CpuName,
	}
	return kernelRepository.HandShakeKernel(ctx, request)
}

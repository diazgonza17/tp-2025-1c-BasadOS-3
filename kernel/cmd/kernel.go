package main

import (
	"bufio"
	"fmt"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/controller"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/schedulers/longtermscheduler"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/schedulers/middletermscheduler"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/schedulers/shorttermscheduler"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/servicelocator"
	"log/slog"
	"os"
	"strconv"
	"sync"
	"time"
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

	// Init service locator
	servicelocator.InitServiceLocator()

	// Setup de los canales de comunicacion
	schedulersNewsChannel := make(chan dto.SchedulerNew)

	// Setup de las colas de procesos
	newProcessQueue := queue.NewProcessQueue()
	blockedProcessQueue := queue.NewProcessQueue()
	readyProcessQueue := queue.NewProcessQueue()
	susReadyProcessQueue := queue.NewProcessQueue()
	susBlockedProcessQueue := queue.NewProcessQueue()
	exitProcessQueue := queue.NewProcessQueue()
	execProcessQueue := queue.NewProcessQueue()

	// Setup handler
	r := router.NewRouter(strconv.Itoa(shared.GetKernelConfig().PortKernel))
	kernelHandler := controller.KernelHandlerFactory()
	kernelHandler.RegisterRoutes(r)
	kernelHandler.SetupHandler(
		schedulersNewsChannel,
		newProcessQueue,
		exitProcessQueue,
		execProcessQueue,
		blockedProcessQueue,
		readyProcessQueue,
	)

	var wgApi sync.WaitGroup
	wgApi.Add(1)

	// Comportamiento de la Api derivado a una go routine
	go func() {
		defer wgApi.Done()
		if appErr := runWebApp(r); appErr != nil {
			shared.Logger().Error("Error running server", fmt.Sprintf("cause: %s", appErr))
		}
	}()

	// Setup de los schedulers
	ltScheduler := longtermscheduler.NewLongTermScheduler(schedulersNewsChannel, newProcessQueue, readyProcessQueue, exitProcessQueue, susReadyProcessQueue)
	mdScheduler := middletermscheduler.NewMiddleTermScheduler(schedulersNewsChannel, readyProcessQueue, blockedProcessQueue, susReadyProcessQueue, susBlockedProcessQueue)
	stScheduler := shorttermscheduler.NewShortTermScheduler(schedulersNewsChannel, readyProcessQueue, blockedProcessQueue, execProcessQueue, exitProcessQueue)

	// Inicio de los planificadores (al presionar "Enter")
	time.Sleep(300 * time.Millisecond) // Pequeño sleep para que levante correctamente la api
	fmt.Println("¨\nPress enter to start...")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')

	go ltScheduler.StartScheduler(enum.FifoAlgorithm)
	go mdScheduler.StartScheduler()
	go stScheduler.StartScheduler(enum.FifoAlgorithm)

	wgApi.Wait()
	close(schedulersNewsChannel)
}

func runWebApp(r *router.Router) error {
	if err := r.Listen(); err != nil {
		return err
	}
	return nil
}

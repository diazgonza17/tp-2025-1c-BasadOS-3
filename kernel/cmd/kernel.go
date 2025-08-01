package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/controller"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/helpers"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/schedulers/longtermscheduler"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/schedulers/middletermscheduler"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/schedulers/shorttermscheduler"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/servicelocator"
)

func main() {
	ctx := context.Background()

	// Load and map configs
	if err := shared.InitKernelConfig("kernel.config.yml"); err != nil {
		shared.Logger().ScreenLogger().Error("Error mapping config", err)
		return
	}

	// Init logger
	shared.InitLogger("kernel_logs.log")
	defer shared.Logger().CloseFile()

	// Load program args
	if len(os.Args) < 3 {
		shared.Logger().ScreenLogger().Error("Missing required arguments: FileName, ProcessSize. Usage: kernel <file_name> <process_size>")
		return
	}
	processInstructionsFile := os.Args[1]
	processSize, argsErr := strconv.Atoi(os.Args[2])
	if argsErr != nil {
		shared.Logger().ScreenLogger().Error(fmt.Sprintf("Error parsing process size: %s\n", argsErr.Error()))
		return
	}

	// Init service locator
	servicelocator.InitServiceLocator()

	// Setup de los canales de comunicacion
	interruptConfirmationChannel := make(chan int, 100) // TODO: Deprecar

	// Setup de las colas de procesos
	newProcessQueue := queue.NewProcessQueue("QUEUE_NEW")
	blockedProcessQueue := queue.NewProcessQueue("QUEUE_BLOCKED")
	readyProcessQueue := queue.NewProcessQueue("QUEUE_READY")
	susReadyProcessQueue := queue.NewProcessQueue("QUEUE_SUS_READY")
	susBlockedProcessQueue := queue.NewProcessQueue("QUEUE_SUS_BLOCKED")
	exitProcessQueue := queue.NewProcessQueue("QUEUE_EXIT")
	execProcessQueue := queue.NewProcessQueue("QUEUE_EXEC")

	// Setup de las colas de tareas
	longTermSchedulerTaskQueue := queue.NewSchedulerTaskQueue("LONG_TERM_TASKS")
	middleTermSchedulerTaskQueue := queue.NewSchedulerTaskQueue("MIDDLE_TERM_TASKS")
	shortTermSchedulerTaskQueue := queue.NewSchedulerTaskQueue("SHORT_TERM_TASKS")
	interruptionConfirmationQueue := queue.NewInterruptionConfirmationQueue("INTERRUPTION_CONFIRMATION_QUEUE")

	// Setup de los schedulers
	longTermData := &longtermscheduler.InitialData{
		NewProcessQueue:        newProcessQueue,
		ReadyProcessQueue:      readyProcessQueue,
		ExecProcessQueue:       execProcessQueue,
		ExitProcessQueue:       exitProcessQueue,
		SusReadyQueue:          susReadyProcessQueue,
		LongTermSchedulerTasks: longTermSchedulerTaskQueue,
	}
	ltScheduler := longtermscheduler.NewLongTermScheduler(longTermData)

	middleTermData := &middletermscheduler.InitialData{
		Tasks:                  middleTermSchedulerTaskQueue,
		BlockedProcessQueue:    blockedProcessQueue,
		SusBlockedProcessQueue: susBlockedProcessQueue,
		SusReadyProcessQueue:   susReadyProcessQueue,
		LongTermSchedulerTasks: longTermSchedulerTaskQueue,
	}
	mdScheduler := middletermscheduler.NewMiddleTermScheduler(middleTermData)

	blockedProcessByIoMap := make(map[string]queue.ProcessQueue)
	shortTermData := &shorttermscheduler.InitialData{
		InterruptConfirmationChan:  interruptConfirmationChannel,
		InterruptConfirmationQueue: interruptionConfirmationQueue,
		LongTermSchedulerTasks:     longTermSchedulerTaskQueue,
		ReadyProcessQueue:          readyProcessQueue,
		BlockedProcessQueue:        blockedProcessQueue,
		ExecProcessQueue:           execProcessQueue,
		ExitBlockedProcessQueue:    exitProcessQueue,
		SchedulerTask:              shortTermSchedulerTaskQueue,
		BlockedProcessByIoQueue:    blockedProcessByIoMap,
	}
	stScheduler := shorttermscheduler.NewShortTermScheduler(shortTermData)

	// Inicio de los schedulers
	var longTermStrategy enum.SchedulerAlgorithm
	if err := longTermStrategy.Parse(shared.GetKernelConfig().LongTermSchedulerAlgorithm); err != nil {
		shared.Logger().ScreenLogger().Error(err.Error())
		return
	}

	var shortTermStrategy enum.SchedulerAlgorithm
	if err := shortTermStrategy.Parse(shared.GetKernelConfig().ShortTermSchedulerAlgorithm); err != nil {
		shared.Logger().ScreenLogger().Error(err.Error())
		return
	}

	go ltScheduler.StartScheduler(longTermStrategy)
	go mdScheduler.StartScheduler(ctx)
	go stScheduler.StartScheduler(shortTermStrategy)

	// Setup handler
	initialHandlerData := &controller.HandlerInitialData{
		NewProcessQueue:            newProcessQueue,
		ExitProcessQueue:           exitProcessQueue,
		ExecProcessQueue:           execProcessQueue,
		BlockedProcessQueue:        blockedProcessQueue,
		ReadyProcessQueue:          readyProcessQueue,
		SusReadyProcessQueue:       susReadyProcessQueue,
		SusBlockedProcessQueue:     susBlockedProcessQueue,
		MiddleTermTasksQueue:       middleTermSchedulerTaskQueue,
		ShortTermTasksQueue:        shortTermSchedulerTaskQueue,
		LongTermTaskQueue:          longTermSchedulerTaskQueue,
		InterruptConfirmationChan:  interruptConfirmationChannel,
		InterruptConfirmationQueue: interruptionConfirmationQueue,
	}
	kernelIp := shared.GetKernelConfig().IpKernel
	kernelPort := shared.GetKernelConfig().PortKernel
	r := router.NewRouter(kernelIp, kernelPort)
	kernelHandler := controller.KernelHandlerFactory()
	kernelHandler.RegisterRoutes(r)
	kernelHandler.SetupHandler(initialHandlerData)

	var wgApi sync.WaitGroup
	wgApi.Add(1)

	// Comportamiento de la Api derivado a una go routine
	go func() {
		defer wgApi.Done()
		if appErr := runWebApp(r); appErr != nil {
			shared.Logger().ScreenLogger().Error("Error running server", fmt.Sprintf("cause: %s", appErr))
		}
	}()

	// Inicio de los planificadores (al presionar "Enter")
	time.Sleep(300 * time.Millisecond) // Pequeño sleep para que levante correctamente la api
	fmt.Println("¨\nPress enter to start...")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')

	mainProcess := entity.NewPCB(helpers.GenerateIncrementalPID(), 0, enum.ProcessStatusNew, processSize)
	mainProcess.LastExecutionDetails.LastEstDuration = float64(shared.GetKernelConfig().InitialEstimate)
	mainProcess.InstructionsFileName = processInstructionsFile

	newProcessQueue.Mu.Lock()
	newProcessQueue.Enqueue(mainProcess)
	newProcessQueue.Mu.Unlock()
	newProcessQueue.ItemReleased()

	wgApi.Wait()

	closeAllChannels(
		interruptConfirmationChannel,
		shortTermSchedulerTaskQueue,
		middleTermSchedulerTaskQueue,
		longTermSchedulerTaskQueue,
		newProcessQueue,
		susReadyProcessQueue,
		execProcessQueue,
		exitProcessQueue,
		readyProcessQueue,
		susBlockedProcessQueue,
		blockedProcessQueue,
	)
}

func runWebApp(r *router.Router) error {
	if err := r.Listen(); err != nil {
		return err
	}
	return nil
}

func closeAllChannels(
	interruptConfirmation chan int,
	shortTermTasks, longTermTasks, middleTermTasks *queue.SchedulerTaskQueue,
	queues ...*queue.ProcessQueue,
) {
	close(interruptConfirmation)

	shortTermTasks.CloseChannel()
	middleTermTasks.CloseChannel()
	longTermTasks.CloseChannel()

	for i := range queues {
		queues[i].CloseChannel()
	}
}

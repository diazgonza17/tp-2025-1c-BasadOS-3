package main

import (
	"bufio"
	"fmt"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/controller"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/helpers"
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
		slog.Error("Missing required arguments: FileName, ProcessSize. Usage: kernel <file_name> <process_size>")
		return
	}
	processInstructionsFile := os.Args[1]
	processSize, argsErr := strconv.Atoi(os.Args[2])
	if argsErr != nil {
		slog.Error("Error parsing process size: %s\n", argsErr.Error())
		return
	}

	// Init service locator
	servicelocator.InitServiceLocator()

	// Setup de los canales de comunicacion con un buffer de 10 mensajes
	channelBufferSize := 10
	shortTermSchedulerNews := make(chan dto.SchedulerNew, channelBufferSize)
	longtermSchedulerNews := make(chan dto.SchedulerNew, channelBufferSize)
	middleTermsSchedulerNews := make(chan dto.SchedulerNew, channelBufferSize)

	// Setup de las colas de procesos
	newProcessQueue := queue.NewProcessQueue("QUEUE_NEW")
	blockedProcessQueue := queue.NewProcessQueue("QUEUE_BLOCKED")
	readyProcessQueue := queue.NewProcessQueue("QUEUE_READY")
	susReadyProcessQueue := queue.NewProcessQueue("QUEUE_SUS_READY")
	susBlockedProcessQueue := queue.NewProcessQueue("QUEUE_SUS_BLOCKED")
	exitProcessQueue := queue.NewProcessQueue("QUEUE_EXIT")
	execProcessQueue := queue.NewProcessQueue("QUEUE_EXEC")

	// Setup de los schedulers
	longTermData := &longtermscheduler.InitialData{
		NewProcessQueue:        newProcessQueue,
		ReadyProcessQueue:      readyProcessQueue,
		ExecProcessQueue:       execProcessQueue,
		ExitProcessQueue:       exitProcessQueue,
		SusReadyQueue:          susReadyProcessQueue,
		LongTermSchedulerNews:  longtermSchedulerNews,
		ShortTermSchedulerNews: shortTermSchedulerNews,
	}
	ltScheduler := longtermscheduler.NewLongTermScheduler(longTermData)

	middleTermData := &middletermscheduler.InitialData{
		BlockedProcessQueue:    blockedProcessQueue,
		SusBlockedProcessQueue: susBlockedProcessQueue,
		SusReadyProcessQueue:   susReadyProcessQueue,
		NewsChannel:            middleTermsSchedulerNews,
		LongTermSchedulerNews:  longtermSchedulerNews,
	}
	mdScheduler := middletermscheduler.NewMiddleTermScheduler(middleTermData)

	shortTermData := &shorttermscheduler.InitialData{
		NewsChannel:             shortTermSchedulerNews,
		ReadyProcessQueue:       readyProcessQueue,
		BlockedProcessQueue:     blockedProcessQueue,
		ExecProcessQueue:        execProcessQueue,
		ExitBlockedProcessQueue: exitProcessQueue,
	}
	stScheduler := shorttermscheduler.NewShortTermScheduler(shortTermData)

	// Inicio de los schedulers
	var longTermStrategy enum.SchedulerAlgorithm
	if err := longTermStrategy.Parse(shared.GetKernelConfig().LongTermSchedulerAlgorithm); err != nil {
		slog.Error(err.Error())
	}

	var shortTermStrategy enum.SchedulerAlgorithm
	if err := shortTermStrategy.Parse(shared.GetKernelConfig().ShortTermSchedulerAlgorithm); err != nil {
		slog.Error(err.Error())
	}

	go ltScheduler.StartScheduler(longTermStrategy)
	go mdScheduler.StartScheduler()
	go stScheduler.StartScheduler(shortTermStrategy)

	// Setup handler
	initialHandlerData := &controller.HandlerInitialData{
		NewProcessQueue:         newProcessQueue,
		ExitProcessQueue:        exitProcessQueue,
		ExecProcessQueue:        execProcessQueue,
		BlockedProcessQueue:     blockedProcessQueue,
		ReadyProcessQueue:       readyProcessQueue,
		ShortTermSchedulerNews:  shortTermSchedulerNews,
		MiddleTermSchedulerNews: middleTermsSchedulerNews,
		LongTermSchedulerNews:   longtermSchedulerNews,
	}
	r := router.NewRouter(strconv.Itoa(shared.GetKernelConfig().PortKernel))
	kernelHandler := controller.KernelHandlerFactory()
	kernelHandler.RegisterRoutes(r)
	kernelHandler.SetupHandler(initialHandlerData)

	var wgApi sync.WaitGroup
	wgApi.Add(1)

	// Comportamiento de la Api derivado a una go routine
	go func() {
		defer wgApi.Done()
		if appErr := runWebApp(r); appErr != nil {
			shared.Logger().Error("Error running server", fmt.Sprintf("cause: %s", appErr))
		}
	}()

	// Inicio de los planificadores (al presionar "Enter")
	time.Sleep(300 * time.Millisecond) // Pequeño sleep para que levante correctamente la api
	fmt.Println("¨\nPress enter to start...")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')

	mainProcess := entity.NewPCB(helpers.GeneratePIDByTime(), 0, enum.ProcessStatusReady, processSize)
	mainProcess.InstructionsFileName = processInstructionsFile

	mainProcess.LastExecutionDetails.LastEstDuration = 1
	mainProcess.LastExecutionDetails.LastExecDuration = 100

	mainProcess2 := entity.NewPCB(helpers.GeneratePIDByTime()+1, 0, enum.ProcessStatusReady, processSize)
	mainProcess.InstructionsFileName = processInstructionsFile
	mainProcess2.LastExecutionDetails.LastEstDuration = 3
	mainProcess2.LastExecutionDetails.LastExecDuration = 1000

	mainProcess3 := entity.NewPCB(helpers.GeneratePIDByTime()+2, 0, enum.ProcessStatusReady, processSize)
	mainProcess3.InstructionsFileName = processInstructionsFile
	mainProcess3.LastExecutionDetails.LastEstDuration = 0
	mainProcess3.LastExecutionDetails.LastExecDuration = 10

	newProcessQueue.Mu.Lock()
	readyProcessQueue.Enqueue(mainProcess)
	readyProcessQueue.Enqueue(mainProcess2)
	readyProcessQueue.Enqueue(mainProcess3)
	newProcessQueue.Mu.Unlock()

	shortTermSchedulerNews <- dto.SchedulerNew{
		PID:          mainProcess.PID,
		ActualStatus: enum.ProcessStatusReady,
		NewStatus:    enum.ProcessStatusExec,
		Receiver:     enum.SubModuleShortTermScheduler,
	}
	readyProcessQueue.ItemReleased()

	shortTermSchedulerNews <- dto.SchedulerNew{
		PID:          mainProcess2.PID,
		ActualStatus: enum.ProcessStatusReady,
		NewStatus:    enum.ProcessStatusExec,
		Receiver:     enum.SubModuleShortTermScheduler,
	}
	readyProcessQueue.ItemReleased()

	shortTermSchedulerNews <- dto.SchedulerNew{
		PID:          mainProcess3.PID,
		ActualStatus: enum.ProcessStatusReady,
		NewStatus:    enum.ProcessStatusExec,
		Receiver:     enum.SubModuleShortTermScheduler,
	}
	readyProcessQueue.ItemReleased()

	wgApi.Wait()

	closeAllChannels(
		longtermSchedulerNews,
		middleTermsSchedulerNews,
		shortTermSchedulerNews,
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
	longtermSchedulerNews, middleTermsSchedulerNews, shortTermSchedulerNews chan dto.SchedulerNew,
	queues ...*queue.ProcessQueue,
) {
	close(longtermSchedulerNews)
	close(middleTermsSchedulerNews)
	close(shortTermSchedulerNews)

	for i := range queues {
		queues[i].CloseChannel()
	}
}

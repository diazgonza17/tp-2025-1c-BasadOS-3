package controller

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/encoder"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/mapper"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/controller/contracts"
	syscallsContracts "github.com/sisoputnfrba/tp-golang/kernel/internal/controller/contracts/syscalls"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/controller/contracts/testing"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/helpers"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/servicelocator"
	repository "github.com/sisoputnfrba/tp-golang/kernel/internal/repository/memory"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/service"
)

type BaseRegisterDependencyService interface {
	RegisterIo(name string, ioIp string, ioPort int)
	RegisterCpu(cpuID, ioIp string, ioPort int)
}

type HandlerInitialData struct {
	NewProcessQueue            *queue.ProcessQueue
	ExitProcessQueue           *queue.ProcessQueue
	ExecProcessQueue           *queue.ProcessQueue
	BlockedProcessQueue        *queue.ProcessQueue
	ReadyProcessQueue          *queue.ProcessQueue
	SusReadyProcessQueue       *queue.ProcessQueue
	SusBlockedProcessQueue     *queue.ProcessQueue
	ShortTermTasksQueue        *queue.SchedulerTaskQueue
	MiddleTermTasksQueue       *queue.SchedulerTaskQueue
	LongTermTaskQueue          *queue.SchedulerTaskQueue
	InterruptConfirmationChan  chan int
	InterruptConfirmationQueue *queue.InterruptionConfirmationQueue
}

func KernelHandlerFactory() *KernelHandler {
	return newKernelHandler(
		mapper.MapperFactory(),
		service.RegisterDependencyServiceFactory(),
	)
}

func newKernelHandler(automapper mapper.Mapper, registerDependencyService BaseRegisterDependencyService) *KernelHandler {
	return &KernelHandler{
		autoMapper:                automapper,
		registerDependencyService: registerDependencyService,
	}
}

type KernelHandler struct {
	autoMapper                 mapper.Mapper
	registerDependencyService  BaseRegisterDependencyService
	newProcessQueue            *queue.ProcessQueue
	exitProcessQueue           *queue.ProcessQueue
	execProcessQueue           *queue.ProcessQueue
	blockedProcessQueue        *queue.ProcessQueue
	readyProcessQueue          *queue.ProcessQueue
	susReadyProcessQueue       *queue.ProcessQueue
	susBlockedProcessQueue     *queue.ProcessQueue
	shortTermTasksQueue        *queue.SchedulerTaskQueue
	middleTermTasksQueue       *queue.SchedulerTaskQueue
	longTermTasksQueue         *queue.SchedulerTaskQueue
	shortTermSchedulerNews     chan dto.SchedulerNew
	middleTermSchedulerNews    chan dto.SchedulerNew
	longTermSchedulerNews      chan dto.SchedulerNew
	InterruptConfirmationChan  chan int
	interruptConfirmationQueue *queue.InterruptionConfirmationQueue
}

func (handler *KernelHandler) SetupHandler(data *HandlerInitialData) {
	handler.newProcessQueue = data.NewProcessQueue
	handler.exitProcessQueue = data.ExitProcessQueue
	handler.execProcessQueue = data.ExecProcessQueue
	handler.blockedProcessQueue = data.BlockedProcessQueue
	handler.readyProcessQueue = data.ReadyProcessQueue
	handler.susReadyProcessQueue = data.SusReadyProcessQueue
	handler.susBlockedProcessQueue = data.SusBlockedProcessQueue
	handler.shortTermTasksQueue = data.ShortTermTasksQueue
	handler.middleTermTasksQueue = data.MiddleTermTasksQueue
	handler.longTermTasksQueue = data.LongTermTaskQueue
	handler.InterruptConfirmationChan = data.InterruptConfirmationChan
	handler.interruptConfirmationQueue = data.InterruptConfirmationQueue
}

func (handler *KernelHandler) RegisterRoutes(router *router.Router) {
	router.Mux.Get(basePath+"/ping", handler.pingOperation)
	router.Mux.Get(basePath+"/ping-memory", handler.pingMemoryOperation)
	router.Mux.Post(basePath+"/register/io", handler.registerIoOperation)
	router.Mux.Post(basePath+"/register/cpu", handler.registerCpuOperation)
	router.Mux.Post(basePath+"/interrupt-confirmation", handler.receiveInterruptionConfirmation)
	router.Mux.Post(basePath+"/io/finish", handler.receiveIoFinalizationOperation)
	router.Mux.Post(basePath+"/syscall/init-proc", handler.initProcSyscallOperation)
	router.Mux.Post(basePath+"/syscall/io", handler.ioSyscallOperation)
	router.Mux.Post(basePath+"/syscall/exit", handler.exitSyscallOperation)
	router.Mux.Post(basePath+"/syscall/dump-memory", handler.dumpMemorySyscallOperation)
	router.Mux.Post(basePath+"/syscall/dump-memory/finished", handler.informDumpMemoryFinishedOperation)

	// Testing methods
	router.Mux.Post(basePath+"/testing/inyect-new-process", handler.inyectNewProcess)
	router.Mux.Post(basePath+"/testing/inyect-ready-process", handler.inyectReadyProcess)
	router.Mux.Get(basePath+"/testing/queues", handler.getQueues)
	router.Mux.Get(basePath+"/testing/services", handler.getServices)
	router.Mux.Get(basePath+"/testing/used-cpus", handler.getUsedCpusAndPIDs)
	router.Mux.Post(basePath+"/testing/remove-cpu-reservation", handler.removeCpuReservation)
}

// pingOperation godoc
// @Summary      Ping del kernel
// @Description  Verifica que el kernel está activo
// @Tags         Kernel
// @Produce      json
// @Success      200  {object}  httpmessages.PingMessage
// @Router       /kernel/ping [get]
func (handler *KernelHandler) pingOperation(w http.ResponseWriter, _ *http.Request) {
	responseBody := httpmessages.PingMessage{
		Message: "pong",
		From:    "kernel",
	}
	_ = encoder.EncodeJSON(w, responseBody, http.StatusOK)
}

func (handler *KernelHandler) pingMemoryOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	memoryRepository := repository.MemoryRepositoryFactory()

	memoryMessage, err := memoryRepository.PingMemory(ctx)
	if err != nil {
		shared.Logger().ScreenLogger().Error("Error on ping memory operation:", err)
	}

	memoryMessage.To = shared.ModuleName
	_ = encoder.EncodeJSON(w, memoryMessage, http.StatusOK)
}

func (handler *KernelHandler) registerIoOperation(w http.ResponseWriter, r *http.Request) {
	var request contracts.RegisterIoRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(r.Context(), badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	handler.registerDependencyService.RegisterIo(request.Name, request.Ip, request.Port)
	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)
}

func (handler *KernelHandler) registerCpuOperation(w http.ResponseWriter, r *http.Request) {
	var request contracts.RegisterCpuRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(r.Context(), badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	handler.registerDependencyService.RegisterCpu(request.Name, request.Ip, request.Port)
	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)
}

func (handler *KernelHandler) receiveInterruptionConfirmation(w http.ResponseWriter, r *http.Request) {
	var request dto.ProcessExecutionNew
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(r.Context(), badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	go func() {
		defer func() {
			if r := recover(); r != nil {
				shared.Logger().ScreenLogger().Error("Panic in receiveInterruptionConfirmation goroutine:", r)
			}
		}()

		handler.execProcessQueue.Mu.Lock()
		if process := handler.execProcessQueue.FindByPID(request.PID); process != nil {
			(*process).PC = request.PC
		}
		handler.execProcessQueue.Mu.Unlock()
		//handler.InterruptConfirmationChan <- request.PID
		handler.interruptConfirmationQueue.Enqueue(request.PID)
	}()

	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)
}

func (handler *KernelHandler) initProcSyscallOperation(w http.ResponseWriter, r *http.Request) {
	var request syscallsContracts.InitProcSyscallRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(r.Context(), badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	handler.logSyscallOperation(request.ParentPID, enum.InitProcSyscall)

	newPID := helpers.GenerateIncrementalPID()
	newProcess := entity.NewPCB(newPID, 0, enum.ProcessStatusNew, request.NewProcessSize)
	newProcess.InstructionsFileName = request.NewProcessFileName

	handler.newProcessQueue.Mu.Lock()
	handler.newProcessQueue.Enqueue(newProcess)
	handler.newProcessQueue.Mu.Unlock()
	handler.newProcessQueue.ItemReleased()

	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)
}

func (handler *KernelHandler) exitSyscallOperation(w http.ResponseWriter, r *http.Request) {
	var request syscallsContracts.ExitProcSyscallRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(r.Context(), badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	handler.logSyscallOperation(request.PID, enum.ExitSyscall)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				shared.Logger().ScreenLogger().Error("Panic in exitSyscallOperation goroutine:", r)
			}
		}()

		schedulerTask := &dto.SchedulerTask{
			PID:          request.PID,
			ActualStatus: enum.ProcessStatusExec,
			NewStatus:    enum.ProcessStatusExit,
		}

		processInExec := handler.execProcessQueue.FindByPID(request.PID)
		if processInExec != nil {
			(*processInExec).PC = request.PC
		}

		handler.longTermTasksQueue.Enqueue(schedulerTask)
	}()

	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)
}

func (handler *KernelHandler) dumpMemorySyscallOperation(w http.ResponseWriter, r *http.Request) {
	var request syscallsContracts.DumpMemorySyscallRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(r.Context(), badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	handler.logSyscallOperation(request.PID, enum.DumpMemorySyscall)
	processInExec := handler.execProcessQueue.FindByPID(request.PID)
	if processInExec != nil {
		(*processInExec).PC = request.PC
	}

	go func() {
		defer func() {
			if r := recover(); r != nil {
				shared.Logger().ScreenLogger().Error("Panic in dumpMemorySyscallOperation goroutine:", r)
			}
		}()

		dumpTask := &dto.SchedulerTask{
			PID:                 request.PID,
			ActualStatus:        enum.ProcessStatusExec,
			NewStatus:           enum.ProcessStatusBlocked,
			DumpMemoryRequested: true,
		}

		handler.shortTermTasksQueue.Enqueue(dumpTask)
	}()
	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)
}

func (handler *KernelHandler) informDumpMemoryFinishedOperation(w http.ResponseWriter, r *http.Request) {
	var request syscallsContracts.DumpMemoryFinalizationRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(r.Context(), badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	go func() {
		defer func() {
			if r := recover(); r != nil {
				shared.Logger().ScreenLogger().Error("Panic in informDumpMemoryFinishedOperation goroutine:", r)
			}
		}()
		finalStatus := enum.ProcessStatusReady
		if !request.Success {
			finalStatus = enum.ProcessStatusExit
		}

		dumpFinishTask := dto.SchedulerTask{
			PID:          request.PID,
			ActualStatus: enum.ProcessStatusBlocked,
			NewStatus:    finalStatus,
		}
		handler.shortTermTasksQueue.Enqueue(&dumpFinishTask)
	}()
	go func() {
		defer func() {
			if r := recover(); r != nil {
				shared.Logger().ScreenLogger().Error("Panic in informDumpMemoryFinishedOperation goroutine:", r)
			}
		}()
		finalStatus := enum.ProcessStatusSuspendedReady
		if !request.Success {
			finalStatus = enum.ProcessStatusExit
		}

		dumpFinishTask := dto.SchedulerTask{
			PID:          request.PID,
			ActualStatus: enum.ProcessStatusSuspendedBlocked,
			NewStatus:    finalStatus,
		}
		handler.longTermTasksQueue.Enqueue(&dumpFinishTask)

		//handler.middleTermSchedulerNews <- dto.SchedulerNew{
		//	PID:          request.PID,
		//	ActualStatus: enum.ProcessStatusSuspendedBlocked,
		//	NewStatus:    finalStatus,
		//}
	}()

	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)
}

func (handler *KernelHandler) ioSyscallOperation(w http.ResponseWriter, r *http.Request) {
	var request syscallsContracts.IoSyscallRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(r.Context(), badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	handler.logSyscallOperation(request.PID, enum.IOSyscall)

	ioRequest := &dto.IoRequest{
		PID:                request.PID,
		DeviceName:         request.DeviceName,
		TimeInMilliseconds: request.TimeInMilliseconds,
	}

	shortTermTask := &dto.SchedulerTask{
		PID:          request.PID,
		ActualStatus: enum.ProcessStatusExec,
		NewStatus:    enum.ProcessStatusBlocked,
		IoRequest:    ioRequest,
	}
	handler.shortTermTasksQueue.Enqueue(shortTermTask)

	processInExec := handler.execProcessQueue.FindByPID(request.PID)
	if processInExec != nil {
		(*processInExec).PC = request.PC
	}

	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)
}

func (handler *KernelHandler) receiveIoFinalizationOperation(w http.ResponseWriter, r *http.Request) {
	var request syscallsContracts.IoFinishProcessRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(r.Context(), badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	shared.Logger().Info("## PID: " + strconv.Itoa(request.PID) + " finalizo IO y pasa a READY o SUSPENDED_READY")

	go func() {
		defer func() {
			if r := recover(); r != nil {
				shared.Logger().ScreenLogger().Error("Panic in receiveIoFinalizationOperation goroutine:", r)
			}
		}()
		servicelocator.GetServiceLocator().EnableIoInstance(request.DeviceName)

		shortTermTask := &dto.SchedulerTask{
			PID:          request.PID,
			ActualStatus: enum.ProcessStatusBlocked,
			NewStatus:    enum.ProcessStatusReady,
		}
		handler.shortTermTasksQueue.Enqueue(shortTermTask)
	}()

	go func() {
		defer func() {
			if r := recover(); r != nil {
				shared.Logger().ScreenLogger().Error("Panic in receiveIoFinalizationOperation goroutine:", r)
			}
		}()
		middleTermTask := &dto.SchedulerTask{
			PID:          request.PID,
			ActualStatus: enum.ProcessStatusSuspendedBlocked,
			NewStatus:    enum.ProcessStatusSuspendedReady,
		}
		handler.middleTermTasksQueue.Enqueue(middleTermTask)
	}()

	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)
}

func (handler *KernelHandler) logSyscallOperation(PID int, syscall enum.Syscall) {
	shared.Logger().Info("## PID: " + strconv.Itoa(PID) + " - Solicitó syscall: " + syscall.String())
}

// Testing methods
func (handler *KernelHandler) inyectReadyProcess(w http.ResponseWriter, r *http.Request) {
	var request testing.InyectReadyProcess
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(r.Context(), badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	newReadyPcb := entity.NewPCB(request.PID, request.PC, enum.ProcessStatusReady, request.Size)
	newReadyPcb.InstructionsFileName = request.InstructionsFileName

	go func() {
		handler.readyProcessQueue.Mu.Lock()
		handler.readyProcessQueue.Enqueue(newReadyPcb)
		handler.readyProcessQueue.Mu.Unlock()
		handler.readyProcessQueue.ItemReleased()
	}()
}

func (handler *KernelHandler) inyectNewProcess(w http.ResponseWriter, r *http.Request) {
	var request testing.InyectNewProcess
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(r.Context(), badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	newPcb := entity.NewPCB(request.PID, request.PC, enum.ProcessStatusNew, request.Size)
	newPcb.InstructionsFileName = request.InstructionsFileName

	go func() {
		handler.newProcessQueue.Mu.Lock()
		handler.newProcessQueue.Enqueue(newPcb)
		handler.newProcessQueue.Mu.Unlock()
		handler.newProcessQueue.ItemReleased()
	}()
}

func (handler *KernelHandler) getQueues(w http.ResponseWriter, r *http.Request) {
	queues := map[string]any{
		"new":         handler.newProcessQueue.RetrieveItemsMap(),
		"ready":       handler.readyProcessQueue.RetrieveItemsMap(),
		"exec":        handler.execProcessQueue.RetrieveItemsMap(),
		"blocked":     handler.blockedProcessQueue.RetrieveItemsMap(),
		"sus_ready":   handler.susReadyProcessQueue.RetrieveItemsMap(),
		"sus_blocked": handler.susBlockedProcessQueue.RetrieveItemsMap(),
		"exit":        handler.exitProcessQueue.RetrieveItemsMap(),
	}

	_ = encoder.EncodeJSON(w, queues, http.StatusOK)
}

func (handler *KernelHandler) getServices(w http.ResponseWriter, r *http.Request) {
	sl := servicelocator.GetServiceLocator()
	_ = encoder.EncodeJSON(w, sl.RetrieveAllServices(), http.StatusOK)
}

func (handler *KernelHandler) getUsedCpusAndPIDs(w http.ResponseWriter, r *http.Request) {
	sl := servicelocator.GetServiceLocator()
	_ = encoder.EncodeJSON(w, sl.RetrieveUsedCpus(), http.StatusOK)
}

func (handler *KernelHandler) removeCpuReservation(w http.ResponseWriter, r *http.Request) {
	var request dto.PidDto
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(r.Context(), badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	handler.execProcessQueue.Mu.Lock()
	execProcess := handler.execProcessQueue.FindByPID(request.PID)
	if execProcess != nil {
		handler.readyProcessQueue.Mu.Lock()
		handler.execProcessQueue.Dequeue(execProcess)
		execProcess.ChangeStatus(enum.ProcessStatusReady)
		handler.readyProcessQueue.Enqueue(execProcess)
		handler.readyProcessQueue.Mu.Unlock()
	}
	handler.execProcessQueue.Mu.Unlock()
	handler.readyProcessQueue.ItemReleased()

	sl := servicelocator.GetServiceLocator()
	sl.EnableCpuInstance(request.PID)
	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)
}

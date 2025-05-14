package controller

import (
	"encoding/json"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/encoder"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/mapper"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/controller/contracts"
	syscallsContracts "github.com/sisoputnfrba/tp-golang/kernel/internal/controller/contracts/syscalls"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository/memory"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/service"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

type BaseRegisterDependencyService interface {
	RegisterIo(name string, ioIp string, ioPort int)
	RegisterCpu(ioIp string, ioPort int)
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
	autoMapper                mapper.Mapper
	registerDependencyService BaseRegisterDependencyService
	schedulersNewsChannel     chan dto.SchedulerNew
	newProcessQueue           *queue.ProcessQueue
	exitProcessQueue          *queue.ProcessQueue
	execProcessQueue          *queue.ProcessQueue
	blockedProcessQueue       *queue.ProcessQueue
	readyProcessQueue         *queue.ProcessQueue
}

func (handler *KernelHandler) SetupHandler(
	schedulerNewsChannel chan dto.SchedulerNew,
	newProcessQueue,
	exitProcessQueue,
	execProcessQueue,
	blockedProcessQueue,
	readyProcessQueue *queue.ProcessQueue,
) {
	handler.schedulersNewsChannel = schedulerNewsChannel
	handler.newProcessQueue = newProcessQueue
	handler.exitProcessQueue = exitProcessQueue
	handler.execProcessQueue = execProcessQueue
	handler.blockedProcessQueue = blockedProcessQueue
	handler.readyProcessQueue = readyProcessQueue
}

func (handler *KernelHandler) RegisterRoutes(router *router.Router) {
	router.Mux.Get(basePath+"/ping", handler.pingOperation)
	router.Mux.Get(basePath+"/ping-memory", handler.pingMemoryOperation)
	router.Mux.Post(basePath+"/register/io", handler.registerIoOperation)
	router.Mux.Post(basePath+"/register/cpu", handler.registerCpuOperation)
	router.Mux.Post(basePath+"/io/finish", handler.informIoFinalizationOperation)
	router.Mux.Post(basePath+"/syscall/init-proc", handler.initProcSyscallOperation)
	router.Mux.Post(basePath+"/syscall/io", handler.ioSyscallOperation)
	router.Mux.Post(basePath+"/syscall/exit", handler.exitSyscallOperation)
	router.Mux.Post(basePath+"/syscall/dump-memory", handler.dumpMemorySyscallOperation)
}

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
		slog.Error("Error on ping memory operation:", err)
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

	handler.registerDependencyService.RegisterCpu(request.Ip, request.Port)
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

	handler.logSyscallOperation(request.PID, enum.InitProcSyscall)

	now := time.Now()
	newPID := request.PID + now.Minute() + now.Second()
	newProcess := entity.NewPCB(newPID, 0, enum.ProcessStatusNew, request.Size)
	handler.newProcessQueue.Enqueue(newProcess)

	handler.schedulersNewsChannel <- dto.SchedulerNew{
		PID:       newPID,
		NewStatus: enum.ProcessStatusNew,
		Receiver:  enum.SubModuleLongTermScheduler,
	}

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
	execPCB := handler.execProcessQueue.FindByPID(request.PID)
	if execPCB == nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewNotFoundApiError(r.Context(), "PCB", "PID", className),
			http.StatusNotFound,
		)
		return
	}

	handler.execProcessQueue.Dequeue(execPCB)

	execPCB.ChangeStatus(enum.ProcessStatusExit)
	handler.exitProcessQueue.Enqueue(execPCB)
	handler.schedulersNewsChannel <- dto.SchedulerNew{
		PID:       execPCB.PID,
		NewStatus: enum.ProcessStatusExit,
		Receiver:  enum.SubModuleLongTermScheduler,
	}

	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)
}

// TODO: Completar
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

	processToBlock := handler.execProcessQueue.FindByPID(request.PID)
	if processToBlock == nil {
		_ = encoder.EncodeJSON(w, errorhandler.NewNotFoundApiError(r.Context(), "PCB", "PID", className), http.StatusNotFound)
		return
	}

	handler.execProcessQueue.Dequeue(processToBlock)
	processToBlock.ChangeStatus(enum.ProcessStatusBlocked)
	handler.blockedProcessQueue.Enqueue(processToBlock)

	handler.schedulersNewsChannel <- dto.SchedulerNew{
		PID:       processToBlock.PID,
		NewStatus: enum.ProcessStatusBlocked,
		Receiver:  enum.SubModuleShortTermScheduler,
		IoRequest: &dto.IoRequest{
			DeviceName:         request.DeviceName,
			TimeInMilliseconds: request.TimeInMilliseconds,
		},
	}

	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)
}

func (handler *KernelHandler) informIoFinalizationOperation(w http.ResponseWriter, r *http.Request) {
	var request syscallsContracts.IoFinishProcessRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(r.Context(), badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	// TODO: Agregar logica desencolado del proceso de la cola del dispositivo io

	processToReady := handler.blockedProcessQueue.FindByPID(request.PID)
	if processToReady == nil {
		_ = encoder.EncodeJSON(w, errorhandler.NewNotFoundApiError(r.Context(), "PCB", "PID", className), http.StatusNotFound)
		return
	}

	processToReady.ChangeStatus(enum.ProcessStatusReady)
	handler.readyProcessQueue.Enqueue(processToReady)
	handler.schedulersNewsChannel <- dto.SchedulerNew{
		PID:       processToReady.PID,
		NewStatus: enum.ProcessStatusReady,
		Receiver:  enum.SubModuleShortTermScheduler,
	}

	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)
}

func (handler *KernelHandler) logSyscallOperation(PID int, syscall enum.Syscall) {
	shared.Logger().Info("“## PID: " + strconv.Itoa(PID) + " - Solicitó syscall: " + syscall.String() + "\n")
}

package controller

import (
	"encoding/json"
	"fmt"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/baserest"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/encoder"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/mmu"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/orchestrator"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/repository"
	"log/slog"
	"net/http"
)

func CpuHandlerFactory(interruptQueue *queue.InterruptQueue) baserest.Handler {
	orchestratorEntity := orchestrator.FactoryOrchestrator(interruptQueue)
	return newCpuHandler(orchestratorEntity, interruptQueue)
}

func newCpuHandler(orchestrator *orchestrator.Orchestrator, interruptorQueue *queue.InterruptQueue) *cpuHandler {
	return &cpuHandler{
		orchestrator:   orchestrator,
		interruptQueue: interruptorQueue,
	}
}

type cpuHandler struct {
	orchestrator   *orchestrator.Orchestrator
	interruptQueue *queue.InterruptQueue
}

func (handler *cpuHandler) RegisterRoutes(router *router.Router) {
	router.Mux.Get(basePath+"/ping", handler.pingOperation)
	router.Mux.Get(basePath+"/ping-memory", handler.pingMemoryOperation)
	router.Mux.Get(basePath+"/ping-kernel", handler.pingKernelOperation)
	router.Mux.Post(basePath+"/dispatch", handler.dispatchOperation)
	router.Mux.Post(basePath+"/interrupt", handler.receiveInterruptOperation)
	router.Mux.Post(basePath+"/delete-process-info", handler.deleteProcessInformationOperation)
}

func (handler *cpuHandler) pingOperation(w http.ResponseWriter, _ *http.Request) {

	responseBody := httpmessages.PingMessage{
		Message: "pong",
		From:    "cpu",
	}

	_ = encoder.EncodeJSON(w, responseBody, http.StatusOK)
}

func (handler *cpuHandler) pingKernelOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	kernelRepository := repository.KernelRepositoryFactory()

	kernelMessage, err := kernelRepository.PingKernel(ctx)
	if err != nil {
		slog.Error("Error on ping kernel operation:", err)
	}

	kernelMessage.To = shared.ModuleName
	_ = encoder.EncodeJSON(w, kernelMessage, http.StatusOK)
}

func (handler *cpuHandler) pingMemoryOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	memoryRepository := repository.MemoryRepositoryFactory()

	memoryMessage, err := memoryRepository.PingMemory(ctx)
	if err != nil {
		slog.Error("Error on ping memory operation:", err)
	}

	memoryMessage.To = shared.ModuleName
	_ = encoder.EncodeJSON(w, memoryMessage, http.StatusOK)
}

func (handler *cpuHandler) dispatchOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var readRequest contracts.DispatchRequest
	if err := json.NewDecoder(r.Body).Decode(&readRequest); err != nil {
		apiErr := errorhandler.NewBadRequestApiError(ctx, badRequestErrorMessage, className, err)
		_ = encoder.EncodeJSON(w, apiErr, apiErr.Status())
		return
	}

	shared.Logger().ScreenLogger().Debug("Received dispatch", slog.Int("PID", readRequest.PID), slog.Int("PC", readRequest.PC))

	go handler.orchestrator.Execute(&readRequest)
	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)
}

func (handler *cpuHandler) receiveInterruptOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	shared.Logger().Info(fmt.Sprintf("## Interrupción Recibida - Llega interrupción al puerto Interrupt"))

	var interruptRequest contracts.InterruptRequest
	if err := json.NewDecoder(r.Body).Decode(&interruptRequest); err != nil {
		apiErr := errorhandler.NewBadRequestApiError(ctx, badRequestErrorMessage, className, err)
		_ = encoder.EncodeJSON(w, apiErr, apiErr.Status())
		return
	}

	interrupt := entity.Interruption{
		PID:    interruptRequest.PID,
		Reason: interruptRequest.Message,
	}
	go handler.interruptQueue.Enqueue(&interrupt)

	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)

}

func (handler *cpuHandler) deleteProcessInformationOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var suspendProcessRequest *contracts.SuspendProcessRequest
	if err := json.NewDecoder(r.Body).Decode(&suspendProcessRequest); err != nil {
		apiErr := errorhandler.NewBadRequestApiError(ctx, badRequestErrorMessage, className, err)
		_ = encoder.EncodeJSON(w, apiErr, apiErr.Status())
	}

	go func() {
		globalMmu := mmu.RetrieveMMU()
		globalMmu.FlushCaches(suspendProcessRequest.PID)
	}()
	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)
}

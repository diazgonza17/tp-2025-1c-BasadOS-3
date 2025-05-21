package controller

import (
	"encoding/json"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/service"
	"log/slog"
	"net/http"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/baserest"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/encoder"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/repository"
)

func CpuHandlerFactory() baserest.Handler {
	return newCpuHandler(
		service.DispatchServiceFactory(),
	)
}

func newCpuHandler(dispatchService *service.DispatchService) *cpuHandler {
	return &cpuHandler{
		dispatchService: dispatchService,
	}
}

type cpuHandler struct {
	dispatchService *service.DispatchService
}

func (handler *cpuHandler) RegisterRoutes(router *router.Router) {
	router.Mux.Get(basePath+"/ping", handler.pingOperation)
	router.Mux.Get(basePath+"/ping-memory", handler.pingMemoryOperation)
	router.Mux.Get(basePath+"/ping-kernel", handler.pingKernelOperation)
	router.Mux.Post(basePath+"/dispatch", handler.dispatchOperation)
	router.Mux.Post(basePath+"/interrupt", handler.receiveInterruptOperation)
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

// TODO: Corregir este metodo
func (handler *cpuHandler) dispatchOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var readRequest contracts.DispatchRequest
	if err := json.NewDecoder(r.Body).Decode(&readRequest); err != nil {
		apiErr := errorhandler.NewBadRequestApiError(ctx, badRequestErrorMessage, className, err)
		_ = encoder.EncodeJSON(w, apiErr, apiErr.Status())
		return
	}

	slog.Info("Received dispatch", slog.Int("PID", readRequest.PID), slog.Int("PC", readRequest.PC))

	handler.dispatchService.Execute(&readRequest)
	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)

	/*
		err = handler.NotifyKernel(ctx, result)
			if err != nil {
				slog.Error("Error notifying kernel:", err)
				http.Error(w, "Failed to notify kernel", http.StatusInternalServerError)
				return
			}

			_ = encoder.EncodeJSON(w, map[string]string{
				"status": "execution started",
			}, http.StatusOK)
	*/
}

/*
func (handler *cpuHandler) ExecuteProcess(ctx context.Context, pid int, pc int) (contracts.DispatchResponse, error) {
	return contracts.DispatchResponse{
		PID:    pid,
		PC:     pc + 1,
		Reason: "FIN",
	}, nil
}
*/

func (handler *cpuHandler) receiveInterruptOperation(w http.ResponseWriter, _ *http.Request) {
	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)
}

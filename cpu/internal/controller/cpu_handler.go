package controller

import (
	"context"
	"encoding/json"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
	"log/slog"
	"net/http"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/baserest"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/encoder"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/mapper"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/repository"
)

func CpuHandlerFactory() baserest.Handler {
	return newCpuHandler(
		mapper.MapperFactory(),
		repository.KernelRepositoryFactory(),
		repository.MemoryRepositoryFactory(),
	)
}

func newCpuHandler(automapper mapper.Mapper, kernelRepository *repository.KernelRepository, memoryRepository *repository.MemoryRepository) *cpuHandler {
	return &cpuHandler{
		autoMapper:       automapper,
		kernelRepository: kernelRepository,
		memoryRepository: memoryRepository,
	}
}

type cpuHandler struct {
	autoMapper       mapper.Mapper
	kernelRepository *repository.KernelRepository
	memoryRepository *repository.MemoryRepository
}

func (handler *cpuHandler) RegisterRoutes(router *router.Router) {
	router.Mux.Get(basePath+"/ping", handler.pingOperation)
	router.Mux.Get(basePath+"/ping-memory", handler.pingMemoryOperation)
	router.Mux.Get(basePath+"/ping-kernel", handler.pingKernelOperation)
	router.Mux.Post(basePath+"/dispatch", handler.dispatchCPUOperation)
	router.Mux.Post(basePath+"/interrupt", handler.interruptCPUOperation)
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

func (handler *cpuHandler) dispatchCPUOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var readRequest contracts.DispatchRequest
	if err := json.NewDecoder(r.Body).Decode(&readRequest); err != nil {
		slog.Error("Error decoding dispatch readRequest:", err)
		http.Error(w, "Invalid dispatch readRequest", http.StatusBadRequest)
		return
	}

	slog.Info("Received dispatch", slog.Int("PID", readRequest.PID), slog.Int("PC", readRequest.PC))

	result, err := handler.ExecuteProcess(ctx, readRequest.PID, readRequest.PC)
	if err != nil {
		slog.Error("Error executing process:", err)
		http.Error(w, "CPU execution failed", http.StatusInternalServerError)
		return
	}

	err = handler.NotifyKernel(ctx, result)
	if err != nil {
		slog.Error("Error notifying kernel:", err)
		http.Error(w, "Failed to notify kernel", http.StatusInternalServerError)
		return
	}

	_ = encoder.EncodeJSON(w, map[string]string{
		"status": "execution started",
	}, http.StatusOK)
}

func (handler *cpuHandler) ExecuteProcess(ctx context.Context, pid int, pc int) (contracts.DispatchResponse, error) {
	return contracts.DispatchResponse{
		PID:    pid,
		PC:     pc + 1,
		Reason: "FIN",
	}, nil
}

func (handler *cpuHandler) NotifyKernel(w http.ResponseWriter, r *http.Request) {
	responseBody := &dto.DispatchMessage{
		Message: "finish",
	}
	_ = encoder.EncodeJSON(w, responseBody, http.StatusOK)
}

func (handler *cpuHandler) interruptCPUOperation(w http.ResponseWriter, r *http.Request) {
	responseBody := &dto.InterruptMessage{
		Message: "ok",
	}
	_ = encoder.EncodeJSON(w, responseBody, http.StatusOK)
}

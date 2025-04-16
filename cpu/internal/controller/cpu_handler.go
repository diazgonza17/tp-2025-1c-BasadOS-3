package controller

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/baserest"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/encoder"
	httpMessage "github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/messages"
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

func newCpuHandler(automapper mapper.Mapper, kernelRepository *repository.MemoryRepository, memoryRepository *repository.MemoryRepository) *cpuHandler {
	return &cpuHandler{
		autoMapper:       automapper,
		kernelRepository: kernelRepository,
		memoryRepository: memoryRepository,
	}
}

type cpuHandler struct {
	autoMapper       mapper.Mapper
	kernelRepository *repository.MemoryRepository
	memoryRepository *repository.MemoryRepository
}

func (handler *cpuHandler) RegisterRoutes(router *router.Router) {
	router.Mux.Get(basePath+"/ping", handler.pingOperation)
	router.Mux.Get(basePath+"/ping-memory", handler.pingMemoryOperation)
	router.Mux.Get(basePath+"/ping-kernel", handler.pingKernelOperation)
}

func (handler *cpuHandler) pingOperation(w http.ResponseWriter, _ *http.Request) {

	responseBody := httpMessage.PingMessage{
		Message: "pong",
		From:    "cpu",
	}

	_ = encoder.EncodeJSON(w, responseBody, http.StatusOK)
}

func (handler *cpuHandler) pingKernelOperation(w http.ResponseWriter, _ *http.Request) {
	ctx := context.Background()
	kernelRepository := repository.KernelRepositoryFactory()

	kernelMessage, err := kernelRepository.PingKernel(ctx)
	if err != nil {
		slog.Error("Error on ping kernel operation:", err)
	}

	kernelMessage.To = shared.ModuleName
	_ = encoder.EncodeJSON(w, kernelMessage, http.StatusOK)
}

func (handler *cpuHandler) pingMemoryOperation(w http.ResponseWriter, _ *http.Request) {
	ctx := context.Background()
	memoryRepository := repository.MemoryRepositoryFactory()

	memoryMessage, err := memoryRepository.PingMemory(ctx)
	if err != nil {
		slog.Error("Error on ping memory operation:", err)
	}

	memoryMessage.To = shared.ModuleName
	_ = encoder.EncodeJSON(w, memoryMessage, http.StatusOK)
}

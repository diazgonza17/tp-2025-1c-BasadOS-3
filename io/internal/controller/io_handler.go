package controller

import (
	"context"
	"github.com/sisoputnfrba/tp-golang/io/cmd/shared"
	"log/slog"
	"net/http"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/baserest"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/encoder"
	httpMessage "github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/messages"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/mapper"
	"github.com/sisoputnfrba/tp-golang/io/internal/repository"
)

func IoHandlerFactory() baserest.Handler {
	return newIoHandler(
		mapper.MapperFactory(),
		repository.KernelRepositoryFactory(),
	)
}

func newIoHandler(automapper mapper.Mapper, kernelRepository *repository.KernelRepository) *IoHandler {
	return &IoHandler{
		autoMapper:       automapper,
		kernelRepository: kernelRepository,
	}
}

type IoHandler struct {
	autoMapper       mapper.Mapper
	kernelRepository *repository.KernelRepository
}

func (handler *IoHandler) RegisterRoutes(router *router.Router) {
	router.Mux.Get(basePath+"/ping", handler.pingOperation)
	router.Mux.Get(basePath+"/ping-kernel", handler.pingKernelOperation)
}

func (handler *IoHandler) pingOperation(w http.ResponseWriter, _ *http.Request) {
	responseBody := httpMessage.PingMessage{
		Message: "pong",
		From:    "io",
		To:      "",
	}
	_ = encoder.EncodeJSON(w, responseBody, http.StatusOK)
}

func (handler *IoHandler) pingKernelOperation(w http.ResponseWriter, _ *http.Request) {
	ctx := context.Background()
	kernelRepository := repository.KernelRepositoryFactory()

	kernelMessage, err := kernelRepository.PingKernel(ctx)
	if err != nil {
		slog.Error("Error on ping kernel operation:", err)
	}

	kernelMessage.To = shared.ModuleName
	_ = encoder.EncodeJSON(w, kernelMessage, http.StatusOK)
}

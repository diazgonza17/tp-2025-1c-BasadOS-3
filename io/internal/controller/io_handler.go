package controller

import (
	"context"
	"net/http"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/baserest"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/encoder"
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

func (handler *IoHandler) pingOperation(w http.ResponseWriter, r *http.Request) {
	responseBody := map[string]string{"Result": "pong from io"}
	_ = encoder.EncodeJSON(w, responseBody, http.StatusOK)
}

func (handler *IoHandler) pingKernelOperation(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	kernelRepository := repository.KernelRepositoryFactory()

	kernelMessage := kernelRepository.PingKernel(ctx)

	responseBody := map[string]string{"Result": kernelMessage}
	_ = encoder.EncodeJSON(w, responseBody, http.StatusOK)
}

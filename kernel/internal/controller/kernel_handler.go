package controller

import (
	"encoding/json"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/baserest"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/encoder"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/mapper"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository/memory"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/service"
	"log/slog"
	"net/http"
)

type BaseRegisterDependencyService interface {
	RegisterIo(name string, ioIp string, ioPort int)
	RegisterCpu(ioIp string, ioPort int)
}

func KernelHandlerFactory() baserest.Handler {
	return newKernelHandler(
		mapper.MapperFactory(),
		service.RegisterDependencyServiceFactory(),
	)
}

func newKernelHandler(automapper mapper.Mapper, registerDependencyService BaseRegisterDependencyService) *kernelHandler {
	return &kernelHandler{
		autoMapper:                automapper,
		registerDependencyService: registerDependencyService,
	}
}

type kernelHandler struct {
	autoMapper                mapper.Mapper
	registerDependencyService BaseRegisterDependencyService
}

func (handler *kernelHandler) RegisterRoutes(router *router.Router) {
	router.Mux.Get(basePath+"/ping", handler.pingOperation)
	router.Mux.Get(basePath+"/ping-memory", handler.pingMemoryOperation)
	router.Mux.Post(basePath+"/io/finish", handler.finishIoOperation)
	router.Mux.Post(basePath+"/io/handshake", handler.handshakeIo)
	router.Mux.Post(basePath+"/register/io", handler.registerIoOperation)
	router.Mux.Post(basePath+"/register/cpu", handler.registerCpuOperation)
}

func (handler *kernelHandler) pingOperation(w http.ResponseWriter, _ *http.Request) {
	responseBody := httpmessages.PingMessage{
		Message: "pong",
		From:    "kernel",
	}
	_ = encoder.EncodeJSON(w, responseBody, http.StatusOK)
}

func (handler *kernelHandler) pingMemoryOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	memoryRepository := repository.MemoryRepositoryFactory()

	memoryMessage, err := memoryRepository.PingMemory(ctx)
	if err != nil {
		slog.Error("Error on ping memory operation:", err)
	}

	memoryMessage.To = shared.ModuleName
	_ = encoder.EncodeJSON(w, memoryMessage, http.StatusOK)
}

func (handler *kernelHandler) handshakeIo(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var message httpmessages.HandshakeMessage
	if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
		_ = encoder.EncodeJSON(w, errorhandler.NewBadRequestApiError(ctx, "Error decoding request body", className, err), http.StatusBadRequest)
		return
	}

	_ = encoder.EncodeJSON(w, message, http.StatusOK)
}

func (handler *kernelHandler) finishIoOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var message *dto.IoFinishMessage
	if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
		_ = encoder.EncodeJSON(w, errorhandler.NewBadRequestApiError(ctx, "Error decoding request body", className, err), http.StatusBadRequest)
		return
	}

	_ = encoder.EncodeJSON(w, message, http.StatusOK)
}

func (handler *kernelHandler) registerIoOperation(w http.ResponseWriter, r *http.Request) {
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

func (handler *kernelHandler) registerCpuOperation(w http.ResponseWriter, r *http.Request) {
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

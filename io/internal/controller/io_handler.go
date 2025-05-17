package controller

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-golang/io/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/io/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/io/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/io/internal/service"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/encoder"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/mapper"
	"github.com/sisoputnfrba/tp-golang/io/internal/repository"
)

func IoHandlerFactory(name string) *IoHandler {
	return newIoHandler(
		name,
		mapper.MapperFactory(),
		repository.KernelRepositoryFactory(),
		service.IoServiceFactory(),
		make(chan struct{}, shared.GetIoConfig().MaxIoQueue),
	)
}

func newIoHandler(name string, automapper mapper.Mapper, kernelRepository *repository.KernelRepository, service *service.IoService, sem chan struct{}) *IoHandler {
	return &IoHandler{
		name:             name,
		autoMapper:       automapper,
		kernelRepository: kernelRepository,
		ioService:        service,
		sem:              sem,
	}
}

type IoHandler struct {
	name             string
	autoMapper       mapper.Mapper
	kernelRepository *repository.KernelRepository
	ioService        *service.IoService
	sem              chan struct{}
}

func (handler *IoHandler) RegisterRoutes(router *router.Router) {
	router.Mux.Get(basePath+"/ping", handler.pingOperation)
	router.Mux.Get(basePath+"/ping-kernel", handler.pingKernelOperation)
	router.Mux.Post(basePath+"/handshake", handler.handshakeKernelOperation)
	router.Mux.Post(basePath+"/operation", handler.handleIoOperation)
}

func (handler *IoHandler) pingOperation(w http.ResponseWriter, _ *http.Request) {
	responseBody := httpmessages.PingMessage{
		Message: "pong",
		From:    "io",
		To:      "",
	}
	_ = encoder.EncodeJSON(w, responseBody, http.StatusOK)
}

func (handler *IoHandler) pingKernelOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	kernelMessage, err := handler.kernelRepository.PingKernel(ctx)
	if err != nil {
		slog.Error("Error on ping kernel operation:", err)
		_ = encoder.EncodeJSON(w, errorhandler.NewInternalServerApiError(ctx, "Error", "Ping", className, err), http.StatusInternalServerError)
		return
	}

	kernelMessage.To = shared.ModuleName
	_ = encoder.EncodeJSON(w, kernelMessage, http.StatusOK)
}

func (handler *IoHandler) handshakeKernelOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	handshake := httpmessages.HandshakeMessage{
		Name: handler.name,
		IP:   shared.GetIoConfig().IpIo,
		Port: shared.GetIoConfig().PortIo,
	}

	kernelMessage, err := handler.kernelRepository.HandshakeKernel(ctx, handshake)
	if err != nil {
		_ = encoder.EncodeJSON(w, errorhandler.NewInternalServerApiError(ctx, "Error", "Handshake", className, err), http.StatusInternalServerError)
		return
	}

	_ = encoder.EncodeJSON(w, kernelMessage, http.StatusOK)
}

func (handler *IoHandler) handleIoOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ioSem := handler.sem

	var req contracts.IoOperationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		_ = encoder.EncodeJSON(w, errorhandler.NewBadRequestApiError(ctx, "Error decoding request body", className, err), http.StatusBadRequest)
		return
	}

	var operation dto.IoOperation
	if err := handler.autoMapper.Map(req, &operation); err != nil {
		_ = encoder.EncodeJSON(w, errorhandler.NewInternalServerApiError(ctx, "Error", "Mapping Request", className, err), http.StatusInternalServerError)
		return
	}

	select {
	case ioSem <- struct{}{}:
		go func(op dto.IoOperation) {
			defer func() { <-ioSem }()
			handler.ioService.Execute(&op)
		}(operation)
		w.WriteHeader(http.StatusAccepted)
		return
	default:
		_ = encoder.EncodeJSON(w, errorhandler.NewApiError(ctx, "Too Many Requests", "Error", className, http.StatusTooManyRequests, nil), http.StatusTooManyRequests)
		return
	}
}

func (handler *IoHandler) CloseSemChannel() {
	close(handler.sem)
}

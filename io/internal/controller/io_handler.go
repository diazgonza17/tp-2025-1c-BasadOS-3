package controller

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-golang/io/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/io/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/io/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/io/internal/service"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/baserest"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/encoder"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/mapper"
	"github.com/sisoputnfrba/tp-golang/io/internal/repository"
)

func IoHandlerFactory(name string) baserest.Handler {
	return newIoHandler(
		name,
		mapper.MapperFactory(),
		repository.KernelRepositoryFactory(),
		service.IoServiceFactory(),
	)
}

func newIoHandler(name string, automapper mapper.Mapper, kernelRepository *repository.KernelRepository, service *service.IoService) *IoHandler {
	return &IoHandler{
		name:             name,
		autoMapper:       automapper,
		kernelRepository: kernelRepository,
		ioService:        service,
	}
}

type IoHandler struct {
	name             string
	autoMapper       mapper.Mapper
	kernelRepository *repository.KernelRepository
	ioService        *service.IoService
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

	var wgOperation sync.WaitGroup
	wgOperation.Add(1)

	go func() {
		defer wgOperation.Done()
		handler.ioService.Execute(&operation)
	}()

	w.WriteHeader(http.StatusAccepted)
	wgOperation.Wait()
}

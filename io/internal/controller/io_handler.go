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
		service.IOServiceFactory(),
	)
}

func newIoHandler(automapper mapper.Mapper, kernelRepository *repository.KernelRepository, service *service.IOService) *IoHandler {
	return &IoHandler{
		autoMapper:       automapper,
		kernelRepository: kernelRepository,
		ioService:        service,
	}
}

type IoHandler struct {
	autoMapper       mapper.Mapper
	kernelRepository *repository.KernelRepository
	ioService        *service.IOService
}

func (handler *IoHandler) RegisterRoutes(router *router.Router) {
	router.Mux.Get(basePath+"/ping", handler.pingOperation)
	router.Mux.Get(basePath+"/ping-kernel", handler.pingKernelOperation)
	router.Mux.Post(basePath+"/io", handler.ioOperation)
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
	kernelRepository := repository.KernelRepositoryFactory()

	kernelMessage, err := kernelRepository.PingKernel(ctx)
	if err != nil {
		slog.Error("Error on ping kernel operation:", err)
	}

	kernelMessage.To = shared.ModuleName
	_ = encoder.EncodeJSON(w, kernelMessage, http.StatusOK)
}

// func handleBadRequest() => encoder.EncodeJSON(w, errorhandler.NewBadRequestApiError(ctx, "Error decoding request body", className, err), http.StatusBadRequest)

func (handler *IoHandler) ioOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	// kernelRepository := repository.KernelRepositoryFactory()

	var req contracts.IORequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// slog.Error("Error decoding request body:", err)
		// w.WriteHeader(http.StatusBadRequest)

		// handleBadRequest(message, err)
		_ = encoder.EncodeJSON(w, errorhandler.NewBadRequestApiError(ctx, "Error decoding request body", className, err), http.StatusBadRequest)
		return
	}

	var myDto dto.IORequestDto
	if err := handler.autoMapper.Map(req, &myDto); err != nil {
		_ = encoder.EncodeJSON(w, errorhandler.NewInternalServerApiError(ctx, "Error", "Mapping Request", className, err), http.StatusInternalServerError)
		return
	}

	// TODO: meterle gorutima
	go handler.ioService.Execute(&myDto, ctx)
	// if err := handler.ioService.Execute(myDto, ctx); err != nil {
	// 	// slog.Error("Error executing IO service:", err)
	// 	// w.WriteHeader(http.StatusInternalServerError)

	// 	_ = encoder.EncodeJSON(w, errorhandler.NewInternalServerApiError(ctx, "Error", "Executing IO service", className, err), http.StatusInternalServerError)
	// 	return
	// }

	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)

	// kernelMessage, err
}

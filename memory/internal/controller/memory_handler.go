package controller

import (
	"context"
	"encoding/json"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/memory/internal/service"
	"net/http"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/baserest"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/encoder"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/mapper"
)

type BaseReserveMemorySpaceService interface {
	Execute(ctx context.Context, request *contracts.MemorySpaceAvailabilityRequest) (*contracts.MemorySpaceAvailabilityResponse, error)
}

type BaseGetMemorySpaceService interface {
	Execute(ctx context.Context) (*contracts.MemoryFreeSpaceResponse, error)
}

type BaseGetInstructionsService interface {
	Execute(ctx context.Context, request *contracts.PIDRequest) (*contracts.InstructionsResponse, error)
}

type BaseGetInstructionByLineService interface {
	Execute(ctx context.Context, req *contracts.PIDLineRequest) (*contracts.InstructionResponse, error)
}

type BaseFreeMemorySpaceService interface {
	Execute(ctx context.Context, request *contracts.MemoryProcessTerminationRequest) (*contracts.FreeMemorySpaceResponse, error)
}

func MemoryHandlerFactory() baserest.Handler {
	return newMemoryHandler(
		mapper.MapperFactory(),
		service.ReserveMemorySpaceServiceFactory(),
		service.GetMemorySpaceServiceFactory(),
		service.GetInstructionsServiceFactory(),
		service.GetInstructionByLineServiceFactory(),
		service.FreeMemorySpaceServiceFactory(),
	)
}

func newMemoryHandler(automapper mapper.Mapper, reserveMemorySpaceService BaseReserveMemorySpaceService, getMemorySpaceService BaseGetMemorySpaceService, getInstructionsService BaseGetInstructionsService, getInstructionByLineService BaseGetInstructionByLineService, freeMemorySpaceService BaseFreeMemorySpaceService) *memoryHandler {
	return &memoryHandler{
		autoMapper:                  automapper,
		reserveMemorySpaceService:   reserveMemorySpaceService,
		getMemorySpaceService:       getMemorySpaceService,
		getInstructionsService:      getInstructionsService,
		getInstructionByLineService: getInstructionByLineService,
		freeMemorySpaceService:      freeMemorySpaceService,
	}
}

type memoryHandler struct {
	autoMapper                  mapper.Mapper
	reserveMemorySpaceService   BaseReserveMemorySpaceService
	getMemorySpaceService       BaseGetMemorySpaceService
	getInstructionsService      BaseGetInstructionsService
	getInstructionByLineService BaseGetInstructionByLineService
	freeMemorySpaceService      BaseFreeMemorySpaceService
}

func (handler *memoryHandler) RegisterRoutes(router *router.Router) {
	router.Mux.Get(basePath+"/ping", handler.pingOperation)
	router.Mux.Get(basePath+"/memory-free-space", handler.getFreeMemorySpaceOperation)
	router.Mux.Post(basePath+"/reserve-memory-space", handler.reserveMemorySpaceOperation)
	router.Mux.Post(basePath+"/pid/instructions", handler.getInstructionsByPIDOperation)
	router.Mux.Post(basePath+"/pid/instruction-line", handler.getInstructionByLineOperation)
	router.Mux.Post(basePath+"/pid/free-memory-space", handler.freeMemorySpaceOperation)
}

func (handler *memoryHandler) pingOperation(w http.ResponseWriter, _ *http.Request) {
	responseBody := httpmessages.PingMessage{
		Message: "pong",
		From:    shared.ModuleName,
	}
	_ = encoder.EncodeJSON(w, responseBody, http.StatusOK)
}

func (handler *memoryHandler) reserveMemorySpaceOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request contracts.MemorySpaceAvailabilityRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(r.Context(), badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	result, err := handler.reserveMemorySpaceService.Execute(ctx, &request)
	if err != nil {
		apiErr := errorhandler.NewInternalServerApiError(ctx, "reserve memory", "error reserving memory space", className, err)
		_ = encoder.EncodeJSON(w, apiErr, http.StatusInternalServerError)
		return
	}

	_ = encoder.EncodeJSON(w, result, http.StatusOK)
}

func (handler *memoryHandler) getFreeMemorySpaceOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	result, err := handler.getMemorySpaceService.Execute(ctx)
	if err != nil {
		apiErr := errorhandler.NewInternalServerApiError(ctx, "get memory space", "error getting free memory space", className, err)
		_ = encoder.EncodeJSON(w, apiErr, http.StatusInternalServerError)
		return
	}

	_ = encoder.EncodeJSON(w, result, http.StatusOK)
}

func (handler *memoryHandler) getInstructionsByPIDOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request contracts.PIDRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(r.Context(), "invalid pid request", className, err),
			http.StatusBadRequest,
		)
		return
	}

	result, err := handler.getInstructionsService.Execute(ctx, &request)
	if err != nil {
		apiErr := errorhandler.NewNotFoundApiError(ctx, "get pid instructions", err.Error(), className)
		_ = encoder.EncodeJSON(w, apiErr, http.StatusNotFound)
		return
	}

	_ = encoder.EncodeJSON(w, result, http.StatusOK)
}

func (handler *memoryHandler) getInstructionByLineOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request contracts.PIDLineRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(r.Context(), "invalid pid/line request", className, err),
			http.StatusBadRequest,
		)
		return
	}

	result, err := handler.getInstructionByLineService.Execute(ctx, &request)
	if err != nil {
		apiErr := errorhandler.NewNotFoundApiError(ctx, "get instruction by line", err.Error(), className)
		_ = encoder.EncodeJSON(w, apiErr, http.StatusNotFound)
		return
	}

	_ = encoder.EncodeJSON(w, result, http.StatusOK)
}

func (handler *memoryHandler) freeMemorySpaceOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request contracts.MemoryProcessTerminationRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(ctx, badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	result, err := handler.freeMemorySpaceService.Execute(ctx, &request)
	if err != nil {
		apiErr := errorhandler.NewInternalServerApiError(ctx, "free memory", "error freeing memory space", className, err)
		_ = encoder.EncodeJSON(w, apiErr, http.StatusInternalServerError)
		return
	}

	_ = encoder.EncodeJSON(w, result, http.StatusOK)
}

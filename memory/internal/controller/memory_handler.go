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

type BaseReserveMemoryService interface {
	Execute(ctx context.Context, request *contracts.MemoryAvailabilityRequest) (*contracts.MemoryAvailabilityResponse, error)
}

type BaseGetMemorySpaceService interface {
	Execute(ctx context.Context, request *contracts.MemoryAvailabilitySpace) (*contracts.MemoryAvailabilitySpace, error)
}

type BaseGetInstructionsService interface {
	Execute(ctx context.Context, request *contracts.PIDRequest) (*contracts.InstructionsResponse, error)
}

type BaseGetInstructionByLineService interface {
	Execute(ctx context.Context, req *contracts.PIDLineRequest) (*contracts.InstructionResponse, error)
}

func MemoryHandlerFactory() baserest.Handler {
	return newMemoryHandler(
		mapper.MapperFactory(),
		service.ReserveMemoryServiceFactory(),
		service.GetMemorySpaceServiceFactory(),
		service.GetInstructionsServiceFactory(),
		service.GetInstructionByLineServiceFactory(),
	)
}

func newMemoryHandler(automapper mapper.Mapper, reserveMemoryService BaseReserveMemoryService, getMemoryService BaseGetMemorySpaceService, getInstructionsService BaseGetInstructionsService, getInstructionByLineService BaseGetInstructionByLineService) *memoryHandler {
	return &memoryHandler{
		autoMapper:                  automapper,
		reserveMemoryService:        reserveMemoryService,
		getMemorySpaceService:       getMemoryService,
		getInstructionsService:      getInstructionsService,
		getInstructionByLineService: getInstructionByLineService,
	}
}

type memoryHandler struct {
	autoMapper                  mapper.Mapper
	reserveMemoryService        BaseReserveMemoryService
	getMemorySpaceService       BaseGetMemorySpaceService
	getInstructionsService      BaseGetInstructionsService
	getInstructionByLineService BaseGetInstructionByLineService
}

func (handler *memoryHandler) RegisterRoutes(router *router.Router) {
	router.Mux.Get(basePath+"/ping", handler.pingOperation)
	router.Mux.Get(basePath+"/free-space", handler.getFreeMemoryOperation)
	router.Mux.Post(basePath+"/reserve-space", handler.reserveSpaceOperation)
	router.Mux.Post(basePath+"/pid/instructions/", handler.getInstructionsByPIDOperation)
	router.Mux.Post(basePath+"/pid/instruction-line/", handler.getInstructionByLineOperation)
}

func (handler *memoryHandler) pingOperation(w http.ResponseWriter, _ *http.Request) {
	responseBody := httpmessages.PingMessage{
		Message: "pong",
		From:    shared.ModuleName,
	}
	_ = encoder.EncodeJSON(w, responseBody, http.StatusOK)
}

func (handler *memoryHandler) reserveSpaceOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request contracts.MemoryAvailabilityRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(r.Context(), badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	result, err := handler.reserveMemoryService.Execute(ctx, &request)
	if err != nil {
		apiErr := errorhandler.NewInternalServerApiError(ctx, "reserve memory", "error reserving memory space", className, err)
		_ = encoder.EncodeJSON(w, apiErr, http.StatusInternalServerError)
		return
	}

	_ = encoder.EncodeJSON(w, result, http.StatusOK)
}

func (handler *memoryHandler) getFreeMemoryOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	result, err := handler.getMemorySpaceService.Execute(ctx, nil)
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

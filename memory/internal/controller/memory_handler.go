package controller

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/mapper"
	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/memory/internal/service"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/baserest"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/encoder"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
)

func MemoryHandlerFactory() baserest.Handler {
	return newMemoryHandler(
		mapper.MapperFactory(),
		service.ReserveMemorySpaceServiceFactory(),
		service.GetMemorySpaceServiceFactory(),
		service.GetInstructionsServiceFactory(),
		service.FreeMemorySpaceServiceFactory(),
		service.GetPageTableServiceFactory(),
		service.GetFrameServiceFactory(),
		service.SuspendProcessServiceFactory(),
		service.ResumeProcessServiceFactory(),
		service.WriteMemoryUserServiceFactory(),
		service.ReadMemoryUserServiceFactory(),
		service.DumpMemoryServiceFactory(),
	)
}

func newMemoryHandler(
	mapper mapper.Mapper,
	reserveMemorySpaceService BaseReserveMemorySpaceService,
	getMemorySpaceService BaseGetMemorySpaceService,
	getInstructionsService BaseGetInstructionsService,
	freeMemorySpaceService BaseFreeMemorySpaceService,
	getPageTableService BaseGetPageTableService,
	getFrameService BaseGetFrameService,
	suspendProcessService BaseSuspendProcessService,
	resumeProcessService BaseResumeProcessService,
	writeUserMemorySpaceService BaseWriteUserMemoryService,
	readMemorySpaceService BaseReadUserMemoryService,
	dumpMemoryService BaseDumpMemoryService,
) *memoryHandler {
	return &memoryHandler{
		autoMapper:                mapper,
		reserveMemorySpaceService: reserveMemorySpaceService,
		getMemorySpaceService:     getMemorySpaceService,
		getInstructionsService:    getInstructionsService,
		freeMemorySpaceService:    freeMemorySpaceService,
		getPageTableService:       getPageTableService,
		getFrameService:           getFrameService,
		suspendProcessService:     suspendProcessService,
		resumeProcessService:      resumeProcessService,
		writeUserMemoryService:    writeUserMemorySpaceService,
		readUserMemoryService:     readMemorySpaceService,
		dumpMemoryService:         dumpMemoryService,
	}
}

type memoryHandler struct {
	autoMapper                mapper.Mapper
	reserveMemorySpaceService BaseReserveMemorySpaceService
	getMemorySpaceService     BaseGetMemorySpaceService
	getInstructionsService    BaseGetInstructionsService
	freeMemorySpaceService    BaseFreeMemorySpaceService
	getPageTableService       BaseGetPageTableService
	getFrameService           BaseGetFrameService
	suspendProcessService     BaseSuspendProcessService
	resumeProcessService      BaseResumeProcessService
	writeUserMemoryService    BaseWriteUserMemoryService
	readUserMemoryService     BaseReadUserMemoryService
	dumpMemoryService         BaseDumpMemoryService
}

func (handler *memoryHandler) RegisterRoutes(router *router.Router) {
	router.Mux.Get(basePath+"/ping", handler.pingOperation)
	router.Mux.Post(basePath+"/dump", handler.dumpMemoryOperation)
	router.Mux.Get(basePath+"/available-space", handler.getAvailableSpaceOperation)
	router.Mux.Post(basePath+"/reserve-space", handler.reserveSpaceOperation)
	router.Mux.Post(basePath+"/pid/instructions", handler.getInstructionsOperation)
	router.Mux.Post(basePath+"/pid/instruction-line", handler.getInstructionByLineOperation)
	router.Mux.Post(basePath+"/pid/pages", handler.getPageTableOperation) // Testing
	router.Mux.Post(basePath+"/pid/frame", handler.getFrameOperation)
	router.Mux.Post(basePath+"/release-space", handler.releaseSpaceOperation)
	router.Mux.Post(basePath+"/suspended-process", handler.suspendProcessOperation)
	router.Mux.Post(basePath+"/resume-process", handler.resumeProcessOperation)
	router.Mux.Post(basePath+"/user-memory/write", handler.writeUserMemoryOperation)
	router.Mux.Post(basePath+"/user-memory/read", handler.readUserMemoryOperation)

	// Testing
	router.Mux.Get(basePath+"/testing/user-memory/processes", handler.getRegisteredProcesesOperation)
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

	var request contracts.MemorySpaceAvailabilityRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(r.Context(), badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	var reserveMemoryRequest dto.ReserveMemorySpaceRequest
	if err := handler.autoMapper.Map(request, &reserveMemoryRequest); err != nil {
		apiErr := errorhandler.NewBadRequestApiError(ctx, "error mapping request", className, err)
		_ = encoder.EncodeJSON(w, apiErr, http.StatusBadRequest)
	}

	if err := handler.reserveMemorySpaceService.Execute(ctx, &reserveMemoryRequest); err != nil {
		_ = encoder.EncodeJSON(w, err, err.Status())
		return
	}

	response := contracts.MemorySpaceAvailabilityResponse{IsAvailable: true}
	_ = encoder.EncodeJSON(w, response, http.StatusOK)
}

func (handler *memoryHandler) getAvailableSpaceOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	result, err := handler.getMemorySpaceService.Execute(ctx)
	if err != nil {
		apiErr := errorhandler.NewInternalServerApiError(ctx, "get memory space", "error getting free memory space", className, err)
		_ = encoder.EncodeJSON(w, apiErr, http.StatusInternalServerError)
		return
	}

	_ = encoder.EncodeJSON(w, result, http.StatusOK)
}

func (handler *memoryHandler) getInstructionsOperation(w http.ResponseWriter, r *http.Request) {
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

	result, err := handler.getInstructionsService.GetInstructions(ctx, &request)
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

	result, err := handler.getInstructionsService.GetInstructionByLine(ctx, &request)
	if err != nil {
		_ = encoder.EncodeJSON(w, err, http.StatusNotFound)
		return
	}

	_ = encoder.EncodeJSON(w, result, http.StatusOK)
}

func (handler *memoryHandler) releaseSpaceOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request contracts.FreeMemorySpaceRequest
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

	response := contracts.FreeMemorySpaceResponse{
		BooleanResultDto: result,
	}
	_ = encoder.EncodeJSON(w, response, http.StatusOK)
}

func (handler *memoryHandler) dumpMemoryOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request contracts.DumpMemoryRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(ctx, badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	go func() {
		routineContext := context.Background()
		_ = handler.dumpMemoryService.Execute(routineContext, request.PID)
	}()

	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)
}

func (handler *memoryHandler) getPageTableOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request contracts.PIDRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(ctx, badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	result, err := handler.getPageTableService.Execute(ctx, request.PID)
	if err != nil {
		_ = encoder.EncodeJSON(w, err, err.Status())
		return
	}

	response := &contracts.PageTableResponse{
		PageTableDto: result,
	}
	_ = encoder.EncodeJSON(w, response, http.StatusOK)
}

func (handler *memoryHandler) getFrameOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var request contracts.GetFrameRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(ctx, badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
		return
	}

	frameResult, err := handler.getFrameService.Execute(ctx, request.GetFrameDto)
	if err != nil {
		_ = encoder.EncodeJSON(w, err, err.Status())
	}

	response := &contracts.GetFrameResponse{
		FrameDto: frameResult,
	}
	_ = encoder.EncodeJSON(w, response, http.StatusOK)
}

func (handler *memoryHandler) suspendProcessOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request contracts.SuspendProcessRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(ctx, badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
	}

	err := handler.suspendProcessService.Execute(ctx, request.PID)
	if err != nil {
		_ = encoder.EncodeJSON(w, err, err.Status())
		return
	}

	_ = encoder.EncodeJSON(w, nil, http.StatusNoContent)
}

func (handler *memoryHandler) resumeProcessOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request contracts.ResumeProcessRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(ctx, badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
	}

	result, err := handler.resumeProcessService.Execute(ctx, request.PID)
	if err != nil {
		_ = encoder.EncodeJSON(w, err, err.Status())
		return
	}

	if !result {
		err = errorhandler.NewInternalServerApiError(ctx, "resume process", "error resuming process", className, nil)
		_ = encoder.EncodeJSON(w, err, http.StatusInternalServerError)
		return
	}

	response := &contracts.ResumeProcessResponse{
		Success: true,
	}
	_ = encoder.EncodeJSON(w, response, http.StatusOK)
}

func (handler *memoryHandler) writeUserMemoryOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request contracts.WriteUserMemoryRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(ctx, badRequestErrorMessage, className, err),
			http.StatusBadRequest,
		)
	}

	result, err := handler.writeUserMemoryService.Execute(ctx, request.PID, request.Frame, request.Offset, request.Content)
	if err != nil {
		_ = encoder.EncodeJSON(w, err, err.Status())
		return
	}

	if !result {
		response := &contracts.WriteUserMemoryResponse{}
		_ = encoder.EncodeJSON(w, response, http.StatusOK)
		return
	}

	response := &contracts.WriteUserMemoryResponse{
		Success: true,
	}
	_ = encoder.EncodeJSON(w, response, http.StatusOK)
}

func (handler *memoryHandler) readUserMemoryOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request contracts.ReadUserMemoryRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		_ = encoder.EncodeJSON(
			w,
			errorhandler.NewBadRequestApiError(ctx, "invalid read memory request", className, err),
			http.StatusBadRequest,
		)
		return
	}

	result, err := handler.readUserMemoryService.Execute(ctx, request.PID, request.Frame, request.Offset, request.Size)
	if err != nil {
		_ = encoder.EncodeJSON(w, err, err.Status())
		return
	}

	_ = encoder.EncodeJSON(w, &contracts.ReadUserMemoryResponse{Content: result}, http.StatusOK)
}

// Testing

func (handler *memoryHandler) getRegisteredProcesesOperation(w http.ResponseWriter, r *http.Request) {
	result := shared.GetRealMemory().GetPIDs()
	_ = encoder.EncodeJSON(w, result, http.StatusOK)
}

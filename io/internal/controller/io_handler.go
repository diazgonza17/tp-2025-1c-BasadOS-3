package controller

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-golang/io/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/io/internal/controller/contracts"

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

func (handler *IoHandler) ioOperation(w http.ResponseWriter, r *http.Request) {
	// ctx := r.Context()
	// kernelRepository := repository.KernelRepositoryFactory()

	var req contracts.IORequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("Error decoding request body:", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// shared.Logger().Info(
	// 	fmt.Sprintf("## PID: %d - Inicio de IO - Tiempo: %d", req.PID, req.Time),
	// )

	// time.Sleep(time.Duration(req.Time) * time.Millisecond)

	// shared.Logger().Info(
	// 	fmt.Sprintf("## PID: %d - Fin de IO", req.PID),
	// )

	// kernelMessage, err
}

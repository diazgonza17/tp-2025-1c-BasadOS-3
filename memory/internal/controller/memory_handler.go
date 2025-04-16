package controller

import (
	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"net/http"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/baserest"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/encoder"
	httpMessages "github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/mapper"
)

func MemoryHandlerFactory() baserest.Handler {
	return newMemoryHandler(mapper.MapperFactory())
}

func newMemoryHandler(automapper mapper.Mapper) *memoryHandler {
	return &memoryHandler{
		autoMapper: automapper,
	}
}

type memoryHandler struct {
	autoMapper mapper.Mapper
}

func (handler *memoryHandler) RegisterRoutes(router *router.Router) {
	router.Mux.Get(basePath+"/ping_memory", handler.pingOperation)
}

func (handler *memoryHandler) pingOperation(w http.ResponseWriter, _ *http.Request) {
	responseBody := httpMessages.PingMessage{
		Message: "pong",
		From:    shared.ModuleName,
	}
	_ = encoder.EncodeJSON(w, responseBody, http.StatusOK)
}

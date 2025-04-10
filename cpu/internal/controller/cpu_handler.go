package controller

import (
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/baserest"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/encoder"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/mapper"
	"net/http"
)

func CpuHandlerFactory() baserest.Handler {
	return newCpuHandler(mapper.MapperFactory())
}

func newCpuHandler(automapper mapper.Mapper) *cpuHandler {
	return &cpuHandler{
		autoMapper: automapper,
	}
}

type cpuHandler struct {
	autoMapper mapper.Mapper
}

func (handler *cpuHandler) RegisterRoutes(router *router.Router) {
	router.Mux.Get(basePath+"/ping", handler.pingOperation)
}

func (handler *cpuHandler) pingOperation(w http.ResponseWriter, r *http.Request) {
	responseBody := map[string]string{"Result": "pong"}
	_ = encoder.EncodeJSON(w, responseBody, http.StatusOK)
}

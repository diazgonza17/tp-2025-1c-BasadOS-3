package controller

import (
	"net/http"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/baserest"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/encoder"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/mapper"
)

func KernelHandlerFactory() baserest.Handler {
	return newKernelHandler(mapper.MapperFactory())
}

func newKernelHandler(automapper mapper.Mapper) *kernelHandler {
	return &kernelHandler{
		autoMapper: automapper,
	}
}

type kernelHandler struct {
	autoMapper mapper.Mapper
}

func (handler *kernelHandler) RegisterRoutes(router *router.Router) {
	router.Mux.Get(basePath+"/ping", handler.pingOperation)
}

func (handler *kernelHandler) pingOperation(w http.ResponseWriter, r *http.Request) {
	responseBody := map[string]string{"result": "pong from kernel"}
	_ = encoder.EncodeJSON(w, responseBody, http.StatusOK)
}

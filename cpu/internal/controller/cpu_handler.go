package controller

import (
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/automapper"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/baserest"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"net/http"
)

func CpuHandlerFactory() baserest.Handler {
	return newCpuHandler(automapper.AutoMapperFactory())
}

func newCpuHandler(automapper automapper.AutoMapper) *cpuHandler {
	return &cpuHandler{
		autoMapper: automapper,
	}
}

type cpuHandler struct {
	autoMapper automapper.AutoMapper
}

func (handler *cpuHandler) RegisterRoutes(router *router.Router) {
	router.ChiRouter.Get(basePath+"ping", handler.pingOperation)
}

func (handler *cpuHandler) pingOperation(w http.ResponseWriter, r *http.Request) {
	_, err := w.Write([]byte("pong"))
	if err != nil {
		return
	}
	w.WriteHeader(http.StatusOK)
}

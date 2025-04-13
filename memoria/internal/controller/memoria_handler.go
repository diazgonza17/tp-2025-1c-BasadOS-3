package controller

import (
	"net/http"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/baserest"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/encoder"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/mapper"
)

func MemoriaHandlerFactory() baserest.Handler {
	return newMemoriaHandler(mapper.MapperFactory())
}

func newMemoriaHandler(automapper mapper.Mapper) *memoriaHandler {
	return &memoriaHandler{
		autoMapper: automapper,
	}
}

type memoriaHandler struct {
	autoMapper mapper.Mapper
}

func (handler *memoriaHandler) RegisterRoutes(router *router.Router) {
	router.Mux.Get(basePath+"/ping", handler.pingOperation)
}

func (handler *memoriaHandler) pingOperation(w http.ResponseWriter, r *http.Request) {
	responseBody := map[string]string{"Result": "pong"}
	_ = encoder.EncodeJSON(w, responseBody, http.StatusOK)
}

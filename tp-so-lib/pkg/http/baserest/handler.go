package baserest

import "github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"

type Handler interface {
	RegisterRoutes(r *router.Router)
}

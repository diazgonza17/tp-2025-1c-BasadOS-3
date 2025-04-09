package baserest

type Handler interface {
	RegisterRoutes(r *Router)
}

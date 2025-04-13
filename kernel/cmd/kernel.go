package main

import (
	"fmt"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/controller"
)

func main() {
	port := "3001"

	// Setup handler
	r := router.NewRouter(port)
	kernelHandler := controller.KernelHandlerFactory()
	kernelHandler.RegisterRoutes(r)

	if appErr := runWebApp(r); appErr != nil {
		fmt.Print("Error running server")
	}
}

func runWebApp(r *router.Router) error {
	if err := r.Listen(); err != nil {
		return err
	}
	return nil
}

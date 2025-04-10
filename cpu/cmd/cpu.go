package main

import (
	"fmt"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/router"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller"
)

func main() {
	port := "3000"

	// Setup handler
	r := router.NewRouter(port)
	cpuHandler := controller.CpuHandlerFactory()
	cpuHandler.RegisterRoutes(r)

	if err := r.Listen(); err != nil {
		fmt.Print("Error starting server on port: 3000")
		return
	}
}

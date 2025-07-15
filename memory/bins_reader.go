package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	// Abrir el archivo
	file, err := os.Open("./swap_file.bin")
	if err != nil {
		fmt.Println("Error al abrir el archivo:", err)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		fmt.Println("Error al leer el archivo:", err)
		return
	}

	// Mostrar el contenido leído
	fmt.Printf("Contenido del archivo:\n%s\n", data)
}

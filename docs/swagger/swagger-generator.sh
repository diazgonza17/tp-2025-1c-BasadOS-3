#!/bin/bash

# Verifica si el comando swag está instalado
if ! command -v swag &> /dev/null; then
    exit 1
fi

# Genera la documentación Swagger
echo "Generation swagger documentation..."
swag init --parseDependency --parseInternal --parseDepth 10 --generalInfo ./kernel/cmd/kernel.go --output ./docs/swagger/kernel
swag init --parseDependency --parseInternal --parseDepth 10 --generalInfo ./io/cmd/io.go --output ./docs/swagger/io
swag init --parseDependency --parseInternal --parseDepth 10 --generalInfo ./cpu/cmd/cpu.go --output ./docs/swagger/cpu
swag init --parseDependency --parseInternal --parseDepth 10 --generalInfo ./memory/cmd/memory.go --output ./docs/swagger/memory

if [ $? -eq 0 ]; then
    echo "Documentación generada exitosamente"
else
    echo "Error al generar la documentación Swagger."
    exit 1
fi
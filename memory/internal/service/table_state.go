package service

import "github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"

// tableState Entidad para seguir el estado de las operaciones sobre las tablas de páginas
type tableState struct {
	table *entity.PageTable
	path  []int
}

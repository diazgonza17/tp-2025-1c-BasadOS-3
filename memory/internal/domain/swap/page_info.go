package swap

import "github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"

// PageInfo representa información de una página en el contexto de operaciones de swap
type PageInfo struct {
	Path  []int                  // Ruta en la tabla multinivel [nivel0, nivel1, nivel2]
	Entry *entity.PageTableEntry // Referencia a la entrada de la tabla de páginas
	Frame int                    // Número de frame físico
}

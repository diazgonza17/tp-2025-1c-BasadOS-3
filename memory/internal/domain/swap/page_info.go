package swap

import "github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"

// PageInfo Entidad para guardar informacion de la pagina en swap
type PageInfo struct {
	Path  []int
	Entry *entity.PageTableEntry
	Frame int
}

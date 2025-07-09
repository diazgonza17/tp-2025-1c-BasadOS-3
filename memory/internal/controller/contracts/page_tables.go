package contracts

import (
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"
)

type PageTableRequest struct {
	*dto.PidDto
}

type PageTableResponse struct {
	*dto.PageTableDto
}

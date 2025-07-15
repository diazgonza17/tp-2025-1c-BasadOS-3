package contracts

import "github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"

type WriteUserMemoryRequest struct {
	*dto.PidDto
	Frame   int    `json:"frame"`
	Offset  int    `json:"offset"`
	Content string `json:"content"`
}

type WriteUserMemoryResponse struct {
	Success bool `json:"success"`
}

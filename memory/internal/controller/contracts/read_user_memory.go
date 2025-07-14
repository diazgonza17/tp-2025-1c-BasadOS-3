package contracts

import "github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"

type ReadUserMemoryRequest struct {
	*dto.PidDto
	FrameNumber int `json:"frame_number"`
	Offset      int `json:"offset"`
	Size        int `json:"size"`
}

type ReadUserMemoryResponse struct {
	Content string `json:"content"`
}

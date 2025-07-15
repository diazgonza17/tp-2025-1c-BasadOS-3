package contracts

import "github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"

type ReadMemoryRequest struct {
	*dto.PidDto
	Frame  int `json:"frame"`
	Offset int `json:"offset"`
	Size   int `json:"size"`
}

type ReadMemoryResponse struct {
	Content string `json:"content"`
}

type WriteMemoryRequest struct {
	*dto.PidDto
	Frame   int    `json:"frame"`
	Offset  int    `json:"offset"`
	Content string `json:"content"`
}

type GetFrameRequest struct {
	*dto.GetFrameRequest
}

type GetFrameResponse struct {
	FrameNumber int `json:"frame_number"`
}

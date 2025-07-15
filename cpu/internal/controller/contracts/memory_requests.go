package contracts

import "github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"

type ReadMemoryRequest struct {
	Address string `json:"address"`
	Size    int    `json:"size"`
}

type ReadMemoryResponse struct {
	Value string `json:"value"`
}

type WriteMemoryRequest struct {
	Address string `json:"address"`
	Value   string `json:"value"`
}

type GetFrameRequest struct {
	*dto.GetFrameRequest
}

type GetFrameResponse struct {
	FrameNumber int `json:"frame_number"`
}

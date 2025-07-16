package contracts

import "github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"

type GetFrameRequest struct {
	*dto.GetFrameDto
}

type GetFrameResponse struct {
	*dto.FrameDto
}

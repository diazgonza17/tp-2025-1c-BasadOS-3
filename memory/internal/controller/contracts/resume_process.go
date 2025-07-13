package contracts

import "github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"

type ResumeProcessRequest struct {
	*dto.PidDto
}

type ResumeProcessResponse struct {
	Success bool `json:"success"`
}

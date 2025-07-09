package contracts

import "github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"

type PIDRequest struct {
	*dto.PidDto
	InstructionsFileName string `json:"instructions_file_name"`
}

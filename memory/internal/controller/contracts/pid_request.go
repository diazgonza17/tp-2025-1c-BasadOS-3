package contracts

import "github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"

type PIDRequest struct {
	*dto.PIDDto
	InstructionsFileName string `json:"instructions_file_name"`
}

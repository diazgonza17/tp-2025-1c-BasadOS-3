package contracts

import "github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"

type DispatchRequest struct {
	*dto.ExecutionBasicData
	InstructionFileName string `json:"instructions_file_name"`
}

type DispatchResponse struct {
	*dto.ExecutionBasicData
	Reason string `json:"reason"`
}

type InterruptRequest struct {
	*dto.ExecutionBasicData
	Message string `json:"interrupt_message"`
}

type SuspendProcessRequest struct {
	*dto.PidDto
}

package service

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/helpers"
)

func GetInstructionByLineServiceFactory() *GetInstructionByLineService {
	return newGetInstructionByLineService()
}

func newGetInstructionByLineService() *GetInstructionByLineService {
	return &GetInstructionByLineService{}
}

type GetInstructionByLineService struct {
}

func (service *GetInstructionByLineService) Execute(ctx context.Context, req *contracts.PIDLineRequest) (*contracts.InstructionResponse, errorhandler.ApiError) {
	instructionLineResponse := &contracts.InstructionResponse{}

	instructionsLoader := helpers.NewInstructionsFileLoader()
	instructions, err := instructionsLoader.Load(req.InstructionsFileName)
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Unexpected error", "error loading instruction file", getInstructionsServiceClassName, err)
	}
	if len(instructions)-1 < req.Line {
		return nil, errorhandler.NewBadRequestApiError(ctx, "invalid line", getInstructionsByLineServiceClassName, fmt.Errorf("line %d not found in file %s", req.Line, req.InstructionsFileName))
	}
	instructionLineResponse.Instruction = instructions[req.Line]

	return instructionLineResponse, nil
}

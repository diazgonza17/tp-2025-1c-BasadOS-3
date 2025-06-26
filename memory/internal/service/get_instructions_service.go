package service

import (
	"context"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/helpers"
)

func GetInstructionsServiceFactory() *GetInstructionsService {
	return newGetInstructionsService()
}

func newGetInstructionsService() *GetInstructionsService {
	return &GetInstructionsService{}
}

type GetInstructionsService struct {
}

func (service *GetInstructionsService) Execute(ctx context.Context, req *contracts.PIDRequest) (*contracts.InstructionsResponse, error) {
	instructionsResponse := &contracts.InstructionsResponse{}

	instructionsLoader := helpers.NewInstructionsFileLoader()
	instructions, err := instructionsLoader.Load(req.InstructionsFileName)
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Unexpected error", "error loading instruction file", getInstructionsServiceClassName, err)
	}
	instructionsResponse.Instructions = instructions

	return instructionsResponse, nil
}

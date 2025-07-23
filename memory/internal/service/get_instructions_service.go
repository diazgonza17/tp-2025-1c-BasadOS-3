package service

import (
	"context"
	"fmt"
	"time"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/helpers"
)

func GetInstructionsServiceFactory() *GetInstructionsService {
	loader := helpers.NewInstructionsFileLoader()
	return newGetInstructionsService(loader)
}

func newGetInstructionsService(loader *helpers.InstructionsFileLoader) *GetInstructionsService {
	return &GetInstructionsService{
		instructionsLoader: loader,
	}
}

type GetInstructionsService struct {
	instructionsLoader *helpers.InstructionsFileLoader
}

func (service *GetInstructionsService) GetInstructions(ctx context.Context, req *contracts.PIDRequest) (*contracts.InstructionsResponse, error) {
	service.applyMemoryDelay()

	instructions, err := service.instructionsLoader.Load(req.InstructionsFileName)
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Unexpected error", "error loading instruction file", getInstructionsServiceClassName, err)
	}

	instructionsResponse := &contracts.InstructionsResponse{
		Instructions: instructions,
	}

	return instructionsResponse, nil
}

func (service *GetInstructionsService) GetInstructionByLine(ctx context.Context, req *contracts.PIDLineRequest) (*contracts.InstructionResponse, errorhandler.ApiError) {
	service.applyMemoryDelay()

	realMemory := shared.GetRealMemory()
	pcb, exists := realMemory.GetPCB(req.PID)
	if !exists {
		return nil, errorhandler.NewNotFoundApiError(ctx, "process not found", getInstructionsByLineServiceClassName, fmt.Errorf("PID %d not found", req.PID).Error())
	}

	instructions, err := service.instructionsLoader.Load(req.InstructionsFileName)
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Unexpected error", "error loading instruction file", getInstructionsServiceClassName, err)
	}
	if len(instructions)-1 < req.Line {
		return nil, errorhandler.NewBadRequestApiError(ctx, "invalid line", getInstructionsByLineServiceClassName, fmt.Errorf("line %d not found in file %s", req.Line, req.InstructionsFileName))
	}

	if pcb.Metrics != nil {
		pcb.Metrics.IncrementInstructionsFetched()
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("PID %d - Incrementado InstructionsFetched (total: %d)", req.PID, pcb.Metrics.InstructionsFetched()))
	}

	shared.Logger().ScreenLogger().Debug(fmt.Sprintf("## PID: %d - Obtener instrucción: %d - Instrucción: %s", req.PID, req.Line, instructions[req.Line]))

	instructionLineResponse := &contracts.InstructionResponse{
		Instruction: instructions[req.Line],
	}

	return instructionLineResponse, nil
}

func (service *GetInstructionsService) applyMemoryDelay() {
	delayMs := shared.GetMemoryConfig().MemoryDelay
	if delayMs > 0 {
		shared.Logger().Debug(fmt.Sprintf("Applying memory delay for instruction fetch: %d ms", delayMs))
		time.Sleep(time.Duration(delayMs) * time.Millisecond)
	}
}

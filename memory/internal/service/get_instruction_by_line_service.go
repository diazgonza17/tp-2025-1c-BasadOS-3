package service

import (
	"bufio"
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
	"os"
	"path/filepath"
	"runtime"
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
	_, currentFile, _, _ := runtime.Caller(0)
	projectRoot := filepath.Join(filepath.Dir(currentFile), "..", "..", "..")

	filePath := filepath.Join(projectRoot, "memory/instruction_files", fmt.Sprintf("/%s.txt", req.InstructionsFileName))

	file, err := os.Open(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, errorhandler.NewNotFoundApiError(ctx, "InstructionFile", fmt.Sprintf("not found file with name %s", req.InstructionsFileName), getInstructionsByLineServiceClassName)
		}
		return nil, errorhandler.NewInternalServerApiError(ctx, "Unexpected error", "error loading instruction file", getInstructionsByLineServiceClassName, err)
	}
	defer func(file *os.File) { _ = file.Close() }(file)

	scanner := bufio.NewScanner(file)
	currentLine := 0

	for scanner.Scan() {
		if currentLine == req.Line {
			return &contracts.InstructionResponse{
				Instruction: scanner.Text(),
			}, nil
		}
		currentLine++
	}

	return nil, errorhandler.NewBadRequestApiError(ctx, "invalid line", getInstructionsByLineServiceClassName, fmt.Errorf("line %d not found in file %s", req.Line, req.InstructionsFileName))
}

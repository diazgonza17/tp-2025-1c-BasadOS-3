package service

import (
	"bufio"
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
	"os"
	"path/filepath"
)

func GetInstructionByLineServiceFactory() *GetInstructionByLineService {
	return newGetInstructionByLineService()
}

func newGetInstructionByLineService() *GetInstructionByLineService {
	return &GetInstructionByLineService{}
}

type GetInstructionByLineService struct {
}

func (service *GetInstructionByLineService) Execute(_ context.Context, req *contracts.PIDLineRequest) (*contracts.InstructionResponse, error) {
	filePath := filepath.Join("memory", fmt.Sprintf("%s.txt", req.PID))

	file, err := os.Open(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file for PID %s not found", req.PID)
		}
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	currentLine := 0

	for scanner.Scan() {
		if currentLine == req.LineNum {
			return &contracts.InstructionResponse{
				Instruction: scanner.Text(),
			}, nil
		}
		currentLine++
	}

	return nil, fmt.Errorf("line %d not found in PID %s file", req.LineNum, req.PID)
}

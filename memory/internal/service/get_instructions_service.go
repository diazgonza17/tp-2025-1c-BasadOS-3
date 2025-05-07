package service

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
	"os"
	"path/filepath"
)

func GetInstructionsServiceFactory() *GetInstructionsService {
	return newGetInstructionsService()
}

func newGetInstructionsService() *GetInstructionsService {
	return &GetInstructionsService{}
}

type GetInstructionsService struct {
}

func (service *GetInstructionsService) Execute(_ context.Context, req *contracts.PIDRequest) (*contracts.InstructionsResponse, error) {
	filePath := filepath.Join("memory", fmt.Sprintf("%s.txt", req.PID))
	content, err := os.ReadFile(filePath)

	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file for PID %s not found", req.PID)
		}
		return nil, err
	}

	return &contracts.InstructionsResponse{
		Content: string(content),
	}, nil
}

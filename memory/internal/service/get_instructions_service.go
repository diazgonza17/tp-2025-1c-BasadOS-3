package service

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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
	_, currentFile, _, _ := runtime.Caller(0)
	projectRoot := filepath.Join(filepath.Dir(currentFile), "..", "..", "..")

	filePath := filepath.Join(projectRoot, "memory/instruction_files", fmt.Sprintf("%s.txt", req.PID))

	content, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file for PID %s not found", req.PID)
		}
		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(string(content)), "\n")

	return &contracts.InstructionsResponse{
		Instructions: lines,
	}, nil

}

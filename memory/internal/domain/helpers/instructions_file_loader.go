package helpers

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func NewInstructionsFileLoader() *InstructionsFileLoader {
	return &InstructionsFileLoader{}
}

type InstructionsFileLoader struct {
}

func (loader *InstructionsFileLoader) Load(instructionsFileName string) ([]string, error) {
	instructionList := make([]string, 0)
	filePath := filepath.Join(loader.getInstructionsDirectory(), fmt.Sprintf("/%s.txt", instructionsFileName))

	file, err := os.Open(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("instruction file '%s' not found in 'memory/instruction_files'", instructionsFileName)
		}
		return nil, fmt.Errorf("there is an error loading the instructions file: %s", instructionsFileName)
	}
	defer func() { _ = file.Close() }()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		newLine := strings.TrimSpace(scanner.Text())
		instructionList = append(instructionList, newLine)
	}
	return instructionList, nil
}

func (loader *InstructionsFileLoader) getInstructionsDirectory() string {
	_, currentFile, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(currentFile), "..", "..", "..", instructionsDirectory)
}

package service

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sisoputnfrba/tp-golang/memory/internal/domain"
)

func LoadInstructions(pid int, scriptsPath string) ([]domain.Instruction, error) {
	filename := filepath.Join(scriptsPath, fmt.Sprintf("%d.txt", pid))
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("could not open script for PID %d: %w", pid, err)
	}
	defer file.Close()

	var instructions []domain.Instruction
	scanner := bufio.NewScanner(file)
	lineNumber := 0

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue // ignorar líneas vacías o comentarios
		}

		parts := strings.Fields(line) // separa por espacios
		instr := domain.Instruction{
			LineNumber: lineNumber,
			Operation:  strings.ToUpper(parts[0]),
			Args:       parts[1:],
		}
		instructions = append(instructions, instr)
		lineNumber++
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading script file: %w", err)
	}

	return instructions, nil
}

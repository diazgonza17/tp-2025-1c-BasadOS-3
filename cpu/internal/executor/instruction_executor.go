package executor

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"log/slog"
	"strings"

	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/repository"
)

type InstructionExecutor struct {
	memoryRepository *repository.MemoryRepository
}

func NewInstructionExecutor(memoryRepo *repository.MemoryRepository) *InstructionExecutor {
	return &InstructionExecutor{memoryRepository: memoryRepo}
}

func (e *InstructionExecutor) ExecuteInstruction(ctx context.Context, instruction *dto.InstructionConfig) error {
	switch strings.ToLower(instruction.Operation) {
	case "no-op":
		return nil
	case "read":
		return e.handleRead(ctx, instruction)
	case "write":
		return e.handleWrite(ctx, instruction)
	default:
		slog.Error("Unknown instruction", slog.String("op", instruction.Operation))
		return fmt.Errorf("unknown instruction: %s", instruction.Operation)
	}
}

func (e *InstructionExecutor) handleRead(ctx context.Context, instruction *dto.InstructionConfig) error {
	address := instruction.Operands[0]
	req := &httpmessages.ReadMemoryRequest{
		Address: address,
	}
	_, err := e.memoryRepository.ReadMemory(ctx, req)
	return err
}

func (e *InstructionExecutor) handleWrite(ctx context.Context, instruction *dto.InstructionConfig) error {
	address := instruction.Operands[0]
	value := instruction.Operands[1]
	req := &httpmessages.WriteMemoryRequest{
		Address: address,
		Value:   value,
	}
	return e.memoryRepository.WriteMemory(ctx, req)
}

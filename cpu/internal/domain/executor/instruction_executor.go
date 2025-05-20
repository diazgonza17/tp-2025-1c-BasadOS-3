package executor

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller/contracts"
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

func (executor *InstructionExecutor) ExecuteInstruction(ctx context.Context, instruction *dto.InstructionConfig) error {
	switch strings.ToLower(instruction.Operation) {
	case "no-op":
		return nil
	case "read":
		return executor.handleRead(ctx, instruction)
	case "write":
		return executor.handleWrite(ctx, instruction)
	default:
		slog.Error("Unknown instruction", slog.String("op", instruction.Operation))
		return fmt.Errorf("unknown instruction: %s", instruction.Operation)
	}
}

func (executor *InstructionExecutor) handleRead(ctx context.Context, instruction *dto.InstructionConfig) error {
	address := instruction.Operands[0]
	req := &contracts.ReadMemoryRequest{
		Address: address,
	}
	_, err := executor.memoryRepository.ReadMemory(ctx, req)
	return err
}

func (executor *InstructionExecutor) handleWrite(ctx context.Context, instruction *dto.InstructionConfig) error {
	address := instruction.Operands[0]
	value := instruction.Operands[1]
	req := &contracts.WriteMemoryRequest{
		Address: address,
		Value:   value,
	}
	return executor.memoryRepository.WriteMemory(ctx, req)
}

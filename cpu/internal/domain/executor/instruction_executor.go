package executor

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller/contracts"
	"log/slog"
	"strconv"
	"strings"

	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/repository"
)

type InstructionExecutor struct {
	memoryRepository *repository.MemoryRepository
	kernelRepository *repository.KernelRepository
	updatedPC        *int
}

func NewInstructionExecutor(memoryRepo *repository.MemoryRepository, kernelRepo *repository.KernelRepository) *InstructionExecutor {
	return &InstructionExecutor{
		memoryRepository: memoryRepo,
		kernelRepository: kernelRepo,
	}
}

func (executor *InstructionExecutor) GetUpdatedPC() *int {
	return executor.updatedPC
}

func (executor *InstructionExecutor) ExecuteInstruction(ctx context.Context, pid, pc int, instruction *dto.InstructionConfig) error {
	slog.Debug("Executing instruction: ", instruction.Operation)
	switch strings.ToLower(instruction.Operation) {
	case "noop":
		return nil
	case "read":
		return executor.handleRead(ctx, instruction)
	case "write":
		return executor.handleWrite(ctx, instruction)
	case "goto":
		return executor.handleGoto(ctx, instruction)
	case "exit":
		return executor.handleExitSyscall(ctx, pid, pc)
	case "io":
		return executor.handleIoSyscall(ctx, pid, pc, instruction)
	case "init_proc":
		return executor.handleInitProcSyscall(ctx, pid, pc, instruction)
	case "dump_memory":
		return executor.handleDumpMemorySyscall(ctx, pid)
	default:
		slog.Error("Unknown instruction", slog.String("op", instruction.Operation))
		return fmt.Errorf("unknown instruction: %s", instruction.Operation)
	}
}

func (executor *InstructionExecutor) handleGoto(_ context.Context, instruction *dto.InstructionConfig) error {
	slog.Info("Executing goto", slog.String("operation", instruction.Operation))

	targetStr := instruction.FirstOperand
	targetPC, err := strconv.Atoi(targetStr)
	if err != nil {
		slog.Error("Invalid GOTO target", slog.String("target", targetStr))
		return fmt.Errorf("invalid GOTO target: %v", err)
	}

	executor.updatedPC = &targetPC
	return nil
}

func (executor *InstructionExecutor) handleRead(ctx context.Context, instruction *dto.InstructionConfig) error {
	address := instruction.FirstOperand
	req := &contracts.ReadMemoryRequest{
		Address: address,
	}
	_, err := executor.memoryRepository.ReadMemory(ctx, req)
	return err
}

func (executor *InstructionExecutor) handleWrite(ctx context.Context, instruction *dto.InstructionConfig) error {
	address := instruction.FirstOperand
	value := instruction.SecondOperand
	req := &contracts.WriteMemoryRequest{
		Address: address,
		Value:   value,
	}
	return executor.memoryRepository.WriteMemory(ctx, req)
}

func (executor *InstructionExecutor) handleExitSyscall(ctx context.Context, pid, pc int) error {
	request := &dto.SyscallRequest{
		PID:     pid,
		PC:      pc,
		Message: "EXIT",
	}
	return executor.kernelRepository.SendExitSyscall(ctx, request)
}

func (executor *InstructionExecutor) handleIoSyscall(ctx context.Context, pid, pc int, instruction *dto.InstructionConfig) error {
	timeInMillis, _ := strconv.ParseInt(instruction.SecondOperand, 10, 64)

	request := &dto.SyscallRequest{
		PID:     pid,
		PC:      pc,
		Message: "IO",
		IoSyscallRequest: &dto.IoSyscallRequest{
			IoDeviceName: instruction.FirstOperand,
			TimeInMillis: timeInMillis,
		},
	}
	return executor.kernelRepository.SendIoSyscall(ctx, request)
}

func (executor *InstructionExecutor) handleInitProcSyscall(ctx context.Context, pid, pc int, instruction *dto.InstructionConfig) error {
	processSize, _ := strconv.Atoi(instruction.SecondOperand)
	request := &dto.SyscallRequest{
		PID:     pid,
		PC:      pc,
		Message: "INIT PROC",
		InitProcessRequest: &dto.InitProcessRequest{
			FileName: instruction.FirstOperand,
			Size:     processSize,
		},
	}
	return executor.kernelRepository.SendInitProcSyscall(ctx, request)
}

func (executor *InstructionExecutor) handleDumpMemorySyscall(ctx context.Context, pid int) error {
	request := &dto.SyscallRequest{
		PID:     pid,
		Message: "DUMP MEMORY",
	}
	return executor.kernelRepository.SendDumpMemorySyscall(ctx, request)
}

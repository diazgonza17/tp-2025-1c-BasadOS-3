package executor

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/repository"
	"log/slog"
	"strconv"
	"strings"
	"time"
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
	slog.Debug("Executing instruction", slog.String("operation", instruction.Operation), slog.Int("pid", pid), slog.Int("pc", pc))

	switch strings.ToLower(instruction.Operation) {
	case "noop":
		return executor.handleNoop(ctx)

	case "read":
		return executor.handleRead(ctx, instruction, pid)

	case "write":
		return executor.handleWrite(ctx, instruction, pid)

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
		slog.Error("Unknown instruction", slog.String("operation", instruction.Operation))
		return fmt.Errorf("unknown instruction: %s", instruction.Operation)
	}
}

func (executor *InstructionExecutor) handleGoto(_ context.Context, instruction *dto.InstructionConfig) error {
	if instruction.FirstOperand == "" {
		return fmt.Errorf("missing target for GOTO")
	}

	targetPC, err := strconv.Atoi(instruction.FirstOperand)
	if err != nil {
		slog.Error("Invalid GOTO target", slog.String("target", instruction.FirstOperand))
		return fmt.Errorf("invalid GOTO target: %v", err)
	}

	slog.Info("Executing GOTO", slog.Int("new_pc", targetPC))
	executor.updatedPC = &targetPC
	return nil
}

func (executor *InstructionExecutor) handleRead(ctx context.Context, instruction *dto.InstructionConfig, pid int) error {
	if instruction.FirstOperand == "" {
		return fmt.Errorf("missing address for READ")
	}

	slog.Info("READ request", slog.Int("pid", pid), slog.String("address", instruction.FirstOperand))

	req := &contracts.ReadMemoryRequest{
		Address: instruction.FirstOperand,
	}
	_, err := executor.memoryRepository.ReadMemory(ctx, req)
	return err
}

func (executor *InstructionExecutor) handleWrite(ctx context.Context, instruction *dto.InstructionConfig, pid int) error {
	if instruction.FirstOperand == "" || instruction.SecondOperand == "" {
		return fmt.Errorf("missing address or value for WRITE")
	}

	slog.Info("WRITE request", slog.Int("pid", pid), slog.String("address", instruction.FirstOperand), slog.String("value", instruction.SecondOperand))

	req := &contracts.WriteMemoryRequest{
		Address: instruction.FirstOperand,
		Value:   instruction.SecondOperand,
	}
	return executor.memoryRepository.WriteMemory(ctx, req)
}

func (executor *InstructionExecutor) handleExitSyscall(ctx context.Context, pid int, pc int) error {
	slog.Info("EXIT syscall", slog.Int("pid", pid), slog.Int("pc", pc))

	request := &dto.SyscallRequest{
		PID:     pid,
		PC:      pc,
		Message: "EXIT",
	}
	return executor.kernelRepository.SendExitSyscall(ctx, request)
}

func (executor *InstructionExecutor) handleIoSyscall(ctx context.Context, pid int, pc int, instruction *dto.InstructionConfig) error {
	if instruction.FirstOperand == "" || instruction.SecondOperand == "" {
		return fmt.Errorf("missing device name or duration for IO")
	}

	timeInMillis, err := strconv.ParseInt(instruction.SecondOperand, 10, 64)
	if err != nil {
		slog.Error("Invalid IO duration", slog.String("value", instruction.SecondOperand))
		return fmt.Errorf("invalid IO time: %v", err)
	}

	slog.Info("IO syscall", slog.Int("pid", pid), slog.String("device", instruction.FirstOperand), slog.Int64("duration", timeInMillis))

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

func (executor *InstructionExecutor) handleInitProcSyscall(ctx context.Context, pid int, pc int, instruction *dto.InstructionConfig) error {
	if instruction.FirstOperand == "" || instruction.SecondOperand == "" {
		return fmt.Errorf("missing filename or size for INIT_PROC")
	}

	processSize, err := strconv.Atoi(instruction.SecondOperand)
	if err != nil {
		slog.Error("Invalid INIT_PROC size", slog.String("value", instruction.SecondOperand))
		return fmt.Errorf("invalid INIT_PROC size: %v", err)
	}

	slog.Info("INIT_PROC syscall", slog.Int("pid", pid), slog.String("file", instruction.FirstOperand), slog.Int("size", processSize))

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
	slog.Info("DUMP_MEMORY syscall", slog.Int("pid", pid))

	request := &dto.SyscallRequest{
		PID:     pid,
		Message: "DUMP MEMORY",
	}
	return executor.kernelRepository.SendDumpMemorySyscall(ctx, request)
}

func (executor *InstructionExecutor) handleNoop(_ context.Context) error {
	slog.Info("Executing NOOP")
	time.Sleep(1 * time.Second)
	return nil
}

func (executor *InstructionExecutor) ConfirmInterrupt(ctx context.Context, pid int, pc int, reason string) error {
	request := &dto.InterruptConfirmationRequest{
		PID:    pid,
		PC:     pc,
		Reason: reason,
	}

	return executor.kernelRepository.SendInterruptConfirmation(ctx, request)
}

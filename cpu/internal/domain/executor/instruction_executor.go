package executor

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/mmu"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/repository"
	"log/slog"
	"strconv"
	"strings"
	"time"
)

type InstructionExecutor struct {
	memoryRepository *repository.MemoryRepository
	kernelRepository *repository.KernelRepository
	mmu              *mmu.MemoryManagementUnit
}

func NewInstructionExecutor(memoryRepo *repository.MemoryRepository, kernelRepo *repository.KernelRepository, mmu *mmu.MemoryManagementUnit) *InstructionExecutor {
	return &InstructionExecutor{
		memoryRepository: memoryRepo,
		kernelRepository: kernelRepo,
		mmu:              mmu,
	}
}

func (executor *InstructionExecutor) ExecuteInstruction(ctx context.Context, execData *dto.ExecutionBasicData, instruction *dto.InstructionConfig) error {
	var instructionErr error
	var gotoHasBeenHandled bool
	defer func() {
		if !gotoHasBeenHandled && execData.PC != -1 {
			execData.PC++
		}
	}()

	slog.Debug("Executing instruction", slog.String("operation", instruction.Operation), slog.Int("pid", execData.PID), slog.Int("pc", execData.PC))

	switch strings.ToLower(instruction.Operation) {
	case "noop":
		instructionErr = executor.handleNoop()
		break
	case "read":
		instructionErr = executor.handleRead(ctx, execData, instruction)
		break
	case "write":
		instructionErr = executor.handleWrite(ctx, execData, instruction)
		break
	case "goto":
		instructionErr = executor.handleGoto(execData, instruction)
		gotoHasBeenHandled = true
		break
	case "exit":
		instructionErr = executor.handleExitSyscall(ctx, execData)
		break
	case "io":
		instructionErr = executor.handleIoSyscall(ctx, execData, instruction)
		break
	case "init_proc":
		instructionErr = executor.handleInitProcSyscall(ctx, execData, instruction)
		break
	case "dump_memory":
		instructionErr = executor.handleDumpMemorySyscall(ctx, execData)
		break
	case "":
		instructionErr = fmt.Errorf("empty instruction")
		slog.Error(instructionErr.Error())
		break
	default:
		instructionErr = fmt.Errorf("unknown instruction: %s", instruction.Operation)
		slog.Error(instructionErr.Error())
		break
	}

	return instructionErr
}

func (executor *InstructionExecutor) handleGoto(execData *dto.ExecutionBasicData, instruction *dto.InstructionConfig) error {
	if instruction.FirstOperand == "" {
		return fmt.Errorf("missing target for GOTO")
	}

	targetPC, err := strconv.Atoi(instruction.FirstOperand)
	if err != nil {
		slog.Error("Invalid GOTO target", slog.String("target", instruction.FirstOperand))
		return fmt.Errorf("invalid GOTO target: %v", err)
	}

	slog.Info("Executing GOTO", slog.Int("new_pc", targetPC))
	execData.PC = targetPC
	return nil
}

func (executor *InstructionExecutor) handleRead(ctx context.Context, execData *dto.ExecutionBasicData, instruction *dto.InstructionConfig) error {
	if instruction.FirstOperand == "" || instruction.SecondOperand == "" {
		return fmt.Errorf("missing logic address or size for READ")
	}

	slog.Info("READ request", slog.Int("pid", execData.PID), slog.String("address", instruction.FirstOperand))

	size, err := strconv.Atoi(instruction.SecondOperand)
	if err != nil {
		slog.Error("Invalid Size", slog.String("size", instruction.SecondOperand))
		return fmt.Errorf("invalid Size: %v", err)
	}

	logicalDirection, logicDirErr := strconv.Atoi(instruction.FirstOperand)
	if logicDirErr != nil {
		shared.Logger().Error(fmt.Sprintf("Invalid Logic direction %s", instruction.FirstOperand))
		return logicDirErr
	}

	frame, offset, readByte := executor.mmu.ReadByteByDirection(ctx, execData.PID, logicalDirection)
	if readByte != "" {
		shared.Logger().Info(
			fmt.Sprintf("## PID: %d - Accion: LEER - Dirección Física: %d-%d - Valor: %s", execData.PID, frame, offset, readByte),
		)
		return nil
	}

	req := &contracts.ReadMemoryRequest{
		PidDto: &dto.PidDto{
			PID: execData.PID,
		},
		Frame:  frame,
		Offset: offset,
		Size:   size,
	}
	content, err := executor.memoryRepository.ReadMemory(ctx, req)
	slog.Info(fmt.Sprintf("Contenido leido: %s", content.Content))
	return err
}

func (executor *InstructionExecutor) handleWrite(ctx context.Context, execData *dto.ExecutionBasicData, instruction *dto.InstructionConfig) error {
	if instruction.FirstOperand == "" || instruction.SecondOperand == "" {
		return fmt.Errorf("missing logic address or value for WRITE")
	}

	slog.Info("WRITE request", slog.Int("pid", execData.PID), slog.String("address", instruction.FirstOperand), slog.String("value", instruction.SecondOperand))

	logicalDirection, logicDirErr := strconv.Atoi(instruction.FirstOperand)
	if logicDirErr != nil {
		shared.Logger().Error(fmt.Sprintf("Invalid Logic direction %s", instruction.FirstOperand))
		return logicDirErr
	}

	frame, offset, writeErr := executor.mmu.WriteByteByDirection(ctx, execData.PID, logicalDirection, instruction.SecondOperand)
	if writeErr == nil {
		shared.Logger().Info(
			fmt.Sprintf("## PID: %d - Accion: Escribir - Dirección Física: %d-%d - Valor: %s", execData.PID, frame, offset, instruction.SecondOperand),
		)
	}

	return writeErr
}

func (executor *InstructionExecutor) handleExitSyscall(ctx context.Context, execData *dto.ExecutionBasicData) error {
	slog.Info("EXIT syscall", slog.Int("pid", execData.PID), slog.Int("pc", execData.PC))

	request := &dto.SyscallRequest{
		PID:     execData.PID,
		PC:      execData.PC + 1,
		Message: "EXIT",
	}
	execData.PC = -1
	return executor.kernelRepository.SendExitSyscall(ctx, request)
}

func (executor *InstructionExecutor) handleIoSyscall(ctx context.Context, execData *dto.ExecutionBasicData, instruction *dto.InstructionConfig) error {
	if instruction.FirstOperand == "" || instruction.SecondOperand == "" {
		return fmt.Errorf("missing device name or duration for IO")
	}

	timeInMillis, err := strconv.ParseInt(instruction.SecondOperand, 10, 64)
	if err != nil {
		slog.Error("Invalid IO duration", slog.String("value", instruction.SecondOperand))
		return fmt.Errorf("invalid IO time: %v", err)
	}

	slog.Info("IO syscall", slog.Int("pid", execData.PID), slog.String("device", instruction.FirstOperand), slog.Int64("duration", timeInMillis))

	request := &dto.SyscallRequest{
		PID:     execData.PID,
		PC:      execData.PC + 1,
		Message: "IO",
		IoSyscallRequest: &dto.IoSyscallRequest{
			IoDeviceName: instruction.FirstOperand,
			TimeInMillis: timeInMillis,
		},
	}
	execData.PC = -1
	return executor.kernelRepository.SendIoSyscall(ctx, request)
}

func (executor *InstructionExecutor) handleInitProcSyscall(ctx context.Context, execData *dto.ExecutionBasicData, instruction *dto.InstructionConfig) error {
	if instruction.FirstOperand == "" || instruction.SecondOperand == "" {
		return fmt.Errorf("missing filename or size for INIT_PROC")
	}

	processSize, err := strconv.Atoi(instruction.SecondOperand)
	if err != nil {
		slog.Error("Invalid INIT_PROC size", slog.String("value", instruction.SecondOperand))
		return fmt.Errorf("invalid INIT_PROC size: %v", err)
	}

	slog.Info("INIT_PROC syscall", slog.Int("pid", execData.PID), slog.String("file", instruction.FirstOperand), slog.Int("size", processSize))

	request := &dto.SyscallRequest{
		PID:     execData.PID,
		PC:      execData.PC + 1,
		Message: "INIT PROC",
		InitProcessRequest: &dto.InitProcessRequest{
			FileName: instruction.FirstOperand,
			Size:     processSize,
		},
	}
	return executor.kernelRepository.SendInitProcSyscall(ctx, request)
}

func (executor *InstructionExecutor) handleDumpMemorySyscall(ctx context.Context, execData *dto.ExecutionBasicData) error {
	slog.Info("DUMP_MEMORY syscall", slog.Int("pid", execData.PID))

	request := &dto.SyscallRequest{
		PID:     execData.PID,
		PC:      execData.PC + 1,
		Message: "DUMP MEMORY",
	}
	execData.PC = -1
	return executor.kernelRepository.SendDumpMemorySyscall(ctx, request)
}

func (executor *InstructionExecutor) handleNoop() error {
	slog.Info("Executing NOOP")
	time.Sleep(1 * time.Second)
	return nil
}

func (executor *InstructionExecutor) ConfirmInterrupt(ctx context.Context, execData *dto.ExecutionBasicData, reason string) error {
	request := &dto.InterruptConfirmationRequest{
		PID:    execData.PID,
		PC:     execData.PC + 1,
		Reason: reason,
	}

	return executor.kernelRepository.SendInterruptConfirmation(ctx, request)
}

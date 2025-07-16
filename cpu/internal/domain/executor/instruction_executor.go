package executor

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/repository"
	"strconv"
	"strings"
	"time"
)

type InstructionExecutor struct {
	memoryRepository *repository.MemoryRepository
	kernelRepository *repository.KernelRepository
	updatedPC        int
}

func NewInstructionExecutor(memoryRepo *repository.MemoryRepository, kernelRepo *repository.KernelRepository) *InstructionExecutor {
	return &InstructionExecutor{
		memoryRepository: memoryRepo,
		kernelRepository: kernelRepo,
	}
}

func (executor *InstructionExecutor) GetUpdatedPC() int {
	return executor.updatedPC
}

func (executor *InstructionExecutor) ExecuteInstruction(ctx context.Context, execData *dto.ExecutionBasicData, instruction *dto.InstructionConfig) error {
	var instructionErr error
	var gotoHasBeenHandled bool
	defer func() {
		if !gotoHasBeenHandled && execData.PC != -1 {
			execData.PC++
		}
	}()

	shared.Logger().Info(fmt.Sprintf("## PID: %d - Ejecutando: %s - %s - %s", execData.PID, instruction.Operation, instruction.FirstOperand, instruction.SecondOperand))
	instructionToExecute := strings.ToLower(instruction.Operation)
	switch instructionToExecute {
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
		shared.Logger().ScreenLogger().Error(instructionErr.Error())
		break
	default:
		instructionErr = fmt.Errorf("unknown instruction: %s", instruction.Operation)
		shared.Logger().ScreenLogger().Error(instructionErr.Error())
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
		shared.Logger().ScreenLogger().Error(fmt.Sprintf("Invalid GOTO target %s", instruction.FirstOperand))
		return fmt.Errorf("invalid GOTO target: %v", err)
	}

	shared.Logger().ScreenLogger().Debug(fmt.Sprintf("Executing GOTO %d", targetPC))
	execData.PC = targetPC
	return nil
}

func (executor *InstructionExecutor) handleRead(ctx context.Context, execData *dto.ExecutionBasicData, instruction *dto.InstructionConfig) error {
	if instruction.FirstOperand == "" {
		return fmt.Errorf("missing address for READ")
	}

	req := &contracts.ReadMemoryRequest{
		Address: instruction.FirstOperand,
	}
	_, err := executor.memoryRepository.ReadMemory(ctx, req)
	return err
}

func (executor *InstructionExecutor) handleWrite(ctx context.Context, execData *dto.ExecutionBasicData, instruction *dto.InstructionConfig) error {
	if instruction.FirstOperand == "" || instruction.SecondOperand == "" {
		return fmt.Errorf("missing address or value for WRITE")
	}

	req := &contracts.WriteMemoryRequest{
		Address: instruction.FirstOperand,
		Value:   instruction.SecondOperand,
	}
	return executor.memoryRepository.WriteMemory(ctx, req)
}

func (executor *InstructionExecutor) handleExitSyscall(ctx context.Context, execData *dto.ExecutionBasicData) error {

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
		shared.Logger().ScreenLogger().Error(fmt.Sprintf("Invalid IO duration, value: %s", instruction.SecondOperand))
		return fmt.Errorf("invalid IO time: %v", err)
	}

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
		return fmt.Errorf("invalid INIT_PROC size: %v", err)
	}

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
	request := &dto.SyscallRequest{
		PID:     execData.PID,
		PC:      execData.PC + 1,
		Message: "DUMP MEMORY",
	}
	execData.PC = -1
	return executor.kernelRepository.SendDumpMemorySyscall(ctx, request)
}

func (executor *InstructionExecutor) handleNoop() error {
	shared.Logger().ScreenLogger().Debug("Executing NOOP")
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

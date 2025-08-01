package executor

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/mmu"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/repository"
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

	shared.Logger().Info(fmt.Sprintf("## PID: %d - Ejecutando: %s - %s - %s", execData.PID, instruction.Operation, instruction.FirstOperand, instruction.SecondOperand))
	shared.Logger().ScreenLogger().Debug(fmt.Sprintf("## PID: %d - Ejecutando: %s - %s - %s", execData.PID, instruction.Operation, instruction.FirstOperand, instruction.SecondOperand))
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
	var bytesRead string
	var frame, offset int

	shared.Logger().Info(fmt.Sprintf("## PID: %d - Accion: LEER - Dirección Física: %d-%d - Valor: %s", execData.PID, frame, offset, bytesRead))

	if instruction.FirstOperand == "" || instruction.SecondOperand == "" {
		return fmt.Errorf("missing logic address or size for READ")
	}

	shared.Logger().ScreenLogger().Debug(fmt.Sprintf("READ request, PID: %d, ADDRESS: %s", execData.PID, instruction.FirstOperand))

	size, err := strconv.Atoi(instruction.SecondOperand)
	if err != nil {
		shared.Logger().ScreenLogger().Error(fmt.Sprintf("Invalid Size, size: %s", instruction.SecondOperand))
		return fmt.Errorf("invalid size: %v", err)
	}

	logicalDirection, logicDirErr := strconv.Atoi(instruction.FirstOperand)
	if logicDirErr != nil {
		shared.Logger().ScreenLogger().Error(fmt.Sprintf("Invalid Logic direction %s", instruction.FirstOperand))
		return logicDirErr
	}

	frame, offset, bytesRead, cacheResult := executor.mmu.ReadByteByDirection(ctx, execData.PID, logicalDirection)
	if cacheResult == enum.CacheHitResult {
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
	if err != nil {
		shared.Logger().ScreenLogger().Error(fmt.Sprintf("error reading in memory err: %s", err.Error()))
	}

	bytesRead = content.Content
	shared.Logger().ScreenLogger().Debug(fmt.Sprintf("Contenido leido: %s", bytesRead))
	return err
}

func (executor *InstructionExecutor) handleWrite(ctx context.Context, execData *dto.ExecutionBasicData, instruction *dto.InstructionConfig) error {
	var frame, offset int
	var writeErr error

	shared.Logger().Info(fmt.Sprintf("## PID: %d - Accion: Escribir - Dirección Física: %d-%d - Valor: %s", execData.PID, frame, offset, instruction.SecondOperand))

	if instruction.FirstOperand == "" || instruction.SecondOperand == "" {
		return fmt.Errorf("missing logic address or value for WRITE")
	}

	shared.Logger().ScreenLogger().Debug(fmt.Sprintf("WRITE request, PID: %d, LOGICAL_ADDRESS: %s, VALUE: %s", execData.PID, instruction.FirstOperand, instruction.SecondOperand))

	logicalDirection, logicDirErr := strconv.Atoi(instruction.FirstOperand)
	if logicDirErr != nil {
		shared.Logger().Error(fmt.Sprintf("Invalid Logic direction %s", instruction.FirstOperand))
		return logicDirErr
	}

	frame, offset, cacheResult, writeErr := executor.mmu.WriteByteByDirection(ctx, execData.PID, logicalDirection, instruction.SecondOperand)
	if cacheResult == enum.CacheHitResult {
		return writeErr
	}

	shared.Logger().ScreenLogger().Debug(fmt.Sprintf("cache page not found, writing directly in memory, PID: %d, Content: %s", execData.PID, instruction.SecondOperand))
	req := &dto.WriteMemoryRequest{
		PidDto:  &dto.PidDto{PID: execData.PID},
		Frame:   frame,
		Offset:  offset,
		Content: instruction.SecondOperand,
	}
	writeErr = executor.memoryRepository.WriteMemory(ctx, req)
	if writeErr != nil {
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("error writing in memory, error: %s, content: %s", writeErr.Error(), instruction.SecondOperand))
	}
	return writeErr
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
	// Persiste las paginas modificadas en cache
	executor.mmu.SaveCacheData(execData.PID)

	shared.Logger().ScreenLogger().Debug(fmt.Sprintf("Sending interruption confirmation (PID: %d)...", execData.PID))

	return executor.kernelRepository.SendInterruptConfirmation(ctx, request)
}

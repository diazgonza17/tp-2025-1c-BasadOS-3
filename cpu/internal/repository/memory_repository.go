package repository

import (
	"context"
	gohttpclient "github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	http "github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/retrier"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
	"strconv"
	"strings"
)

func MemoryRepositoryFactory() *MemoryRepository {
	memoryDomain := "http://" + shared.GetCpuConfig().IpMemory + ":" + strconv.Itoa(shared.GetCpuConfig().PortMemory) + "/memory"
	client := gohttpclient.New(memoryDomain)
	
	// Wrap the client with retry functionality for connection issues
	factory := retrier.NewFactory()
	retryClient := factory.WrapExistingClientForConnections(client)
	
	return newMemoryRepository(retryClient)
}

func newMemoryRepository(httpClient *retrier.HttpRetryWrapper) *MemoryRepository {
	return &MemoryRepository{
		httpClient: httpClient,
	}
}

type MemoryRepository struct {
	httpClient *retrier.HttpRetryWrapper
}

func (repository *MemoryRepository) PingMemory(ctx context.Context) (*http.PingMessage, errorhandler.ApiError) {
	var message *http.PingMessage
	apiErr := repository.httpClient.PerformJsonRequest(ctx, "GET", "/ping", nil, &message, memoryRepositoryClass)
	if apiErr != nil {
		return nil, apiErr
	}
	return message, nil
}

func (repository *MemoryRepository) GetAllInstructions(ctx context.Context, pid int, instructionFileName string) ([]dto.InstructionConfig, errorhandler.ApiError) {
	newCtx, cancel := context.WithTimeout(ctx, memoryGeneralTimeOut)
	defer cancel()

	payload := dto.RetrieveInstructionsRequest{
		PID:                 pid,
		InstructionFileName: instructionFileName,
	}

	var rawInstructions dto.MemoryInstructionsResponse
	apiErr := repository.httpClient.PerformJsonRequest(newCtx, "POST", instructionUrl, payload, &rawInstructions, memoryRepositoryClass)
	if apiErr != nil {
		return nil, apiErr
	}

	var instructions []dto.InstructionConfig
	for i := range rawInstructions.RawInstructions {
		newInstruction := dto.InstructionConfig{
			PID: pid,
		}
		repository.mapInstruction(rawInstructions.RawInstructions[i], &newInstruction)
		instructions = append(instructions, newInstruction)
	}

	return instructions, nil
}

func (repository *MemoryRepository) GetInstructionByPC(ctx context.Context, pid, pc int, instructionsFileName string) (*dto.InstructionConfig, errorhandler.ApiError) {
	newCtx, cancel := context.WithTimeout(ctx, memoryGeneralTimeOut)
	defer cancel()

	payload := dto.RetrieveInstructionsRequest{
		PID:                 pid,
		Line:                pc,
		InstructionFileName: instructionsFileName,
	}

	var rawInstruction dto.MemoryRawInstructionResponse
	apiErr := repository.httpClient.PerformJsonRequest(newCtx, "POST", instructionLineUrl, payload, &rawInstruction, memoryRepositoryClass)
	if apiErr != nil {
		return nil, apiErr
	}

	var instruction dto.InstructionConfig
	instruction.PID = pid

	repository.mapInstruction(rawInstruction.RawInstruction, &instruction)

	return &instruction, nil
}

func (repository *MemoryRepository) ReadMemory(ctx context.Context, request *contracts.ReadMemoryRequest) (*contracts.ReadMemoryResponse, errorhandler.ApiError) {
	newCtx, cancel := context.WithTimeout(ctx, memoryGeneralTimeOut)
	defer cancel()

	var readResponse *contracts.ReadMemoryResponse
	apiErr := repository.httpClient.PerformJsonRequest(newCtx, "POST", readUserMemoryUrl, request, &readResponse, memoryRepositoryClass)
	if apiErr != nil {
		return nil, apiErr
	}

	return readResponse, nil
}

func (repository *MemoryRepository) WriteMemory(ctx context.Context, request *dto.WriteMemoryRequest) errorhandler.ApiError {
	newCtx, cancel := context.WithTimeout(ctx, memoryGeneralTimeOut)
	defer cancel()

	apiErr := repository.httpClient.PerformJsonRequest(newCtx, "POST", writeUserMemoryUrl, request, nil, memoryRepositoryClass)
	if apiErr != nil {
		return apiErr
	}

	return nil
}

func (repository *MemoryRepository) mapInstruction(rawInstruction string, instruction *dto.InstructionConfig) {
	splitedInstructions := strings.Split(rawInstruction, " ")
	instruction.Operation = splitedInstructions[0]

	if len(splitedInstructions) > 3 {
		//shared.Logger().Error("Invalid operation", rawInstruction)
		return
	}

	if len(splitedInstructions) > 1 {
		instruction.FirstOperand = splitedInstructions[1]
	}

	if len(splitedInstructions) > 2 {
		instruction.SecondOperand = splitedInstructions[2]
	}
}

func (repository *MemoryRepository) GetFrame(ctx context.Context, request *dto.GetFrameRequest) (*dto.FrameDto, errorhandler.ApiError) {
	newCtx, cancel := context.WithTimeout(ctx, memoryGeneralTimeOut)
	defer cancel()

	var frame dto.FrameDto
	apiErr := repository.httpClient.PerformJsonRequest(newCtx, "POST", getProcessPagesInfo, request, &frame, memoryRepositoryClass)
	if apiErr != nil {
		return nil, apiErr
	}

	return &frame, nil
}

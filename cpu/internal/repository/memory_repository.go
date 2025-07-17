package repository

import (
	"context"
	"encoding/json"
	gohttpclient "github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	http "github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
	"strconv"
	"strings"
)

func MemoryRepositoryFactory() *MemoryRepository {
	memoryDomain := "http://" + shared.GetCpuConfig().IpMemory + ":" + strconv.Itoa(shared.GetCpuConfig().PortMemory) + "/memory"
	client := gohttpclient.New(memoryDomain)
	return newMemoryRepository(client)
}

func newMemoryRepository(httpClient *gohttpclient.Client) *MemoryRepository {
	return &MemoryRepository{
		httpClient: httpClient,
	}
}

type MemoryRepository struct {
	httpClient *gohttpclient.Client
}

func (repository *MemoryRepository) PingMemory(ctx context.Context) (*http.PingMessage, errorhandler.ApiError) {
	response, err := repository.httpClient.Get(ctx, "/ping")
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "there was an error pinging memory", memoryRepositoryClass, err)
	}

	var message *http.PingMessage
	if err = json.Unmarshal(response.Body(), &message); err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to deserialize memory response", memoryRepositoryClass, err)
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
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(newCtx, "Kernel repository error", "failed to serialize kernel response", kernelRepositoryClass, err)
	}

	response, err := repository.httpClient.Post(newCtx, instructionUrl, gohttpclient.WithBody(body))
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(newCtx, "Memory repository error", "failed to fetch next instruction", memoryRepositoryClass, err)
	}

	var rawInstructions dto.MemoryInstructionsResponse
	if err = json.Unmarshal(response.Body(), &rawInstructions); err != nil {
		return nil, errorhandler.NewInternalServerApiError(newCtx, "Memory repository error", "failed to deserialize rawInstructions", memoryRepositoryClass, err)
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
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(newCtx, "Kernel repository error", "failed to serialize kernel response", kernelRepositoryClass, err)
	}

	response, err := repository.httpClient.Post(newCtx, instructionLineUrl, gohttpclient.WithBody(body))
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(newCtx, "Memory repository error", "failed to fetch next instruction", memoryRepositoryClass, err)
	}

	var rawInstruction dto.MemoryRawInstructionResponse
	if err = json.Unmarshal(response.Body(), &rawInstruction); err != nil {
		return nil, errorhandler.NewInternalServerApiError(newCtx, "Memory repository error", "failed to deserialize instruction", memoryRepositoryClass, err)
	}

	var instruction dto.InstructionConfig
	instruction.PID = pid

	repository.mapInstruction(rawInstruction.RawInstruction, &instruction)

	return &instruction, nil
}

func (repository *MemoryRepository) ReadMemory(ctx context.Context, request *contracts.ReadMemoryRequest) (*contracts.ReadMemoryResponse, errorhandler.ApiError) {
	newCtx, cancel := context.WithTimeout(ctx, memoryGeneralTimeOut)
	defer cancel()

	jsonBody, err := json.Marshal(request)
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(newCtx, "Memory repository error", "failed to encode JSON for read", memoryRepositoryClass, err)
	}

	response, err := repository.httpClient.Post(ctx, readUserMemoryUrl, gohttpclient.WithBody(jsonBody))
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "there was an error calling read", memoryRepositoryClass, err)
	}

	var readResponse *contracts.ReadMemoryResponse
	if err = json.Unmarshal(response.Body(), &readResponse); err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to deserialize read response", memoryRepositoryClass, err)
	}

	return readResponse, nil
}

func (repository *MemoryRepository) WriteMemory(ctx context.Context, request *dto.WriteMemoryRequest) errorhandler.ApiError {
	newCtx, cancel := context.WithTimeout(ctx, memoryGeneralTimeOut)
	defer cancel()

	jsonBody, err := json.Marshal(request)
	if err != nil {
		return errorhandler.NewInternalServerApiError(newCtx, "Memory repository error", "failed to encode JSON for write", memoryRepositoryClass, err)
	}

	_, err = repository.httpClient.Post(ctx, writeUserMemoryUrl, gohttpclient.WithBody(jsonBody))
	if err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "there was an error calling write", memoryRepositoryClass, err)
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

	jsonBody, err := json.Marshal(request)
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to encode JSON for getPageFrame", memoryRepositoryClass, err)
	}

	response, err := repository.httpClient.Post(newCtx, getProcessPagesInfo, gohttpclient.WithBody(jsonBody))
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "there was an error calling getPageFrame", memoryRepositoryClass, err)
	}

	var frame dto.FrameDto
	if err = json.Unmarshal(response.Body(), &frame); err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to deserialize read response", memoryRepositoryClass, err)
	}

	return &frame, nil
}

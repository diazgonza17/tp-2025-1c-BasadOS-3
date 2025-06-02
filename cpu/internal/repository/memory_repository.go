package repository

import (
	"context"
	"encoding/json"
	http "github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
	"strconv"

	gohttpclient "github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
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
	payload := dto.RetrieveInstructionsRequest{
		PID:                 pid,
		InstructionFileName: instructionFileName,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "failed to serialize kernel response", kernelRepositoryClass, err)
	}

	response, err := repository.httpClient.Post(ctx, "/pid/instructions", gohttpclient.WithBody(body))
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to fetch next instruction", memoryRepositoryClass, err)
	}

	// TODO: Revisar si esto mapea correctamente la lista de instrucciones de la response
	var instructions []dto.InstructionConfig
	if err = json.Unmarshal(response.Body(), &instructions); err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to deserialize instructions", memoryRepositoryClass, err)
	}

	return instructions, nil
}

func (repository *MemoryRepository) GetInstructionByPC(ctx context.Context, pid int, pc int) (*dto.InstructionConfig, errorhandler.ApiError) {
	response, err := repository.httpClient.Get(ctx, "/next-instruction/"+strconv.Itoa(pid)+"/"+strconv.Itoa(pc))
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to fetch next instruction", memoryRepositoryClass, err)
	}

	var instruction dto.InstructionConfig
	if err = json.Unmarshal(response.Body(), &instruction); err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to deserialize instruction", memoryRepositoryClass, err)
	}

	return &instruction, nil
}

func (repository *MemoryRepository) ReadMemory(ctx context.Context, request *contracts.ReadMemoryRequest) (*contracts.ReadMemoryResponse, errorhandler.ApiError) {
	jsonBody, err := json.Marshal(request)
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to encode JSON for read", memoryRepositoryClass, err)
	}

	response, err := repository.httpClient.Post(ctx, "/read", gohttpclient.WithBody(jsonBody))
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "there was an error calling read", memoryRepositoryClass, err)
	}

	var readResponse *contracts.ReadMemoryResponse
	if err = json.Unmarshal(response.Body(), &readResponse); err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to deserialize read response", memoryRepositoryClass, err)
	}

	return readResponse, nil
}

func (repository *MemoryRepository) WriteMemory(ctx context.Context, request *contracts.WriteMemoryRequest) errorhandler.ApiError {
	jsonBody, err := json.Marshal(request)
	if err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to encode JSON for write", memoryRepositoryClass, err)
	}

	_, err = repository.httpClient.Post(ctx, "/write", gohttpclient.WithBody(jsonBody))
	if err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "there was an error calling write", memoryRepositoryClass, err)
	}

	return nil
}

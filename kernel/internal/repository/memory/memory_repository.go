package repository

import (
	"context"
	"encoding/json"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
	"strconv"

	"github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
)

func MemoryRepositoryFactory() repository.BaseMemoryRepository {
	memoryDomain := "http://" + shared.GetKernelConfig().IpMemory + ":" + strconv.Itoa(shared.GetKernelConfig().PortMemory) + "/memory"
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

func (repository *MemoryRepository) PingMemory(ctx context.Context) (*httpmessages.PingMessage, errorhandler.ApiError) {
	response, err := repository.httpClient.Get(ctx, "/ping")
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "there was an error pinging memory", memoryRepositoryClass, err)
	}

	var message *httpmessages.PingMessage
	if err = json.Unmarshal(response.Body(), &message); err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to deserialize memory response", memoryRepositoryClass, err)
	}

	return message, nil
}

func (repository *MemoryRepository) RequestAvailability(_ context.Context, _ *dto.MemoryAvailabilityRequest) (*dto.MemoryAvailabilityResponse, errorhandler.ApiError) {
	var memoryResponse *dto.MemoryAvailabilityResponse
	// TODO: Implement me
	return memoryResponse, nil
}

func (repository *MemoryRepository) InformProcessTermination(_ context.Context, _ *dto.MemoryProcessTerminationRequest) (*dto.MemoryProcessTerminationResponse, errorhandler.ApiError) {
	// TODO: Implement me
	return nil, nil
}

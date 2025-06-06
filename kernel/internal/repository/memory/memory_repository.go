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

func (repository *MemoryRepository) RequestAvailability(ctx context.Context, request *dto.MemoryAvailabilityRequest) (*dto.MemoryAvailabilityResponse, errorhandler.ApiError) {
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to serialize request body", memoryRepositoryClass, err)
	}

	response, err := repository.httpClient.Post(ctx,
		"/reserve-memory-space",
		gohttpclient.WithBody(requestBody),
		gohttpclient.WithHeader("Content-Type", "application/json"),
	)

	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "error calling memory /reserve-memory-space", memoryRepositoryClass, err)
	}

	var resultEntity *dto.MemoryAvailabilityResponse
	if err = json.Unmarshal(response.Body(), &resultEntity); err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to parse response from memory", memoryRepositoryClass, err)
	}

	return resultEntity, nil
}

func (repository *MemoryRepository) InformProcessTermination(ctx context.Context, request *dto.MemoryProcessTerminationRequest) (*dto.MemoryProcessTerminationResponse, errorhandler.ApiError) {
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to serialize request body", memoryRepositoryClass, err)
	}

	response, err := repository.httpClient.Post(ctx,
		"/pid/free-memory-space",
		gohttpclient.WithBody(requestBody),
		gohttpclient.WithHeader("Content-Type", "application/json"),
	)

	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "error calling memory /pid/free-memory-space", memoryRepositoryClass, err)
	}

	var resultEntity *dto.MemoryProcessTerminationResponse
	if err = json.Unmarshal(response.Body(), &resultEntity); err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to parse response from memory", memoryRepositoryClass, err)
	}

	return resultEntity, nil
}

func (repository *MemoryRepository) FreeMemorySpace(ctx context.Context, request *dto.FreeMemorySpaceRequest) (*dto.FreeMemorySpaceResponse, errorhandler.ApiError) {
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to serialize request body", memoryRepositoryClass, err)
	}

	response, err := repository.httpClient.Post(ctx,
		"/pid/free-memory-space",
		gohttpclient.WithBody(requestBody),
		gohttpclient.WithHeader("Content-Type", "application/json"),
	)

	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "error calling memory /pid/free-memory-space", memoryRepositoryClass, err)
	}

	var freeMemorySpaceResponse *dto.FreeMemorySpaceResponse
	if err = json.Unmarshal(response.Body(), &freeMemorySpaceResponse); err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to parse response from memory", memoryRepositoryClass, err)
	}

	return freeMemorySpaceResponse, nil
}

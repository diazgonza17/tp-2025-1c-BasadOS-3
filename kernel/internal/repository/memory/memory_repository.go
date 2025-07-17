package repository

import (
	"context"
	"encoding/json"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	repo2 "github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
	"strconv"

	"github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
)

func MemoryRepositoryFactory() *MemoryRepository {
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
	newCtx, cancel := context.WithTimeout(ctx, generalTimeOut)
	defer cancel()

	response, err := repository.httpClient.Get(newCtx, "/ping")
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(newCtx, "Memory repository error", "there was an error pinging memory", className, err)
	}

	var message *httpmessages.PingMessage
	if err = json.Unmarshal(response.Body(), &message); err != nil {
		return nil, errorhandler.NewInternalServerApiError(newCtx, "Memory repository error", "failed to deserialize memory response", className, err)
	}

	return message, nil
}

func (repository *MemoryRepository) RequestAvailability(ctx context.Context, request *dto.MemoryAvailabilityRequest) errorhandler.ApiError {
	newCtx, cancel := context.WithTimeout(ctx, generalTimeOut)
	defer cancel()

	requestBody, err := json.Marshal(request)
	if err != nil {
		return errorhandler.NewInternalServerApiError(newCtx, "Memory repository error", "failed to serialize request body", className, err)
	}

	_, err = repository.httpClient.Post(newCtx,
		reserveSpaceUrl,
		gohttpclient.WithBody(requestBody),
		gohttpclient.WithHeader("Content-Type", "application/json"),
	)

	if err != nil {
		return errorhandler.NewInternalServerApiError(newCtx, "Memory repository error", "error calling memory /reserve-memory-space", className, err)
	}

	return nil
}

func (repository *MemoryRepository) InformProcessTermination(ctx context.Context, request *dto.MemoryProcessTerminationRequest) (*dto.MemoryProcessTerminationResponse, errorhandler.ApiError) {
	newCtx, cancel := context.WithTimeout(ctx, generalTimeOut)
	defer cancel()

	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(newCtx, "Memory repository error", "failed to serialize request body", className, err)
	}

	response, err := repository.httpClient.Post(newCtx,
		releaseSpaceUrl,
		gohttpclient.WithBody(requestBody),
		gohttpclient.WithHeader("Content-Type", "application/json"),
	)

	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(newCtx, "Memory repository error", "error calling memory /pid/free-memory-space", className, err)
	}

	var resultEntity *dto.MemoryProcessTerminationResponse
	if err = json.Unmarshal(response.Body(), &resultEntity); err != nil {
		return nil, errorhandler.NewInternalServerApiError(newCtx, "Memory repository error", "failed to parse response from memory", className, err)
	}

	return resultEntity, nil
}

func (repository *MemoryRepository) FreeMemorySpace(ctx context.Context, request *dto.FreeMemorySpaceRequest) (*dto.FreeMemorySpaceResponse, errorhandler.ApiError) {
	newCtx, cancel := context.WithTimeout(ctx, generalTimeOut)
	defer cancel()

	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(newCtx, memoryRepositoryErrorTitle, "failed to serialize request body", className, err)
	}

	response, err := repository.httpClient.Post(newCtx,
		releaseSpaceUrl,
		gohttpclient.WithBody(requestBody),
		gohttpclient.WithHeader("Content-Type", "application/json"),
	)

	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(newCtx, memoryRepositoryErrorTitle, "error calling memory /pid/free-memory-space", className, err)
	}

	var freeMemorySpaceResponse *dto.FreeMemorySpaceResponse
	if err = json.Unmarshal(response.Body(), &freeMemorySpaceResponse); err != nil {
		return nil, errorhandler.NewInternalServerApiError(newCtx, memoryRepositoryErrorTitle, "failed to parse response from memory", className, err)
	}

	return freeMemorySpaceResponse, nil
}

func (repository *MemoryRepository) InformProcessSuspended(ctx context.Context, request *dto.PidDto) errorhandler.ApiError {
	newCtx, cancel := context.WithTimeout(ctx, generalTimeOut)
	defer cancel()

	body, bodyErr := json.Marshal(request)
	if bodyErr != nil {
		return errorhandler.NewInternalServerApiError(newCtx, memoryRepositoryErrorTitle, repo2.SerializePayloadError, className, bodyErr)
	}

	_, err := repository.httpClient.Post(newCtx, suspendedProcessUrl, gohttpclient.WithBody(body))
	if err != nil {
		return errorhandler.NewInternalServerApiError(newCtx, memoryRepositoryErrorTitle, repo2.InformeSuspendProcessError, className, err)
	}

	return nil
}

func (repository *MemoryRepository) InformProcessResumed(ctx context.Context, request *dto.PidDto) errorhandler.ApiError {
	newCtx, cancel := context.WithTimeout(ctx, generalTimeOut)
	defer cancel()

	body, bodyErr := json.Marshal(request)
	if bodyErr != nil {
		return errorhandler.NewInternalServerApiError(newCtx, memoryRepositoryErrorTitle, repo2.SerializePayloadError, className, bodyErr)
	}

	_, err := repository.httpClient.Post(newCtx, resumeProcessUrl, gohttpclient.WithBody(body))
	if err != nil {
		return errorhandler.NewInternalServerApiError(newCtx, memoryRepositoryErrorTitle, repo2.InformeSuspendProcessError, className, err)
	}
	return nil
}

func (repository *MemoryRepository) DumpOperation(ctx context.Context, request *dto.PidDto) errorhandler.ApiError {
	newCtx, cancel := context.WithTimeout(ctx, generalTimeOut)
	defer cancel()

	body, bodyErr := json.Marshal(request)
	if bodyErr != nil {
		return errorhandler.NewInternalServerApiError(newCtx, memoryRepositoryErrorTitle, repo2.SerializePayloadError, className, bodyErr)
	}

	_, err := repository.httpClient.Post(newCtx, dumpMemoryUrl, gohttpclient.WithBody(body))
	if err != nil {
		return errorhandler.NewInternalServerApiError(newCtx, memoryRepositoryErrorTitle, "fail dumping memory", className, err)
	}

	return nil
}

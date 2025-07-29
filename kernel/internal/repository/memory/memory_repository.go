package repository

import (
	"context"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"strconv"

	"github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/retrier"
)

func MemoryRepositoryFactory() *MemoryRepository {
	memoryDomain := "http://" + shared.GetKernelConfig().IpMemory + ":" + strconv.Itoa(shared.GetKernelConfig().PortMemory) + "/memory"
	client := gohttpclient.New(memoryDomain)

	// Wrap the client with retry functionality for connection issues
	factory := retrier.NewFactory()
	retryClient := factory.WrapExistingClientForConnections(client)

	return newMemoryRepository(retryClient)
}

func newMemoryRepository(httpClient *retrier.HttpRetryWrapper) *MemoryRepository {
	return &MemoryRepository{
		clientWrapper: httpClient,
	}
}

type MemoryRepository struct {
	clientWrapper *retrier.HttpRetryWrapper
}

func (repository *MemoryRepository) PingMemory(ctx context.Context) (*httpmessages.PingMessage, errorhandler.ApiError) {
	newCtx, cancel := context.WithTimeout(ctx, generalTimeOut)
	defer cancel()

	var message *httpmessages.PingMessage
	apiErr := repository.clientWrapper.PerformJsonRequest(newCtx, "GET", "/ping", nil, &message, className)
	if apiErr != nil {
		return nil, apiErr
	}

	return message, nil
}

func (repository *MemoryRepository) RequestAvailability(ctx context.Context, request *dto.MemoryAvailabilityRequest) (*dto.MemoryAvailabilityResponse, errorhandler.ApiError) {
	newCtx, cancel := context.WithTimeout(ctx, generalTimeOut)
	defer cancel()

	var response dto.MemoryAvailabilityResponse
	if apiErr := repository.clientWrapper.PerformJsonRequest(newCtx, "POST", reserveSpaceUrl, request, &response, className); apiErr != nil {
		return nil, apiErr
	}

	return &response, nil
}

func (repository *MemoryRepository) InformProcessTermination(ctx context.Context, request *dto.MemoryProcessTerminationRequest) (*dto.MemoryProcessTerminationResponse, errorhandler.ApiError) {
	newCtx, cancel := context.WithTimeout(ctx, generalTimeOut)
	defer cancel()

	var resultEntity *dto.MemoryProcessTerminationResponse
	apiErr := repository.clientWrapper.PerformJsonRequest(newCtx, "POST", releaseSpaceUrl, request, &resultEntity, className)
	if apiErr != nil {
		return nil, apiErr
	}

	return resultEntity, nil
}

func (repository *MemoryRepository) FreeMemorySpace(ctx context.Context, request *dto.FreeMemorySpaceRequest) (*dto.FreeMemorySpaceResponse, errorhandler.ApiError) {
	newCtx, cancel := context.WithTimeout(ctx, generalTimeOut)
	defer cancel()

	var freeMemorySpaceResponse *dto.FreeMemorySpaceResponse
	apiErr := repository.clientWrapper.PerformJsonRequest(newCtx, "POST", releaseSpaceUrl, request, &freeMemorySpaceResponse, className)
	if apiErr != nil {
		return nil, apiErr
	}

	return freeMemorySpaceResponse, nil
}

func (repository *MemoryRepository) InformProcessSuspended(ctx context.Context, request *dto.PidDto) errorhandler.ApiError {
	newCtx, cancel := context.WithTimeout(ctx, generalTimeOut)
	defer cancel()

	apiErr := repository.clientWrapper.PerformJsonRequest(newCtx, "POST", suspendedProcessUrl, request, nil, className)
	if apiErr != nil {
		return apiErr
	}

	return nil
}

func (repository *MemoryRepository) InformProcessResumed(ctx context.Context, request *dto.PidDto) errorhandler.ApiError {
	newCtx, cancel := context.WithTimeout(ctx, generalTimeOut)
	defer cancel()

	apiErr := repository.clientWrapper.PerformJsonRequest(newCtx, "POST", resumeProcessUrl, request, nil, className)
	if apiErr != nil {
		return apiErr
	}
	return nil
}

func (repository *MemoryRepository) DumpOperation(ctx context.Context, request *dto.PidDto) errorhandler.ApiError {
	newCtx, cancel := context.WithTimeout(ctx, generalTimeOut)
	defer cancel()

	apiErr := repository.clientWrapper.PerformJsonRequest(newCtx, "POST", dumpMemoryUrl, request, nil, className)
	if apiErr != nil {
		return apiErr
	}

	return nil
}

package repository

import (
	"context"
	"github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/retrier"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"strconv"
)

func CpuRepositoryFactory(cpuID, ipCpu string, portCpu int) *CpuRepository {
	cpuDomain := "http://" + ipCpu + ":" + strconv.Itoa(portCpu) + "/cpu"
	client := gohttpclient.New(cpuDomain)
	
	// Wrap the client with retry functionality for connection issues
	factory := retrier.NewFactory()
	retryClient := factory.WrapExistingClientForConnections(client)
	
	return newCpuRepository(cpuID, retryClient)
}

func newCpuRepository(cpuID string, httpClient *retrier.HttpRetryWrapper) *CpuRepository {
	return &CpuRepository{
		id:         cpuID,
		httpClient: httpClient,
	}
}

type CpuRepository struct {
	id         string
	httpClient *retrier.HttpRetryWrapper
}

func (repository *CpuRepository) GetID() string {
	return repository.id
}

func (repository *CpuRepository) DispatchProcess(request *dto.DispatchProcessRequest) errorhandler.ApiError {
	ctx, cancel := context.WithTimeout(context.Background(), generalTimeOut)
	defer cancel()

	apiErr := repository.httpClient.PerformJsonRequest(ctx, "POST", cpuDispatchUrl, request, nil, className)
	if apiErr != nil {
		return apiErr
	}
	return nil
}

func (repository *CpuRepository) SendInterrupt(request *dto.InterruptRequest) errorhandler.ApiError {
	ctx, cancel := context.WithTimeout(context.Background(), generalTimeOut)
	defer cancel()

	apiErr := repository.httpClient.PerformJsonRequest(ctx, "POST", cpuInterruptUrl, request, nil, className)
	if apiErr != nil {
		return apiErr
	}

	return nil
}

func (repository *CpuRepository) RequestProcessInfoDeletion(request *dto.PidDto) errorhandler.ApiError {
	ctx, cancel := context.WithTimeout(context.Background(), generalTimeOut)
	defer cancel()

	apiErr := repository.httpClient.PerformJsonRequest(ctx, "POST", cpuSuspendedProcessUrl, request, nil, className)
	if apiErr != nil {
		return apiErr
	}

	return nil
}

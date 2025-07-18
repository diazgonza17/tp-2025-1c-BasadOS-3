package repository

import (
	"context"
	"encoding/json"
	"github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	repo2 "github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
	"strconv"
)

func CpuRepositoryFactory(cpuID, ipCpu string, portCpu int) *CpuRepository {
	cpuDomain := "http://" + ipCpu + ":" + strconv.Itoa(portCpu) + "/cpu"
	client := gohttpclient.New(cpuDomain)
	return newCpuRepository(cpuID, client)
}

func newCpuRepository(cpuID string, httpClient *gohttpclient.Client) *CpuRepository {
	return &CpuRepository{
		id:         cpuID,
		httpClient: httpClient,
	}
}

type CpuRepository struct {
	id         string
	httpClient *gohttpclient.Client
}

func (repository *CpuRepository) GetID() string {
	return repository.id
}

func (repository *CpuRepository) DispatchProcess(request *dto.DispatchProcessRequest) errorhandler.ApiError {
	ctx, cancel := context.WithTimeout(context.Background(), generalTimeOut)
	defer cancel()

	body, err := json.Marshal(request)
	if err != nil {
		return errorhandler.NewInternalServerApiError(ctx, cpuRepositoryErrorTitle, repo2.SerializePayloadError, className, err)
	}

	if _, err = repository.httpClient.Post(ctx, cpuDispatchUrl, gohttpclient.WithBody(body)); err != nil {
		return errorhandler.NewInternalServerApiError(ctx, cpuRepositoryErrorTitle, dispatchProcessErrorDetail, className, err)
	}
	return nil
}

func (repository *CpuRepository) SendInterrupt(request *dto.InterruptRequest) errorhandler.ApiError {
	ctx, cancel := context.WithTimeout(context.Background(), generalTimeOut)
	defer cancel()

	body, bodyErr := json.Marshal(request)
	if bodyErr != nil {
		return errorhandler.NewInternalServerApiError(ctx, cpuRepositoryErrorTitle, repo2.SerializePayloadError, className, bodyErr)
	}

	_, err := repository.httpClient.Post(ctx, cpuInterruptUrl, gohttpclient.WithBody(body))
	if err != nil {
		return errorhandler.NewInternalServerApiError(ctx, cpuRepositoryErrorTitle, dispatchProcessErrorDetail, className, err)
	}

	return nil
}

func (repository *CpuRepository) RequestProcessInfoDeletion(request *dto.PidDto) errorhandler.ApiError {
	ctx, cancel := context.WithTimeout(context.Background(), generalTimeOut)
	defer cancel()

	body, bodyErr := json.Marshal(request)
	if bodyErr != nil {
		return errorhandler.NewInternalServerApiError(ctx, cpuRepositoryErrorTitle, repo2.SerializePayloadError, className, bodyErr)
	}

	_, err := repository.httpClient.Post(ctx, cpuSuspendedProcessUrl, gohttpclient.WithBody(body))
	if err != nil {
		return errorhandler.NewInternalServerApiError(ctx, cpuRepositoryErrorTitle, repo2.InformeSuspendProcessError, className, err)
	}

	return nil
}

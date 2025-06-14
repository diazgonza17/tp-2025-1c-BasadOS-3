package repository

import (
	"context"
	"encoding/json"
	"github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"strconv"
	"time"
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
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	body, err := json.Marshal(request)
	if err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "failed to serialize syscall request", className, err)
	}

	if _, err = repository.httpClient.Post(ctx, "/dispatch", gohttpclient.WithBody(body)); err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "failed to send process to cpu", className, err)
	}
	return nil
}

func (repository *CpuRepository) SentInterrupt(_ context.Context, _ *dto.InterruptRequest) errorhandler.ApiError {
	return nil
}

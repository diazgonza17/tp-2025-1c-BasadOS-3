package repository

import (
	"context"
	"encoding/json"
	"github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"strconv"
)

func CpuRepositoryFactory(ipCpu string, portCpu int) *CpuRepository {
	cpuDomain := "http:// " + ipCpu + ":" + strconv.Itoa(portCpu) + "/cpu"
	client := gohttpclient.New(cpuDomain)
	return newCpuRepository(client)
}

func newCpuRepository(httpClient *gohttpclient.Client) *CpuRepository {
	return &CpuRepository{
		httpClient: httpClient,
	}
}

type CpuRepository struct {
	httpClient *gohttpclient.Client
}

func (repository *CpuRepository) DispatchProcess(ctx context.Context, request *dto.DispatchProcessRequest) errorhandler.ApiError {
	body, err := json.Marshal(request)
	if err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "failed to serialize syscall request", className, err)
	}

	if _, err = repository.httpClient.Post(ctx, "/dispatch", gohttpclient.WithBody(body)); err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "failed to send syscall to kernel", className, err)
	}
	return nil
}

func (repository *CpuRepository) SentInterrupt(_ context.Context, _ *dto.InterruptRequest) errorhandler.ApiError {
	return nil
}

package repository

import (
	"context"
	"github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/controller/contracts"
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

func (repository *CpuRepository) DispatchProcess(_ context.Context, _ *dto.DispatchProcessRequest) errorhandler.ApiError {
	defer func() { repository.isBeingUsed = false }()

	return nil
}

func (repository *CpuRepository) SentInterrupt(_ context.Context, _ *contracts.InterruptRequest) errorhandler.ApiError {
	defer func() { repository.isBeingUsed = false }()

	return nil
}

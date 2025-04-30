package repository

import (
	gohttpclient "github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/controller/contracts"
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

func (repository *CpuRepository) dispatchProcess(_ *contracts.DispatchProcessRequest) errorhandler.ApiError {
	return nil
}

func (repository *CpuRepository) sentInterrupt(_ *contracts.InterruptRequest) errorhandler.ApiError {
	return nil
}

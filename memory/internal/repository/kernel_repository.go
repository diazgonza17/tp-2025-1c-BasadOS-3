package repository

import (
	"context"
	"encoding/json"
	gohttpclient "github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"
	"strconv"
)

func KernelRepositoryFactory() *KernelRepository {
	kernelDomain := "http://" + shared.GetMemoryConfig().IpKernel + ":" + strconv.Itoa(shared.GetMemoryConfig().PortKernel) + "/kernel"
	client := gohttpclient.New(kernelDomain)
	return newKernelRepository(client)
}
func newKernelRepository(client *gohttpclient.Client) *KernelRepository {
	return &KernelRepository{
		httpclient: client,
	}
}

type KernelRepository struct {
	httpclient *gohttpclient.Client
}

func (repository *KernelRepository) InformDumpFinalizationStatus(ctx context.Context, request *dto.DumpFinalizationMessage) errorhandler.ApiError {
	requestBody, err := json.Marshal(request)
	if err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to serialize request body", kernelRepositoryClassName, err)
	}

	_, err = repository.httpclient.Post(ctx, dumpFinalizationUrl, gohttpclient.WithBody(requestBody))
	if err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "there was an error sending dump finalization message", kernelRepositoryClassName, err)
	}

	return nil
}

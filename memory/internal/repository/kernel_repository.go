package repository

import (
	"context"
	gohttpclient "github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/retrier"
	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"
	"strconv"
)

func KernelRepositoryFactory() *KernelRepository {
	kernelDomain := "http://" + shared.GetMemoryConfig().IpKernel + ":" + strconv.Itoa(shared.GetMemoryConfig().PortKernel) + "/kernel"
	client := gohttpclient.New(kernelDomain)
	
	// Wrap the client with retry functionality for connection issues
	factory := retrier.NewFactory()
	retryClient := factory.WrapExistingClientForConnections(client)
	
	return newKernelRepository(retryClient)
}
func newKernelRepository(client *retrier.HttpRetryWrapper) *KernelRepository {
	return &KernelRepository{
		httpclient: client,
	}
}

type KernelRepository struct {
	httpclient *retrier.HttpRetryWrapper
}

func (repository *KernelRepository) InformDumpFinalizationStatus(ctx context.Context, request *dto.DumpFinalizationMessage) errorhandler.ApiError {
	apiErr := repository.httpclient.PerformJsonRequest(ctx, "POST", dumpFinalizationUrl, request, nil, kernelRepositoryClassName)
	if apiErr != nil {
		return apiErr
	}

	return nil
}

package repository

import (
	"context"
	"encoding/json"
	"github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
)

func KernelRepositoryFactory() *KernelRepository {
	client := gohttpclient.New(kernelDomain)
	return newKernelRepository(client)
}

func newKernelRepository(httpClient *gohttpclient.Client) *KernelRepository {
	return &KernelRepository{
		httpClient: httpClient,
	}
}

type KernelRepository struct {
	httpClient *gohttpclient.Client
}

func (repository *KernelRepository) PingKernel(ctx context.Context) (*httpmessages.PingMessage, errorhandler.ApiError) {
	response, err := repository.httpClient.Get(ctx, "/ping")
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "there was an error pinging kernel", kernelRepositoryClass, err)
	}

	var message *httpmessages.PingMessage
	if err = json.Unmarshal(response.Body(), &message); err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "failed to deserialize kernel response", kernelRepositoryClass, err)
	}

	return message, nil
}

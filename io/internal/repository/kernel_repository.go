package repository

import (
	"context"
	"log/slog"

	gohttpclient "github.com/bozd4g/go-http-client"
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

func (repository *KernelRepository) PingKernel(ctx context.Context) string {
	res, err := repository.httpClient.Get(ctx, "/ping")
	if err != nil {
		slog.Info("Error conectando con kernel")
	}

	if res == nil {
		slog.Info("response nulo")
	}

	var message string
	if err := res.Unmarshal(&message); err != nil {
		slog.Error("Error deserializando response del kernel")
	}

	return message
}

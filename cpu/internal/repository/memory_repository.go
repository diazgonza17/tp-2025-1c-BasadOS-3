package repository

import (
	"context"
	"encoding/json"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"strconv"

	gohttpclient "github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	http "github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
)

func MemoryRepositoryFactory() *MemoryRepository {
	memoryDomain := "http://" + shared.GetCpuConfig().IpMemory + ":" + strconv.Itoa(shared.GetCpuConfig().PortMemory) + "/memory"
	client := gohttpclient.New(memoryDomain)
	return newMemoryRepository(client)
}

func newMemoryRepository(httpClient *gohttpclient.Client) *MemoryRepository {
	return &MemoryRepository{
		httpClient: httpClient,
	}
}

type MemoryRepository struct {
	httpClient *gohttpclient.Client
}

func (repository *MemoryRepository) PingMemory(ctx context.Context) (*http.PingMessage, errorhandler.ApiError) {
	response, err := repository.httpClient.Get(ctx, "/ping")
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "there was an error pinging memory", memoryRepositoryClass, err)
	}

	var message *http.PingMessage
	if err = json.Unmarshal(response.Body(), &message); err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to deserialize memory response", memoryRepositoryClass, err)
	}

	return message, nil
}

func (repository *MemoryRepository) ReadMemory(ctx context.Context, request *http.ReadMemoryRequest) (*http.ReadMemoryResponse, errorhandler.ApiError) {
	jsonBody, err := json.Marshal(request)
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to encode JSON for read", memoryRepositoryClass, err)
	}

	response, err := repository.httpClient.Post(ctx, "/read", gohttpclient.WithBody(jsonBody))
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "there was an error calling read", memoryRepositoryClass, err)
	}

	var readResponse *http.ReadMemoryResponse
	if err = json.Unmarshal(response.Body(), &readResponse); err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to deserialize read response", memoryRepositoryClass, err)
	}

	return readResponse, nil
}

func (repository *MemoryRepository) WriteMemory(ctx context.Context, request *http.WriteMemoryRequest) errorhandler.ApiError {
	jsonBody, err := json.Marshal(request)
	if err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "failed to encode JSON for write", memoryRepositoryClass, err)
	}

	_, err = repository.httpClient.Post(ctx, "/write", gohttpclient.WithBody(jsonBody))
	if err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Memory repository error", "there was an error calling write", memoryRepositoryClass, err)
	}

	return nil
}

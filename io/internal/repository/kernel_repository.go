package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/io/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/io/internal/controller/contracts"
	"strconv"

	gohttpclient "github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
)

func KernelRepositoryFactory() *KernelRepository {
	kernelDomain := fmt.Sprintf("http://%s:%s/kernel", shared.GetIoConfig().IpKernel, strconv.Itoa(shared.GetIoConfig().PortKernel))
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

func (repository *KernelRepository) RegisterWithKernel(ctx context.Context, handshakeMessage contracts.RegisterIoRequest) errorhandler.ApiError {
	body, err := json.Marshal(handshakeMessage)
	if err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "failed to serialize handshake message", kernelRepositoryClass, err)
	}

	response, err := repository.httpClient.Post(ctx, "/register/io", gohttpclient.WithBody(body))
	if err != nil || response.Status() != 204 {
		return errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "there was an error handshaking kernel", kernelRepositoryClass, err)
	}
	return nil
}

func (repository *KernelRepository) InformIoFinish(ctx context.Context, PID int) errorhandler.ApiError {
	payload := map[string]any{"device_name": shared.GetIoConfig().DeviceName, "PID": PID}
	body, err := json.Marshal(payload)
	if err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "failed to serialize kernel response", kernelRepositoryClass, err)
	}

	if _, err := repository.httpClient.Post(ctx, "/io/finish", gohttpclient.WithBody(body)); err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "there was an error informing IO finish", kernelRepositoryClass, err)
	}

	return nil
}

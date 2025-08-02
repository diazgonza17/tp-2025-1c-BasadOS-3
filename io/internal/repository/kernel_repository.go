package repository

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/io/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/io/internal/controller/contracts"
	"strconv"

	gohttpclient "github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/retrier"
)

func KernelRepositoryFactory() *KernelRepository {
	kernelDomain := fmt.Sprintf("http://%s:%s/kernel", shared.GetIoConfig().IpKernel, strconv.Itoa(shared.GetIoConfig().PortKernel))
	client := gohttpclient.New(kernelDomain)

	// Wrap the client with retry functionality for connection issues
	factory := retrier.NewFactory()
	retryClient := factory.WrapExistingClientForConnections(client)

	return newKernelRepository(retryClient)
}

func newKernelRepository(httpClient *retrier.HttpRetryWrapper) *KernelRepository {
	return &KernelRepository{
		httpClient: httpClient,
	}
}

type KernelRepository struct {
	httpClient *retrier.HttpRetryWrapper
}

func (repository *KernelRepository) PingKernel(ctx context.Context) (*httpmessages.PingMessage, errorhandler.ApiError) {
	var message *httpmessages.PingMessage
	newCtx, cancel := context.WithTimeout(ctx, defaultTimeOut)
	defer cancel()

	err := repository.httpClient.PerformJsonRequest(
		newCtx,
		"GET",
		"/ping",
		nil,
		&message,
		kernelRepositoryClass,
	)

	if err != nil {
		return nil, err
	}

	return message, nil
}

func (repository *KernelRepository) RegisterWithKernel(ctx context.Context, handshakeMessage contracts.RegisterIoRequest) errorhandler.ApiError {
	newCtx, cancel := context.WithTimeout(ctx, defaultTimeOut)
	defer cancel()

	err := repository.httpClient.PerformJsonRequest(
		newCtx,
		"POST",
		"/register/io",
		handshakeMessage,
		nil,
		kernelRepositoryClass,
	)

	return err
}

func (repository *KernelRepository) InformIoFinish(ctx context.Context, PID int) errorhandler.ApiError {
	newCtx, cancel := context.WithTimeout(ctx, defaultTimeOut)
	defer cancel()

	payload := map[string]any{"device_name": shared.GetIoConfig().DeviceName, "PID": PID}

	err := repository.httpClient.PerformJsonRequest(
		newCtx,
		"POST",
		"/io/finish",
		payload,
		nil,
		kernelRepositoryClass,
	)

	return err
}

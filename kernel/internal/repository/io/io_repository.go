package repository

import (
	"context"
	gohttpclient "github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/retrier"
	"strconv"
)

func NewIoRepository(ip string, port int) *IoRepository {
	ioDomain := "http://" + ip + ":" + strconv.Itoa(port) + "/io"
	client := gohttpclient.New(ioDomain)
	
	// Wrap the client with retry functionality for connection issues
	factory := retrier.NewFactory()
	retryClient := factory.WrapExistingClientForConnections(client)
	
	return &IoRepository{
		httpClient: retryClient,
	}
}

type IoRepository struct {
	ip         string
	available  bool
	httpClient *retrier.HttpRetryWrapper
}

func (repository *IoRepository) GetIp() string {
	return repository.ip
}

func (repository *IoRepository) RequestIoOperation(ctx context.Context, PID, time int) errorhandler.ApiError {
	request := map[string]int{"PID": PID, "time": time}
	
	apiErr := repository.httpClient.PerformJsonRequest(ctx, "POST", ioOperationUrl, request, nil, className)
	if apiErr != nil {
		return apiErr
	}
	return nil
}

func (repository *IoRepository) IsAvailable() bool {
	return repository.available
}

func (repository *IoRepository) Use() {
	repository.available = false
}

func (repository *IoRepository) Release() {
	repository.available = true
}

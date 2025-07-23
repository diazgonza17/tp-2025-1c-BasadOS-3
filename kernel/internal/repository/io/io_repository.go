package repository

import (
	"context"
	"encoding/json"
	gohttpclient "github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"strconv"
)

func NewIoRepository(ip string, port int) *IoRepository {
	ioDomain := "http://" + ip + ":" + strconv.Itoa(port) + "/io"
	client := gohttpclient.New(ioDomain)
	return &IoRepository{
		httpClient: client,
	}
}

type IoRepository struct {
	ip         string
	available  bool
	httpClient *gohttpclient.Client
}

func (repository *IoRepository) GetIp() string {
	return repository.ip
}

func (repository *IoRepository) RequestIoOperation(ctx context.Context, PID, time int) errorhandler.ApiError {
	requestBody, err := json.Marshal(map[string]int{"PID": PID, "time": time})
	if err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Io repository error", "failed to serialize request body", className, err)
	}

	_, err = repository.httpClient.Post(ctx, ioOperationUrl, gohttpclient.WithBody(requestBody))
	if err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Io operation", "there was an error in io operation", className, err)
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

package repository

import (
	"context"
	"encoding/json"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
	"strconv"

	gohttpclient "github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	http "github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
)

func KernelRepositoryFactory() *KernelRepository {
	kernelDomain := "http://" + shared.GetCpuConfig().IpKernel + ":" + strconv.Itoa(shared.GetCpuConfig().PortKernel) + "/kernel"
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

func (repository *KernelRepository) PingKernel(ctx context.Context) (*http.PingMessage, errorhandler.ApiError) {
	response, err := repository.httpClient.Get(ctx, "/ping")
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "there was an error pinging kernel", kernelRepositoryClass, err)
	}

	var message *http.PingMessage
	if err = json.Unmarshal(response.Body(), &message); err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "failed to deserialize kernel response", kernelRepositoryClass, err)
	}

	return message, nil
}

func (repository *KernelRepository) GetNextInstruction(ctx context.Context, pid int) (*dto.InstructionConfig, errorhandler.ApiError) {
	response, err := repository.httpClient.Get(ctx, "/next-instruction/"+strconv.Itoa(pid))
	if err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "failed to fetch next instruction", kernelRepositoryClass, err)
	}

	var instruction dto.InstructionConfig
	if err := json.Unmarshal(response.Body(), &instruction); err != nil {
		return nil, errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "failed to deserialize instruction", kernelRepositoryClass, err)
	}

	return &instruction, nil
}

func (repository *KernelRepository) NotifyKernel(ctx context.Context, pid int, notificationMessage any) errorhandler.ApiError {
	// TODO: Completar
	return nil
}

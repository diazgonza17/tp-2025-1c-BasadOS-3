package repository

import (
	"context"
	"encoding/json"
	gohttpclient "github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	http "github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
	"strconv"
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

func (repository *KernelRepository) HandShakeKernel(ctx context.Context, request *dto.RegisterCpuRequest) errorhandler.ApiError {
	body, err := json.Marshal(request)
	if err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "failed to serialize cpu information", kernelRepositoryClass, err)
	}

	_, apiErr := repository.httpClient.Post(ctx, "/register/cpu", gohttpclient.WithBody(body))
	if apiErr != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "there was an error registering cpu", kernelRepositoryClass, err)
	}
	return nil
}

func (repository *KernelRepository) NotifyKernel(_ context.Context, _ int, _ any) error {
	// TODO: Completar

	return nil
}

func (repository *KernelRepository) SendExitSyscall(ctx context.Context, request *dto.SyscallRequest) error {
	return repository.sendSyscall(ctx, request, "/exit")
}

func (repository *KernelRepository) SendIoSyscall(ctx context.Context, request *dto.SyscallRequest) error {
	return repository.sendSyscall(ctx, request, "/io")
}

func (repository *KernelRepository) SendInitProcSyscall(ctx context.Context, request *dto.SyscallRequest) error {
	return repository.sendSyscall(ctx, request, "/init-proc")
}

func (repository *KernelRepository) SendDumpMemorySyscall(ctx context.Context, request *dto.SyscallRequest) error {
	return repository.sendSyscall(ctx, request, "/dump-memory")
}

func (repository *KernelRepository) sendSyscall(ctx context.Context, request *dto.SyscallRequest, endpoint string) error {
	body, err := json.Marshal(request)
	if err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "failed to serialize syscall request", kernelRepositoryClass, err)
	}

	if _, err = repository.httpClient.Post(ctx, "/syscall"+endpoint, gohttpclient.WithBody(body)); err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "failed to send syscall to kernel", kernelRepositoryClass, err)
	}

	return nil
}

func (repository *KernelRepository) SendInterruptConfirmation(ctx context.Context, request *dto.InterruptConfirmationRequest) error {
	body, err := json.Marshal(request)
	if err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "failed to serialize interrupt request", kernelRepositoryClass, err)
	}

	if _, err = repository.httpClient.Post(ctx, "/receive-execution-new", gohttpclient.WithBody(body)); err != nil {
		return errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "failed to send interrupt to kernel", kernelRepositoryClass, err)
	}

	return nil
}

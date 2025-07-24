package repository

import (
	"context"
	gohttpclient "github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	http "github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/http/httpmessages"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/retrier"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
	"strconv"
	"time"
)

func KernelRepositoryFactory() *KernelRepository {
	kernelDomain := "http://" + shared.GetCpuConfig().IpKernel + ":" + strconv.Itoa(shared.GetCpuConfig().PortKernel) + "/kernel"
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

func (repository *KernelRepository) PingKernel(ctx context.Context) (*http.PingMessage, errorhandler.ApiError) {
	var message *http.PingMessage
	
	err := repository.httpClient.PerformJsonRequest(
		ctx,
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

func (repository *KernelRepository) HandShakeKernel(ctx context.Context, request *dto.RegisterCpuRequest) errorhandler.ApiError {
	err := repository.httpClient.PerformJsonRequest(
		ctx,
		"POST",
		"/register/cpu",
		request,
		nil,
		kernelRepositoryClass,
	)
	
	return err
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
	newCtx, cancel := context.WithTimeout(ctx, time.Second*120)
	defer cancel()

	err := repository.httpClient.PerformJsonRequest(
		newCtx,
		"POST",
		"/syscall"+endpoint,
		request,
		nil,
		kernelRepositoryClass,
	)

	return err
}

func (repository *KernelRepository) SendInterruptConfirmation(ctx context.Context, request *dto.InterruptConfirmationRequest) error {
	err := repository.httpClient.PerformJsonRequest(
		ctx,
		"POST",
		interruptConfirmationUrl,
		request,
		nil,
		kernelRepositoryClass,
	)

	return err
}

package shared

import (
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/configsloader"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
)

var kernelConfig *dto.KernelConfig

func GetKernelConfig() *dto.KernelConfig {
	return kernelConfig
}

func InitKernelConfig(fileName string) error {
	kernelConfig = &dto.KernelConfig{}
	return configsloader.LoadConfigFile(fileName, kernelConfig)
}

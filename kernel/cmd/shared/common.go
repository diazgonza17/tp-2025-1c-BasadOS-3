package shared

import (
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/configsloader"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/loggerwrapper"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
)

var kernelConfig *dto.KernelConfig
var logger *loggerwrapper.LoggerWrapper

func GetKernelConfig() *dto.KernelConfig {
	return kernelConfig
}

func InitKernelConfig(fileName string) error {
	kernelConfig = &dto.KernelConfig{}
	return configsloader.LoadConfigFile(fileName, kernelConfig)
}

func InitLogger(fileName string) {
	logger = loggerwrapper.LoggerWrapperByFileFactory(fileName, GetKernelConfig().LogLevel)
}

func Logger() *loggerwrapper.LoggerWrapper {
	return logger
}

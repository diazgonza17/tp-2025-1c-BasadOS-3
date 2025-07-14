package shared

import (
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/configsloader"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/loggerwrapper"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/swap"
)

var memoryConfig *dto.MemoryConfig
var logger *loggerwrapper.LoggerWrapper
var realMemory *entity.RealMemory
var swapManager *swap.SwapManager

func GetMemoryConfig() *dto.MemoryConfig {
	return memoryConfig
}

func InitMemoryConfig(fileName string) error {
	memoryConfig = &dto.MemoryConfig{}
	return configsloader.LoadConfigFile(fileName, memoryConfig)
}

func InitLogger(fileName string) {
	logger = loggerwrapper.LoggerWrapperByFileFactory(fileName, GetMemoryConfig().LogLevel)
}

func InitSwapManager() {
	swapManager, _ = swap.NewSwapManager(
		memoryConfig.SwapfilePath,
		memoryConfig.PageSize,
		memoryConfig.MemoryDelay,
	)
}

func Logger() *loggerwrapper.LoggerWrapper {
	return logger
}

func InitRealMemory() {
	realMemory = entity.NewRealMemory(memoryConfig.MemorySize, memoryConfig.PageSize)
}

func GetRealMemory() *entity.RealMemory {
	return realMemory
}

func GetSwapManager() *swap.SwapManager {
	return swapManager
}

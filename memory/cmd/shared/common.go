package shared

import (
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/configsloader"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/loggerwrapper"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"
)

var memoryConfig *dto.MemoryConfig
var logger *loggerwrapper.LoggerWrapper
var realMemory *entity.RealMemory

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

func Logger() *loggerwrapper.LoggerWrapper {
	return logger
}

func InitRealMemory() {
	realMemory = entity.NewRealMemory(memoryConfig.MemorySize, memoryConfig.PageSize)
}

func GetRealMemory() *entity.RealMemory {
	return realMemory
}

package shared

import (
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/configsloader"
	"github.com/sisoputnfrba/tp-golang/memoria/internal/domain/dto"
)

var memoryConfig *dto.MemoryConfig

func GetMemoryConfig() *dto.MemoryConfig {
	return memoryConfig
}

func InitMemoryConfig(fileName string) error {
	memoryConfig = &dto.MemoryConfig{}
	return configsloader.LoadConfigFile(fileName, memoryConfig)
}

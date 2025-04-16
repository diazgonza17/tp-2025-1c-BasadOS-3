package shared

import (
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/configloader"
	"github.com/sisoputnfrba/tp-golang/memoria/internal/domain/dto"
)

var memoryConfig *dto.MemoryConfig

func GetMemoryConfig() *dto.MemoryConfig {
	return memoryConfig
}

func InitMemoryConfig(fileName string) error {
	memoryConfig = &dto.MemoryConfig{}
	return configloader.LoadConfigFile(fileName, memoryConfig)
}

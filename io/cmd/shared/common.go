package shared

import (
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/configsloader"
	"github.com/sisoputnfrba/tp-golang/io/internal/domain/dto"
)

var ioConfig *dto.IoConfig

func GetIoConfig() *dto.IoConfig {
	return ioConfig
}

func InitIoConfig(fileName string) error {
	ioConfig = &dto.IoConfig{}
	return configsloader.LoadConfigFile(fileName, ioConfig)
}

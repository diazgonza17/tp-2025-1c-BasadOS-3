package shared

import (
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/configsloader"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
)

var cpuConfig *dto.CpuConfig

func GetCpuConfig() *dto.CpuConfig {
	return cpuConfig
}

func InitCpuConfig(fileName string) error {
	cpuConfig = &dto.CpuConfig{}
	return configsloader.LoadConfigFile(fileName, cpuConfig)
}

package configsloader

import (
	"gopkg.in/yaml.v3"
	"os"
)

func LoadConfigFile[T any](fileName string, dest T) error {
	data, err := os.ReadFile(baseConfigPath + fileName)
	if err != nil {
		return err
	}

	if err = yaml.Unmarshal(data, &dest); err != nil {
		return err
	}

	return nil
}

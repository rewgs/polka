package polka

import (
	"encoding/json"
	"os"
)

type Config struct {
	Path string
	Data *ConfigData
}

func NewConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var configData ConfigData
	if err := json.Unmarshal(data, &configData); err != nil {
		return nil, err
	}

	return &Config{
		Path: path,
		Data: &configData,
	}, nil
}

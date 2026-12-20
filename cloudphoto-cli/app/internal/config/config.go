// Package config читает настройки из переменных окружения.
package config

import (
	"fmt"
	"os"
)

const (
	Endpoint = "https://storage.yandexcloud.net"
	Region   = "ru-central1"
)

type Config struct {
	MetaBucket   string
	PhotosBucket string
	AccessKey    string
	SecretKey    string
}

func Load() (Config, error) {
	var cfg Config
	vars := []struct {
		name string
		dst  *string
	}{
		{"META_BUCKET", &cfg.MetaBucket},
		{"PHOTOS_BUCKET", &cfg.PhotosBucket},
		{"AWS_ACCESS_KEY_ID", &cfg.AccessKey},
		{"AWS_SECRET_ACCESS_KEY", &cfg.SecretKey},
	}
	for _, v := range vars {
		if *v.dst = os.Getenv(v.name); *v.dst == "" {
			return Config{}, fmt.Errorf("не задана переменная окружения %s", v.name)
		}
	}
	return cfg, nil
}

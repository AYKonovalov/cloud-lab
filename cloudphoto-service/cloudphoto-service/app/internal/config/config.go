// Package config читает настройки из переменных окружения.
package config

import (
	"fmt"
	"os"
	"strings"
)

const (
	Endpoint = "https://storage.yandexcloud.net"
	Region   = "ru-central1"
)

type Config struct {
	Port         string
	MetaBucket   string
	PhotosBucket string
	PublicBase   string // например, https://photos.pr00.itiscl.ru
	AccessKey    string
	SecretKey    string
}

func Load() (Config, error) {
	cfg := Config{Port: os.Getenv("PORT")}
	if cfg.Port == "" {
		cfg.Port = "8080" // только для локального запуска
	}

	required := []struct {
		name string
		dst  *string
	}{
		{"META_BUCKET", &cfg.MetaBucket},
		{"PHOTOS_BUCKET", &cfg.PhotosBucket},
		{"PUBLIC_BASE", &cfg.PublicBase},
		{"AWS_ACCESS_KEY_ID", &cfg.AccessKey},
		{"AWS_SECRET_ACCESS_KEY", &cfg.SecretKey},
	}
	for _, v := range required {
		if *v.dst = os.Getenv(v.name); *v.dst == "" {
			return Config{}, fmt.Errorf("не задана переменная окружения %s", v.name)
		}
	}
	cfg.PublicBase = strings.TrimRight(cfg.PublicBase, "/")
	return cfg, nil
}

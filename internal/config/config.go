package config

import (
	"log"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env string `env:"ENV" env-default:"prod"`

	HTTP          HttpConfig
	TGNotificator TGNotificatorConfig
}

type HttpConfig struct {
	ListenAddr string `env:"HTTP_LISTEN_ADDR" env-default:":8080"`
}

type TGNotificatorConfig struct {
	BotToken        string `env:"TG_BOT_TOKEN" env-required:"true"`
	ChatID          string `env:"TG_CHAT_ID" env-required:"true"`
	MessageThreadID string `env:"TG_THREAD_ID" env-required:"false"`
}

func MustLoad() *Config {
	var cfg Config

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		log.Fatalf("failed to load config from environment: %v", err)
	}

	return &cfg
}

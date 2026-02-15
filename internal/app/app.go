package app

import (
	"log/slog"

	"github.com/fishkaoff/notificator-service/internal/config"
	"github.com/fishkaoff/notificator-service/internal/httpserver"
	"github.com/fishkaoff/notificator-service/internal/services/tgnotificator"
)

type App struct {
	HttpServer *httpserver.HttpServer
}

func New(cfg *config.Config, log *slog.Logger) *App {
	ntfSvc := tgnotificator.New(cfg, log)

	server := httpserver.New(cfg.HTTP.ListenAddr, log, ntfSvc)
	return &App{
		HttpServer: server,
	} 
}

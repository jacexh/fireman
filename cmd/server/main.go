package main

import (
	"log/slog"
	"os"

	"go.uber.org/fx"

	"github.com/jacexh/fireman/internal/agent"
	"github.com/jacexh/fireman/internal/envvar"
	"github.com/jacexh/fireman/internal/marketplace"
	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/pkg/database"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
	"github.com/jacexh/fireman/internal/plugin"
	"github.com/jacexh/fireman/internal/task"
	"github.com/jacexh/fireman/internal/user"
)

func main() {
	cfgPath := "configs/default.yml"
	if p := os.Getenv("FIREMAN_CONFIG"); p != "" {
		cfgPath = p
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		slog.Error("failed to load config", slog.Any("error", err))
		os.Exit(1)
	}

	app := fx.New(
		fx.Supply(cfg),
		fx.Provide(database.NewEngine),
		fx.Provide(httpsrv.NewServer),
		user.Module,
		envvar.Module,
		plugin.Module,
		agent.Module,
		task.Module,
		marketplace.Module,
	)

	app.Run()
}

package database

import (
	"context"
	"log/slog"

	"go.uber.org/fx"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/pkg/config"

	_ "github.com/go-sql-driver/mysql"
)

func NewEngine(lc fx.Lifecycle, cfg *config.Config) (*xorm.Engine, error) {
	engine, err := xorm.NewEngine("mysql", cfg.Database.DSN)
	if err != nil {
		return nil, err
	}
	engine.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	engine.SetMaxIdleConns(cfg.Database.MaxIdleConns)

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			slog.Info("database connection established")
			return engine.PingContext(ctx)
		},
		OnStop: func(ctx context.Context) error {
			slog.Info("closing database connection")
			return engine.Close()
		},
	})

	return engine, nil
}

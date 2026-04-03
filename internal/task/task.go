package task

import (
	"go.uber.org/fx"

	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
	"github.com/jacexh/fireman/internal/task/application"
	"github.com/jacexh/fireman/internal/task/domain"
	"github.com/jacexh/fireman/internal/task/infrastructure/persistence"
	handler "github.com/jacexh/fireman/internal/task/interfaces/http"
)

var Module = fx.Module(
	"domain.task",
	fx.Provide(persistence.NewRepository),
	fx.Provide(persistence.NewMessageRepository),
	fx.Provide(persistence.NewQueryRepository),
	fx.Provide(func(
		repo domain.Repository,
		msgRepo domain.MessageRepository,
		qr application.QueryRepository,
		cfg *config.Config,
	) *application.Application {
		return application.NewApplication(repo, msgRepo, qr, cfg.Task.GetDefaultExpiry())
	}),
	fx.Provide(handler.NewHandler),
	fx.Invoke(func(h *handler.Handler, srv *httpsrv.Server, cfg *config.Config) {
		h.Register(srv.Router, httpsrv.AuthRequired(&cfg.Auth))
	}),
)

package agent

import (
	"go.uber.org/fx"

	"github.com/jacexh/fireman/internal/agent/application"
	"github.com/jacexh/fireman/internal/agent/infrastructure/persistence"
	handler "github.com/jacexh/fireman/internal/agent/interfaces/http"
	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
)

var Module = fx.Module(
	"domain.agent",
	fx.Provide(persistence.NewRepository),
	fx.Provide(persistence.NewAgentVersionRepository),
	fx.Provide(persistence.NewQueryRepository),
	fx.Provide(application.NewApplication),
	fx.Provide(handler.NewHandler),
	fx.Invoke(func(h *handler.Handler, srv *httpsrv.Server, cfg *config.Config) {
		h.Register(srv.Router, httpsrv.AuthRequired(&cfg.Auth))
	}),
)

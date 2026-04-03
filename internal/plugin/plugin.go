package plugin

import (
	"go.uber.org/fx"

	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
	"github.com/jacexh/fireman/internal/plugin/application"
	"github.com/jacexh/fireman/internal/plugin/infrastructure/persistence"
	handler "github.com/jacexh/fireman/internal/plugin/interfaces/http"
)

var Module = fx.Module(
	"domain.plugin",
	fx.Provide(persistence.NewRepository),
	fx.Provide(persistence.NewPluginVersionRepository),
	fx.Provide(persistence.NewQueryRepository),
	fx.Provide(application.NewApplication),
	fx.Provide(handler.NewHandler),
	fx.Invoke(func(h *handler.Handler, srv *httpsrv.Server, cfg *config.Config) {
		h.Register(srv.Router, httpsrv.AuthRequired(&cfg.Auth))
	}),
)

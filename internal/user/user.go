package user

import (
	"go.uber.org/fx"

	"github.com/jacexh/fireman/internal/pkg/httpsrv"
	"github.com/jacexh/fireman/internal/user/application"
	"github.com/jacexh/fireman/internal/user/infrastructure/auth"
	"github.com/jacexh/fireman/internal/user/infrastructure/persistence"
	handler "github.com/jacexh/fireman/internal/user/interfaces/http"
)

var Module = fx.Module(
	"domain.user",
	fx.Provide(persistence.NewRepository),
	fx.Provide(persistence.NewQueryRepository),
	fx.Provide(auth.NewTokenService),
	fx.Provide(application.NewApplication),
	fx.Provide(handler.NewHandler),
	fx.Invoke(func(h *handler.Handler, srv *httpsrv.Server) {
		h.Register(srv.Router)
	}),
)

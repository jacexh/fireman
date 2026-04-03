package marketplace

import (
	"go.uber.org/fx"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/marketplace/application"
	"github.com/jacexh/fireman/internal/marketplace/domain"
	"github.com/jacexh/fireman/internal/marketplace/infrastructure/persistence"
	handler "github.com/jacexh/fireman/internal/marketplace/interfaces/http"
	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
)

var Module = fx.Module(
	"domain.marketplace",
	fx.Provide(func(db *xorm.Engine) domain.Repository {
		return persistence.NewRepository(db)
	}),
	fx.Provide(func(db *xorm.Engine) application.QueryRepository {
		return persistence.NewQueryRepository(db)
	}),
	fx.Provide(func(db *xorm.Engine) application.ResourceValidator {
		return persistence.NewResourceValidator(db)
	}),
	fx.Provide(application.NewApplication),
	fx.Provide(handler.NewHandler),
	fx.Invoke(func(h *handler.Handler, srv *httpsrv.Server, cfg *config.Config) {
		h.Register(srv.Router, httpsrv.AuthRequired(&cfg.Auth))
	}),
)

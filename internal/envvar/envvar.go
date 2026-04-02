package envvar

import (
	"go.uber.org/fx"

	"github.com/jacexh/fireman/internal/envvar/application"
	"github.com/jacexh/fireman/internal/envvar/infrastructure/crypto"
	"github.com/jacexh/fireman/internal/envvar/infrastructure/persistence"
	handler "github.com/jacexh/fireman/internal/envvar/interfaces/http"
	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
)

var Module = fx.Module(
	"domain.envvar",
	fx.Provide(func(cfg *config.Config) (application.Encryptor, error) {
		return crypto.NewAESEncryptor(cfg.Encryption.Key)
	}),
	fx.Provide(persistence.NewRepository),
	fx.Provide(persistence.NewQueryRepository),
	fx.Provide(application.NewApplication),
	fx.Provide(handler.NewHandler),
	fx.Invoke(func(h *handler.Handler, srv *httpsrv.Server) {
		h.Register(srv.Router)
	}),
)

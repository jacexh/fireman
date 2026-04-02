package httpsrv

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.uber.org/fx"

	"github.com/jacexh/fireman/internal/pkg/config"
)

type Server struct {
	Router chi.Router
	cfg    *config.Config
}

func NewServer(lc fx.Lifecycle, cfg *config.Config) *Server {
	r := chi.NewRouter()
	r.Use(Logger)
	r.Use(Recovery)
	r.Use(RequestID)
	r.Use(SecurityHeaders)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		JSON(w, r, http.StatusOK, map[string]string{"status": "healthy"})
	})

	srv := &Server{Router: r, cfg: cfg}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				slog.Info("http server starting", slog.String("addr", cfg.Server.Addr))
				if err := http.ListenAndServe(cfg.Server.Addr, r); err != nil && err != http.ErrServerClosed {
					slog.Error("http server error", slog.Any("error", err))
				}
			}()
			return nil
		},
	})

	return srv
}

package task

import (
	"go.uber.org/fx"
	"k8s.io/client-go/kubernetes"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
	"github.com/jacexh/fireman/internal/pkg/k8s"
	"github.com/jacexh/fireman/internal/task/application"
	"github.com/jacexh/fireman/internal/task/domain"
	"github.com/jacexh/fireman/internal/task/infrastructure/orchestration"
	"github.com/jacexh/fireman/internal/task/infrastructure/persistence"
	httpHandler "github.com/jacexh/fireman/internal/task/interfaces/http"
	wsHandler "github.com/jacexh/fireman/internal/task/interfaces/ws"
)

var Module = fx.Module(
	"domain.task",
	// Persistence
	fx.Provide(persistence.NewRepository),
	fx.Provide(persistence.NewMessageRepository),
	fx.Provide(persistence.NewQueryRepository),

	// K8s client
	fx.Provide(func(cfg *config.Config) (kubernetes.Interface, error) {
		return k8s.NewClientset(&cfg.Kubernetes)
	}),

	// K8s managers
	fx.Provide(func(client kubernetes.Interface, cfg *config.Config) *k8s.PodManager {
		return k8s.NewPodManager(client, cfg.Kubernetes.Namespace, cfg.Kubernetes.RunnerImage, cfg.Kubernetes.GRPCPort)
	}),
	fx.Provide(func(client kubernetes.Interface, cfg *config.Config) *k8s.PVCManager {
		return k8s.NewPVCManager(client, cfg.Kubernetes.Namespace, cfg.Kubernetes.StorageClass, cfg.Kubernetes.StorageSize)
	}),

	// Orchestrator + bootstrap fetcher
	fx.Provide(func(podMgr *k8s.PodManager, pvcMgr *k8s.PVCManager, cfg *config.Config) application.Orchestrator {
		return orchestration.NewK8sOrchestrator(podMgr, pvcMgr, cfg.Kubernetes.GRPCPort)
	}),
	fx.Provide(func(db *xorm.Engine, cfg *config.Config) application.BootstrapFetcher {
		return orchestration.NewBootstrapFetcher(db, cfg.Encryption.Key)
	}),

	// Application
	fx.Provide(func(
		repo domain.Repository,
		msgRepo domain.MessageRepository,
		qr application.QueryRepository,
		cfg *config.Config,
		orch application.Orchestrator,
		bootstrap application.BootstrapFetcher,
	) *application.Application {
		return application.NewApplication(repo, msgRepo, qr, cfg.Task.GetDefaultExpiry(), orch, bootstrap)
	}),

	// HTTP handler
	fx.Provide(httpHandler.NewHandler),
	fx.Invoke(func(h *httpHandler.Handler, srv *httpsrv.Server, cfg *config.Config) {
		h.Register(srv.Router, httpsrv.AuthRequired(&cfg.Auth))
	}),

	// WebSocket handler
	fx.Provide(func(
		app *application.Application,
		orch application.Orchestrator,
		bootstrap application.BootstrapFetcher,
		msgRepo domain.MessageRepository,
	) *wsHandler.Handler {
		return wsHandler.NewHandler(app, orch, bootstrap, msgRepo)
	}),
	fx.Invoke(func(h *wsHandler.Handler, srv *httpsrv.Server, cfg *config.Config) {
		h.Register(srv.Router, httpsrv.AuthRequired(&cfg.Auth))
	}),
)

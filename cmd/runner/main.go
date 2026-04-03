package main

import (
	"log/slog"
	"net"
	"os"

	"google.golang.org/grpc"

	pb "github.com/jacexh/fireman/api/runnerpb"
	"github.com/jacexh/fireman/internal/runner/service"
)

func main() {
	addr := envOrDefault("RUNNER_GRPC_ADDR", ":50051")
	ccBinary := envOrDefault("RUNNER_CC_BINARY", "claude")
	workDir := envOrDefault("RUNNER_WORK_DIR", "/workspace")
	pluginsDir := envOrDefault("RUNNER_PLUGINS_DIR", "/plugins")

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		slog.Error("failed to listen", slog.Any("error", err))
		os.Exit(1)
	}

	srv := grpc.NewServer()
	runnerSvc := service.NewRunnerService(ccBinary, workDir, pluginsDir)
	pb.RegisterRunnerServiceServer(srv, runnerSvc)

	slog.Info("runner starting", slog.String("addr", addr))
	if err := srv.Serve(lis); err != nil {
		slog.Error("grpc server error", slog.Any("error", err))
		os.Exit(1)
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

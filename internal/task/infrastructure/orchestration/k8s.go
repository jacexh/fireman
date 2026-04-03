package orchestration

import (
	"context"
	"fmt"
	"time"

	"github.com/jacexh/fireman/internal/pkg/k8s"
	"github.com/jacexh/fireman/internal/task/application"
)

var _ application.Orchestrator = (*k8sOrchestrator)(nil)

type k8sOrchestrator struct {
	podMgr   *k8s.PodManager
	pvcMgr   *k8s.PVCManager
	grpcPort int32
}

func NewK8sOrchestrator(podMgr *k8s.PodManager, pvcMgr *k8s.PVCManager, grpcPort int32) application.Orchestrator {
	return &k8sOrchestrator{podMgr: podMgr, pvcMgr: pvcMgr, grpcPort: grpcPort}
}

func (o *k8sOrchestrator) Provision(ctx context.Context, taskID string, envVars map[string]string) (string, string, error) {
	pvcName, err := o.pvcMgr.Create(ctx, taskID)
	if err != nil {
		return "", "", fmt.Errorf("create pvc: %w", err)
	}

	podName, err := o.podMgr.Create(ctx, &k8s.PodSpec{
		TaskID:  taskID,
		PVCName: pvcName,
		EnvVars: envVars,
	})
	if err != nil {
		o.pvcMgr.Delete(ctx, taskID)
		return "", "", fmt.Errorf("create pod: %w", err)
	}

	if _, err := o.podMgr.WaitReady(ctx, podName, 2*time.Minute); err != nil {
		o.podMgr.Delete(ctx, taskID)
		o.pvcMgr.Delete(ctx, taskID)
		return "", "", fmt.Errorf("wait pod ready: %w", err)
	}

	return podName, pvcName, nil
}

func (o *k8sOrchestrator) Deprovision(ctx context.Context, taskID string) error {
	return o.podMgr.Delete(ctx, taskID)
}

func (o *k8sOrchestrator) Reprovision(ctx context.Context, taskID, volumeName string, envVars map[string]string) (string, error) {
	podName, err := o.podMgr.Create(ctx, &k8s.PodSpec{
		TaskID:  taskID,
		PVCName: volumeName,
		EnvVars: envVars,
	})
	if err != nil {
		return "", fmt.Errorf("create pod: %w", err)
	}

	if _, err := o.podMgr.WaitReady(ctx, podName, 2*time.Minute); err != nil {
		o.podMgr.Delete(ctx, taskID)
		return "", fmt.Errorf("wait pod ready: %w", err)
	}

	return podName, nil
}

func (o *k8sOrchestrator) Cleanup(ctx context.Context, taskID string) error {
	o.podMgr.Delete(ctx, taskID)
	return o.pvcMgr.Delete(ctx, taskID)
}

func (o *k8sOrchestrator) GetRunnerAddr(ctx context.Context, podName string) (string, error) {
	ip, err := o.podMgr.GetIP(ctx, podName)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s:%d", ip, o.grpcPort), nil
}

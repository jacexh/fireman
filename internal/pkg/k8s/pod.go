package k8s

import (
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/kubernetes"
)

type PodManager struct {
	client    kubernetes.Interface
	namespace string
	image     string
	grpcPort  int32
}

func NewPodManager(client kubernetes.Interface, namespace, image string, grpcPort int32) *PodManager {
	return &PodManager{
		client:    client,
		namespace: namespace,
		image:     image,
		grpcPort:  grpcPort,
	}
}

type PodSpec struct {
	TaskID  string
	PVCName string
	EnvVars map[string]string
}

func (m *PodManager) Create(ctx context.Context, spec *PodSpec) (string, error) {
	name := fmt.Sprintf("fireman-runner-%s", spec.TaskID)

	envVars := make([]corev1.EnvVar, 0, len(spec.EnvVars)+4)
	envVars = append(envVars,
		corev1.EnvVar{Name: "RUNNER_GRPC_ADDR", Value: fmt.Sprintf(":%d", m.grpcPort)},
		corev1.EnvVar{Name: "RUNNER_WORK_DIR", Value: "/workspace"},
		corev1.EnvVar{Name: "RUNNER_PLUGINS_DIR", Value: "/plugins"},
		corev1.EnvVar{Name: "RUNNER_TASK_ID", Value: spec.TaskID},
	)
	for k, v := range spec.EnvVars {
		envVars = append(envVars, corev1.EnvVar{Name: k, Value: v})
	}

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: m.namespace,
			Labels: map[string]string{
				"app":     "fireman",
				"role":    "runner",
				"task-id": spec.TaskID,
			},
		},
		Spec: corev1.PodSpec{
			RestartPolicy: corev1.RestartPolicyNever,
			Containers: []corev1.Container{
				{
					Name:  "runner",
					Image: m.image,
					Env:   envVars,
					Ports: []corev1.ContainerPort{
						{Name: "grpc", ContainerPort: m.grpcPort, Protocol: corev1.ProtocolTCP},
					},
					VolumeMounts: []corev1.VolumeMount{
						{Name: "workspace", MountPath: "/workspace"},
						{Name: "plugins", MountPath: "/plugins"},
					},
				},
			},
			Volumes: []corev1.Volume{
				{
					Name: "workspace",
					VolumeSource: corev1.VolumeSource{
						PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
							ClaimName: spec.PVCName,
						},
					},
				},
				{
					Name: "plugins",
					VolumeSource: corev1.VolumeSource{
						EmptyDir: &corev1.EmptyDirVolumeSource{},
					},
				},
			},
		},
	}

	created, err := m.client.CoreV1().Pods(m.namespace).Create(ctx, pod, metav1.CreateOptions{})
	if err != nil {
		return "", fmt.Errorf("create pod: %w", err)
	}
	return created.Name, nil
}

func (m *PodManager) WaitReady(ctx context.Context, podName string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	watcher, err := m.client.CoreV1().Pods(m.namespace).Watch(ctx, metav1.ListOptions{
		FieldSelector: fmt.Sprintf("metadata.name=%s", podName),
	})
	if err != nil {
		return "", fmt.Errorf("watch pod: %w", err)
	}
	defer watcher.Stop()

	for event := range watcher.ResultChan() {
		if event.Type == watch.Error {
			return "", fmt.Errorf("watch error")
		}
		pod, ok := event.Object.(*corev1.Pod)
		if !ok {
			continue
		}
		if isPodReady(pod) {
			return pod.Status.PodIP, nil
		}
		if pod.Status.Phase == corev1.PodFailed || pod.Status.Phase == corev1.PodSucceeded {
			return "", fmt.Errorf("pod terminated with phase %s", pod.Status.Phase)
		}
	}
	return "", fmt.Errorf("timeout waiting for pod %s to be ready", podName)
}

func (m *PodManager) Delete(ctx context.Context, taskID string) error {
	name := fmt.Sprintf("fireman-runner-%s", taskID)
	return m.client.CoreV1().Pods(m.namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

func (m *PodManager) GetIP(ctx context.Context, podName string) (string, error) {
	pod, err := m.client.CoreV1().Pods(m.namespace).Get(ctx, podName, metav1.GetOptions{})
	if err != nil {
		return "", err
	}
	if pod.Status.PodIP == "" {
		return "", fmt.Errorf("pod %s has no IP", podName)
	}
	return pod.Status.PodIP, nil
}

func isPodReady(pod *corev1.Pod) bool {
	for _, cond := range pod.Status.Conditions {
		if cond.Type == corev1.PodReady && cond.Status == corev1.ConditionTrue {
			return true
		}
	}
	return false
}

package k8s

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

type PVCManager struct {
	client       kubernetes.Interface
	namespace    string
	storageClass string
	storageSize  string
}

func NewPVCManager(client kubernetes.Interface, namespace, storageClass, storageSize string) *PVCManager {
	return &PVCManager{
		client:       client,
		namespace:    namespace,
		storageClass: storageClass,
		storageSize:  storageSize,
	}
}

func (m *PVCManager) Create(ctx context.Context, taskID string) (string, error) {
	name := fmt.Sprintf("fireman-task-%s", taskID)

	pvc := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: m.namespace,
			Labels: map[string]string{
				"app":     "fireman",
				"task-id": taskID,
			},
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceStorage: resource.MustParse(m.storageSize),
				},
			},
		},
	}

	if m.storageClass != "" {
		pvc.Spec.StorageClassName = &m.storageClass
	}

	created, err := m.client.CoreV1().PersistentVolumeClaims(m.namespace).Create(ctx, pvc, metav1.CreateOptions{})
	if err != nil {
		return "", fmt.Errorf("create pvc: %w", err)
	}
	return created.Name, nil
}

func (m *PVCManager) Delete(ctx context.Context, taskID string) error {
	name := fmt.Sprintf("fireman-task-%s", taskID)
	return m.client.CoreV1().PersistentVolumeClaims(m.namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

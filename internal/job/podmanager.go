package job

import (
	"context"
	"fmt"
	"io"
	"time"

	"go.uber.org/zap"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/liqcui/cogninexus/pkg/errors"
	"github.com/liqcui/cogninexus/pkg/k8s"
	"github.com/liqcui/cogninexus/pkg/logger"
)

// PodManager handles Kubernetes Pod operations for jobs
type PodManager struct {
	k8sClient *k8s.Client
	logger    *zap.Logger
}

// NewPodManager creates a new pod manager
func NewPodManager(k8sClient *k8s.Client) *PodManager {
	return &PodManager{
		k8sClient: k8sClient,
		logger:    logger.Get().With(zap.String("component", "pod-manager")),
	}
}

// CreatePodForJob creates a Kubernetes Pod for a job
func (pm *PodManager) CreatePodForJob(ctx context.Context, job *Job) (*corev1.Pod, error) {
	podName := fmt.Sprintf("%s-%s", job.Name, job.ID[:8])

	// Build container spec
	container := corev1.Container{
		Name:    "job-container",
		Image:   job.Image,
		Command: job.Command,
		Args:    job.Args,
		Resources: corev1.ResourceRequirements{
			Requests: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse(fmt.Sprintf("%d", job.CPUCores)),
				corev1.ResourceMemory: resource.MustParse(fmt.Sprintf("%dGi", job.MemoryGB)),
			},
			Limits: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse(fmt.Sprintf("%d", job.CPUCores)),
				corev1.ResourceMemory: resource.MustParse(fmt.Sprintf("%dGi", job.MemoryGB)),
			},
		},
		ImagePullPolicy: corev1.PullIfNotPresent,
	}

	// Add GPU resources if requested
	if job.GPUCount > 0 {
		container.Resources.Requests["nvidia.com/gpu"] = resource.MustParse(fmt.Sprintf("%d", job.GPUCount))
		container.Resources.Limits["nvidia.com/gpu"] = resource.MustParse(fmt.Sprintf("%d", job.GPUCount))
	}

	// Add environment variables
	if job.Env != nil {
		for key, value := range job.Env {
			container.Env = append(container.Env, corev1.EnvVar{
				Name:  key,
				Value: value,
			})
		}
	}

	// Add volume mounts
	volumes := []corev1.Volume{}
	for _, vm := range job.Volumes {
		container.VolumeMounts = append(container.VolumeMounts, corev1.VolumeMount{
			Name:      vm.Name,
			MountPath: vm.MountPath,
			ReadOnly:  vm.ReadOnly,
		})

		// Create corresponding volume
		if vm.PVCName != "" {
			volumes = append(volumes, corev1.Volume{
				Name: vm.Name,
				VolumeSource: corev1.VolumeSource{
					PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
						ClaimName: vm.PVCName,
					},
				},
			})
		} else if vm.HostPath != "" {
			volumes = append(volumes, corev1.Volume{
				Name: vm.Name,
				VolumeSource: corev1.VolumeSource{
					HostPath: &corev1.HostPathVolumeSource{
						Path: vm.HostPath,
					},
				},
			})
		}
	}

	// Build Pod spec
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      podName,
			Namespace: job.Namespace,
			Labels: map[string]string{
				"app":       "cogninexus-job",
				"job-id":    job.ID,
				"job-name":  job.Name,
				"job-type":  string(job.Type),
				"tenant-id": job.TenantID,
				"user-id":   job.UserID,
			},
			Annotations: map[string]string{
				"cogninexus.io/job-id":   job.ID,
				"cogninexus.io/tenant":   job.TenantID,
				"cogninexus.io/priority": fmt.Sprintf("%d", job.Priority),
			},
		},
		Spec: corev1.PodSpec{
			Containers:    []corev1.Container{container},
			RestartPolicy: corev1.RestartPolicyNever,
			Volumes:       volumes,
		},
	}

	// Set priority class if applicable
	if job.Priority > 50 {
		pod.Spec.PriorityClassName = "high-priority"
	}

	// Create pod in Kubernetes
	createdPod, err := pm.k8sClient.CreatePod(ctx, job.Namespace, pod)
	if err != nil {
		pm.logger.Error("Failed to create pod",
			zap.String("job_id", job.ID),
			zap.String("pod_name", podName),
			zap.Error(err),
		)
		return nil, errors.Wrap(errors.ErrCodeInternal, "failed to create pod", err)
	}

	pm.logger.Info("Pod created for job",
		zap.String("job_id", job.ID),
		zap.String("pod_name", createdPod.Name),
		zap.String("namespace", createdPod.Namespace),
	)

	return createdPod, nil
}

// DeletePod deletes a Kubernetes Pod
func (pm *PodManager) DeletePod(ctx context.Context, namespace, podName string) error {
	if err := pm.k8sClient.DeletePod(ctx, namespace, podName); err != nil {
		pm.logger.Error("Failed to delete pod",
			zap.String("pod_name", podName),
			zap.String("namespace", namespace),
			zap.Error(err),
		)
		return err
	}

	pm.logger.Info("Pod deleted",
		zap.String("pod_name", podName),
		zap.String("namespace", namespace),
	)
	return nil
}

// GetPodStatus retrieves the status of a pod
func (pm *PodManager) GetPodStatus(ctx context.Context, namespace, podName string) (*corev1.PodStatus, error) {
	pod, err := pm.k8sClient.GetPod(ctx, namespace, podName)
	if err != nil {
		return nil, err
	}

	return &pod.Status, nil
}

// GetPodLogs retrieves logs from a pod
func (pm *PodManager) GetPodLogs(ctx context.Context, namespace, podName string, tailLines int) (string, error) {
	podLogOpts := &corev1.PodLogOptions{}
	if tailLines > 0 {
		lines := int64(tailLines)
		podLogOpts.TailLines = &lines
	}

	req := pm.k8sClient.Clientset.CoreV1().Pods(namespace).GetLogs(podName, podLogOpts)

	podLogs, err := req.Stream(ctx)
	if err != nil {
		pm.logger.Error("Failed to get pod logs",
			zap.String("pod_name", podName),
			zap.String("namespace", namespace),
			zap.Error(err),
		)
		return "", errors.Wrap(errors.ErrCodeInternal, "failed to get pod logs", err)
	}
	defer podLogs.Close()

	logs, err := io.ReadAll(podLogs)
	if err != nil {
		return "", errors.Wrap(errors.ErrCodeInternal, "failed to read pod logs", err)
	}

	return string(logs), nil
}

// WatchPodStatus watches for pod status changes
func (pm *PodManager) WatchPodStatus(ctx context.Context, namespace string, jobID string, statusChan chan<- JobStatus) {
	// Get pod with label selector
	labelSelector := fmt.Sprintf("job-id=%s", jobID)

	// This is a simplified version - in production, you'd use a proper watch
	// For now, we'll poll the pod status
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			pods, err := pm.k8sClient.GetPods(ctx, namespace, labelSelector)
			if err != nil {
				pm.logger.Error("Failed to get pods", zap.Error(err))
				continue
			}

			if len(pods.Items) == 0 {
				continue
			}

			pod := &pods.Items[0]

			// Map pod phase to job status
			var jobStatus JobStatus
			switch pod.Status.Phase {
			case corev1.PodPending:
				jobStatus = JobStatusScheduled
			case corev1.PodRunning:
				jobStatus = JobStatusRunning
			case corev1.PodSucceeded:
				jobStatus = JobStatusSucceeded
			case corev1.PodFailed:
				jobStatus = JobStatusFailed
			default:
				continue
			}

			select {
			case statusChan <- jobStatus:
			case <-ctx.Done():
				return
			}

		case <-ctx.Done():
			return
		}
	}
}

// CreateNotebookPod creates a Jupyter notebook pod
func (pm *PodManager) CreateNotebookPod(ctx context.Context, job *Job, config *NotebookConfig) (*corev1.Pod, error) {
	podName := fmt.Sprintf("notebook-%s", job.ID[:8])

	// Jupyter notebook command
	command := []string{"jupyter", "lab"}
	args := []string{
		"--ip=0.0.0.0",
		"--port=" + fmt.Sprintf("%d", config.Port),
		"--no-browser",
		"--allow-root=" + fmt.Sprintf("%t", config.AllowRoot),
	}

	if config.NotebookDir != "" {
		args = append(args, "--notebook-dir="+config.NotebookDir)
	}
	if config.Token != "" {
		args = append(args, "--NotebookApp.token="+config.Token)
	}

	container := corev1.Container{
		Name:    "notebook",
		Image:   job.Image,
		Command: command,
		Args:    args,
		Ports: []corev1.ContainerPort{
			{
				Name:          "http",
				ContainerPort: int32(config.Port),
				Protocol:      corev1.ProtocolTCP,
			},
		},
		Resources: corev1.ResourceRequirements{
			Requests: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse(fmt.Sprintf("%d", job.CPUCores)),
				corev1.ResourceMemory: resource.MustParse(fmt.Sprintf("%dGi", job.MemoryGB)),
			},
			Limits: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse(fmt.Sprintf("%d", job.CPUCores)),
				corev1.ResourceMemory: resource.MustParse(fmt.Sprintf("%dGi", job.MemoryGB)),
			},
		},
	}

	if job.GPUCount > 0 {
		container.Resources.Requests["nvidia.com/gpu"] = resource.MustParse(fmt.Sprintf("%d", job.GPUCount))
		container.Resources.Limits["nvidia.com/gpu"] = resource.MustParse(fmt.Sprintf("%d", job.GPUCount))
	}

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      podName,
			Namespace: job.Namespace,
			Labels: map[string]string{
				"app":      "cogninexus-notebook",
				"job-id":   job.ID,
				"job-type": string(job.Type),
			},
		},
		Spec: corev1.PodSpec{
			Containers:    []corev1.Container{container},
			RestartPolicy: corev1.RestartPolicyNever,
		},
	}

	createdPod, err := pm.k8sClient.CreatePod(ctx, job.Namespace, pod)
	if err != nil {
		return nil, errors.Wrap(errors.ErrCodeInternal, "failed to create notebook pod", err)
	}

	pm.logger.Info("Notebook pod created",
		zap.String("job_id", job.ID),
		zap.String("pod_name", createdPod.Name),
	)

	return createdPod, nil
}

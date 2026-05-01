package k8s

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"

	"go.uber.org/zap"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// Config holds Kubernetes client configuration
type Config struct {
	InCluster  bool
	Kubeconfig string
	Namespace  string
}

// Client wraps the Kubernetes clientset
type Client struct {
	Clientset     *kubernetes.Clientset
	DynamicClient dynamic.Interface
	Config        *rest.Config
	Namespace     string
	logger        *zap.Logger
	mu            sync.RWMutex
}

var (
	globalClient *Client
	once         sync.Once
)

// NewClient creates a new Kubernetes client
func NewClient(cfg Config) (*Client, error) {
	var config *rest.Config
	var err error

	if cfg.InCluster {
		// In-cluster configuration
		config, err = rest.InClusterConfig()
		if err != nil {
			return nil, fmt.Errorf("failed to get in-cluster config: %w", err)
		}
	} else {
		// Out-of-cluster configuration
		kubeconfigPath := cfg.Kubeconfig
		if kubeconfigPath == "" {
			if home := homedir.HomeDir(); home != "" {
				kubeconfigPath = filepath.Join(home, ".kube", "config")
			}
		}

		config, err = clientcmd.BuildConfigFromFlags("", kubeconfigPath)
		if err != nil {
			return nil, fmt.Errorf("failed to build config from kubeconfig: %w", err)
		}
	}

	// Create clientset
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create kubernetes clientset: %w", err)
	}

	// Create dynamic client
	dynamicClient, err := dynamic.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create dynamic client: %w", err)
	}

	namespace := cfg.Namespace
	if namespace == "" {
		namespace = "default"
	}

	client := &Client{
		Clientset:     clientset,
		DynamicClient: dynamicClient,
		Config:        config,
		Namespace:     namespace,
		logger:        logger.Get().With(zap.String("component", "k8s-client")),
	}

	// Verify connection
	if err := client.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect to kubernetes cluster: %w", err)
	}

	client.logger.Info("Kubernetes client initialized",
		zap.String("namespace", namespace),
		zap.Bool("in_cluster", cfg.InCluster),
	)

	return client, nil
}

// InitGlobalClient initializes the global Kubernetes client
func InitGlobalClient(cfg Config) error {
	var err error
	once.Do(func() {
		globalClient, err = NewClient(cfg)
	})
	return err
}

// GetGlobalClient returns the global Kubernetes client
func GetGlobalClient() *Client {
	return globalClient
}

// Ping verifies the connection to the Kubernetes cluster
func (c *Client) Ping() error {
	ctx := context.Background()
	_, err := c.Clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{Limit: 1})
	if err != nil {
		return fmt.Errorf("failed to list namespaces: %w", err)
	}
	return nil
}

// GetNodes returns all nodes in the cluster
func (c *Client) GetNodes(ctx context.Context) (*corev1.NodeList, error) {
	nodes, err := c.Clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		c.logger.Error("Failed to get nodes", zap.Error(err))
		return nil, err
	}
	return nodes, nil
}

// GetNode returns a specific node
func (c *Client) GetNode(ctx context.Context, name string) (*corev1.Node, error) {
	node, err := c.Clientset.CoreV1().Nodes().Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		c.logger.Error("Failed to get node", zap.String("node", name), zap.Error(err))
		return nil, err
	}
	return node, nil
}

// GetGPUNodes returns nodes with GPU resources
func (c *Client) GetGPUNodes(ctx context.Context) ([]*corev1.Node, error) {
	nodes, err := c.GetNodes(ctx)
	if err != nil {
		return nil, err
	}

	var gpuNodes []*corev1.Node
	for i := range nodes.Items {
		node := &nodes.Items[i]
		// Check for nvidia.com/gpu resource
		if _, hasGPU := node.Status.Capacity["nvidia.com/gpu"]; hasGPU {
			gpuNodes = append(gpuNodes, node)
		}
	}

	c.logger.Info("Found GPU nodes",
		zap.Int("total_nodes", len(nodes.Items)),
		zap.Int("gpu_nodes", len(gpuNodes)),
	)

	return gpuNodes, nil
}

// GetPods returns pods in the specified namespace
func (c *Client) GetPods(ctx context.Context, namespace string, labelSelector string) (*corev1.PodList, error) {
	if namespace == "" {
		namespace = c.Namespace
	}

	opts := metav1.ListOptions{}
	if labelSelector != "" {
		opts.LabelSelector = labelSelector
	}

	pods, err := c.Clientset.CoreV1().Pods(namespace).List(ctx, opts)
	if err != nil {
		c.logger.Error("Failed to get pods",
			zap.String("namespace", namespace),
			zap.String("selector", labelSelector),
			zap.Error(err),
		)
		return nil, err
	}

	return pods, nil
}

// GetPod returns a specific pod
func (c *Client) GetPod(ctx context.Context, namespace, name string) (*corev1.Pod, error) {
	if namespace == "" {
		namespace = c.Namespace
	}

	pod, err := c.Clientset.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		c.logger.Error("Failed to get pod",
			zap.String("namespace", namespace),
			zap.String("pod", name),
			zap.Error(err),
		)
		return nil, err
	}

	return pod, nil
}

// CreatePod creates a new pod
func (c *Client) CreatePod(ctx context.Context, namespace string, pod *corev1.Pod) (*corev1.Pod, error) {
	if namespace == "" {
		namespace = c.Namespace
	}

	createdPod, err := c.Clientset.CoreV1().Pods(namespace).Create(ctx, pod, metav1.CreateOptions{})
	if err != nil {
		c.logger.Error("Failed to create pod",
			zap.String("namespace", namespace),
			zap.String("pod", pod.Name),
			zap.Error(err),
		)
		return nil, err
	}

	c.logger.Info("Pod created",
		zap.String("namespace", namespace),
		zap.String("pod", createdPod.Name),
	)

	return createdPod, nil
}

// DeletePod deletes a pod
func (c *Client) DeletePod(ctx context.Context, namespace, name string) error {
	if namespace == "" {
		namespace = c.Namespace
	}

	err := c.Clientset.CoreV1().Pods(namespace).Delete(ctx, name, metav1.DeleteOptions{})
	if err != nil {
		c.logger.Error("Failed to delete pod",
			zap.String("namespace", namespace),
			zap.String("pod", name),
			zap.Error(err),
		)
		return err
	}

	c.logger.Info("Pod deleted",
		zap.String("namespace", namespace),
		zap.String("pod", name),
	)

	return nil
}

// WatchNodes watches for node changes
func (c *Client) WatchNodes(ctx context.Context) error {
	watcher, err := c.Clientset.CoreV1().Nodes().Watch(ctx, metav1.ListOptions{})
	if err != nil {
		return fmt.Errorf("failed to watch nodes: %w", err)
	}
	defer watcher.Stop()

	c.logger.Info("Watching for node changes")

	for {
		select {
		case event, ok := <-watcher.ResultChan():
			if !ok {
				c.logger.Warn("Node watch channel closed")
				return nil
			}

			node, ok := event.Object.(*corev1.Node)
			if !ok {
				c.logger.Warn("Unexpected object type in watch event")
				continue
			}

			c.logger.Info("Node event",
				zap.String("type", string(event.Type)),
				zap.String("node", node.Name),
			)

		case <-ctx.Done():
			c.logger.Info("Stopping node watch")
			return ctx.Err()
		}
	}
}

// GetNamespace returns a namespace
func (c *Client) GetNamespace(ctx context.Context, name string) (*corev1.Namespace, error) {
	ns, err := c.Clientset.CoreV1().Namespaces().Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		c.logger.Error("Failed to get namespace", zap.String("namespace", name), zap.Error(err))
		return nil, err
	}
	return ns, nil
}

// CreateNamespace creates a new namespace
func (c *Client) CreateNamespace(ctx context.Context, name string, labels map[string]string) (*corev1.Namespace, error) {
	ns := &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name:   name,
			Labels: labels,
		},
	}

	createdNs, err := c.Clientset.CoreV1().Namespaces().Create(ctx, ns, metav1.CreateOptions{})
	if err != nil {
		c.logger.Error("Failed to create namespace", zap.String("namespace", name), zap.Error(err))
		return nil, err
	}

	c.logger.Info("Namespace created", zap.String("namespace", name))
	return createdNs, nil
}

// DeleteNamespace deletes a namespace
func (c *Client) DeleteNamespace(ctx context.Context, name string) error {
	err := c.Clientset.CoreV1().Namespaces().Delete(ctx, name, metav1.DeleteOptions{})
	if err != nil {
		c.logger.Error("Failed to delete namespace", zap.String("namespace", name), zap.Error(err))
		return err
	}

	c.logger.Info("Namespace deleted", zap.String("namespace", name))
	return nil
}

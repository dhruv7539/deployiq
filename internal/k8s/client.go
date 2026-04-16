package k8s

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

// Client defines the interface for interacting with Kubernetes.
type Client interface {
	GetDeployment(ctx context.Context, name, namespace string) (*appsv1.Deployment, error)
	ListDeployments(ctx context.Context, namespace string) ([]appsv1.Deployment, error)
	GetPodLogs(ctx context.Context, podName, namespace string, lines int64) (string, error)
	GetPodsForDeployment(ctx context.Context, deploymentName, namespace string) ([]corev1.Pod, error)
	GetEvents(ctx context.Context, namespace string) ([]corev1.Event, error)
	GetNodeMetrics(ctx context.Context) ([]NodeMetrics, error)
}

// NodeMetrics holds basic node resource info.
type NodeMetrics struct {
	Name   string
	CPU    string
	Memory string
}

// k8sClient is the real implementation using client-go.
type k8sClient struct {
	clientset kubernetes.Interface
	logger    *slog.Logger
}

// New creates a new K8s client. Uses in-cluster config if available, else kubeconfig.
func New(kubeconfig string, inCluster bool) (Client, error) {
	var (
		config *rest.Config
		err    error
	)

	if inCluster {
		config, err = rest.InClusterConfig()
		if err != nil {
			return nil, fmt.Errorf("k8s.New: in-cluster config: %w", err)
		}
	} else {
		if kubeconfig == "" {
			if home := homedir.HomeDir(); home != "" {
				kubeconfig = filepath.Join(home, ".kube", "config")
			}
		}
		config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
		if err != nil {
			return nil, fmt.Errorf("k8s.New: build config from flags: %w", err)
		}
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("k8s.New: create clientset: %w", err)
	}

	return &k8sClient{
		clientset: clientset,
		logger:    slog.Default(),
	}, nil
}

// NewWithClientset creates a k8sClient with an existing clientset (for testing).
func NewWithClientset(clientset kubernetes.Interface) Client {
	return &k8sClient{
		clientset: clientset,
		logger:    slog.Default(),
	}
}

func (c *k8sClient) GetDeployment(ctx context.Context, name, namespace string) (*appsv1.Deployment, error) {
	dep, err := c.clientset.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("k8s.GetDeployment: %w", err)
	}
	return dep, nil
}

func (c *k8sClient) ListDeployments(ctx context.Context, namespace string) ([]appsv1.Deployment, error) {
	list, err := c.clientset.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("k8s.ListDeployments: %w", err)
	}
	return list.Items, nil
}

func (c *k8sClient) GetPodsForDeployment(ctx context.Context, deploymentName, namespace string) ([]corev1.Pod, error) {
	// Get deployment to find label selector
	dep, err := c.GetDeployment(ctx, deploymentName, namespace)
	if err != nil {
		return nil, fmt.Errorf("k8s.GetPodsForDeployment: %w", err)
	}

	selector := metav1.FormatLabelSelector(dep.Spec.Selector)
	pods, err := c.clientset.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{
		LabelSelector: selector,
	})
	if err != nil {
		return nil, fmt.Errorf("k8s.GetPodsForDeployment: list pods: %w", err)
	}
	return pods.Items, nil
}

func (c *k8sClient) GetPodLogs(ctx context.Context, podName, namespace string, lines int64) (string, error) {
	req := c.clientset.CoreV1().Pods(namespace).GetLogs(podName, &corev1.PodLogOptions{
		TailLines: &lines,
	})

	stream, err := req.Stream(ctx)
	if err != nil {
		return "", fmt.Errorf("k8s.GetPodLogs: open stream: %w", err)
	}
	defer stream.Close()

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, stream); err != nil {
		return "", fmt.Errorf("k8s.GetPodLogs: read stream: %w", err)
	}
	return buf.String(), nil
}

func (c *k8sClient) GetEvents(ctx context.Context, namespace string) ([]corev1.Event, error) {
	events, err := c.clientset.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("k8s.GetEvents: %w", err)
	}
	return events.Items, nil
}

func (c *k8sClient) GetNodeMetrics(_ context.Context) ([]NodeMetrics, error) {
	// TODO: implement with metrics-server API or node_exporter
	return []NodeMetrics{}, nil
}

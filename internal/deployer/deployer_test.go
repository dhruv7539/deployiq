package deployer

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/dhruv7539/deployiq/internal/k8s"
)

func TestHealthChecker_HealthyDeployment(t *testing.T) {
	fakeClient := fake.NewSimpleClientset()

	replicas := int32(2)
	dep := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "api-server", Namespace: "default"},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{"app": "api-server"},
			},
		},
		Status: appsv1.DeploymentStatus{
			AvailableReplicas: 2,
			Conditions: []appsv1.DeploymentCondition{
				{Type: "Available", Status: "True"},
			},
		},
	}
	fakeClient.AppsV1().Deployments("default").Create(context.Background(), dep, metav1.CreateOptions{})

	client := k8s.NewWithClientset(fakeClient)
	checker := NewHealthChecker(client)

	result, err := checker.Check(context.Background(), HealthCheckOptions{
		DeploymentName: "api-server",
		Namespace:      "default",
		Timeout:        10 * time.Second,
		PollInterval:   100 * time.Millisecond,
		MinAvailable:   2,
		MaxRestarts:    3,
	})
	require.NoError(t, err)
	assert.True(t, result.Healthy)
}

func TestHealthChecker_CrashLoopDetection(t *testing.T) {
	fakeClient := fake.NewSimpleClientset()

	replicas := int32(1)
	dep := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "crashing-app", Namespace: "default"},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{"app": "crashing-app"},
			},
		},
		Status: appsv1.DeploymentStatus{AvailableReplicas: 0},
	}
	fakeClient.AppsV1().Deployments("default").Create(context.Background(), dep, metav1.CreateOptions{})

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "crashing-app-abc123",
			Namespace: "default",
			Labels:    map[string]string{"app": "crashing-app"},
		},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{
					RestartCount: 10,
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"},
					},
				},
			},
		},
	}
	fakeClient.CoreV1().Pods("default").Create(context.Background(), pod, metav1.CreateOptions{})

	client := k8s.NewWithClientset(fakeClient)
	checker := NewHealthChecker(client)

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	result, err := checker.Check(ctx, HealthCheckOptions{
		DeploymentName: "crashing-app",
		Namespace:      "default",
		Timeout:        300 * time.Millisecond,
		PollInterval:   50 * time.Millisecond,
		MinAvailable:   1,
		MaxRestarts:    3,
	})
	require.NoError(t, err)
	assert.False(t, result.Healthy)
}

func TestHealthChecker_Timeout(t *testing.T) {
	fakeClient := fake.NewSimpleClientset()

	replicas := int32(3)
	dep := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "slow-deploy", Namespace: "default"},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "slow"}},
		},
		Status: appsv1.DeploymentStatus{AvailableReplicas: 1},
	}
	fakeClient.AppsV1().Deployments("default").Create(context.Background(), dep, metav1.CreateOptions{})

	client := k8s.NewWithClientset(fakeClient)
	checker := NewHealthChecker(client)

	result, err := checker.Check(context.Background(), HealthCheckOptions{
		DeploymentName: "slow-deploy",
		Namespace:      "default",
		Timeout:        200 * time.Millisecond,
		PollInterval:   50 * time.Millisecond,
		MinAvailable:   3,
		MaxRestarts:    3,
	})
	require.NoError(t, err)
	assert.False(t, result.Healthy)
	assert.Contains(t, result.Message, "timeout")
}

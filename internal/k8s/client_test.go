package k8s

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestGetDeployment(t *testing.T) {
	tests := []struct {
		name       string
		deployName string
		namespace  string
		setup      func(clientset *fake.Clientset)
		wantErr    bool
	}{
		{
			name:       "existing deployment",
			deployName: "api-server",
			namespace:  "production",
			setup: func(cs *fake.Clientset) {
				dep := &appsv1.Deployment{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "api-server",
						Namespace: "production",
					},
				}
				cs.AppsV1().Deployments("production").Create(context.Background(), dep, metav1.CreateOptions{})
			},
			wantErr: false,
		},
		{
			name:       "non-existent deployment",
			deployName: "missing-service",
			namespace:  "production",
			setup:      func(_ *fake.Clientset) {},
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeClient := fake.NewSimpleClientset()
			tt.setup(fakeClient)
			client := NewWithClientset(fakeClient)

			dep, err := client.GetDeployment(context.Background(), tt.deployName, tt.namespace)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.deployName, dep.Name)
		})
	}
}

func TestGetEvents(t *testing.T) {
	fakeClient := fake.NewSimpleClientset()
	event := &corev1.Event{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-event",
			Namespace: "default",
		},
		Message: "Pod crashed",
	}
	fakeClient.CoreV1().Events("default").Create(context.Background(), event, metav1.CreateOptions{})

	client := NewWithClientset(fakeClient)
	events, err := client.GetEvents(context.Background(), "default")
	require.NoError(t, err)
	assert.Len(t, events, 1)
	assert.Equal(t, "Pod crashed", events[0].Message)
}

func TestListDeployments(t *testing.T) {
	fakeClient := fake.NewSimpleClientset()
	for _, name := range []string{"api-server", "worker", "gateway"} {
		dep := &appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		}
		fakeClient.AppsV1().Deployments("default").Create(context.Background(), dep, metav1.CreateOptions{})
	}

	client := NewWithClientset(fakeClient)
	deps, err := client.ListDeployments(context.Background(), "default")
	require.NoError(t, err)
	assert.Len(t, deps, 3)
}

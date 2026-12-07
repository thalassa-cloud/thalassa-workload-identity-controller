package podmutator

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	iamv1beta1 "github.com/thalassa-cloud/thalassa-workload-identity-controller/api/v1beta1"
	"github.com/thalassa-cloud/thalassa-workload-identity-controller/internal/wif"
)

const paymentsBindingAnnotation = `{"payments":"payments-wif"}`

func TestHandlerResolvesBindingStatus(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, iamv1beta1.AddToScheme(scheme))

	binding := readyBinding("payments-wif", testAppName)
	handler := &Handler{
		Client:   fake.NewClientBuilder().WithScheme(scheme).WithObjects(binding).Build(),
		Decoder:  admission.NewDecoder(scheme),
		Audience: testAudience,
	}
	pod := basePod()
	pod.Annotations = map[string]string{
		wif.AnnotationWIFBindings: paymentsBindingAnnotation,
	}
	response := handler.Handle(context.Background(), admissionRequest(t, pod))

	require.True(t, response.Allowed)
	require.NotEmpty(t, response.Patches)
}

func TestHandlerRejectsUnusableBinding(t *testing.T) {
	tests := []struct {
		name        string
		binding     *iamv1beta1.WorkloadIdentityBinding
		annotation  string
		wantMessage string
	}{
		{
			name:        "missing binding",
			annotation:  `{"payments":"missing"}`,
			wantMessage: "does not exist",
		},
		{
			name:        "wrong service account",
			binding:     readyBinding("payments-wif", "other"),
			annotation:  paymentsBindingAnnotation,
			wantMessage: "targets ServiceAccount",
		},
		{
			name: "not ready",
			binding: func() *iamv1beta1.WorkloadIdentityBinding {
				binding := readyBinding("payments-wif", testAppName)
				binding.Status.Phase = iamv1beta1.PhasePending
				return binding
			}(),
			annotation:  paymentsBindingAnnotation,
			wantMessage: "not Ready",
		},
		{
			name:        "invalid selection",
			annotation:  `{`,
			wantMessage: "parse",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := runtime.NewScheme()
			require.NoError(t, corev1.AddToScheme(scheme))
			require.NoError(t, iamv1beta1.AddToScheme(scheme))
			builder := fake.NewClientBuilder().WithScheme(scheme)
			if tt.binding != nil {
				builder = builder.WithObjects(tt.binding)
			}
			handler := &Handler{
				Client:   builder.Build(),
				Decoder:  admission.NewDecoder(scheme),
				Audience: testAudience,
			}
			pod := basePod()
			pod.Annotations = map[string]string{wif.AnnotationWIFBindings: tt.annotation}

			response := handler.Handle(context.Background(), admissionRequest(t, pod))

			require.False(t, response.Allowed)
			require.Contains(t, response.Result.Message, tt.wantMessage)
		})
	}
}

func readyBinding(name, serviceAccountName string) *iamv1beta1.WorkloadIdentityBinding {
	return &iamv1beta1.WorkloadIdentityBinding{
		ObjectMeta: metav1.ObjectMeta{
			Name:       name,
			Namespace:  "ns",
			Generation: 2,
		},
		ServiceAccountName: serviceAccountName,
		Status: iamv1beta1.WorkloadIdentityBindingStatus{
			Phase:              iamv1beta1.PhaseReady,
			ServiceAccountID:   testSAID,
			OrganisationID:     testOrgID,
			ProjectID:          testProject,
			ObservedGeneration: 2,
			Conditions: []metav1.Condition{{
				Type:               iamv1beta1.ConditionReady,
				Status:             metav1.ConditionTrue,
				Reason:             "Ready",
				ObservedGeneration: 2,
			}},
		},
	}
}

func admissionRequest(t *testing.T, pod *corev1.Pod) admission.Request {
	t.Helper()
	raw, err := json.Marshal(pod)
	require.NoError(t, err)
	return admission.Request{
		AdmissionRequest: admissionv1.AdmissionRequest{
			Name:      pod.Name,
			Namespace: pod.Namespace,
			Object:    runtime.RawExtension{Raw: raw},
		},
	}
}

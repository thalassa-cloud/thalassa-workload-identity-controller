package podmutator

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/thalassa-cloud/thalassa-workload-identity-controller/internal/wif"
)

const (
	testAudience   = "https://api.thalassa.cloud"
	testOrgID      = "org-1"
	testSAID       = "sa-1"
	testProject    = "proj-1"
	testAppName    = "app"
	testAuditAlias = "audit"
)

func TestOptedIn(t *testing.T) {
	tests := []struct {
		name string
		pod  *corev1.Pod
		want bool
	}{
		{name: "nil", want: false},
		{name: "no labels", pod: &corev1.Pod{}, want: false},
		{
			name: "wrong value",
			pod:  &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{wif.LabelWIFUse: "yes"}}},
			want: false,
		},
		{
			name: "opted in",
			pod:  &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{wif.LabelWIFUse: wif.LabelWIFUseValue}}},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, OptedIn(tt.pod))
		})
	}
}

func TestBindingSelectionsFromPod(t *testing.T) {
	tests := []struct {
		name       string
		annotation string
		want       []BindingSelection
		wantErr    string
	}{
		{
			name:       "valid and sorted",
			annotation: `{"payments":"payments-wif","audit":"audit-wif"}`,
			want: []BindingSelection{
				{Alias: testAuditAlias, BindingName: "audit-wif"},
				{Alias: "payments", BindingName: "payments-wif"},
			},
		},
		{name: "missing", wantErr: "required"},
		{name: "empty map", annotation: `{}`, wantErr: "at least one"},
		{name: "invalid json", annotation: `{`, wantErr: "parse"},
		{name: "duplicate alias", annotation: `{"audit":"one","audit":"two"}`, wantErr: "duplicate"},
		{name: "invalid alias", annotation: `{"UPPER":"binding"}`, wantErr: "invalid binding alias"},
		{name: "invalid binding", annotation: `{"alias":"UPPER"}`, wantErr: "invalid WorkloadIdentityBinding"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pod := basePod()
			if tt.annotation != "" {
				pod.Annotations = map[string]string{wif.AnnotationWIFBindings: tt.annotation}
			}
			got, err := BindingSelectionsFromPod(pod)
			if tt.wantErr != "" {
				require.Error(t, err)
				require.Contains(t, err.Error(), tt.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestBindingSelectionsFromPodLimitsAliases(t *testing.T) {
	annotation := "{"
	for i := 0; i <= maxBindingAliases; i++ {
		if i > 0 {
			annotation += ","
		}
		annotation += fmt.Sprintf("%q:%q", fmt.Sprintf("alias-%d", i), fmt.Sprintf("binding-%d", i))
	}
	annotation += "}"
	pod := basePod()
	pod.Annotations = map[string]string{wif.AnnotationWIFBindings: annotation}

	_, err := BindingSelectionsFromPod(pod)
	require.Error(t, err)
	require.Contains(t, err.Error(), "maximum")
}

func TestMutatePod(t *testing.T) {
	identities := []Identity{
		{Alias: testAuditAlias, OrganisationID: testOrgID, ServiceAccountID: "sa-audit"},
		{Alias: "payments", OrganisationID: testOrgID, ServiceAccountID: testSAID, ProjectID: testProject},
	}

	t.Run("injects multiple aliases", func(t *testing.T) {
		pod := basePod()
		pod.Spec.InitContainers = []corev1.Container{{Name: "init", Image: "busybox"}}
		changed, err := MutatePod(pod, identities, testAudience)
		require.NoError(t, err)
		require.True(t, changed)
		require.Len(t, pod.Spec.Volumes, 2)

		container := pod.Spec.Containers[0]
		require.Equal(t, "sa-audit", envValue(container, "THALASSA_AUDIT_SERVICE_ACCOUNT_ID"))
		require.Equal(t, testSAID, envValue(container, "THALASSA_PAYMENTS_SERVICE_ACCOUNT_ID"))
		require.Equal(t, testProject, envValue(container, "THALASSA_PAYMENTS_PROJECT_ID"))
		require.Equal(t, "/var/run/secrets/thalassa/payments/token",
			envValue(container, "THALASSA_PAYMENTS_SUBJECT_TOKEN_FILE"))
		require.Len(t, container.VolumeMounts, 2)
		require.Len(t, pod.Spec.InitContainers[0].VolumeMounts, 2)
	})

	t.Run("idempotent", func(t *testing.T) {
		pod := basePod()
		changed, err := MutatePod(pod, identities, testAudience)
		require.NoError(t, err)
		require.True(t, changed)
		changed, err = MutatePod(pod, identities, testAudience)
		require.NoError(t, err)
		require.False(t, changed)
		require.Len(t, pod.Spec.Volumes, 2)
	})

	t.Run("rejects conflicting environment variable", func(t *testing.T) {
		pod := basePod()
		pod.Spec.Containers[0].Env = []corev1.EnvVar{{
			Name: "THALASSA_AUDIT_SERVICE_ACCOUNT_ID", Value: "other",
		}}
		_, err := MutatePod(pod, identities, testAudience)
		require.Error(t, err)
		require.Contains(t, err.Error(), "conflicts")
	})

	t.Run("rejects conflicting named volume", func(t *testing.T) {
		pod := basePod()
		pod.Spec.Volumes = []corev1.Volume{{Name: "thalassa-wif-audit"}}
		_, err := MutatePod(pod, identities, testAudience)
		require.Error(t, err)
		require.Contains(t, err.Error(), "volume thalassa-wif-audit conflicts")
	})

	t.Run("rejects incomplete identity", func(t *testing.T) {
		pod := basePod()
		_, err := MutatePod(
			pod,
			[]Identity{{Alias: testAuditAlias, OrganisationID: testOrgID}},
			testAudience,
		)
		require.Error(t, err)
		require.Contains(t, err.Error(), "incomplete")
	})
}

func basePod() *corev1.Pod {
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testAppName,
			Namespace: "ns",
			Labels:    map[string]string{wif.LabelWIFUse: wif.LabelWIFUseValue},
		},
		Spec: corev1.PodSpec{
			ServiceAccountName: testAppName,
			Containers: []corev1.Container{{
				Name:  testAppName,
				Image: "busybox",
			}},
		},
	}
}

func envValue(c corev1.Container, name string) string {
	for _, e := range c.Env {
		if e.Name == name {
			return e.Value
		}
	}
	return ""
}

package wif

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/thalassa-cloud/client-go/iam"
)

func TestBuildKubernetesSubject(t *testing.T) {
	tests := []struct {
		name      string
		namespace string
		sa        string
		want      string
		wantErr   string
	}{
		{name: "ok", namespace: "monitoring", sa: "prometheus", want: "system:serviceaccount:monitoring:prometheus"},
		{name: "empty ns", namespace: "", sa: "x", wantErr: "required"},
		{name: "slash", namespace: "a/b", sa: "x", wantErr: "must not contain"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := BuildKubernetesSubject(tt.namespace, tt.sa)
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

func TestResourceKeyStable(t *testing.T) {
	sub := "system:serviceaccount:ns:sa"
	a := ResourceKey("ns", "sa", "binding-a", sub, "https://oidc.example/")
	b := ResourceKey("ns", "sa", "binding-a", sub, "https://oidc.example")
	require.Equal(t, a, b)
	require.Len(t, a, 16)
	c := ResourceKey("other", "sa", "binding-a", sub, "https://oidc.example")
	require.NotEqual(t, a, c)
	d := ResourceKey("ns", "sa", "binding-b", sub, "https://oidc.example")
	require.NotEqual(t, a, d)
}

func TestParseScopes(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    []iam.AccessCredentialsScope
		wantErr string
	}{
		{
			name: "default",
			raw:  "",
			want: []iam.AccessCredentialsScope{AccessCredentialsScopeOpenID},
		},
		{
			name: "custom",
			raw:  "openid,api:read",
			want: []iam.AccessCredentialsScope{AccessCredentialsScopeOpenID, iam.AccessCredentialsScopeAPIRead},
		},
		{name: "wildcard", raw: "*", wantErr: "wildcard"},
		{name: "unknown", raw: "nope", wantErr: "unsupported"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseScopes(tt.raw)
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

func TestParseScopeList(t *testing.T) {
	tests := []struct {
		name  string
		parts []string
		want  []iam.AccessCredentialsScope
	}{
		{name: "nil", want: []iam.AccessCredentialsScope{AccessCredentialsScopeOpenID}},
		{name: "empty", parts: []string{}, want: []iam.AccessCredentialsScope{AccessCredentialsScopeOpenID}},
		{name: "blank only", parts: []string{"", "  "}, want: []iam.AccessCredentialsScope{AccessCredentialsScopeOpenID}},
		{
			name:  "explicit",
			parts: []string{"api:write"},
			want:  []iam.AccessCredentialsScope{iam.AccessCredentialsScopeAPIWrite},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseScopeList(tt.parts)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestIsEnabledAndDeleteResources(t *testing.T) {
	require.False(t, IsEnabled(nil))
	require.True(t, IsEnabled(map[string]string{AnnotationEnabled: "true"}))
	require.False(t, DeleteResources(nil))
	require.True(t, DeleteResources(map[string]string{AnnotationDeleteResources: "true"}))
}

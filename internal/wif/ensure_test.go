package wif

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/thalassa-cloud/client-go/iam"
)

const (
	testProviderID  = "idp-1"
	testIssuer      = "https://oidc.example"
	testClusterID   = "k8s-1"
	testRoleID      = "role-1"
	testRoleSlug    = "reader"
	testSAName      = "app"
	testNamespace   = "ns"
	testAudience    = "https://api.thalassa.cloud"
	testPolicySlug  = "obs-write"
	testPolicyID    = "pol-1"
	testSubject     = "system:serviceaccount:ns:app"
	testBinding     = "app-identity"
	testManagedSAID = "sa-1"
	testOldPolicyID = "pol-old"
	testOldRoleID   = "role-old"
)

type fakeIAM struct {
	providers []iam.FederatedIdentityProvider
	sas       []iam.ServiceAccount
	fis       []iam.FederatedIdentity
	roles     []iam.OrganisationRole
	bindings  map[string][]iam.OrganisationRoleBinding
	policies  []iam.IamPolicy
	pBindings map[string][]iam.IamPolicyBinding

	createSACalls int
	createFICalls int
	updateFICalls int
	createRBCalls int
	createPBCalls int
	deleteSACalls int
	deleteFICalls int
}

func (f *fakeIAM) ListFederatedIdentityProviders(context.Context, *iam.ListFederatedIdentityProvidersRequest) ([]iam.FederatedIdentityProvider, error) {
	return append([]iam.FederatedIdentityProvider(nil), f.providers...), nil
}
func (f *fakeIAM) ListServiceAccounts(context.Context, *iam.ListServiceAccountsRequest) ([]iam.ServiceAccount, error) {
	return append([]iam.ServiceAccount(nil), f.sas...), nil
}
func (f *fakeIAM) CreateServiceAccount(_ context.Context, create iam.CreateServiceAccountRequest) (*iam.ServiceAccount, error) {
	f.createSACalls++
	identity := "sa-new"
	if f.createSACalls > 1 {
		identity = "sa-new-2"
	}
	sa := iam.ServiceAccount{Identity: identity, Name: create.Name, Labels: create.Labels, Annotations: create.Annotations}
	f.sas = append(f.sas, sa)
	return &sa, nil
}
func (f *fakeIAM) DeleteServiceAccount(_ context.Context, identity string) error {
	f.deleteSACalls++
	out := f.sas[:0]
	for _, sa := range f.sas {
		if sa.Identity != identity {
			out = append(out, sa)
		}
	}
	f.sas = out
	return nil
}
func (f *fakeIAM) ListFederatedIdentities(context.Context, *iam.ListFederatedIdentitiesRequest) ([]iam.FederatedIdentity, error) {
	return append([]iam.FederatedIdentity(nil), f.fis...), nil
}
func (f *fakeIAM) CreateFederatedIdentity(_ context.Context, create iam.CreateFederatedIdentityRequest) (*iam.FederatedIdentity, error) {
	f.createFICalls++
	identity := "fi-new"
	if f.createFICalls > 1 {
		identity = "fi-new-2"
	}
	fi := iam.FederatedIdentity{
		Identity:          identity,
		Name:              create.Name,
		Description:       create.Description,
		Labels:            create.Labels,
		Annotations:       create.Annotations,
		ProviderSubject:   create.ProviderSubject,
		TrustedAudiences:  create.TrustedAudiences,
		AudienceMatchMode: create.AudienceMatchMode,
		AllowedScopes:     create.AllowedScopes,
	}
	f.fis = append(f.fis, fi)
	return &fi, nil
}
func (f *fakeIAM) UpdateFederatedIdentity(_ context.Context, identity string, update iam.UpdateFederatedIdentityRequest) (*iam.FederatedIdentity, error) {
	f.updateFICalls++
	for i := range f.fis {
		if f.fis[i].Identity == identity {
			f.fis[i].Name = update.Name
			f.fis[i].Description = update.Description
			f.fis[i].Labels = update.Labels
			f.fis[i].Annotations = update.Annotations
			f.fis[i].TrustedAudiences = update.TrustedAudiences
			f.fis[i].AudienceMatchMode = update.AudienceMatchMode
			f.fis[i].AllowedScopes = update.AllowedScopes
			return &f.fis[i], nil
		}
	}
	return nil, errors.New("not found")
}
func (f *fakeIAM) DeleteFederatedIdentity(_ context.Context, identity string) error {
	f.deleteFICalls++
	out := f.fis[:0]
	for _, fi := range f.fis {
		if fi.Identity != identity {
			out = append(out, fi)
		}
	}
	f.fis = out
	return nil
}
func (f *fakeIAM) GetOrganisationRole(_ context.Context, identity string) (*iam.OrganisationRole, error) {
	for i := range f.roles {
		if f.roles[i].Identity == identity {
			return &f.roles[i], nil
		}
	}
	return nil, errors.New("not found")
}
func (f *fakeIAM) ListOrganisationRoles(context.Context, *iam.ListOrganisationRolesRequest) ([]iam.OrganisationRole, error) {
	return append([]iam.OrganisationRole(nil), f.roles...), nil
}
func (f *fakeIAM) ListRoleBindings(_ context.Context, roleIdentity string, _ *iam.ListRoleBindingsRequest) ([]iam.OrganisationRoleBinding, error) {
	return append([]iam.OrganisationRoleBinding(nil), f.bindings[roleIdentity]...), nil
}
func (f *fakeIAM) CreateRoleBinding(_ context.Context, roleIdentity string, create iam.CreateRoleBinding) (*iam.OrganisationRoleBinding, error) {
	f.createRBCalls++
	b := iam.OrganisationRoleBinding{Identity: "rb-new", Name: create.Name, Labels: create.Labels}
	if create.ServiceAccountIdentity != nil {
		b.ServiceAccount = &iam.ServiceAccount{Identity: *create.ServiceAccountIdentity}
	}
	f.bindings[roleIdentity] = append(f.bindings[roleIdentity], b)
	return &b, nil
}
func (f *fakeIAM) DeleteRoleBinding(_ context.Context, roleIdentity, bindingIdentity string) error {
	out := f.bindings[roleIdentity][:0]
	for _, b := range f.bindings[roleIdentity] {
		if b.Identity != bindingIdentity {
			out = append(out, b)
		}
	}
	f.bindings[roleIdentity] = out
	return nil
}
func (f *fakeIAM) GetIamPolicy(_ context.Context, identity string) (*iam.IamPolicy, error) {
	for i := range f.policies {
		if f.policies[i].Identity == identity {
			return &f.policies[i], nil
		}
	}
	return nil, errors.New("not found")
}
func (f *fakeIAM) ListIamPolicies(context.Context, *iam.ListIamPoliciesRequest) ([]iam.IamPolicy, error) {
	return append([]iam.IamPolicy(nil), f.policies...), nil
}
func (f *fakeIAM) ListIamPolicyBindings(_ context.Context, policyIdentity string, _ *iam.ListIamPolicyBindingsRequest) ([]iam.IamPolicyBinding, error) {
	return append([]iam.IamPolicyBinding(nil), f.pBindings[policyIdentity]...), nil
}
func (f *fakeIAM) CreateIamPolicyBinding(_ context.Context, policyIdentity string, create iam.CreateIamPolicyBindingRequest) (*iam.IamPolicyBinding, error) {
	f.createPBCalls++
	identity := "pb-new"
	if f.createPBCalls > 1 {
		identity = "pb-new-2"
	}
	b := iam.IamPolicyBinding{Identity: identity, Name: create.Name, Labels: create.Labels}
	if create.ServiceAccountIdentity != nil {
		b.ServiceAccount = &iam.ServiceAccount{Identity: *create.ServiceAccountIdentity}
	}
	if f.pBindings == nil {
		f.pBindings = map[string][]iam.IamPolicyBinding{}
	}
	f.pBindings[policyIdentity] = append(f.pBindings[policyIdentity], b)
	return &b, nil
}
func (f *fakeIAM) DeleteIamPolicyBinding(_ context.Context, policyIdentity, bindingIdentity string) error {
	out := f.pBindings[policyIdentity][:0]
	for _, b := range f.pBindings[policyIdentity] {
		if b.Identity != bindingIdentity {
			out = append(out, b)
		}
	}
	f.pBindings[policyIdentity] = out
	return nil
}

func testProvider() iam.FederatedIdentityProvider {
	return iam.FederatedIdentityProvider{
		Identity:       testProviderID,
		ProviderIssuer: testIssuer,
		Labels:         map[string]string{LabelKubernetesClusterID: testClusterID},
	}
}

func TestEnsureWorkloadIdentityCreates(t *testing.T) {
	f := &fakeIAM{
		providers: []iam.FederatedIdentityProvider{testProvider()},
		roles:     []iam.OrganisationRole{{Identity: testRoleID, Name: "Reader", Slug: testRoleSlug}},
		bindings:  map[string][]iam.OrganisationRoleBinding{},
	}
	res, err := EnsureWorkloadIdentity(context.Background(), f, EnsureInput{
		Namespace:        testNamespace,
		ServiceAccount:   testSAName,
		BindingName:      testBinding,
		RoleRef:          testRoleSlug,
		Scopes:           []iam.AccessCredentialsScope{iam.AccessCredentialsScopeAPIRead},
		TrustedAudiences: []string{testAudience},
		ClusterIdentity:  testClusterID,
	})
	require.NoError(t, err)
	require.Equal(t, testProviderID, res.ProviderID)
	require.Equal(t, "sa-new", res.ServiceAccountID)
	require.Equal(t, "fi-new", res.FederatedIdentityID)
	require.Equal(t, 1, f.createSACalls)
	require.Equal(t, 1, f.createFICalls)
	require.Equal(t, 1, f.createRBCalls)

	// Idempotent second call
	_, err = EnsureWorkloadIdentity(context.Background(), f, EnsureInput{
		Namespace:        testNamespace,
		ServiceAccount:   testSAName,
		BindingName:      testBinding,
		RoleRef:          testRoleSlug,
		Scopes:           []iam.AccessCredentialsScope{iam.AccessCredentialsScopeAPIRead},
		TrustedAudiences: []string{testAudience},
		ClusterIdentity:  testClusterID,
	})
	require.NoError(t, err)
	require.Equal(t, 1, f.createSACalls)
	require.Equal(t, 1, f.createFICalls)
	require.Equal(t, 1, f.createRBCalls)
}

func TestEnsureWorkloadIdentityWithPolicy(t *testing.T) {
	f := &fakeIAM{
		providers: []iam.FederatedIdentityProvider{testProvider()},
		policies:  []iam.IamPolicy{{Identity: testPolicyID, Name: "Obs Write", Slug: testPolicySlug}},
		pBindings: map[string][]iam.IamPolicyBinding{},
	}
	res, err := EnsureWorkloadIdentity(context.Background(), f, EnsureInput{
		Namespace:        testNamespace,
		ServiceAccount:   testSAName,
		BindingName:      testBinding,
		PolicyRef:        testPolicySlug,
		Scopes:           []iam.AccessCredentialsScope{iam.AccessCredentialsScopeAPIRead},
		TrustedAudiences: []string{testAudience},
		ClusterIdentity:  testClusterID,
	})
	require.NoError(t, err)
	require.Equal(t, testPolicyID, res.PolicyID)
	require.Equal(t, 1, f.createPBCalls)
	require.Equal(t, 0, f.createRBCalls)

	_, err = EnsureWorkloadIdentity(context.Background(), f, EnsureInput{
		Namespace:        testNamespace,
		ServiceAccount:   testSAName,
		BindingName:      testBinding,
		PolicyRef:        testPolicySlug,
		Scopes:           []iam.AccessCredentialsScope{iam.AccessCredentialsScopeAPIRead},
		TrustedAudiences: []string{testAudience},
		ClusterIdentity:  testClusterID,
	})
	require.NoError(t, err)
	require.Equal(t, 1, f.createPBCalls)
}

func TestEnsureWorkloadIdentitySeparatesBindingsForOneServiceAccount(t *testing.T) {
	f := &fakeIAM{
		providers: []iam.FederatedIdentityProvider{testProvider()},
		policies:  []iam.IamPolicy{{Identity: testPolicyID, Slug: testPolicySlug}},
		pBindings: map[string][]iam.IamPolicyBinding{},
	}
	for _, bindingName := range []string{"audit", "payments"} {
		result, err := EnsureWorkloadIdentity(context.Background(), f, EnsureInput{
			Namespace:        testNamespace,
			ServiceAccount:   testSAName,
			BindingName:      bindingName,
			PolicyRef:        testPolicySlug,
			Scopes:           []iam.AccessCredentialsScope{iam.AccessCredentialsScopeAPIRead},
			TrustedAudiences: []string{testAudience},
			ClusterIdentity:  testClusterID,
		})
		require.NoError(t, err)
		require.NotEmpty(t, result.ServiceAccountID)
	}
	require.Equal(t, 2, f.createSACalls)
	require.Equal(t, 2, f.createFICalls)
	require.Equal(t, 2, f.createPBCalls)
	require.NotEqual(t, f.sas[0].Labels[LabelWIFKey], f.sas[1].Labels[LabelWIFKey])

	err := DeleteWorkloadIdentity(
		context.Background(),
		f,
		testNamespace,
		testSAName,
		"audit",
		testIssuer,
		"",
		testPolicyID,
	)
	require.NoError(t, err)
	require.Len(t, f.sas, 1)
	require.Equal(t, "payments", f.sas[0].Labels[LabelK8sBinding])
	require.Len(t, f.fis, 1)
	require.Equal(t, "payments", f.fis[0].Labels[LabelK8sBinding])
	require.Len(t, f.pBindings[testPolicyID], 1)
}

func TestEnsureWorkloadIdentityRevokesPreviousAccess(t *testing.T) {
	key := ResourceKey(testNamespace, testSAName, testBinding, testSubject, testIssuer)
	labels := OwnershipLabels(key, testNamespace, testSAName, testBinding)
	managedSA := iam.ServiceAccount{Identity: testManagedSAID, Labels: labels}
	managedFI := iam.FederatedIdentity{
		Identity:          "fi-1",
		Name:              "wif-existing",
		Labels:            labels,
		ProviderSubject:   testSubject,
		AllowedScopes:     []iam.AccessCredentialsScope{iam.AccessCredentialsScopeAPIRead},
		TrustedAudiences:  []string{testAudience},
		AudienceMatchMode: iam.AudienceMatchModeAny,
	}

	tests := []struct {
		name           string
		input          EnsureInput
		roles          []iam.OrganisationRole
		policies       []iam.IamPolicy
		roleBindings   map[string][]iam.OrganisationRoleBinding
		policyBindings map[string][]iam.IamPolicyBinding
		assert         func(*testing.T, *fakeIAM, *EnsureResult)
	}{
		{
			name: "policy replacement",
			input: EnsureInput{
				PolicyRef: "new-policy", PreviousPolicyID: testOldPolicyID,
			},
			policies: []iam.IamPolicy{
				{Identity: testOldPolicyID, Slug: "old-policy"},
				{Identity: "pol-new", Slug: "new-policy"},
			},
			policyBindings: map[string][]iam.IamPolicyBinding{
				testOldPolicyID: {{
					Identity: "pb-old", Labels: labels,
					ServiceAccount: &iam.ServiceAccount{Identity: managedSA.Identity},
				}},
			},
			assert: func(t *testing.T, f *fakeIAM, result *EnsureResult) {
				require.Equal(t, "pol-new", result.PolicyID)
				require.Empty(t, f.pBindings[testOldPolicyID])
				require.Len(t, f.pBindings["pol-new"], 1)
			},
		},
		{
			name: "role replacement",
			input: EnsureInput{
				RoleRef: "new-role", PreviousRoleID: testOldRoleID,
			},
			roles: []iam.OrganisationRole{
				{Identity: testOldRoleID, Slug: "old-role"},
				{Identity: "role-new", Slug: "new-role"},
			},
			roleBindings: map[string][]iam.OrganisationRoleBinding{
				testOldRoleID: {{
					Identity: "rb-old", Labels: labels,
					ServiceAccount: &iam.ServiceAccount{Identity: managedSA.Identity},
				}},
			},
			assert: func(t *testing.T, f *fakeIAM, result *EnsureResult) {
				require.Equal(t, "role-new", result.RoleID)
				require.Empty(t, f.bindings[testOldRoleID])
				require.Len(t, f.bindings["role-new"], 1)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeIAM{
				providers: []iam.FederatedIdentityProvider{testProvider()},
				sas:       []iam.ServiceAccount{managedSA},
				fis:       []iam.FederatedIdentity{managedFI},
				roles:     tt.roles,
				policies:  tt.policies,
				bindings:  tt.roleBindings,
				pBindings: tt.policyBindings,
			}
			if f.bindings == nil {
				f.bindings = map[string][]iam.OrganisationRoleBinding{}
			}
			if f.pBindings == nil {
				f.pBindings = map[string][]iam.IamPolicyBinding{}
			}
			tt.input.Namespace = testNamespace
			tt.input.ServiceAccount = testSAName
			tt.input.BindingName = testBinding
			tt.input.Scopes = []iam.AccessCredentialsScope{iam.AccessCredentialsScopeAPIRead}
			tt.input.TrustedAudiences = []string{testAudience}
			tt.input.ClusterIdentity = testClusterID

			result, err := EnsureWorkloadIdentity(context.Background(), f, tt.input)
			require.NoError(t, err)
			tt.assert(t, f, result)
		})
	}
}

func TestEnsurePolicyAllowlist(t *testing.T) {
	f := &fakeIAM{
		providers: []iam.FederatedIdentityProvider{testProvider()},
		policies:  []iam.IamPolicy{{Identity: testPolicyID, Name: "Obs Write", Slug: testPolicySlug}},
		pBindings: map[string][]iam.IamPolicyBinding{},
	}
	_, err := EnsureWorkloadIdentity(context.Background(), f, EnsureInput{
		Namespace:        testNamespace,
		ServiceAccount:   testSAName,
		BindingName:      testBinding,
		PolicyRef:        testPolicySlug,
		AllowedPolicies:  []string{"other-policy"},
		Scopes:           []iam.AccessCredentialsScope{iam.AccessCredentialsScopeAPIRead},
		TrustedAudiences: []string{testAudience},
		ClusterIdentity:  testClusterID,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "allowlist")
	require.Equal(t, 0, f.createPBCalls)

	res, err := EnsureWorkloadIdentity(context.Background(), f, EnsureInput{
		Namespace:        testNamespace,
		ServiceAccount:   testSAName,
		BindingName:      testBinding,
		PolicyRef:        testPolicySlug,
		AllowedPolicies:  []string{testPolicyID},
		Scopes:           []iam.AccessCredentialsScope{iam.AccessCredentialsScopeAPIRead},
		TrustedAudiences: []string{testAudience},
		ClusterIdentity:  testClusterID,
	})
	require.NoError(t, err)
	require.Equal(t, testPolicyID, res.PolicyID)
}

func TestEnsureRequiresPolicyOrRole(t *testing.T) {
	f := &fakeIAM{
		providers: []iam.FederatedIdentityProvider{testProvider()},
	}
	_, err := EnsureWorkloadIdentity(context.Background(), f, EnsureInput{
		Namespace:        testNamespace,
		ServiceAccount:   testSAName,
		BindingName:      testBinding,
		Scopes:           []iam.AccessCredentialsScope{iam.AccessCredentialsScopeAPIRead},
		TrustedAudiences: []string{testAudience},
		ClusterIdentity:  testClusterID,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "at least one of policy or role")
}

func TestFindProviderNotReady(t *testing.T) {
	f := &fakeIAM{}
	_, err := FindProviderByClusterID(context.Background(), f, "k8s-missing")
	require.Error(t, err)
	var nr *ErrProviderNotReady
	require.ErrorAs(t, err, &nr)
}

func TestEnsureUpdatesFederatedIdentity(t *testing.T) {
	key := ResourceKey(testNamespace, testSAName, testBinding, testSubject, testIssuer)
	labels := OwnershipLabels(key, testNamespace, testSAName, testBinding)
	f := &fakeIAM{
		providers: []iam.FederatedIdentityProvider{testProvider()},
		sas:       []iam.ServiceAccount{{Identity: testManagedSAID, Labels: labels}},
		fis: []iam.FederatedIdentity{{
			Identity: "fi-1", Name: "old", Description: "old", Labels: labels,
			ProviderSubject:   testSubject,
			Annotations:       map[string]string{AnnotationProviderSubject: testSubject},
			AllowedScopes:     []iam.AccessCredentialsScope{iam.AccessCredentialsScopeAPIRead},
			TrustedAudiences:  []string{testAudience},
			AudienceMatchMode: iam.AudienceMatchModeAny,
		}},
		roles: []iam.OrganisationRole{{Identity: testRoleID, Slug: testRoleSlug}},
		bindings: map[string][]iam.OrganisationRoleBinding{testRoleID: {{
			Identity:       "rb-1",
			ServiceAccount: &iam.ServiceAccount{Identity: testManagedSAID},
			Labels:         labels,
		}}},
	}
	_, err := EnsureWorkloadIdentity(context.Background(), f, EnsureInput{
		Namespace:        testNamespace,
		ServiceAccount:   testSAName,
		BindingName:      testBinding,
		RoleRef:          testRoleSlug,
		Scopes:           []iam.AccessCredentialsScope{iam.AccessCredentialsScopeAPIRead, iam.AccessCredentialsScopeAPIWrite},
		TrustedAudiences: []string{testAudience},
		ClusterIdentity:  testClusterID,
	})
	require.NoError(t, err)
	require.Equal(t, 1, f.updateFICalls)
	require.Equal(t, 0, f.createFICalls)
}

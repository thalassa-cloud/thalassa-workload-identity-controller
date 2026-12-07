package podmutator

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/validation"

	"github.com/thalassa-cloud/thalassa-workload-identity-controller/internal/wif"
)

const (
	maxBindingAliases = 16
	maxAliasLength    = 50
)

// BindingSelection maps a pod-local alias to a WorkloadIdentityBinding.
type BindingSelection struct {
	Alias       string
	BindingName string
}

// Identity holds Thalassa IDs resolved from a WorkloadIdentityBinding.
type Identity struct {
	Alias            string
	OrganisationID   string
	ServiceAccountID string
	ProjectID        string
}

// Complete reports whether required exchange IDs are present.
func (id Identity) Complete() bool {
	return strings.TrimSpace(id.Alias) != "" &&
		strings.TrimSpace(id.OrganisationID) != "" &&
		strings.TrimSpace(id.ServiceAccountID) != ""
}

// OptedIn returns true when the pod requests webhook injection.
func OptedIn(pod *corev1.Pod) bool {
	if pod == nil || pod.Labels == nil {
		return false
	}
	return pod.Labels[wif.LabelWIFUse] == wif.LabelWIFUseValue
}

// BindingSelectionsFromPod parses and validates the alias-to-binding map.
func BindingSelectionsFromPod(pod *corev1.Pod) ([]BindingSelection, error) {
	if pod == nil || pod.Annotations == nil {
		return nil, fmt.Errorf("%s annotation is required", wif.AnnotationWIFBindings)
	}
	raw := strings.TrimSpace(pod.Annotations[wif.AnnotationWIFBindings])
	if raw == "" {
		return nil, fmt.Errorf("%s annotation is required", wif.AnnotationWIFBindings)
	}

	decoder := json.NewDecoder(strings.NewReader(raw))
	aliases, err := decodeAliasMap(decoder)
	if err != nil {
		return nil, fmt.Errorf("parse %s annotation: %w", wif.AnnotationWIFBindings, err)
	}
	if err := ensureJSONEOF(decoder); err != nil {
		return nil, fmt.Errorf("parse %s annotation: %w", wif.AnnotationWIFBindings, err)
	}
	if len(aliases) == 0 {
		return nil, fmt.Errorf("%s must select at least one binding", wif.AnnotationWIFBindings)
	}
	if len(aliases) > maxBindingAliases {
		return nil, fmt.Errorf("%s selects %d bindings; maximum is %d",
			wif.AnnotationWIFBindings, len(aliases), maxBindingAliases)
	}

	selections := make([]BindingSelection, 0, len(aliases))
	for alias, bindingName := range aliases {
		alias = strings.TrimSpace(alias)
		bindingName = strings.TrimSpace(bindingName)
		if len(alias) > maxAliasLength {
			return nil, fmt.Errorf("binding alias %q exceeds %d characters", alias, maxAliasLength)
		}
		if problems := validation.IsDNS1123Label(alias); len(problems) > 0 {
			return nil, fmt.Errorf("invalid binding alias %q: %s", alias, strings.Join(problems, "; "))
		}
		if problems := validation.IsDNS1123Subdomain(bindingName); len(problems) > 0 {
			return nil, fmt.Errorf("invalid WorkloadIdentityBinding name %q: %s",
				bindingName, strings.Join(problems, "; "))
		}
		selections = append(selections, BindingSelection{Alias: alias, BindingName: bindingName})
	}
	sort.Slice(selections, func(i, j int) bool {
		return selections[i].Alias < selections[j].Alias
	})
	return selections, nil
}

func decodeAliasMap(decoder *json.Decoder) (map[string]string, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	if token != json.Delim('{') {
		return nil, fmt.Errorf("expected a JSON object")
	}
	aliases := make(map[string]string)
	for decoder.More() {
		aliasToken, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		alias, ok := aliasToken.(string)
		if !ok {
			return nil, fmt.Errorf("binding alias must be a string")
		}
		if _, exists := aliases[alias]; exists {
			return nil, fmt.Errorf("duplicate binding alias %q", alias)
		}
		var bindingName string
		if err := decoder.Decode(&bindingName); err != nil {
			return nil, fmt.Errorf("binding name for alias %q must be a string: %w", alias, err)
		}
		aliases[alias] = bindingName
	}
	if _, err := decoder.Token(); err != nil {
		return nil, err
	}
	return aliases, nil
}

func ensureJSONEOF(decoder *json.Decoder) error {
	var trailing any
	err := decoder.Decode(&trailing)
	if err == io.EOF {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("unexpected trailing JSON value")
}

// MutatePod injects alias-scoped env vars and projected token volumes.
func MutatePod(pod *corev1.Pod, identities []Identity, audience string) (bool, error) {
	if pod == nil {
		return false, fmt.Errorf("pod is required")
	}
	audience = strings.TrimSpace(audience)
	if audience == "" {
		return false, fmt.Errorf("projected token audience is required")
	}

	changed := false
	for _, id := range identities {
		if !id.Complete() {
			return false, fmt.Errorf("identity for alias %q is incomplete", id.Alias)
		}
		volumeChanged, err := ensureProjectedTokenVolume(pod, id.Alias, audience)
		if err != nil {
			return false, err
		}
		changed = changed || volumeChanged

		for i := range pod.Spec.InitContainers {
			containerChanged, err := injectContainer(&pod.Spec.InitContainers[i], id)
			if err != nil {
				return false, err
			}
			changed = changed || containerChanged
		}
		for i := range pod.Spec.Containers {
			containerChanged, err := injectContainer(&pod.Spec.Containers[i], id)
			if err != nil {
				return false, err
			}
			changed = changed || containerChanged
		}
	}
	return changed, nil
}

func injectContainer(c *corev1.Container, id Identity) (bool, error) {
	prefix := envPrefix(id.Alias)
	values := []corev1.EnvVar{
		{Name: prefix + "_ORGANISATION_ID", Value: id.OrganisationID},
		{Name: prefix + "_SERVICE_ACCOUNT_ID", Value: id.ServiceAccountID},
		{Name: prefix + "_SUBJECT_TOKEN_FILE", Value: subjectTokenFile(id.Alias)},
	}
	if id.ProjectID != "" {
		values = append(values, corev1.EnvVar{Name: prefix + "_PROJECT_ID", Value: id.ProjectID})
	}

	changed := false
	for _, env := range values {
		envChanged, err := ensureEnv(c, env.Name, env.Value)
		if err != nil {
			return false, fmt.Errorf("container %q: %w", c.Name, err)
		}
		changed = changed || envChanged
	}
	mountChanged, err := ensureVolumeMount(c, id.Alias)
	if err != nil {
		return false, fmt.Errorf("container %q: %w", c.Name, err)
	}
	return changed || mountChanged, nil
}

func ensureEnv(c *corev1.Container, name, value string) (bool, error) {
	for i := range c.Env {
		if c.Env[i].Name != name {
			continue
		}
		if c.Env[i].Value == value && c.Env[i].ValueFrom == nil {
			return false, nil
		}
		return false, fmt.Errorf("environment variable %s conflicts with workload identity injection", name)
	}
	c.Env = append(c.Env, corev1.EnvVar{Name: name, Value: value})
	return true, nil
}

func ensureVolumeMount(c *corev1.Container, alias string) (bool, error) {
	name := volumeName(alias)
	mountPath := tokenMountPath(alias)
	for _, mount := range c.VolumeMounts {
		if mount.Name == name {
			if mount.MountPath == mountPath && mount.ReadOnly {
				return false, nil
			}
			return false, fmt.Errorf("volume mount %s conflicts with workload identity alias %q", name, alias)
		}
		if mount.MountPath == mountPath {
			return false, fmt.Errorf("mount path %s is already used by volume %s", mountPath, mount.Name)
		}
	}
	c.VolumeMounts = append(c.VolumeMounts, corev1.VolumeMount{
		Name:      name,
		MountPath: mountPath,
		ReadOnly:  true,
	})
	return true, nil
}

func ensureProjectedTokenVolume(pod *corev1.Pod, alias, audience string) (bool, error) {
	name := volumeName(alias)
	for _, volume := range pod.Spec.Volumes {
		if volume.Name != name {
			continue
		}
		if volumeHasThalassaToken(volume, audience) {
			return false, nil
		}
		return false, fmt.Errorf("volume %s conflicts with workload identity alias %q", name, alias)
	}
	exp := int64(3600)
	pod.Spec.Volumes = append(pod.Spec.Volumes, corev1.Volume{
		Name: name,
		VolumeSource: corev1.VolumeSource{
			Projected: &corev1.ProjectedVolumeSource{
				Sources: []corev1.VolumeProjection{{
					ServiceAccountToken: &corev1.ServiceAccountTokenProjection{
						Path:              wif.ProjectedTokenPath,
						Audience:          audience,
						ExpirationSeconds: &exp,
					},
				}},
			},
		},
	})
	return true, nil
}

func volumeHasThalassaToken(v corev1.Volume, audience string) bool {
	if v.Projected == nil {
		return false
	}
	for _, src := range v.Projected.Sources {
		if src.ServiceAccountToken == nil {
			continue
		}
		tok := src.ServiceAccountToken
		if tok.Path == wif.ProjectedTokenPath && tok.Audience == audience {
			return true
		}
	}
	return false
}

func envPrefix(alias string) string {
	return "THALASSA_" + strings.ToUpper(strings.ReplaceAll(alias, "-", "_"))
}

func volumeName(alias string) string {
	return wif.ProjectedVolumePrefix + alias
}

func tokenMountPath(alias string) string {
	return wif.ProjectedTokenMountRoot + "/" + alias
}

func subjectTokenFile(alias string) string {
	return tokenMountPath(alias) + "/" + wif.ProjectedTokenPath
}

package podmutator

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	iamv1beta1 "github.com/thalassa-cloud/thalassa-workload-identity-controller/api/v1beta1"
)

// Handler mutates opted-in pods using selected WorkloadIdentityBindings.
type Handler struct {
	Client   client.Client
	Decoder  admission.Decoder
	Audience string
}

// Handle implements admission.Handler.
func (h *Handler) Handle(ctx context.Context, req admission.Request) admission.Response {
	logger := log.FromContext(ctx).WithValues("pod", req.Namespace+"/"+req.Name)

	pod := &corev1.Pod{}
	if err := h.Decoder.Decode(req, pod); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	// Namespace can be empty on the decoded object for CREATE.
	if pod.Namespace == "" {
		pod.Namespace = req.Namespace
	}

	if !OptedIn(pod) {
		return admission.Allowed("wif.use label not set")
	}

	selections, err := BindingSelectionsFromPod(pod)
	if err != nil {
		return admission.Denied(err.Error())
	}

	saName := pod.Spec.ServiceAccountName
	if saName == "" {
		saName = "default"
	}

	identities := make([]Identity, 0, len(selections))
	for _, selection := range selections {
		var binding iamv1beta1.WorkloadIdentityBinding
		key := types.NamespacedName{Namespace: pod.Namespace, Name: selection.BindingName}
		if err := h.Client.Get(ctx, key, &binding); err != nil {
			if apierrors.IsNotFound(err) {
				return admission.Denied(fmt.Sprintf(
					"WorkloadIdentityBinding %s/%s does not exist", pod.Namespace, selection.BindingName))
			}
			return admission.Errored(http.StatusInternalServerError, err)
		}
		if err := validateBindingForPod(&binding, saName); err != nil {
			logger.Info("selected workload identity binding is not usable",
				"binding", selection.BindingName, "alias", selection.Alias, "reason", err.Error())
			return admission.Denied(err.Error())
		}
		identities = append(identities, Identity{
			Alias:            selection.Alias,
			OrganisationID:   strings.TrimSpace(binding.Status.OrganisationID),
			ServiceAccountID: strings.TrimSpace(binding.Status.ServiceAccountID),
			ProjectID:        strings.TrimSpace(binding.Status.ProjectID),
		})
	}

	changed, err := MutatePod(pod, identities, h.Audience)
	if err != nil {
		return admission.Denied(err.Error())
	}
	if !changed {
		return admission.Allowed("already injected")
	}

	marshaled, err := json.Marshal(pod)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	return admission.PatchResponseFromRaw(req.Object.Raw, marshaled)
}

func validateBindingForPod(binding *iamv1beta1.WorkloadIdentityBinding, serviceAccountName string) error {
	if binding == nil {
		return fmt.Errorf("WorkloadIdentityBinding is required")
	}
	if !binding.DeletionTimestamp.IsZero() {
		return fmt.Errorf("WorkloadIdentityBinding %s is being deleted", binding.Name)
	}
	if binding.ServiceAccountName != serviceAccountName {
		return fmt.Errorf("WorkloadIdentityBinding %s targets ServiceAccount %s, not %s",
			binding.Name, binding.ServiceAccountName, serviceAccountName)
	}
	if binding.Status.ObservedGeneration != binding.Generation {
		return fmt.Errorf("WorkloadIdentityBinding %s has not observed generation %d",
			binding.Name, binding.Generation)
	}
	if binding.Status.Phase != iamv1beta1.PhaseReady ||
		!readyConditionTrue(binding.Status.Conditions, binding.Generation) {
		return fmt.Errorf("WorkloadIdentityBinding %s is not Ready", binding.Name)
	}
	identity := Identity{
		Alias:            "validation",
		OrganisationID:   strings.TrimSpace(binding.Status.OrganisationID),
		ServiceAccountID: strings.TrimSpace(binding.Status.ServiceAccountID),
	}
	if !identity.Complete() {
		return fmt.Errorf("WorkloadIdentityBinding %s has incomplete identity status", binding.Name)
	}
	return nil
}

func readyConditionTrue(conditions []metav1.Condition, generation int64) bool {
	for i := range conditions {
		if conditions[i].Type == iamv1beta1.ConditionReady &&
			conditions[i].Status == metav1.ConditionTrue &&
			conditions[i].ObservedGeneration == generation {
			return true
		}
	}
	return false
}

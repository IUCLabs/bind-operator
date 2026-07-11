package v1alpha1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// BindTSIGAPISpec configures the companion TSIG API that the operator deploys.
// The API exposes an HTTP contract (used by vault-plugin-secrets-bind-tsig) for
// creating, rotating and deleting TSIG keys; it does so by managing BindTSIGKey
// custom resources, which the operator then reconciles into key material.
type BindTSIGAPISpec struct {
	// Image is the companion API container image.
	// +kubebuilder:default="git.example.com/example/bind-tsig-api:latest"
	// +optional
	Image string `json:"image,omitempty"`

	// ImagePullPolicy for the API container.
	// +optional
	ImagePullPolicy corev1.PullPolicy `json:"imagePullPolicy,omitempty"`

	// Replicas of the API. Defaults to 1.
	// +kubebuilder:default=1
	// +optional
	Replicas int32 `json:"replicas,omitempty"`

	// Port the API listens on. Defaults to 8443.
	// +kubebuilder:default=8443
	// +optional
	Port int32 `json:"port,omitempty"`

	// TargetNamespace is where the API creates BindTSIGKey resources. Defaults
	// to the API's own namespace.
	// +optional
	TargetNamespace string `json:"targetNamespace,omitempty"`

	// TokenSecretName holds the master access token clients present to the API.
	// The operator generates a token if the Secret does not exist, so a
	// VaultStaticSecret may pre-seed it instead. Defaults to "<name>-token".
	// +optional
	TokenSecretName string `json:"tokenSecretName,omitempty"`

	// Env are extra environment variables rendered into the API ConfigMap.
	// +optional
	Env map[string]string `json:"env,omitempty"`

	// Service controls how the API is exposed (defaults to ClusterIP).
	// +optional
	Service ClusterServiceSpec `json:"service,omitempty"`

	// Resources for the API container.
	// +optional
	Resources corev1.ResourceRequirements `json:"resources,omitempty"`
}

// BindTSIGAPIStatus reports observed API state.
type BindTSIGAPIStatus struct {
	// +optional
	Phase string `json:"phase,omitempty"`
	// +optional
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`
	// Endpoint is the in-cluster URL clients (Vault) use to reach the API.
	// +optional
	Endpoint string `json:"endpoint,omitempty"`
	// TokenSecret is the Secret holding the master access token.
	// +optional
	TokenSecret string `json:"tokenSecret,omitempty"`
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=btapi
// +kubebuilder:printcolumn:name="Endpoint",type=string,JSONPath=`.status.endpoint`
// +kubebuilder:printcolumn:name="Ready",type=integer,JSONPath=`.status.readyReplicas`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`

// BindTSIGAPI deploys the companion TSIG API. Creating one makes the operator
// reconcile a Deployment, Service, ConfigMap, token Secret and RBAC for it.
type BindTSIGAPI struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BindTSIGAPISpec   `json:"spec,omitempty"`
	Status BindTSIGAPIStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// BindTSIGAPIList contains a list of BindTSIGAPI.
type BindTSIGAPIList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BindTSIGAPI `json:"items"`
}

func init() {
	SchemeBuilder.Register(&BindTSIGAPI{}, &BindTSIGAPIList{})
}

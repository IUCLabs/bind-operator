package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// TSIGAlgorithm is a supported TSIG HMAC algorithm.
// +kubebuilder:validation:Enum=hmac-sha256;hmac-sha512;hmac-sha384;hmac-sha224;hmac-sha1;hmac-md5
type TSIGAlgorithm string

const (
	TSIGHMACSHA256 TSIGAlgorithm = "hmac-sha256"
	TSIGHMACSHA512 TSIGAlgorithm = "hmac-sha512"
)

// BindTSIGKeySpec defines a TSIG key. If no existing key material is imported,
// the operator generates a random key and stores it in a Secret.
type BindTSIGKeySpec struct {
	// ClusterRef names the BindCluster this key is included in. When empty the
	// key is shared with every cluster in the namespace (useful when multiple
	// clusters share one namespace).
	// +optional
	ClusterRef string `json:"clusterRef,omitempty"`

	// Algorithm is the HMAC algorithm. Defaults to hmac-sha256.
	// +kubebuilder:default="hmac-sha256"
	// +optional
	Algorithm TSIGAlgorithm `json:"algorithm,omitempty"`

	// KeyName is the TSIG key name emitted into named.conf. Defaults to the
	// object name.
	// +optional
	KeyName string `json:"keyName,omitempty"`

	// SecretName is the Secret the key material is written to (or read from when
	// ImportExisting is set). Defaults to "<name>-tsig".
	// +optional
	SecretName string `json:"secretName,omitempty"`

	// ImportExisting, when true, means the referenced Secret already contains a
	// `secret` key and the operator will not generate new material.
	// +optional
	ImportExisting bool `json:"importExisting,omitempty"`

	// SecretTemplate customizes metadata written onto the managed key Secret.
	// Useful, for example, to let secret-reflection tooling mirror the key into
	// another namespace. Operator-managed labels are always preserved.
	// +optional
	SecretTemplate *SecretMetadata `json:"secretTemplate,omitempty"`
}

// SecretMetadata carries extra labels and annotations to stamp onto a
// Secret managed by the operator.
type SecretMetadata struct {
	// Annotations to set on the Secret.
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`

	// Labels to set on the Secret.
	// +optional
	Labels map[string]string `json:"labels,omitempty"`
}

// BindTSIGKeyStatus reports observed TSIG key state.
type BindTSIGKeyStatus struct {
	// SecretName holds the generated/managed key material.
	// +optional
	SecretName string `json:"secretName,omitempty"`

	// KeyName as used in named.conf.
	// +optional
	KeyName string `json:"keyName,omitempty"`

	// Ready is true once the key Secret exists.
	// +optional
	Ready bool `json:"ready,omitempty"`

	// ObservedGeneration is the last reconciled generation.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=btk
// +kubebuilder:printcolumn:name="Algorithm",type=string,JSONPath=`.spec.algorithm`
// +kubebuilder:printcolumn:name="Secret",type=string,JSONPath=`.status.secretName`
// +kubebuilder:printcolumn:name="Ready",type=boolean,JSONPath=`.status.ready`

// BindTSIGKey is a TSIG key backing zone transfers, dynamic updates and view
// matching. The key material lives in a Kubernetes Secret, never in the CR.
type BindTSIGKey struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BindTSIGKeySpec   `json:"spec,omitempty"`
	Status BindTSIGKeyStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// BindTSIGKeyList contains a list of BindTSIGKey.
type BindTSIGKeyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BindTSIGKey `json:"items"`
}

func init() {
	SchemeBuilder.Register(&BindTSIGKey{}, &BindTSIGKeyList{})
}

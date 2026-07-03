package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// DNSSECKey describes a key in a signing policy.
type DNSSECKey struct {
	// Lifetime is how long the key is used before rollover, e.g. "P30D" or
	// "unlimited". Empty means unlimited.
	// +optional
	Lifetime string `json:"lifetime,omitempty"`

	// Algorithm overrides the policy algorithm for this key.
	// +optional
	Algorithm string `json:"algorithm,omitempty"`

	// KeySize in bits for RSA algorithms (ignored for ECDSA/EdDSA).
	// +optional
	KeySize int32 `json:"keySize,omitempty"`
}

// BindDNSSECPolicySpec mirrors a BIND9 dnssec-policy. Zones referencing it are
// signed with inline-signing and automated key management.
type BindDNSSECPolicySpec struct {
	// ClusterRef names the owning BindCluster.
	ClusterRef string `json:"clusterRef"`

	// PolicyName is the dnssec-policy name in named.conf. Defaults to the object
	// name.
	// +optional
	PolicyName string `json:"policyName,omitempty"`

	// Algorithm for signing. Defaults to ecdsap256sha256.
	// +kubebuilder:default="ecdsap256sha256"
	// +optional
	Algorithm string `json:"algorithm,omitempty"`

	// CSK, when set, uses a Combined Signing Key instead of split KSK/ZSK.
	// +optional
	CSK *DNSSECKey `json:"csk,omitempty"`

	// KSK is the Key Signing Key configuration (ignored when CSK is set).
	// +optional
	KSK *DNSSECKey `json:"ksk,omitempty"`

	// ZSK is the Zone Signing Key configuration (ignored when CSK is set).
	// +optional
	ZSK *DNSSECKey `json:"zsk,omitempty"`

	// NSEC3 enables NSEC3 hashing instead of NSEC.
	// +optional
	NSEC3 bool `json:"nsec3,omitempty"`

	// MaxZoneTTL, e.g. "P1D".
	// +optional
	MaxZoneTTL string `json:"maxZoneTTL,omitempty"`

	// SignaturesValidity, e.g. "P14D".
	// +optional
	SignaturesValidity string `json:"signaturesValidity,omitempty"`

	// ExtraOptions are raw named.conf lines appended inside the policy block.
	// +optional
	ExtraOptions []string `json:"extraOptions,omitempty"`
}

// BindDNSSECPolicyStatus reports observed policy state.
type BindDNSSECPolicyStatus struct {
	// +optional
	Ready bool `json:"ready,omitempty"`
	// ZoneCount is the number of zones signed with this policy.
	// +optional
	ZoneCount int32 `json:"zoneCount,omitempty"`
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=bdp
// +kubebuilder:printcolumn:name="Cluster",type=string,JSONPath=`.spec.clusterRef`
// +kubebuilder:printcolumn:name="Algorithm",type=string,JSONPath=`.spec.algorithm`
// +kubebuilder:printcolumn:name="Zones",type=integer,JSONPath=`.status.zoneCount`
// +kubebuilder:printcolumn:name="Ready",type=boolean,JSONPath=`.status.ready`

// BindDNSSECPolicy is a reusable DNSSEC signing policy.
type BindDNSSECPolicy struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BindDNSSECPolicySpec   `json:"spec,omitempty"`
	Status BindDNSSECPolicyStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// BindDNSSECPolicyList contains a list of BindDNSSECPolicy.
type BindDNSSECPolicyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BindDNSSECPolicy `json:"items"`
}

func init() {
	SchemeBuilder.Register(&BindDNSSECPolicy{}, &BindDNSSECPolicyList{})
}

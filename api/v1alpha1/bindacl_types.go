package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// BindACLSpec defines a reusable named address_match_list.
type BindACLSpec struct {
	// ClusterRef names the BindCluster whose named.conf this ACL is rendered
	// into. When empty the ACL is available to every cluster in the namespace.
	// +optional
	ClusterRef string `json:"clusterRef,omitempty"`

	// Entries are raw BIND address-match-list elements, e.g. "192.0.2.0/24",
	// "!192.168.1.5", "key transfer-key", "localhost", "any", or the name of
	// another ACL.
	// +kubebuilder:validation:MinItems=1
	Entries []string `json:"entries"`
}

// BindACLStatus reports observed ACL state.
type BindACLStatus struct {
	// +optional
	Ready bool `json:"ready,omitempty"`
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=bacl
// +kubebuilder:printcolumn:name="Cluster",type=string,JSONPath=`.spec.clusterRef`
// +kubebuilder:printcolumn:name="Entries",type=integer,JSONPath=`.spec.entries[*]`
// +kubebuilder:printcolumn:name="Ready",type=boolean,JSONPath=`.status.ready`

// BindACL is a named address-match-list referenced by views, zones and
// policies for match-clients / allow-query / allow-transfer / allow-update.
type BindACL struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BindACLSpec   `json:"spec,omitempty"`
	Status BindACLStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// BindACLList contains a list of BindACL.
type BindACLList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BindACL `json:"items"`
}

func init() {
	SchemeBuilder.Register(&BindACL{}, &BindACLList{})
}

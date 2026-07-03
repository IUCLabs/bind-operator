package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// BindViewSpec defines a split-horizon view. View ordering is significant in
// BIND; use Order to control the sequence in named.conf.
type BindViewSpec struct {
	// ClusterRef names the owning BindCluster.
	ClusterRef string `json:"clusterRef"`

	// Order controls the position of this view in named.conf (ascending). The
	// first view whose match-clients matches a query wins.
	// +kubebuilder:default=100
	// +optional
	Order int32 `json:"order,omitempty"`

	// MatchClients is an address-match-list (inline entries and/or ACL names)
	// selecting which clients this view answers. Defaults to "any".
	// +optional
	MatchClients []string `json:"matchClients,omitempty"`

	// MatchDestinations is an optional destination address-match-list.
	// +optional
	MatchDestinations []string `json:"matchDestinations,omitempty"`

	// Recursion overrides the cluster recursion setting for this view.
	// +optional
	Recursion *bool `json:"recursion,omitempty"`

	// AllowQuery is an address-match-list restricting queries into this view.
	// +optional
	AllowQuery []string `json:"allowQuery,omitempty"`

	// ExtraOptions are raw named.conf lines appended inside the view block.
	// +optional
	ExtraOptions []string `json:"extraOptions,omitempty"`
}

// BindViewStatus reports observed view state.
type BindViewStatus struct {
	// +optional
	Ready bool `json:"ready,omitempty"`
	// ZoneCount is the number of zones currently bound to this view.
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
// +kubebuilder:resource:shortName=bv
// +kubebuilder:printcolumn:name="Cluster",type=string,JSONPath=`.spec.clusterRef`
// +kubebuilder:printcolumn:name="Order",type=integer,JSONPath=`.spec.order`
// +kubebuilder:printcolumn:name="Zones",type=integer,JSONPath=`.status.zoneCount`
// +kubebuilder:printcolumn:name="Ready",type=boolean,JSONPath=`.status.ready`

// BindView is a split-horizon view on a BindCluster.
type BindView struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BindViewSpec   `json:"spec,omitempty"`
	Status BindViewStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// BindViewList contains a list of BindView.
type BindViewList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BindView `json:"items"`
}

func init() {
	SchemeBuilder.Register(&BindView{}, &BindViewList{})
}

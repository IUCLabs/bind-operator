package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// BindCatalogZoneSpec defines a BIND9 catalog zone. The primary publishes it
// and secondaries consume it, so member zones are provisioned onto every
// secondary automatically without per-zone reconfiguration.
type BindCatalogZoneSpec struct {
	// ClusterRef names the owning BindCluster.
	ClusterRef string `json:"clusterRef"`

	// ZoneName is the catalog zone's own origin, e.g. "catalog.internal". It is
	// interpolated into shell commands run in the BIND pod, so it is restricted
	// to DNS label characters.
	// +kubebuilder:validation:Pattern=`^([A-Za-z0-9_]([A-Za-z0-9_-]*[A-Za-z0-9_])?\.)*[A-Za-z0-9_]([A-Za-z0-9_-]*[A-Za-z0-9_])?\.?$`
	// +kubebuilder:validation:MaxLength=253
	ZoneName string `json:"zoneName"`

	// DefaultPrimaries are the addresses member zones point at on secondaries.
	// Defaults to the cluster primary Service.
	// +optional
	DefaultPrimaries []string `json:"defaultPrimaries,omitempty"`

	// TransferKeyRef names the BindTSIGKey authenticating catalog + member zone
	// transfers to secondaries.
	// +optional
	TransferKeyRef string `json:"transferKeyRef,omitempty"`
}

// BindCatalogZoneStatus reports observed catalog state.
type BindCatalogZoneStatus struct {
	// +optional
	Ready bool `json:"ready,omitempty"`
	// MemberCount is the number of member zones registered in the catalog.
	// +optional
	MemberCount int32 `json:"memberCount,omitempty"`
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=bcz
// +kubebuilder:printcolumn:name="Cluster",type=string,JSONPath=`.spec.clusterRef`
// +kubebuilder:printcolumn:name="Zone",type=string,JSONPath=`.spec.zoneName`
// +kubebuilder:printcolumn:name="Members",type=integer,JSONPath=`.status.memberCount`
// +kubebuilder:printcolumn:name="Ready",type=boolean,JSONPath=`.status.ready`

// BindCatalogZone auto-provisions member zones onto cluster secondaries.
type BindCatalogZone struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BindCatalogZoneSpec   `json:"spec,omitempty"`
	Status BindCatalogZoneStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// BindCatalogZoneList contains a list of BindCatalogZone.
type BindCatalogZoneList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BindCatalogZone `json:"items"`
}

func init() {
	SchemeBuilder.Register(&BindCatalogZone{}, &BindCatalogZoneList{})
}

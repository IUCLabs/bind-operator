package v1alpha1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// BindMode selects the behaviour of a BindCluster and maps onto a classic
// BIND deployment role.
//   - authoritative: serves authoritative zones. Ordinal-0 is the primary that
//     holds zone data; the remaining pods are secondaries that replicate via
//     AXFR/IXFR + NOTIFY (optionally driven by a catalog zone). Zones that set
//     spec.dynamicUpdate accept RFC2136 TSIG updates (the external-dns pattern),
//     so no separate mode is needed for external-dns servers.
//   - resolver: N identical recursive resolvers, no zone replication.
//
// +kubebuilder:validation:Enum=authoritative;resolver
type BindMode string

const (
	ModeAuthoritative BindMode = "authoritative"
	ModeResolver      BindMode = "resolver"
)

// ClusterServiceSpec controls how the cluster is exposed to clients.
type ClusterServiceSpec struct {
	// Type of the client-facing Service. Defaults to ClusterIP.
	// +kubebuilder:validation:Enum=ClusterIP;LoadBalancer;NodePort
	// +optional
	Type corev1.ServiceType `json:"type,omitempty"`

	// LoadBalancerIP requests a specific address when Type is LoadBalancer.
	// +optional
	LoadBalancerIP string `json:"loadBalancerIP,omitempty"`

	// ExternalTrafficPolicy for a LoadBalancer/NodePort Service. Local preserves
	// client source IPs (required for source-IP ACLs on the DNS servers) but
	// only routes to nodes running a pod. Defaults to Cluster.
	// +kubebuilder:validation:Enum=Cluster;Local
	// +optional
	ExternalTrafficPolicy corev1.ServiceExternalTrafficPolicy `json:"externalTrafficPolicy,omitempty"`

	// Annotations added to the client-facing Service (e.g. PureLB/MetalLB hints).
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`
}

// BindClusterSpec defines the desired state of a BIND cluster.
type BindClusterSpec struct {
	// Mode selects the cluster role.
	// +kubebuilder:default=authoritative
	Mode BindMode `json:"mode"`

	// Replicas is the number of BIND pods. Ordinal-0 is the primary for the
	// authoritative and dynamic modes.
	// +kubebuilder:default=3
	// +kubebuilder:validation:Minimum=1
	// +optional
	Replicas int32 `json:"replicas,omitempty"`

	// Image is the BIND9 container image. Must ship named, rndc, nsupdate and
	// the POSIX tools the operator execs: sh, mkdir, dirname, cat, head, od,
	// tr, wc, rm, mv.
	// +kubebuilder:default="internetsystemsconsortium/bind9:9.20"
	// +optional
	Image string `json:"image,omitempty"`

	// ImagePullPolicy for the BIND container.
	// +optional
	ImagePullPolicy corev1.PullPolicy `json:"imagePullPolicy,omitempty"`

	// Recursion overrides the default per-mode recursion setting. When nil,
	// resolver mode enables recursion and the other modes disable it.
	// +optional
	Recursion *bool `json:"recursion,omitempty"`

	// Forwarders is a list of upstream resolvers used by resolver mode (and any
	// forward zones that do not specify their own).
	// +optional
	Forwarders []string `json:"forwarders,omitempty"`

	// AllowNewZones enables the rndc addzone/delzone control path required for
	// dynamic zone provisioning. Defaults to true.
	// +kubebuilder:default=true
	// +optional
	AllowNewZones *bool `json:"allowNewZones,omitempty"`

	// CatalogZoneRef names a BindCatalogZone that secondaries consume so member
	// zones are auto-provisioned without per-zone reconfiguration.
	// +optional
	CatalogZoneRef string `json:"catalogZoneRef,omitempty"`

	// ExtraOptions are raw named.conf `options { ... }` lines appended verbatim.
	// +optional
	ExtraOptions []string `json:"extraOptions,omitempty"`

	// StorageClassName for the per-pod PVC that holds zone data and journals.
	// +optional
	StorageClassName *string `json:"storageClassName,omitempty"`

	// StorageSize for the per-pod PVC. Defaults to 1Gi.
	// +kubebuilder:default="1Gi"
	// +optional
	StorageSize string `json:"storageSize,omitempty"`

	// Resources for the BIND container.
	// +optional
	Resources corev1.ResourceRequirements `json:"resources,omitempty"`

	// Service controls how the cluster is exposed for reads (all pods).
	// +optional
	Service ClusterServiceSpec `json:"service,omitempty"`

	// PrimaryService, when set, creates an additional Service routing only to the
	// primary pod (ordinal 0) — the write endpoint for RFC2136/nsupdate, since
	// secondaries reject updates. Reads still use Service (all pods). Use
	// ClusterIP for in-cluster writers (e.g. external-dns) or LoadBalancer for
	// external writers.
	// +optional
	PrimaryService *ClusterServiceSpec `json:"primaryService,omitempty"`

	// NodeSelector for the BIND pods.
	// +optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`

	// Tolerations for the BIND pods.
	// +optional
	Tolerations []corev1.Toleration `json:"tolerations,omitempty"`

	// Affinity for the BIND pods.
	// +optional
	Affinity *corev1.Affinity `json:"affinity,omitempty"`
}

// BindClusterStatus reports observed cluster state.
type BindClusterStatus struct {
	// Phase is a coarse lifecycle summary.
	// +optional
	Phase string `json:"phase,omitempty"`

	// Replicas is the number of BIND pods requested.
	// +optional
	Replicas int32 `json:"replicas,omitempty"`

	// ReadyReplicas is the number of BIND pods currently ready.
	// +optional
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`

	// PrimaryPod is the pod that holds authoritative zone data (ordinal-0).
	// +optional
	PrimaryPod string `json:"primaryPod,omitempty"`

	// PrimaryService is the in-cluster DNS name secondaries transfer from.
	// +optional
	PrimaryService string `json:"primaryService,omitempty"`

	// ObservedGeneration is the last reconciled generation.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// AppliedConfig maps each pod to the hash of the config it last loaded via
	// rndc reconfig.
	// +optional
	AppliedConfig map[string]string `json:"appliedConfig,omitempty"`

	// Conditions represent the latest available observations.
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=bc
// +kubebuilder:printcolumn:name="Mode",type=string,JSONPath=`.spec.mode`
// +kubebuilder:printcolumn:name="Desired",type=integer,JSONPath=`.spec.replicas`
// +kubebuilder:printcolumn:name="Ready",type=integer,JSONPath=`.status.readyReplicas`
// +kubebuilder:printcolumn:name="Primary",type=string,JSONPath=`.status.primaryPod`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`

// BindCluster is a managed set of BIND9 servers.
type BindCluster struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BindClusterSpec   `json:"spec,omitempty"`
	Status BindClusterStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// BindClusterList contains a list of BindCluster.
type BindClusterList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BindCluster `json:"items"`
}

func init() {
	SchemeBuilder.Register(&BindCluster{}, &BindClusterList{})
}

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// RPZTrigger is the match domain of a response-policy rule.
// +kubebuilder:validation:Enum=qname;client-ip;ip;nsdname;nsip
type RPZTrigger string

// RPZAction is the policy action taken on a match.
// +kubebuilder:validation:Enum=nxdomain;nodata;passthru;drop;tcp-only;cname
type RPZAction string

// RPZRule is a single response-policy rule.
type RPZRule struct {
	// Trigger selects what the Match is compared against.
	// +kubebuilder:default=qname
	// +optional
	Trigger RPZTrigger `json:"trigger,omitempty"`

	// Match is the trigger value, e.g. a domain "bad.example." or CIDR.
	Match string `json:"match"`

	// Action taken when the rule matches.
	// +kubebuilder:default=nxdomain
	// +optional
	Action RPZAction `json:"action,omitempty"`

	// Target is the rewrite target when Action is cname.
	// +optional
	Target string `json:"target,omitempty"`
}

// BindPolicySpec defines a Response Policy Zone (RPZ) — a DNS firewall applied
// to a resolver cluster.
type BindPolicySpec struct {
	// ClusterRef names the owning BindCluster (typically a resolver).
	ClusterRef string `json:"clusterRef"`

	// ViewRef optionally scopes the policy to a single view.
	// +optional
	ViewRef string `json:"viewRef,omitempty"`

	// ZoneName is the RPZ zone origin, e.g. "rpz.internal". It is interpolated
	// into shell commands run in the BIND pod, so it is restricted to DNS label
	// characters.
	// +kubebuilder:validation:Pattern=`^([A-Za-z0-9_]([A-Za-z0-9_-]*[A-Za-z0-9_])?\.)*[A-Za-z0-9_]([A-Za-z0-9_-]*[A-Za-z0-9_])?\.?$`
	// +kubebuilder:validation:MaxLength=253
	ZoneName string `json:"zoneName"`

	// Order controls this policy's position in the response-policy clause.
	// +kubebuilder:default=100
	// +optional
	Order int32 `json:"order,omitempty"`

	// Rules are the inline policy triggers.
	// +optional
	Rules []RPZRule `json:"rules,omitempty"`

	// Primaries lets the RPZ zone be transferred from an external feed instead
	// of being locally populated.
	// +optional
	Primaries []string `json:"primaries,omitempty"`

	// TransferKeyRef names the BindTSIGKey used to pull from Primaries.
	// +optional
	TransferKeyRef string `json:"transferKeyRef,omitempty"`
}

// BindPolicyStatus reports observed policy state.
type BindPolicyStatus struct {
	// +optional
	Ready bool `json:"ready,omitempty"`
	// RuleCount is the number of active rules.
	// +optional
	RuleCount int32 `json:"ruleCount,omitempty"`
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=bp
// +kubebuilder:printcolumn:name="Cluster",type=string,JSONPath=`.spec.clusterRef`
// +kubebuilder:printcolumn:name="Zone",type=string,JSONPath=`.spec.zoneName`
// +kubebuilder:printcolumn:name="Rules",type=integer,JSONPath=`.status.ruleCount`
// +kubebuilder:printcolumn:name="Ready",type=boolean,JSONPath=`.status.ready`

// BindPolicy is a Response Policy Zone (RPZ) applied to a cluster.
type BindPolicy struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BindPolicySpec   `json:"spec,omitempty"`
	Status BindPolicyStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// BindPolicyList contains a list of BindPolicy.
type BindPolicyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BindPolicy `json:"items"`
}

func init() {
	SchemeBuilder.Register(&BindPolicy{}, &BindPolicyList{})
}

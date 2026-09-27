package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// DNSRecordSpec defines a single record set applied to a zone via TSIG dynamic
// update (nsupdate) — the external-dns write path expressed as a CRD.
// +kubebuilder:validation:XValidation:rule="!(self.type.lowerAscii() == 'ns' && (!has(self.name) || self.name == '@' || self.name.size() == 0))",message="an apex NS RRset cannot be managed by a DNSRecord: BIND ignores an RRset-wide delete at a zone apex, so this would only append. Use BindZone.spec.nameservers"
type DNSRecordSpec struct {
	// ZoneRef names the BindZone this record belongs to. The cluster, view and
	// update key are derived from the referenced zone.
	ZoneRef string `json:"zoneRef"`

	// Name is the owner name, relative to the zone apex or fully qualified.
	// +kubebuilder:default="@"
	// +optional
	Name string `json:"name,omitempty"`

	// Type is the RR type, e.g. A, AAAA, CNAME, TXT, SRV, MX.
	Type string `json:"type"`

	// TTL for the record set in seconds. Falls back to the zone default TTL.
	// +optional
	TTL *int32 `json:"ttl,omitempty"`

	// Values are the RDATA entries.
	// +kubebuilder:validation:MinItems=1
	Values []string `json:"values"`
}

// DNSRecordStatus reports observed record state.
type DNSRecordStatus struct {
	// Phase is a coarse lifecycle summary (Pending/Applied/Error).
	// +optional
	Phase string `json:"phase,omitempty"`
	// FQDN is the fully-qualified owner name that was applied.
	// +optional
	FQDN string `json:"fqdn,omitempty"`
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=dnsr
// +kubebuilder:printcolumn:name="Zone",type=string,JSONPath=`.spec.zoneRef`
// +kubebuilder:printcolumn:name="Name",type=string,JSONPath=`.spec.name`
// +kubebuilder:printcolumn:name="Type",type=string,JSONPath=`.spec.type`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`

// DNSRecord is an individually-managed record set applied to a BindZone.
type DNSRecord struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   DNSRecordSpec   `json:"spec,omitempty"`
	Status DNSRecordStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// DNSRecordList contains a list of DNSRecord.
type DNSRecordList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []DNSRecord `json:"items"`
}

func init() {
	SchemeBuilder.Register(&DNSRecord{}, &DNSRecordList{})
}

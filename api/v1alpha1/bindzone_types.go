package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ZoneType is the BIND zone type.
// +kubebuilder:validation:Enum=primary;secondary;forward;stub
type ZoneType string

const (
	ZonePrimary   ZoneType = "primary"
	ZoneSecondary ZoneType = "secondary"
	ZoneForward   ZoneType = "forward"
	ZoneStub      ZoneType = "stub"
)

// Record is a single resource record set seeded into a primary zone via
// dynamic update (nsupdate). Ongoing changes may also arrive from DNSRecord
// objects or external RFC2136 clients.
type Record struct {
	// Name is the owner name, relative to the zone apex or fully qualified.
	// Use "@" for the apex.
	// +kubebuilder:default="@"
	// +optional
	Name string `json:"name,omitempty"`

	// Type is the RR type, e.g. A, AAAA, CNAME, MX, TXT, SRV, NS, PTR, CAA.
	Type string `json:"type"`

	// TTL for the record set in seconds. Falls back to the zone default TTL.
	// +optional
	TTL *int32 `json:"ttl,omitempty"`

	// Values are the RDATA entries, e.g. ["10 mail.example.com."] for an MX or
	// ["192.0.2.1","192.0.2.2"] for an A round-robin.
	// +kubebuilder:validation:MinItems=1
	Values []string `json:"values"`
}

// BindZoneSpec defines a DNS zone managed on a BindCluster's primary.
type BindZoneSpec struct {
	// ClusterRef names the owning BindCluster.
	ClusterRef string `json:"clusterRef"`

	// ViewRef optionally binds this zone to a BindView.
	// +optional
	ViewRef string `json:"viewRef,omitempty"`

	// ZoneName is the DNS origin, e.g. "example.com" or "2.0.192.in-addr.arpa".
	// It is interpolated into shell commands run in the BIND pod, so it is
	// restricted to DNS label characters.
	// +kubebuilder:validation:Pattern=`^([A-Za-z0-9_]([A-Za-z0-9_-]*[A-Za-z0-9_])?\.)*[A-Za-z0-9_]([A-Za-z0-9_-]*[A-Za-z0-9_])?\.?$`
	// +kubebuilder:validation:MaxLength=253
	ZoneName string `json:"zoneName"`

	// Type is the zone type. Defaults to primary.
	// +kubebuilder:default=primary
	// +optional
	Type ZoneType `json:"type,omitempty"`

	// DefaultTTL for records that do not set their own TTL. Defaults to 3600.
	// +kubebuilder:default=3600
	// +optional
	DefaultTTL int32 `json:"defaultTTL,omitempty"`

	// Nameservers are the names published in the zone's apex NS RRset, kept in
	// sync on every reconcile. Each entry is a full domain name, never relative
	// to the zone. Prefer out-of-zone names glued by the parent: an
	// in-zone name needs an address record in the zone, and the seed can only
	// supply the primary pod's (unstable) IP for it. When empty the apex NS is
	// the primary's stable in-cluster DNS name.
	// +optional
	Nameservers []string `json:"nameservers,omitempty"`

	// Records are static record sets seeded into a primary zone.
	// +optional
	Records []Record `json:"records,omitempty"`

	// DynamicUpdate enables RFC2136 updates for this zone (external-dns style).
	// When true, UpdateKeyRef must reference a BindTSIGKey.
	// +optional
	DynamicUpdate bool `json:"dynamicUpdate,omitempty"`

	// UpdateKeyRef names the BindTSIGKey permitted to send dynamic updates.
	// +optional
	UpdateKeyRef string `json:"updateKeyRef,omitempty"`

	// AllowTransfer is an address-match-list (inline entries and/or ACL/key
	// names) permitted to AXFR/IXFR this zone.
	// +optional
	AllowTransfer []string `json:"allowTransfer,omitempty"`

	// Catalog, when true, registers this zone as a member of the cluster's
	// catalog zone so secondaries auto-provision it.
	// +kubebuilder:default=true
	// +optional
	Catalog *bool `json:"catalog,omitempty"`

	// DNSSECPolicyRef names a BindDNSSECPolicy to sign this zone with.
	// +optional
	DNSSECPolicyRef string `json:"dnssecPolicyRef,omitempty"`

	// Forwarders lists upstreams for a forward-type zone.
	// +optional
	Forwarders []string `json:"forwarders,omitempty"`

	// Primaries lists source servers for a secondary/stub-type zone.
	// +optional
	Primaries []string `json:"primaries,omitempty"`

	// TransferKeyRef names the BindTSIGKey used to authenticate transfers from
	// Primaries for a secondary zone.
	// +optional
	TransferKeyRef string `json:"transferKeyRef,omitempty"`
}

// BindZoneStatus reports observed zone state.
type BindZoneStatus struct {
	// Phase is a coarse lifecycle summary (Pending/Ready/Error).
	// +optional
	Phase string `json:"phase,omitempty"`
	// Serial is the last observed SOA serial on the primary.
	// +optional
	Serial int64 `json:"serial,omitempty"`
	// RecordCount is the number of managed record sets applied.
	// +optional
	RecordCount int32 `json:"recordCount,omitempty"`
	// Nameservers records the apex NS names the operator last published, so a
	// change to spec.nameservers knows which entries to retract.
	// +optional
	Nameservers []string `json:"nameservers,omitempty"`
	// Signed reports whether DNSSEC signing is active.
	// +optional
	Signed bool `json:"signed,omitempty"`
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=bz
// +kubebuilder:printcolumn:name="Zone",type=string,JSONPath=`.spec.zoneName`
// +kubebuilder:printcolumn:name="Type",type=string,JSONPath=`.spec.type`
// +kubebuilder:printcolumn:name="Cluster",type=string,JSONPath=`.spec.clusterRef`
// +kubebuilder:printcolumn:name="Serial",type=integer,JSONPath=`.status.serial`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`

// BindZone is a forward or reverse DNS zone.
type BindZone struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BindZoneSpec   `json:"spec,omitempty"`
	Status BindZoneStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// BindZoneList contains a list of BindZone.
type BindZoneList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BindZone `json:"items"`
}

func init() {
	SchemeBuilder.Register(&BindZone{}, &BindZoneList{})
}

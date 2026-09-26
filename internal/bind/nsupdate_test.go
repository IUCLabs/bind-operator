package bind

import "testing"

func TestNSUpdateScriptReplaceSemantics(t *testing.T) {
	got := nsupdateScript("acme.example.net", []RecordUpdate{
		{FQDN: "www", Type: "A", TTL: 60, Values: []string{"192.0.2.1", "192.0.2.2"}},
		{FQDN: "old.acme.example.net.", Type: "TXT", Delete: true},
	})
	want := `server 127.0.0.1
zone acme.example.net.
update delete www. A
update add www. 60 A 192.0.2.1
update add www. 60 A 192.0.2.2
update delete old.acme.example.net. TXT
send
`
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// At the apex BIND ignores an RRset-wide delete of NS, so the apex sync must add
// the new names and delete the old ones record by record, adds first: named
// refuses to leave an apex with no NS record.
func TestNSUpdateScriptPerValueApexNS(t *testing.T) {
	got := nsupdateScript("acme.example.net", []RecordUpdate{
		{FQDN: "acme.example.net.", Type: "NS", TTL: 60, Values: []string{"acme-ns1.example.net."}, PerValue: true},
		{FQDN: "acme.example.net.", Type: "NS", Values: []string{"ns1.acme.example.net."}, PerValue: true, Delete: true},
		{FQDN: "ns1.acme.example.net.", Type: "A", Delete: true},
	})
	want := `server 127.0.0.1
zone acme.example.net.
update add acme.example.net. 60 NS acme-ns1.example.net.
update delete acme.example.net. NS ns1.acme.example.net.
update delete ns1.acme.example.net. A
send
`
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

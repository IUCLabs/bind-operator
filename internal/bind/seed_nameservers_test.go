package bind

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// checkZone runs named-checkzone with full integrity checking, the same check
// named applies when loading a primary zone. Skips where the tool is absent.
func checkZone(t *testing.T, zone, content string) {
	t.Helper()
	bin, err := exec.LookPath("named-checkzone")
	if err != nil {
		t.Skip("named-checkzone not installed")
	}
	path := filepath.Join(t.TempDir(), "db")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(bin, "-i", "full", zone, path).CombinedOutput(); err != nil {
		t.Fatalf("zone not loadable: %v\n%s\n%s", err, out, content)
	}
}

func TestRenderSeedZoneDeclaredNameservers(t *testing.T) {
	got := renderSeedZone("acme.example.net", "198.51.100.63", []string{"ns1.example.net", "ns2.example.net."}, 7)
	if strings.Contains(got, "198.51.100.63") {
		t.Errorf("declared nameservers must not pull a pod IP into the zone:\n%s", got)
	}
	for _, want := range []string{"@ IN NS ns1.example.net.\n", "@ IN NS ns2.example.net.\n", "SOA ns1.example.net. hostmaster.acme.example.net."} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	checkZone(t, "acme.example.net", got)
}

// An in-zone nameserver has no address anywhere else, so the seed must glue it
// or named refuses to load the zone.
func TestRenderSeedZoneInZoneNameserverGetsGlue(t *testing.T) {
	got := renderSeedZone("example.com", "192.0.2.1", []string{"ns.example.com"}, 1)
	if !strings.Contains(got, "ns IN A 192.0.2.1\n") {
		t.Errorf("in-zone nameserver needs glue:\n%s", got)
	}
	checkZone(t, "example.com", got)
}

func TestRenderSeedZoneFallbackLoads(t *testing.T) {
	got := renderSeedZone("example.com", "192.0.2.1", nil, 1)
	if !strings.Contains(got, "@ IN NS ns1.example.com.\n") || !strings.Contains(got, "ns1 IN A 192.0.2.1\n") {
		t.Errorf("fallback seed changed shape:\n%s", got)
	}
	checkZone(t, "example.com", got)
}

func TestInZoneOwner(t *testing.T) {
	cases := []struct {
		name, zone, owner string
		in                bool
	}{
		{"ns1.example.com.", "example.com", "ns1", true},
		{"example.com", "example.com.", "@", true},
		{"ns1.example.net", "acme.example.net", "", false},
		{"notexample.com", "example.com", "", false},
	}
	for _, c := range cases {
		owner, in := InZoneOwner(c.name, c.zone)
		if in != c.in || owner != c.owner {
			t.Errorf("InZoneOwner(%q, %q) = %q, %v; want %q, %v", c.name, c.zone, owner, in, c.owner, c.in)
		}
	}
}

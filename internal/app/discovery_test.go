package app

import (
	"strings"
	"testing"

	"nopewarden/internal/fw"
)

func TestDiscoveryPairsReachTheFirewall(t *testing.T) {
	c, _, _ := siteBox(t, "192.168.1.1/24")
	if rc, _, raw := c.call("PUT", "/api/fw/zones", map[string]any{"name": "Smart-home", "kind": "isolated", "ifaces": []string{"eth2"}, "internet": true, "gateway": true}); rc != 200 {
		t.Fatalf("zone: %d %s", rc, raw)
	}
	// Pairing a network with itself, or with one that does not exist, is refused.
	if rc, _, _ := c.call("PUT", "/api/fw/discovery", map[string]any{"pairs": []map[string]string{{"a": "Home", "b": "Home"}}}); rc == 200 {
		t.Fatal("self pair accepted")
	}
	if rc, _, _ := c.call("PUT", "/api/fw/discovery", map[string]any{"pairs": []map[string]string{{"a": "Home", "b": "Nowhere"}}}); rc == 200 {
		t.Fatal("unknown network accepted")
	}
	if rc, _, _ := c.call("PUT", "/api/fw/discovery", map[string]any{"pairs": []map[string]string{{"a": "Home", "b": "Smart-home"}}, "kinds": []string{"nonsense"}}); rc == 200 {
		t.Fatal("unknown kind accepted")
	}
	rc, _, raw := c.call("PUT", "/api/fw/discovery", map[string]any{"pairs": []map[string]string{{"a": "home", "b": "Smart-home"}, {"a": "Smart-home", "b": "Home"}}, "kinds": []string{"printers"}})
	if rc != 200 {
		t.Fatalf("%d %s", rc, raw)
	}
	_, m, _ := c.call("GET", "/api/fw/discovery", nil)
	if len(m["pairs"].([]any)) != 1 {
		t.Fatalf("duplicate pair kept: %v", m["pairs"])
	}
	model, err := fw.Load(c.app.Config)
	if err != nil {
		t.Fatal(err)
	}
	if len(model.MDNS) != 2 {
		t.Fatalf("interfaces: %v", model.MDNS)
	}
	script, err := fw.Compile(model)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(script, "udp dport 5353 accept") {
		t.Fatalf("no discovery rule:\n%s", script)
	}
	// Taking the pairs away takes the rule away.
	c.call("PUT", "/api/fw/discovery", map[string]any{"pairs": []map[string]string{}})
	model, _ = fw.Load(c.app.Config)
	script, _ = fw.Compile(model)
	if strings.Contains(script, "udp dport 5353") {
		t.Fatal("the rule stayed")
	}
}

// Auto pairs the trusted and private networks with each other and leaves guest and isolated ones out;
// it follows the networks as they come and go. Off is the default.
func TestDiscoveryAuto(t *testing.T) {
	c, _, _ := siteBox(t, "192.168.1.1/24")
	if _, m, _ := c.call("GET", "/api/fw/discovery", nil); m["mode"] != "off" {
		t.Fatalf("the default must be Off: %v", m["mode"])
	}
	for name, spec := range map[string]map[string]any{
		"Kids":  {"name": "Kids", "kind": "private", "ifaces": []string{"eth2"}, "internet": true, "gateway": true},
		"Guest": {"name": "Guests", "kind": "guest", "ifaces": []string{"eth3"}, "internet": true, "gateway": true},
	} {
		if rc, _, raw := c.call("PUT", "/api/fw/zones", spec); rc != 200 {
			t.Fatalf("%s: %d %s", name, rc, raw)
		}
	}
	if rc, _, raw := c.call("PUT", "/api/fw/discovery", map[string]any{"mode": "auto", "kinds": []string{"printers"}}); rc != 200 {
		t.Fatalf("%d %s", rc, raw)
	}
	_, m, _ := c.call("GET", "/api/fw/discovery", nil)
	in, out := m["auto_in"].([]any), m["auto_out"].([]any)
	if m["mode"] != "auto" || len(in) != 2 || len(out) != 1 || out[0] != "Guests" {
		t.Fatalf("auto: %v", m)
	}
	model, err := fw.Load(c.app.Config)
	if err != nil {
		t.Fatal(err)
	}
	if len(model.MDNS) != 2 {
		t.Fatalf("the two trusted and private networks take part, the guest network does not: %v", model.MDNS)
	}
	// Going back to Off takes the rule away; Custom keeps the person's own pairs.
	c.call("PUT", "/api/fw/discovery", map[string]any{"mode": "off"})
	model, _ = fw.Load(c.app.Config)
	if len(model.MDNS) != 0 {
		t.Fatalf("off left interfaces: %v", model.MDNS)
	}
	if rc, _, _ := c.call("PUT", "/api/fw/discovery", map[string]any{"mode": "sometimes"}); rc == 200 {
		t.Fatal("an unknown mode was accepted")
	}
}

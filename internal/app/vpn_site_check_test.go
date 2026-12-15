package app

import (
	"strings"
	"testing"
)

// Two sites that use the same range are told so before anything is made.
func TestSiteRangeCheckFlagsOverlap(t *testing.T) {
	c, _, _ := siteBox(t, "192.168.1.1/24")
	rc, m, raw := c.call("POST", "/api/vpn/site/check", map[string]any{"remote_lans": []string{"192.168.1.0/24"}})
	if rc != 200 {
		t.Fatalf("%d %s", rc, raw)
	}
	if m["ok"] != false {
		t.Fatalf("the same range must not be ok: %s", raw)
	}
	clash := m["clash"].([]any)
	if len(clash) != 1 || !strings.Contains(clash[0].(map[string]any)["text"].(string), "192.168.1.0/24") {
		t.Fatalf("%s", raw)
	}
	rc, m, raw = c.call("POST", "/api/vpn/site/check", map[string]any{"remote_lans": []string{"192.168.77.0/24", "10.20.0.0/16", "  ", "nonsense"}})
	if rc != 200 || m["ok"] != true || len(m["clash"].([]any)) != 0 {
		t.Fatalf("different ranges are fine: %d %s", rc, raw)
	}
	if u := m["unread"].([]any); len(u) != 1 || u[0] != "nonsense" {
		t.Fatalf("unread: %s", raw)
	}
	if ours := m["ours"].([]any); len(ours) == 0 {
		t.Fatalf("our own networks are listed so the other side can avoid them: %s", raw)
	}
	// A code from the first site is read too.
	code, err := encodeSiteCode(sitePairing{V: 1, ALans: []string{"192.168.1.0/24"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, m, _ = c.call("POST", "/api/vpn/site/check", map[string]any{"code": code}); m["ok"] != false {
		t.Fatalf("a code with the same range must not be ok: %v", m)
	}
}

func TestSiteLinkTestSteps(t *testing.T) {
	now := int64(10000)
	good := VPNView{Enabled: true, Port: 51820, Networks: []string{"192.168.50.0/24"},
		Peers: []PeerView{{LastSeen: now - 30, Rx: 5000, Tx: 7000}}}
	if r := testSiteLink(good, now); !r.OK || !strings.Contains(r.Summary, "works") || len(r.Steps) != 4 {
		t.Fatalf("%+v", r)
	}
	for name, tc := range map[string]struct {
		v    VPNView
		want string
	}{
		"off":     {VPNView{Enabled: false, Networks: []string{"10.1.0.0/24"}}, "Turn the link on"},
		"never":   {VPNView{Enabled: true, Port: 51999, Networks: []string{"10.1.0.0/24"}, Peers: []PeerView{{}}}, "UDP port 51999"},
		"stale":   {VPNView{Enabled: true, Networks: []string{"10.1.0.0/24"}, Peers: []PeerView{{LastSeen: now - 3600, Rx: 1, Tx: 1}}}, "worked before"},
		"oneway":  {VPNView{Enabled: true, Networks: []string{"10.1.0.0/24"}, Peers: []PeerView{{LastSeen: now - 10, Tx: 900}}}, "not sending anything back"},
		"nothing": {VPNView{Enabled: true, Networks: []string{"10.1.0.0/24"}, Peers: []PeerView{{LastSeen: now - 10}}}, "nothing has crossed"},
		"nonets":  {VPNView{Enabled: true, Peers: []PeerView{{LastSeen: now - 10, Rx: 1, Tx: 1}}}, "create it again"},
	} {
		r := testSiteLink(tc.v, now)
		if r.OK || !strings.Contains(r.Summary, tc.want) {
			t.Errorf("%s: %+v (want %q)", name, r, tc.want)
		}
	}
}

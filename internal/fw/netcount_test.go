package fw

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestNetCountScriptOnlyCounts(t *testing.T) {
	s := NetCountScript([]string{"eth1.20", "eth0", "eth1"})
	for _, bad := range []string{"accept\n", "drop", "reject", "queue", "dnat", "snat", "masquerade"} {
		// the only accept is each chain's policy
		if bad == "accept\n" {
			if strings.Count(s, "accept") != 2 {
				t.Fatalf("only the two chain policies may say accept:\n%s", s)
			}
			continue
		}
		if strings.Contains(s, bad) {
			t.Fatalf("the counting table must never carry %q:\n%s", bad, s)
		}
	}
	for _, want := range []string{`iifname "eth1.20" counter comment "rx:eth1.20"`, `oifname "eth0" counter comment "tx:eth0"`, "hook prerouting", "hook postrouting"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q:\n%s", want, s)
		}
	}
	if strings.Index(s, `"eth0"`) > strings.Index(s, `"eth1"`) {
		t.Fatal("interfaces should be in a fixed order")
	}
}

// With real packets: each network's own interface is counted exactly, in both directions, one network
// never shows up on another, and the table passes the traffic exactly as it would have without it.
func TestNetCountersAreExactPerInterface(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root")
	}
	for _, b := range []string{"ip", "python3"} {
		if _, err := exec.LookPath(b); err != nil {
			t.Skipf("needs %s", b)
		}
	}
	sh := func(cmd string) string {
		out, err := exec.Command("sh", "-c", cmd).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", cmd, err, out)
		}
		return string(out)
	}
	if out, err := exec.Command("ip", "netns", "add", "ghnc1").CombinedOutput(); err != nil {
		t.Skipf("no network namespaces: %s", out)
	}
	sh("ip netns add ghncg; ip netns add ghnc2; ip netns add ghnc3")
	defer exec.Command("sh", "-c", "ip netns del ghnc1; ip netns del ghncg; ip netns del ghnc2; ip netns del ghnc3").Run()
	// Three networks on the gateway: eth1 and eth2 carry traffic, eth3 stays quiet.
	sh(`set -e
ip link add ghn1 type veth peer name eth1 netns ghncg
ip link add ghn2 type veth peer name eth2 netns ghncg
ip link add ghn3 type veth peer name eth3 netns ghncg
ip link set ghn1 netns ghnc1; ip link set ghn2 netns ghnc2; ip link set ghn3 netns ghnc3
# IPv6 neighbour and multicast chatter is real traffic the table rightly counts; keep it out of the byte arithmetic.
for n in ghnc1 ghnc2 ghnc3 ghncg; do ip netns exec $n sysctl -qw net.ipv6.conf.all.disable_ipv6=1 net.ipv6.conf.default.disable_ipv6=1 || true; done
ip -n ghnc1 addr add 10.1.0.2/24 dev ghn1; ip -n ghnc1 link set ghn1 up; ip -n ghnc1 route add default via 10.1.0.1
ip -n ghnc2 addr add 10.2.0.2/24 dev ghn2; ip -n ghnc2 link set ghn2 up; ip -n ghnc2 route add default via 10.2.0.1
ip -n ghnc3 addr add 10.3.0.2/24 dev ghn3; ip -n ghnc3 link set ghn3 up
ip -n ghncg addr add 10.1.0.1/24 dev eth1; ip -n ghncg addr add 10.2.0.1/24 dev eth2; ip -n ghncg addr add 10.3.0.1/24 dev eth3
ip -n ghncg link set eth1 up; ip -n ghncg link set eth2 up; ip -n ghncg link set eth3 up
ip netns exec ghncg sysctl -qw net.ipv4.ip_forward=1`)

	ap := NewApplier(t.TempDir())
	ap.Netns = "ghncg"
	if _, err := ap.NetCounters(); err == nil {
		t.Fatal("before the table is loaded, reading it is an error so the caller can fall back")
	}
	if err := ap.SetNetCounters([]string{"eth1", "eth2", "eth3"}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	os.WriteFile(dir+"/srv.py", []byte(`import socket
s=socket.socket(socket.AF_INET,socket.SOCK_DGRAM); s.bind(("10.2.0.2",9000)); s.settimeout(4)
try:
    while True:
        d,a=s.recvfrom(2000); s.sendto(b"y"*1000,a)
except Exception: pass
`), 0o644)
	os.WriteFile(dir+"/cli.py", []byte(`import socket
s=socket.socket(socket.AF_INET,socket.SOCK_DGRAM); s.settimeout(1)
got=0
for i in range(20):
    s.sendto(b"x"*500,("10.2.0.2",9000))
    try:
        s.recvfrom(2000); got+=1
    except Exception: pass
print(got)
`), 0o644)
	srv := exec.Command("ip", "netns", "exec", "ghnc2", "python3", dir+"/srv.py")
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer srv.Process.Kill()
	exec.Command("sleep", "0.5").Run()
	got := strings.TrimSpace(sh("ip netns exec ghnc1 python3 " + dir + "/cli.py"))
	if got != "20" {
		t.Fatalf("the counting table must not lose traffic: %s of 20 replies arrived", got)
	}
	cs, err := ap.NetCounters()
	if err != nil {
		t.Fatal(err)
	}
	// 20 datagrams of 500 bytes forwarded from eth1 to eth2, 1000 bytes back, 28 bytes of IP and UDP header each.
	want := map[string]NetCount{
		"eth1": {Rx: 20 * 528, Tx: 20 * 1028},
		"eth2": {Rx: 20 * 1028, Tx: 20 * 528},
		"eth3": {},
	}
	for k, w := range want {
		if cs[k] != w {
			t.Fatalf("%s counted %+v, want %+v (all: %v)", k, cs[k], w, cs)
		}
	}

	// Rebuilding for a different set of networks: a network added gets its counter, one removed loses it.
	if err := ap.SetNetCounters([]string{"eth2", "eth3"}); err != nil {
		t.Fatal(err)
	}
	cs, _ = ap.NetCounters()
	if _, has := cs["eth1"]; has || len(cs) != 2 {
		t.Fatalf("after the rebuild only eth2 and eth3 are counted: %v", cs)
	}
	// Loading (and replacing) the real ruleset leaves the counting table alone, and the other way round.
	script, err := Compile(DefaultModel([]string{"eth3"}, []string{"eth1", "eth2"}))
	if err != nil {
		t.Fatal(err)
	}
	if err := ap.run(script, false); err != nil {
		t.Fatal(err)
	}
	if err := ap.run(script, false); err != nil {
		t.Fatal(err)
	}
	if cs, err = ap.NetCounters(); err != nil || len(cs) != 2 {
		t.Fatalf("applying the firewall must not remove the counting table: %v %v", cs, err)
	}
	if err := ap.SetNetCounters([]string{"eth2", "eth3"}); err != nil {
		t.Fatal(err)
	}
	if out, err := ap.nftCmd("list", "table", "inet", tableName).CombinedOutput(); err != nil || !strings.Contains(string(out), "table inet "+tableName) {
		t.Fatalf("reloading the counters must not remove the real firewall: %v %s", err, out)
	}
	if err := ap.SetNetCounters(nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ap.NetCounters(); err == nil {
		t.Fatal("an empty list removes the table")
	}
}

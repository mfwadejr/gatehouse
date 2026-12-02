package fw

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Counting how much each network carries, exactly.
//
// The kernel's counter for a port includes every VLAN riding on it, counted a different way (on the
// wire, with each packet's own headers) from the VLAN's own counter (one large chunk, headers counted
// once). Subtracting one from the other leaves a few percent of the VLAN's speed on the port. So each
// network's traffic is counted by the firewall instead, by interface name, in the same way for every
// kind of network: one counter for what arrives on the interface and one for what leaves it.
//
// The counters live in a table of their own. It has no accept, drop or any other verdict, so it can
// never change what is allowed. It is not part of the firewall rules a person edits or of Review and
// apply, and loading or removing it never touches the real ruleset.

// NetCountTable is the name of the counting table.
const NetCountTable = "nw_netcount"

// NetCountScript is the script that (re)creates the counting table for these interfaces.
func NetCountScript(ifaces []string) string {
	names := append([]string(nil), ifaces...)
	sort.Strings(names)
	var b strings.Builder
	b.WriteString("# NopeWarden network counters: counting only, nothing here allows or blocks anything.\n")
	fmt.Fprintf(&b, "add table inet %s\ndelete table inet %s\n", NetCountTable, NetCountTable)
	fmt.Fprintf(&b, "table inet %s {\n", NetCountTable)
	b.WriteString("\tchain rx {\n\t\ttype filter hook prerouting priority -300; policy accept;\n")
	for _, n := range names {
		fmt.Fprintf(&b, "\t\tiifname %q counter comment %q\n", n, "rx:"+n)
	}
	b.WriteString("\t}\n\tchain tx {\n\t\ttype filter hook postrouting priority 300; policy accept;\n")
	for _, n := range names {
		fmt.Fprintf(&b, "\t\toifname %q counter comment %q\n", n, "tx:"+n)
	}
	b.WriteString("\t}\n}\n")
	return b.String()
}

// NetCount is what one interface has received and sent, in bytes, since the table was loaded.
type NetCount struct {
	Rx uint64 `json:"rx"`
	Tx uint64 `json:"tx"`
}

// SetNetCounters loads the counting table for these interfaces, replacing any earlier one. An empty
// list removes it.
func (a *Applier) SetNetCounters(ifaces []string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(ifaces) == 0 {
		return a.run(fmt.Sprintf("add table inet %s\ndelete table inet %s\n", NetCountTable, NetCountTable), false)
	}
	return a.run(NetCountScript(ifaces), false)
}

// NetCounters reads the counting table. It is an error when the table is not there, so the caller
// can fall back to the kernel's own counters.
func (a *Applier) NetCounters() (map[string]NetCount, error) {
	out, err := a.nftCmd("-j", "list", "table", "inet", NetCountTable).Output()
	if err != nil {
		return nil, fmt.Errorf("the network counters are not loaded")
	}
	var doc struct {
		Nftables []struct {
			Rule *struct {
				Comment string                       `json:"comment"`
				Expr    []map[string]json.RawMessage `json:"expr"`
			} `json:"rule"`
		} `json:"nftables"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		return nil, err
	}
	res := map[string]NetCount{}
	for _, it := range doc.Nftables {
		if it.Rule == nil {
			continue
		}
		dir, name, ok := strings.Cut(it.Rule.Comment, ":")
		if !ok || (dir != "rx" && dir != "tx") {
			continue
		}
		var c Counter
		for _, e := range it.Rule.Expr {
			if raw, ok := e["counter"]; ok {
				json.Unmarshal(raw, &c)
			}
		}
		n := res[name]
		if dir == "rx" {
			n.Rx += c.Bytes
		} else {
			n.Tx += c.Bytes
		}
		res[name] = n
	}
	return res, nil
}

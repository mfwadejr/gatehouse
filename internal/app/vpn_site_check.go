package app

import (
	"fmt"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"nopewarden/internal/api"
)

// Two things that make a site link simple to get right: telling a person up front when the two
// sites use the same address range (nothing can be routed between them then), and a Test the link
// button that says in plain words which part is not working yet.

type siteClash struct {
	Remote string `json:"remote"`
	Ours   string `json:"ours"`
	Text   string `json:"text"`
}

type siteCheck struct {
	OK     bool        `json:"ok"`
	Ours   []string    `json:"ours"`   // the networks here, which the other site must not use
	Clash  []siteClash `json:"clash"`  // the other site's networks that collide with ours
	Unread []string    `json:"unread"` // things typed that are not a network yet
}

// checkSiteRanges compares the other site's networks with everything already used here.
func (a *App) checkSiteRanges(remotes []string, extra []netip.Prefix) siteCheck {
	out := siteCheck{Ours: a.siteLans(a.Config), Clash: []siteClash{}, Unread: []string{}}
	used := append(a.usedPrefixes(a.Config), extra...)
	for _, r := range remotes {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		p, err := mustPrefix(r)
		if err != nil {
			out.Unread = append(out.Unread, r)
			continue
		}
		if u, clash := overlapping(p, used); clash {
			out.Clash = append(out.Clash, siteClash{Remote: p.String(), Ours: u.String(), Text: clashText(p, u)})
		}
	}
	out.OK = len(out.Clash) == 0
	return out
}

func clashText(remote, ours netip.Prefix) string {
	if remote == ours {
		return fmt.Sprintf("The other site uses %s, and so does this one. Two joined sites need different ranges, or traffic cannot tell them apart. Change one of them first: here on the Networks page, or on the other site's router.", remote)
	}
	return fmt.Sprintf("The other site's %s overlaps %s, which is used here. Two joined sites need different ranges. Change one of them first: here on the Networks page, or on the other site's router.", remote, ours)
}

func (a *App) vpnSiteCheck(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
	var in struct {
		RemoteLANs []string `json:"remote_lans"`
		Code       string   `json:"code"` // a code from the first site: its networks are checked
	}
	if !api.Decode(w, r, &in) {
		return
	}
	remotes := in.RemoteLANs
	if strings.TrimSpace(in.Code) != "" {
		if p, err := decodeSiteCode(in.Code); err == nil {
			remotes = append(remotes, p.ALans...)
		}
	}
	api.JSON(w, 200, a.checkSiteRanges(remotes, nil))
}

type siteStep struct {
	Text string `json:"text"`
	OK   bool   `json:"ok"`
}

type siteTest struct {
	OK      bool       `json:"ok"`
	Summary string     `json:"summary"`
	Steps   []siteStep `json:"steps"`
}

// testSiteLink turns what is known about a site link into steps a person can follow. The first step
// that fails also says what to look at.
func testSiteLink(v VPNView, now int64) siteTest {
	t := siteTest{Steps: []siteStep{}}
	add := func(ok bool, text string) { t.Steps = append(t.Steps, siteStep{Text: text, OK: ok}) }
	var p PeerView
	if len(v.Peers) > 0 {
		p = v.Peers[0]
	}
	var help string
	if v.Enabled {
		add(true, "The link is turned on here.")
	} else {
		add(false, "The link is turned off here.")
		help = "Turn the link on, then test again."
	}
	contact := p.LastSeen > 0 && now-p.LastSeen < handshakeStale
	switch {
	case !v.Enabled:
		add(false, "Contact with the other site: not tried while the link is off.")
	case contact:
		add(true, fmt.Sprintf("The other site answered %s ago.", ago(now-p.LastSeen)))
	case p.LastSeen > 0:
		add(false, fmt.Sprintf("The other site last answered %s ago.", ago(now-p.LastSeen)))
		if help == "" {
			help = "It worked before, so check that the other site is on and online. If its internet address changed, the link resumes by itself once it can reach this router again, usually within a minute or two. Test again in a moment."
		}
	default:
		add(false, "The other site has not answered yet.")
		if help == "" {
			help = fmt.Sprintf("Check that the other site is finished (it has the code, or this router's key, address and UDP port %d), that its internet works, and that at least one side can be reached from the internet: a public address, or UDP port %d forwarded to it.", v.Port, v.Port)
		}
	}
	both := p.Rx > 0 && p.Tx > 0
	switch {
	case !contact:
		add(false, "Data both ways: not known until the other site answers.")
	case both:
		add(true, fmt.Sprintf("Data has passed both ways (%s received, %s sent).", byteText(p.Rx), byteText(p.Tx)))
	case p.Tx > 0:
		add(false, "This site is sending, but nothing has come back yet.")
		if help == "" {
			help = "The other site is connected but is not sending anything back. Check that its firewall lets this site's networks in, and that it has routes to them."
		}
	default:
		add(false, "No data has passed yet.")
		if help == "" {
			help = "The tunnel is up but nothing has crossed it yet. Open a device at the other site, or ping an address there, then test again."
		}
	}
	if len(v.Networks) > 0 {
		add(true, "Routes to the other site's networks are set: "+strings.Join(v.Networks, ", ")+".")
	} else {
		add(false, "No networks are set for the other site.")
		if help == "" {
			help = "Remove this link and create it again with the other site's network."
		}
	}
	t.OK = help == ""
	if t.OK {
		t.Summary = "The link works. Both sites can reach each other's networks."
	} else {
		t.Summary = help
	}
	return t
}

func byteText(n int64) string {
	f := float64(n)
	switch {
	case f >= 1<<30:
		return fmt.Sprintf("%.1f GB", f/(1<<30))
	case f >= 1<<20:
		return fmt.Sprintf("%.1f MB", f/(1<<20))
	case f >= 1<<10:
		return fmt.Sprintf("%.1f KB", f/(1<<10))
	}
	return fmt.Sprintf("%d bytes", n)
}

func (a *App) vpnSiteTest(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
	var id int64
	if _, err := fmt.Sscanf(r.PathValue("id"), "%d", &id); err != nil || id <= 0 {
		fail(w, fmt.Errorf("that link was not found"))
		return
	}
	a.refreshVPN()
	a.vpn.mu.Lock()
	views := a.vpn.snap.Views
	a.vpn.mu.Unlock()
	for _, v := range views {
		if v.ID == id && v.Kind == "wireguard" && v.Site {
			api.JSON(w, 200, testSiteLink(v, time.Now().Unix()))
			return
		}
	}
	fail(w, fmt.Errorf("that link was not found"))
}

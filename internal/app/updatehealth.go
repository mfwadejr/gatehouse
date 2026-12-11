package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// healthSnap is how the services a router must keep running looked at one moment.
type healthSnap struct {
	DNS      bool  `json:"dns"`      // something answers on port 53
	DHCP     bool  `json:"dhcp"`     // the DHCP server is listening
	Internet bool  `json:"internet"` // at least one connection is up (or none is being checked)
	At       int64 `json:"at"`
}

// healthView is what the Updates page shows about the last run.
type healthView struct {
	Before  healthSnap `json:"before"`
	After   healthSnap `json:"after"`
	Lost    []string   `json:"lost,omitempty"` // things that worked before the run and do not now
	Checked bool       `json:"checked"`
}

func (a *App) healthNow() healthSnap {
	return healthSnap{
		DNS:      portListening("udp", 53) || portListening("tcp", 53),
		DHCP:     portListening("udp", 67),
		Internet: !a.internetLooksDown(),
		At:       time.Now().Unix(),
	}
}

// saveHealthBefore remembers how things look just before an update starts.
func (a *App) saveHealthBefore() {
	b, _ := json.Marshal(a.healthNow())
	a.Config.SetSetting(updateHealthSetting, string(b))
}

func healthLost(before, after healthSnap) []string {
	var out []string
	if before.DNS && !after.DNS {
		out = append(out, "DNS is not answering")
	}
	if before.DHCP && !after.DHCP {
		out = append(out, "DHCP is not running")
	}
	if before.Internet && !after.Internet {
		out = append(out, "the internet connection is down")
	}
	return out
}

func (a *App) healthBefore() (healthSnap, bool) {
	var s healthSnap
	raw := a.Config.Setting(updateHealthSetting, "")
	if raw == "" || json.Unmarshal([]byte(raw), &s) != nil {
		return s, false
	}
	return s, true
}

// reportHealth compares the services with how they were before the last run and, if anything that
// worked does not any more, says so loudly. The console has only just restarted, so it looks for up
// to a minute before it gives up.
func (a *App) reportHealth() {
	before, ok := a.healthBefore()
	if !ok {
		return
	}
	a.Config.SetSetting(updateHealthSetting, "")
	go func() {
		var after healthSnap
		var lost []string
		for i := 0; i < 7; i++ {
			after = a.healthNow()
			if lost = healthLost(before, after); len(lost) == 0 {
				break
			}
			time.Sleep(10 * time.Second)
		}
		b, _ := json.Marshal(healthView{Before: before, After: after, Lost: lost, Checked: true})
		a.Config.SetSetting("update.health_after", string(b))
		if len(lost) > 0 {
			a.event("system", "error", "After the update, something stopped working",
				fmt.Sprintf("Before the update it worked, and now %s. Check Diagnostics, and restart the services or undo the update if it does not come back.", strings.Join(lost, " and ")))
		}
	}()
}

func (a *App) healthAfter() *healthView {
	raw := a.Config.Setting("update.health_after", "")
	if raw == "" {
		return nil
	}
	var h healthView
	if json.Unmarshal([]byte(raw), &h) != nil {
		return nil
	}
	return &h
}

package app

import (
	"strings"
	"testing"
)

func impRows(cells ...map[string]string) importReq {
	var r importReq
	for i, c := range cells {
		r.Rows = append(r.Rows, importRowIn{N: i + 2, Cells: c})
	}
	return r
}

func TestImportMacFormats(t *testing.T) {
	for _, in := range []string{"AA:BB:CC:00:11:22", "aa-bb-cc-00-11-22", "aabb.cc00.1122", "aabbcc001122", " AABBCC001122 "} {
		if m, ok := normMAC(in); !ok || m != "aa:bb:cc:00:11:22" {
			t.Fatalf("%q -> %q %v", in, m, ok)
		}
	}
	for _, in := range []string{"", "aa:bb:cc", "zz:bb:cc:00:11:22", "aa:bb:cc:00:11:22:33"} {
		if _, ok := normMAC(in); ok {
			t.Fatalf("%q should not be accepted", in)
		}
	}
}

func TestImportCheckApplyAndUndo(t *testing.T) {
	c, _, ids := bulkBox(t)
	a := c.app
	req := impRows(
		map[string]string{"mac": "AABBCC001122", "name": "New cam", "network": "Cameras", "notes": "hall"},
		map[string]string{"mac": "aa-bb-cc-00-00-0b", "name": "Renamed B", "network": "", "notes": ""},
		map[string]string{"mac": "aa:bb:cc:00:00:0c", "name": "", "network": "Streming"},
		map[string]string{"mac": "nonsense"},
		map[string]string{"mac": "aa:bb:cc:00:11:22", "name": "dup"},
		map[string]string{"mac": "aa:bb:cc:00:00:0e", "reserved": "10.9.9.9"},
	)
	rc, m, raw := c.call("POST", "/api/devices/import/check", req)
	if rc != 200 {
		t.Fatalf("check %d %s", rc, raw)
	}
	if m["add"].(float64) != 1 || m["update"].(float64) != 1 || m["problem"].(float64) != 4 {
		t.Fatalf("counts: %v", m)
	}
	rows := m["rows"].([]any)
	fix := rows[2].(map[string]any)["fix"].(map[string]any)
	if fix["value"] != "Streaming" {
		t.Fatalf("suggestion: %v", rows[2])
	}
	if strings.Contains(rows[3].(map[string]any)["note"].(string), "aa:bb:cc:dd:ee:ff") == false {
		t.Fatalf("bad mac note: %v", rows[3])
	}
	// Checking changed nothing.
	if n := countDevices(a); n != 4 {
		t.Fatalf("check added devices: %d", n)
	}

	// Blank cells keep by default (the update mode), so b keeps its (empty) notes and name changes.
	rc, rep, raw := c.call("POST", "/api/devices/import/apply", req)
	if rc != 200 || rep["added"].(float64) != 1 || rep["updated"].(float64) != 1 {
		t.Fatalf("apply %d %s", rc, raw)
	}
	var name, ov string
	a.Config.QueryRow(`SELECT name,override_iface FROM devices WHERE mac='aa:bb:cc:00:11:22'`).Scan(&name, &ov)
	if name != "New cam" || ov != "eth1.20" {
		t.Fatalf("added device: %q %q", name, ov)
	}
	a.Config.QueryRow(`SELECT name FROM devices WHERE id=?`, ids["b"]).Scan(&name)
	if name != "Renamed B" {
		t.Fatalf("b: %q", name)
	}

	// Run again: everything now matches.
	_, again, _ := c.call("POST", "/api/devices/import/check", impRows(req.Rows[0].Cells, req.Rows[1].Cells))
	if again["same"].(float64) != 2 {
		t.Fatalf("second check: %v", again)
	}

	// Undo removes the added one and restores b.
	rc, _, raw = c.call("POST", "/api/devices/import/undo", map[string]any{"id": rep["undo"]})
	if rc != 200 {
		t.Fatalf("undo %d %s", rc, raw)
	}
	if countDevices(a) != 4 {
		t.Fatal("undo should remove the added device")
	}
	a.Config.QueryRow(`SELECT name FROM devices WHERE id=?`, ids["b"]).Scan(&name)
	if name != "dev-b" {
		t.Fatalf("b after undo: %q", name)
	}
}

func countDevices(a *App) int {
	var n int
	a.Config.QueryRow(`SELECT COUNT(*) FROM devices`).Scan(&n)
	return n
}

func TestImportModesAndReservations(t *testing.T) {
	c, _, ids := bulkBox(t)
	a := c.app
	// skip: existing devices are left alone.
	_, m, _ := c.call("POST", "/api/devices/import/check", map[string]any{"mode": "skip", "rows": []any{map[string]any{"n": 2, "cells": map[string]string{"mac": "aa:bb:cc:00:00:0a", "name": "x"}}}})
	if m["skip"].(float64) != 1 {
		t.Fatalf("skip: %v", m)
	}
	// clear: a blank network takes the override off device a; update mode would keep it.
	req := func(mode string) map[string]any {
		return map[string]any{"mode": mode, "rows": []any{map[string]any{"n": 2, "cells": map[string]string{"mac": "aa:bb:cc:00:00:0a", "network": ""}}}}
	}
	_, m, _ = c.call("POST", "/api/devices/import/check", req("update"))
	if m["same"].(float64) != 1 {
		t.Fatalf("update keeps blanks: %v", m)
	}
	rc, _, raw := c.call("POST", "/api/devices/import/apply", req("clear"))
	if rc != 200 || ovOf(a, ids["a"]) != "" {
		t.Fatalf("clear: %d %s %q", rc, raw, ovOf(a, ids["a"]))
	}
	// A reservation: inside the pool works, outside is a problem, a clash is a problem.
	ok := map[string]any{"rows": []any{map[string]any{"n": 2, "cells": map[string]string{"mac": "aa:bb:cc:00:00:0b", "network": "Streaming", "reserved": "192.168.20.150"}}}}
	rc, rep, raw := c.call("POST", "/api/devices/import/apply", ok)
	if rc != 200 || rep["reservations"].(float64) != 1 {
		t.Fatalf("reserve: %d %s", rc, raw)
	}
	clash := map[string]any{"rows": []any{map[string]any{"n": 2, "cells": map[string]string{"mac": "aa:bb:cc:00:00:0c", "network": "Streaming", "reserved": "192.168.20.150"}}}}
	_, m, _ = c.call("POST", "/api/devices/import/check", clash)
	if m["problem"].(float64) != 1 {
		t.Fatalf("clash: %v", m)
	}
}

func TestImportReadsCSVAndExcelAndRoundTrips(t *testing.T) {
	c, _, _ := bulkBox(t)
	a := c.app
	f, err := parseImportFile([]byte("\xef\xbb\xbfMAC Address;Alias;Network\naabbcc001122;Cam;Cameras\n\n"))
	if err != nil || f.Count != 1 || f.Guess["MAC Address"] != "mac" || f.Guess["Alias"] != "name" || f.Guess["Network"] != "network" {
		t.Fatalf("csv: %v %+v", err, f)
	}
	// Our own export, with the Same as Import preset, reads back and matches.
	cols, rows, nets, _ := a.devExportTable(devExportReq{Scope: "all", Preset: "import"})
	x := devicesXLSX(cols, rows, nets)
	g, err := parseImportFile(x)
	if err != nil || g.Count != 4 {
		t.Fatalf("xlsx: %v %+v", err, g)
	}
	want := map[string]string{"Hardware address": "mac", "Name": "name", "Override network": "network", "Profile": "profile", "Device groups": "groups", "Reserved address": "reserved", "Notes": "notes"}
	for h, fld := range want {
		if g.Guess[h] != fld {
			t.Fatalf("%s mapped to %q", h, g.Guess[h])
		}
	}
	req := importReq{}
	for i, r := range g.Rows {
		cells := map[string]string{}
		for j, h := range g.Columns {
			if fld := g.Guess[h]; fld != "" {
				cells[fld] = r[j]
			}
		}
		req.Rows = append(req.Rows, importRowIn{N: i + 2, Cells: cells})
	}
	p, err := a.importPlanFor(req)
	if err != nil || p.Same != 4 || p.Add+p.Update+p.Problem != 0 {
		t.Fatalf("round trip should change nothing: %v %+v", err, p)
	}
	if _, err := parseImportFile([]byte("Name\n")); err == nil {
		t.Fatal("a file with no devices is refused")
	}
}

package app

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"io"
	"strings"
	"testing"
)

func TestDeviceExportFormatsAndScope(t *testing.T) {
	c, _, ids := bulkBox(t)
	a := c.app
	a.Config.Exec(`UPDATE devices SET notes='front door, "north"' WHERE id=?`, ids["a"])

	// Everything, as CSV: a Network column first, the chosen columns after, quoting kept.
	in := devExportReq{Format: "csv", Scope: "all", Columns: []string{"name", "mac", "override", "notes"}}
	cols, rows, nets, err := a.devExportTable(in)
	if err != nil || len(rows) != 4 || len(nets) != 4 || len(cols) != 4 {
		t.Fatalf("all: %v %d %d", err, len(rows), len(cols))
	}
	found := false
	for _, r := range rows {
		if r[0] == "dev-a" {
			found = true
			if r[2] != "Cameras" || r[3] != `front door, "north"` {
				t.Fatalf("row a: %v", r)
			}
		}
	}
	if !found {
		t.Fatal("dev-a missing")
	}

	// Ticked devices only.
	_, rows, _, _ = a.devExportTable(devExportReq{Scope: "ids", IDs: []int64{ids["b"], ids["c"]}, Columns: []string{"name"}})
	if len(rows) != 2 {
		t.Fatalf("ids scope: %v", rows)
	}
	// A preset, and a bad request.
	cols, _, _, _ = a.devExportTable(devExportReq{Scope: "all", Preset: "import"})
	if len(cols) != 7 || cols[0].Key != "mac" {
		t.Fatalf("preset: %v", cols)
	}
	if _, _, _, err := a.devExportTable(devExportReq{Scope: "all", Columns: []string{"nonsense"}}); err == nil {
		t.Fatal("no valid column should be refused")
	}

	// Through the route, each format reads back.
	post := func(f string) []byte {
		rc, _, raw := c.call("POST", "/api/devices/export", map[string]any{"format": f, "scope": "all", "columns": []string{"name", "mac", "network", "notes"}})
		if rc != 200 {
			t.Fatalf("%s: %d %s", f, rc, raw)
		}
		return []byte(raw)
	}
	recs, err := csv.NewReader(bytes.NewReader(post("csv"))).ReadAll()
	if err != nil || len(recs) != 5 || recs[0][0] != "Network" || recs[0][1] != "Name" {
		t.Fatalf("csv: %v %v", err, recs)
	}
	if !strings.Contains(string(post("json")), `"mac": "aa:bb:cc:00:00:0a"`) {
		t.Fatal("json lacks the device")
	}
	if p := post("pdf"); !bytes.HasPrefix(p, []byte("%PDF-")) {
		t.Fatal("pdf header")
	}
	x := post("xlsx")
	zr, err := zip.NewReader(bytes.NewReader(x), int64(len(x)))
	if err != nil {
		t.Fatal(err)
	}
	var sheet1, wb string
	for _, f := range zr.File {
		rd, _ := f.Open()
		b, _ := io.ReadAll(rd)
		rd.Close()
		switch f.Name {
		case "xl/worksheets/sheet1.xml":
			sheet1 = string(b)
		case "xl/workbook.xml":
			wb = string(b)
		}
	}
	if !strings.Contains(wb, `name="All devices"`) || !strings.Contains(sheet1, "dev-a") || !strings.Contains(sheet1, "aa:bb:cc:00:00:0a") {
		t.Fatalf("xlsx content: %s | %s", wb, sheet1)
	}
}

func TestXlsxSheetNamesAreSafeAndUnique(t *testing.T) {
	used := map[string]bool{}
	a := xlsxSheetName("Guest/IoT: [lab]?", used)
	b := xlsxSheetName("guest/iot: [lab]?", used)
	if strings.ContainsAny(a, `[]:*?/\`) || a == b || len(b) > 31 {
		t.Fatalf("%q %q", a, b)
	}
	if n := xlsxSheetName(strings.Repeat("x", 50), used); len(n) != 31 {
		t.Fatalf("long: %q", n)
	}
}

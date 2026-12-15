package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// The built-in catalog only holds lists Firebog ticks, each with a home for its source.
func TestCatalogIsSound(t *testing.T) {
	cats := map[string]bool{}
	for _, c := range catalogCategories {
		cats[c.Key] = true
	}
	keys, urls := map[string]bool{}, map[string]bool{}
	for _, e := range listCatalog {
		switch {
		case e.Key == "" || keys[e.Key]:
			t.Errorf("duplicate or empty key %q", e.Key)
		case urls[e.URL]:
			t.Errorf("%s: duplicate address", e.Key)
		case !strings.HasPrefix(e.URL, "https://"):
			t.Errorf("%s: not https", e.Key)
		case !cats[e.Category]:
			t.Errorf("%s: unknown category %q", e.Key, e.Category)
		case e.Source == "" || !strings.HasPrefix(e.SourceURL, "https://"):
			t.Errorf("%s: each list names its own source", e.Key)
		case !e.Firebog:
			t.Errorf("%s: only Firebog's green-ticked lists are offered", e.Key)
		case e.Descr == "" || e.Size == "":
			t.Errorf("%s: needs a description and a size", e.Key)
		}
		keys[e.Key], urls[e.URL] = true, true
	}
	// The malware category must not depend on the URLhaus export that now needs a sign-in.
	for _, c := range categoryCatalog {
		if strings.Contains(c.URL, "urlhaus") {
			t.Errorf("category %s still uses URLhaus", c.Key)
		}
	}
	for _, e := range listCatalog {
		if strings.Contains(e.URL, "urlhaus") {
			t.Errorf("%s uses URLhaus", e.Key)
		}
	}
}

func TestCatalogAddAndPreview(t *testing.T) {
	c, _, _ := siteBox(t, "192.168.1.1/24")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("0.0.0.0 fresh-one.example\n0.0.0.0 fresh-two.example\n0.0.0.0 fresh-one.example\n"))
	}))
	defer srv.Close()
	c.app.Lists.AllowPrivate = true
	// A copy of the first entry that points at the local server, so nothing leaves the test.
	old := listCatalog[0]
	listCatalog[0].URL = srv.URL + "/list.txt"
	listCatalog[0].Format = "hosts"
	defer func() { listCatalog[0] = old }()

	rc, m, raw := c.call("GET", "/api/dns/catalog", nil)
	if rc != 200 || len(m["lists"].([]any)) != len(listCatalog) || len(m["sources"].([]any)) == 0 || len(m["categories"].([]any)) != len(catalogCategories) {
		t.Fatalf("%d %s", rc, raw)
	}
	if m["lists"].([]any)[0].(map[string]any)["added"] != false {
		t.Fatal("not added yet")
	}
	rc, m, raw = c.call("POST", "/api/dns/catalog/preview", map[string]any{"key": listCatalog[0].Key})
	if rc != 200 || m["names"].(float64) != 2 || m["new"].(float64) != 2 {
		t.Fatalf("preview counts distinct new names: %d %s", rc, raw)
	}
	if rc, _, _ := c.call("POST", "/api/dns/catalog/preview", map[string]any{"key": "no-such-list"}); rc == 200 {
		t.Fatal("an unknown key must be refused")
	}
	// Preview changed nothing.
	var n int
	c.app.Config.QueryRow(`SELECT count(*) FROM blocklists WHERE url=?`, listCatalog[0].URL).Scan(&n)
	if n != 0 {
		t.Fatal("preview must not add the list")
	}
	if rc, _, raw := c.call("POST", "/api/dns/catalog/add", map[string]any{"key": listCatalog[0].Key}); rc != 200 {
		t.Fatalf("add: %d %s", rc, raw)
	}
	if rc, _, _ := c.call("POST", "/api/dns/catalog/add", map[string]any{"key": listCatalog[0].Key}); rc == 200 {
		t.Fatal("adding twice must be refused")
	}
	_, m, _ = c.call("GET", "/api/dns/catalog", nil)
	if first := m["lists"].([]any)[0].(map[string]any); first["added"] != true {
		t.Fatalf("it shows as added: %v", first)
	}
	// Names the lists now block are not counted as new the next time. Wait for the download, then
	// rebuild what is running here, so the test does not depend on how fast the background work is.
	for i := 0; i < 200; i++ {
		var st string
		c.app.Config.QueryRow(`SELECT status FROM blocklists WHERE url=?`, listCatalog[0].URL).Scan(&st)
		if st == "ok" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err := c.app.Lists.ReloadNow(); err != nil {
		t.Fatal(err)
	}
	_, m, _ = c.call("POST", "/api/dns/catalog/preview", map[string]any{"key": listCatalog[0].Key})
	if m["new"].(float64) != 0 {
		t.Fatalf("after adding, nothing is new: %v", m)
	}
}

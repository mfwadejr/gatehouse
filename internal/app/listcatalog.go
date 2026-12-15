package app

import (
	"errors"
	"net/http"
	"time"

	"nopewarden/internal/api"
)

// The lists NopeWarden offers under DNS, Blocking, Browse lists. The catalog is built in and was
// checked by hand: every entry is one that Firebog (firebog.net) marks with a green tick, which is
// its "least likely to interfere with browsing" tier, and was measured against NopeWarden's two
// starting lists (AdGuard DNS filter and StevenBlack unified hosts) on 15 Dec 2026. A list that
// adds almost nothing new, or that Firebog strikes through, is not here. Nothing outside this box
// is contacted until a person presses Preview or Add.
type catalogEntry struct {
	Key       string `json:"key"`
	Name      string `json:"name"`
	Descr     string `json:"descr"`
	Category  string `json:"category"` // malware, trackers or ads
	URL       string `json:"url"`
	Format    string `json:"format"`
	Source    string `json:"source"`
	SourceURL string `json:"source_url"`
	Firebog   bool   `json:"firebog"`
	Size      string `json:"size"` // about how big it is, as measured
	Warn      string `json:"warn,omitempty"`
}

var catalogCategories = []struct{ Key, Name string }{
	{"malware", "Malware and scams"},
	{"trackers", "Trackers and spying"},
	{"ads", "Ads"},
}

var listCatalog = []catalogEntry{
	{"phishing-army", "Phishing Army (extended)", "Websites that imitate banks, shops and logins to steal passwords and card numbers.", "malware",
		"https://phishing.army/download/phishing_army_blocklist_extended.txt", "auto", "Phishing Army", "https://phishing.army", true, "about 150,000 names, 3 MB", ""},
	{"anti-malware", "Anti-malware hosts", "Servers that spread viruses and other malicious software.", "malware",
		"https://raw.githubusercontent.com/DandelionSprout/adfilt/master/Alternate%20versions%20Anti-Malware%20List/AntiMalwareHosts.txt", "auto", "DandelionSprout's Adfilt", "https://github.com/DandelionSprout/adfilt", true, "about 11,700 names, 0.4 MB", ""},
	{"spam404", "Spam404", "Scam and fraud websites reported by the Spam404 team.", "malware",
		"https://raw.githubusercontent.com/Spam404/lists/master/main-blacklist.txt", "auto", "Spam404", "https://github.com/Spam404/lists", true, "about 8,100 names, 0.1 MB", ""},
	{"stalkerware", "Stalkerware", "Servers used by apps that secretly spy on a partner or family member's phone.", "malware",
		"https://raw.githubusercontent.com/AssoEchap/stalkerware-indicators/master/generated/hosts", "auto", "Echap stalkerware indicators", "https://github.com/AssoEchap/stalkerware-indicators", true, "about 900 names, 20 KB", ""},
	{"cyberhost", "CyberHost malware", "A large collection of malware servers.", "malware",
		"https://lists.cyberhost.uk/malware.txt", "auto", "CyberHost", "https://lists.cyberhost.uk", true, "about 105,000 names, 8 MB", "This is a large list. Preview it first and allow any name you rely on."},
	{"easyprivacy", "EasyPrivacy", "Trackers that follow you from site to site.", "trackers",
		"https://v.firebog.net/hosts/Easyprivacy.txt", "auto", "EasyPrivacy, as converted by Firebog", "https://firebog.net", true, "about 43,000 names, 1 MB", ""},
	{"frogeye", "First-party trackers", "Trackers that hide behind a site's own name, which ordinary lists miss.", "trackers",
		"https://hostfiles.frogeye.fr/firstparty-trackers-hosts.txt", "auto", "Frogeye (Geoffrey Frogeye)", "https://hostfiles.frogeye.fr", true, "about 15,000 names, 0.5 MB", "A few of these names are also used by the site itself. If something stops working, allow the name."},
	{"windows-telemetry", "Windows telemetry", "Servers Windows reports your activity to.", "trackers",
		"https://raw.githubusercontent.com/crazy-max/WindowsSpyBlocker/master/data/hosts/spy.txt", "auto", "WindowsSpyBlocker", "https://github.com/crazy-max/WindowsSpyBlocker", true, "about 350 names, 12 KB", "Blocking Windows telemetry can stop Windows Update on some computers. Allow the name if that happens."},
	{"easylist", "EasyList", "A long-standing ad list. Your starting lists already block most ads, so this adds a smaller extra set.", "ads",
		"https://v.firebog.net/hosts/Easylist.txt", "auto", "EasyList, as converted by Firebog", "https://firebog.net", true, "about 52,000 names, 1 MB", ""},
}

type catalogOut struct {
	catalogEntry
	Added bool  `json:"added"`
	ID    int64 `json:"id,omitempty"`
}

func (a *App) catalogEntryByKey(key string) (catalogEntry, bool) {
	for _, e := range listCatalog {
		if e.Key == key {
			return e, true
		}
	}
	return catalogEntry{}, false
}

func (a *App) catalogAdded(url string) (int64, bool) {
	var id int64
	if err := a.Config.QueryRow(`SELECT id FROM blocklists WHERE url=?`, url).Scan(&id); err != nil {
		return 0, false
	}
	return id, true
}

func (a *App) registerCatalogRoutes() {
	s := a.API
	s.Handle("GET /api/dns/catalog", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		out := []catalogOut{}
		srcs := []map[string]string{}
		seen := map[string]bool{}
		for _, e := range listCatalog {
			o := catalogOut{catalogEntry: e}
			o.ID, o.Added = a.catalogAdded(e.URL)
			out = append(out, o)
			if !seen[e.SourceURL] {
				seen[e.SourceURL] = true
				srcs = append(srcs, map[string]string{"name": e.Source, "url": e.SourceURL})
			}
		}
		cats := []map[string]string{}
		for _, c := range catalogCategories {
			cats = append(cats, map[string]string{"key": c.Key, "name": c.Name})
		}
		api.JSON(w, 200, map[string]any{"lists": out, "categories": cats, "sources": srcs})
	})
	s.HandleAdmin("POST /api/dns/catalog/preview", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		var in struct {
			Key string `json:"key"`
		}
		if !api.Decode(w, r, &in) {
			return
		}
		e, ok := a.catalogEntryByKey(in.Key)
		if !ok {
			fail(w, errors.New("that list is not in the catalog"))
			return
		}
		ctx, cancel := contextTimeout(90 * time.Second)
		defer cancel()
		p, err := a.Lists.Preview(ctx, e.URL, e.Format)
		if err != nil {
			fail(w, errors.New("could not download the list to look at it: "+err.Error()))
			return
		}
		api.JSON(w, 200, p)
	})
	s.HandleAdmin("POST /api/dns/catalog/add", func(w http.ResponseWriter, r *http.Request, c *api.Ctx) {
		var in struct {
			Key string `json:"key"`
		}
		if !api.Decode(w, r, &in) {
			return
		}
		e, ok := a.catalogEntryByKey(in.Key)
		if !ok {
			fail(w, errors.New("that list is not in the catalog"))
			return
		}
		if _, have := a.catalogAdded(e.URL); have {
			fail(w, errors.New("you already have this list"))
			return
		}
		id, err := a.Lists.Add(e.Name, e.URL, e.Format, 24)
		if err != nil {
			fail(w, err)
			return
		}
		go func() {
			ctx, cancel := contextTimeout(2 * time.Minute)
			defer cancel()
			if a.Lists.Refresh(ctx, id) == nil {
				a.reloadLists()
			}
		}()
		api.JSON(w, 200, map[string]int64{"id": id})
	})
}

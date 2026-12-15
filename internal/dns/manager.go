package dnssrv

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"nopewarden/internal/sched"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"nopewarden/internal/store"
)

// ListInfo is a blocklist as the console shows it.
type ListInfo struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	URL       string `json:"url"`
	Format    string `json:"format"`
	Enabled   bool   `json:"enabled"`
	Interval  int    `json:"interval_hours"`
	LastFetch int64  `json:"last_fetch"`
	LastOK    int64  `json:"last_ok"`
	Entries   int    `json:"entries"` // names the list blocks
	Allowed   int    `json:"allowed"` // exceptions ("do not block this") the list carries
	Skipped   int    `json:"skipped"` // lines in a syntax NopeWarden does not use
	Status    string `json:"status"`  // new, downloading, ok, error, stale
	Error     string `json:"error,omitempty"`
	Plain     string `json:"plain,omitempty"` // the error in plain words
	RetryAt   int64  `json:"retry_at,omitempty"`
	Local     bool   `json:"local"`
}

const maxListBytes = 200 << 20

// Manager owns blocklists, custom rules and group assignments, and builds the
// immutable engine the resolver reads.
type Manager struct {
	db       *store.DB
	dir      string
	eng      *engineHolder
	http     *http.Client
	now      func() time.Time
	mu       sync.Mutex // serialises reloads and refreshes
	mu2      sync.Mutex // guards fetching and unique
	OnChange func()
	// Online, when set, says whether the internet answers; a list that failed is tried again at
	// once when this goes from false to true, instead of waiting out its backoff.
	Online func() bool
	// Schedule, when set, says when lists are refreshed (one schedule for every list). Without it each
	// list uses its own interval.
	Schedule func() sched.Spec
	// Hold, when it says true, keeps Reload from changing what is running: a change is waiting to be
	// applied from the Review page and the engine is rebuilt then.
	Hold     func() bool
	fetching map[int64]bool // lists being downloaded right now
	unique   int            // distinct names blocked across all enabled lists
	// AllowFetch lets tests permit loopback URLs; production blocks private addresses.
	AllowPrivate bool
}

func NewManager(db *store.DB, dir string, eng *engineHolder) *Manager {
	os.MkdirAll(dir, 0o750)
	return &Manager{db: db, dir: dir, eng: eng, now: time.Now, fetching: map[int64]bool{},
		http: &http.Client{Timeout: 90 * time.Second}}
}

func (m *Manager) file(id int64) string { return filepath.Join(m.dir, fmt.Sprintf("%d.list", id)) }

// SeedDefaults adds the default group and two well-known lists on first run.
func (m *Manager) SeedDefaults() error {
	var n int
	m.db.QueryRow(`SELECT count(*) FROM groups`).Scan(&n)
	if n > 0 {
		return nil
	}
	tx, err := m.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, g := range []struct {
		name string
		filt int
		desc string
	}{{"Default", 1, "Devices without a group"}, {"Trusted", 0, "No DNS filtering"}, {"Kids", 1, "Filtered, add stricter lists here"}} {
		if _, err := tx.Exec(`INSERT INTO groups(name,filtering,description) VALUES(?,?,?)`, g.name, g.filt, g.desc); err != nil {
			return err
		}
	}
	for _, l := range []struct{ name, url, format string }{
		{"AdGuard DNS filter", "https://adguardteam.github.io/HostlistsRegistry/assets/filter_1.txt", "abp"},
		{"StevenBlack unified hosts", "https://raw.githubusercontent.com/StevenBlack/hosts/master/hosts", "hosts"},
	} {
		res, err := tx.Exec(`INSERT INTO blocklists(name,url,format) VALUES(?,?,?)`, l.name, l.url, l.format)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		if _, err := tx.Exec(`INSERT INTO group_blocklists(group_id,blocklist_id) SELECT id,? FROM groups WHERE name IN ('Default','Kids')`, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Lists returns every blocklist.
func (m *Manager) Lists() ([]ListInfo, error) {
	rows, err := m.db.Query(`SELECT id,name,url,format,enabled,interval_hours,last_fetch,last_ok,entries,allowed,skipped,status,error,retry_at,local FROM blocklists ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ListInfo
	for rows.Next() {
		var l ListInfo
		var en, loc int
		if err := rows.Scan(&l.ID, &l.Name, &l.URL, &l.Format, &en, &l.Interval, &l.LastFetch, &l.LastOK, &l.Entries, &l.Allowed, &l.Skipped, &l.Status, &l.Error, &l.RetryAt, &loc); err != nil {
			return nil, err
		}
		l.Enabled, l.Local = en == 1, loc == 1
		if m.isFetching(l.ID) {
			l.Status = "downloading"
		}
		if l.Status == "error" {
			l.Plain = PlainListError(l.Error)
		}
		if l.Status == "ok" && l.Interval > 0 && l.LastOK > 0 && m.now().Unix()-l.LastOK > int64(l.Interval)*3600*3 {
			l.Status = "stale"
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (m *Manager) isFetching(id int64) bool {
	m.mu2.Lock()
	defer m.mu2.Unlock()
	return m.fetching[id]
}

func (m *Manager) setFetching(id int64, on bool) {
	m.mu2.Lock()
	defer m.mu2.Unlock()
	if on {
		m.fetching[id] = true
	} else {
		delete(m.fetching, id)
	}
}

// UniqueBlocked is how many different names the enabled lists block, counting a name once
// even when several lists carry it.
func (m *Manager) UniqueBlocked() int {
	m.mu2.Lock()
	defer m.mu2.Unlock()
	return m.unique
}

// PlainListError turns the technical text of a failed download into a sentence a person can use.
func PlainListError(e string) string {
	l := strings.ToLower(e)
	switch {
	case e == "":
		return ""
	case strings.Contains(l, "no usable entries"):
		return "The file did not look like a blocklist."
	case strings.Contains(l, "larger than"):
		return "The list is too large to use."
	case strings.Contains(l, "server answered"):
		return "The list's website answered with an error."
	case strings.Contains(l, "lookup") || strings.Contains(l, "dial tcp") || strings.Contains(l, "no such host") || strings.Contains(l, "timeout") ||
		strings.Contains(l, "connection refused") || strings.Contains(l, "unreachable") || strings.Contains(l, "deadline exceeded") || strings.Contains(l, "eof"):
		return "Couldn't reach the list's website."
	}
	return "Couldn't download this list."
}

// retryDelay is how long to wait after the n-th failed download in a row: a minute, 2, 5, 15, 30,
// then an hour, until it works.
func retryDelay(n int) time.Duration {
	steps := []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute, 15 * time.Minute, 30 * time.Minute, time.Hour}
	if n < 0 {
		n = 0
	}
	if n >= len(steps) {
		n = len(steps) - 1
	}
	return steps[n]
}

// Nudge lets lists that failed try again at once, for example when the internet comes back.
func (m *Manager) Nudge() {
	m.db.Exec(`UPDATE blocklists SET retry_at=0 WHERE status='error'`)
}

func validListURL(raw string, allowPrivate bool) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return fmt.Errorf("list address must be an http or https URL")
	}
	if !allowPrivate {
		h := u.Hostname()
		if h == "localhost" || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".lan") {
			return fmt.Errorf("list address must not point at this network")
		}
	}
	return nil
}

// Add creates a URL-based list and fetches it.
func (m *Manager) Add(name, rawURL, format string, intervalHours int) (int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, fmt.Errorf("a name is required")
	}
	if err := validListURL(rawURL, m.AllowPrivate); err != nil {
		return 0, err
	}
	if format == "" {
		format = FormatAuto
	}
	if intervalHours <= 0 {
		intervalHours = 24
	}
	res, err := m.db.Exec(`INSERT INTO blocklists(name,url,format,interval_hours) VALUES(?,?,?,?)`, name, rawURL, format, intervalHours)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return 0, fmt.Errorf("a list with that name already exists")
		}
		return 0, err
	}
	id, _ := res.LastInsertId()
	m.db.Exec(`INSERT INTO group_blocklists(group_id,blocklist_id) SELECT id,? FROM groups WHERE name='Default'`, id)
	return id, nil
}

// AddLocal creates a list from pasted or uploaded text.
func (m *Manager) AddLocal(name, text, format string) (int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, fmt.Errorf("a name is required")
	}
	res, err := m.db.Exec(`INSERT INTO blocklists(name,url,format,local,interval_hours) VALUES(?,?,?,1,0)`, name, "", format)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return 0, fmt.Errorf("a list with that name already exists")
		}
		return 0, err
	}
	id, _ := res.LastInsertId()
	if err := m.store(id, strings.NewReader(text), format); err != nil {
		m.db.Exec(`DELETE FROM blocklists WHERE id=?`, id)
		return 0, err
	}
	m.db.Exec(`INSERT INTO group_blocklists(group_id,blocklist_id) SELECT id,? FROM groups WHERE name='Default'`, id)
	return id, m.Reload()
}

// Delete removes a list and its cached file.
func (m *Manager) Delete(id int64) error {
	if _, err := m.db.Exec(`DELETE FROM blocklists WHERE id=?`, id); err != nil {
		return err
	}
	os.Remove(m.file(id))
	return m.Reload()
}

// store parses r, and only if it yields rules replaces the cached file and the row.
func (m *Manager) store(id int64, r io.Reader, format string) error {
	tmp, err := os.CreateTemp(m.dir, "fetch-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := io.Copy(tmp, io.LimitReader(r, maxListBytes+1)); err != nil {
		tmp.Close()
		return err
	}
	if st, _ := tmp.Stat(); st != nil && st.Size() > maxListBytes {
		tmp.Close()
		return fmt.Errorf("list is larger than %d MB", maxListBytes>>20)
	}
	tmp.Seek(0, io.SeekStart)
	count, allowed := 0, 0
	stats, err := Parse(tmp, format, func(r Rule) {
		if r.Allow {
			allowed++
		} else {
			count++
		}
	})
	tmp.Close()
	if err != nil {
		return err
	}
	if count+allowed == 0 {
		return fmt.Errorf("no usable entries found (%d lines skipped)", stats.Skipped)
	}
	if err := os.Rename(tmp.Name(), m.file(id)); err != nil {
		return err
	}
	now := m.now().Unix()
	_, err = m.db.Exec(`UPDATE blocklists SET entries=?, allowed=?, skipped=?, format=CASE WHEN format='auto' THEN ? ELSE format END, last_fetch=?, last_ok=?, status='ok', error='', failures=0, retry_at=0 WHERE id=?`,
		count, allowed, stats.Skipped, stats.Format, now, now, id)
	return err
}

// Refresh downloads one list. On failure the previous copy stays in use.
func (m *Manager) Refresh(ctx context.Context, id int64) error {
	var name, raw, format string
	var local int
	if err := m.db.QueryRow(`SELECT name,url,format,local FROM blocklists WHERE id=?`, id).Scan(&name, &raw, &format, &local); err != nil {
		return err
	}
	if local == 1 || raw == "" {
		return nil
	}
	m.setFetching(id, true)
	defer m.setFetching(id, false)
	// A failed try is not a finished one: the list is tried again soon (1, 2, 5, 15 minutes, then
	// hourly), not after a whole refresh interval.
	fail := func(err error) error {
		var n int
		m.db.QueryRow(`SELECT failures FROM blocklists WHERE id=?`, id).Scan(&n)
		m.db.Exec(`UPDATE blocklists SET last_fetch=?, status='error', error=?, failures=?, retry_at=? WHERE id=?`,
			m.now().Unix(), err.Error(), n+1, m.now().Add(retryDelay(n)).Unix(), id)
		return err
	}
	if err := validListURL(raw, m.AllowPrivate); err != nil {
		return fail(err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return fail(err)
	}
	req.Header.Set("User-Agent", "NopeWarden/1.0")
	resp, err := m.http.Do(req)
	if err != nil {
		return fail(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fail(fmt.Errorf("server answered %s", resp.Status))
	}
	if err := m.store(id, resp.Body, format); err != nil {
		return fail(err)
	}
	return m.Reload()
}

// Due returns lists whose refresh is due. The rows are read to the end first: the schedule lookup
// uses the database too, and the database has one connection.
func (m *Manager) due() []int64 {
	type row struct{ id, lastOK, hours int64 }
	var all []row
	rows, err := m.db.Query(`SELECT id,last_ok,interval_hours FROM blocklists WHERE enabled=1 AND local=0 AND url<>'' AND ?>=retry_at`, m.now().Unix())
	if err != nil {
		return nil
	}
	for rows.Next() {
		var r row
		rows.Scan(&r.id, &r.lastOK, &r.hours)
		all = append(all, r)
	}
	rows.Close()
	var ids []int64
	now := m.now()
	for _, r := range all {
		if m.Schedule != nil {
			var last time.Time
			if r.lastOK > 0 {
				last = time.Unix(r.lastOK, 0)
			}
			if m.Schedule().Due(last, now) {
				ids = append(ids, r.id)
			}
			continue
		}
		if r.lastOK == 0 || now.Unix()-r.lastOK >= r.hours*3600 {
			ids = append(ids, r.id)
		}
	}
	return ids
}

// Run refreshes due lists periodically until ctx is cancelled.
func (m *Manager) Run(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	wasOnline := false
	for {
		if m.Online != nil {
			on := m.Online()
			if on && !wasOnline {
				m.Nudge()
			}
			wasOnline = on
		}
		for _, id := range m.due() {
			rctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
			m.Refresh(rctx, id)
			cancel()
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Reload rebuilds the engine from the database and cached list files.
func (m *Manager) Reload() error {
	if m.Hold != nil && m.Hold() {
		return nil
	}
	return m.ReloadNow()
}

// ReloadNow rebuilds the engine whether or not a change is being held.
func (m *Manager) ReloadNow() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	type lst struct {
		id                        int64
		name                      string
		format                    string
		entries, allowed, skipped int // as saved; corrected below from the file itself
	}
	rows, err := m.db.Query(`SELECT id,name,format,entries,allowed,skipped FROM blocklists WHERE enabled=1 ORDER BY id`)
	if err != nil {
		return err
	}
	var lists []lst
	for rows.Next() {
		var l lst
		rows.Scan(&l.id, &l.name, &l.format, &l.entries, &l.allowed, &l.skipped)
		lists = append(lists, l)
	}
	rows.Close()
	if len(lists) > MaxLists {
		lists = lists[:MaxLists]
	}
	b := newIndexBuilder()
	bit := map[int64]int{}
	bits := map[int64]uint64{}
	for i, l := range lists {
		bit[l.id] = i
		bits[l.id] = 1 << uint(i)
		b.setName(i, l.name)
		f, err := os.Open(m.file(l.id))
		if err != nil {
			continue // not fetched yet
		}
		i := i
		l := l
		blocked, allowed := 0, 0
		stats, _ := Parse(f, l.format, func(r Rule) {
			b.add(i, l.name, r)
			if r.Allow {
				allowed++
			} else {
				blocked++
			}
		})
		f.Close()
		// Lists saved by an older version only knew one number; fill in the three from the file.
		if blocked != l.entries || allowed != l.allowed || stats.Skipped != l.skipped {
			m.db.Exec(`UPDATE blocklists SET entries=?, allowed=?, skipped=? WHERE id=?`, blocked, allowed, stats.Skipped, l.id)
		}
	}
	custom := newCustom()
	crow, err := m.db.Query(`SELECT domain,action FROM custom_rules`)
	if err == nil {
		for crow.Next() {
			var d, a string
			crow.Scan(&d, &a)
			if IsPattern(d) {
				kind, text := PatternText(d)
				if re, err := CompilePattern(kind, text); err == nil {
					if a == "allow" {
						custom.allowRe = append(custom.allowRe, patRule{text: text, re: re})
					} else {
						custom.blockRe = append(custom.blockRe, patRule{text: text, re: re})
					}
				}
				continue
			}
			if a == "allow" {
				custom.allow[d] = ""
			} else {
				custom.block[d] = ""
			}
		}
		crow.Close()
	}
	masks := map[int64]uint64{}
	nofilter := map[int64]bool{}
	grows, err := m.db.Query(`SELECT id,filtering FROM groups`)
	if err == nil {
		for grows.Next() {
			var id int64
			var f int
			grows.Scan(&id, &f)
			masks[id] = 0
			if f == 0 {
				nofilter[id] = true
			}
		}
		grows.Close()
	}
	gb, err := m.db.Query(`SELECT group_id,blocklist_id FROM group_blocklists`)
	if err == nil {
		for gb.Next() {
			var g, l int64
			gb.Scan(&g, &l)
			if i, ok := bit[l]; ok {
				masks[g] |= 1 << uint(i)
			}
		}
		gb.Close()
	}
	m.mu2.Lock()
	m.unique = len(b.ix.block)
	m.mu2.Unlock()
	m.eng.p.Store(&engine{ix: b.ix, custom: custom, masks: masks, nofilter: nofilter, bits: bits})
	if m.OnChange != nil {
		m.OnChange()
	}
	return nil
}

// Explanation answers "why was this blocked?".
type Explanation struct {
	Domain  string   `json:"domain"`
	Blocked bool     `json:"blocked"`
	Reason  string   `json:"reason"` // custom-allow, custom-block, list, none, unfiltered
	Rule    string   `json:"rule,omitempty"`
	List    string   `json:"list,omitempty"` // the list that blocks it, when a list does
	Lists   []string `json:"lists"`          // every enabled list that contains the domain, in or out of the group
	// Filled by ExplainProfiles: the answer for each profile that was checked, and the sentence to show.
	Profiles []ProfileVerdict `json:"profiles,omitempty"`
	Summary  string           `json:"summary,omitempty"`
}

// ProfileVerdict is the answer for one profile.
type ProfileVerdict struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Blocked bool   `json:"blocked"`
	Reason  string `json:"reason"`
	Rule    string `json:"rule,omitempty"`
	List    string `json:"list,omitempty"`
}

// Explain checks a domain for a group and reports which lists contain it.
func (m *Manager) Explain(domain string, group int64) Explanation {
	d := NormalizeSite(domain)
	if d == "" {
		d = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(domain), "."))
	}
	e := m.eng.get()
	ex := Explanation{Domain: d, Reason: "none"}
	for i := 0; i < MaxLists; i++ {
		if _, _, ok := e.ix.Lookup(d, 1<<uint(i)); ok {
			ex.Lists = append(ex.Lists, e.ix.ListName(i))
		}
	}
	sort.Strings(ex.Lists)
	if e.nofilter[group] {
		ex.Reason = "unfiltered"
		return ex
	}
	switch a, rule := e.custom.Check(d); a {
	case "allow":
		ex.Reason, ex.Rule = "custom-allow", rule
		return ex
	case "block":
		ex.Blocked, ex.Reason, ex.Rule = true, "custom-block", rule
		return ex
	}
	if i, rule, ok := e.ix.Lookup(d, e.masks[group]); ok {
		ex.Blocked, ex.Reason, ex.Rule, ex.List = true, "list", rule, e.ix.ListName(i)
		ex.Lists = []string{e.ix.ListName(i)}
		for _, n := range ex.Lists {
			_ = n
		}
		// Keep every containing list visible too.
		ex.Lists = uniq(append(ex.Lists, m.allContaining(e, d)...))
	}
	return ex
}

func (m *Manager) allContaining(e *engine, d string) []string {
	var out []string
	for i := 0; i < MaxLists; i++ {
		if _, _, ok := e.ix.Lookup(d, 1<<uint(i)); ok {
			out = append(out, e.ix.ListName(i))
		}
	}
	return out
}

func uniq(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

// CustomRule is an administrator allow/block entry.
type CustomRule struct {
	ID     int64  `json:"id"`
	Domain string `json:"domain"`
	Action string `json:"action"`
	Note   string `json:"note"`
}

// AddCustom stores an allow or block rule.
func (m *Manager) AddCustom(domain, action, note string) error {
	d := NormalizeSite(domain)
	if d == "" {
		return fmt.Errorf("that does not look like a domain name")
	}
	if action != "allow" && action != "block" {
		return fmt.Errorf("action must be allow or block")
	}
	if _, err := m.db.Exec(`INSERT OR REPLACE INTO custom_rules(domain,action,note,created_at) VALUES(?,?,?,?)`, d, action, note, m.now().Unix()); err != nil {
		return err
	}
	return m.Reload()
}

// AddPattern stores an allow or block rule that is a pattern.
func (m *Manager) AddPattern(kind, text, action, note string) error {
	if action != "allow" && action != "block" {
		return fmt.Errorf("action must be allow or block")
	}
	stored, err := StorePattern(kind, text)
	if err != nil {
		return err
	}
	var n int
	m.db.QueryRow(`SELECT count(*) FROM custom_rules WHERE domain LIKE 'glob:%' OR domain LIKE 're:%'`).Scan(&n)
	if n >= maxPatternRules {
		return fmt.Errorf("that is the most pattern rules NopeWarden will keep (%d). Remove one first", maxPatternRules)
	}
	if _, err := m.db.Exec(`INSERT OR REPLACE INTO custom_rules(domain,action,note,created_at) VALUES(?,?,?,?)`, stored, action, note, m.now().Unix()); err != nil {
		return err
	}
	return m.Reload()
}

// DeleteCustom removes a rule.
func (m *Manager) DeleteCustom(id int64) error {
	if _, err := m.db.Exec(`DELETE FROM custom_rules WHERE id=?`, id); err != nil {
		return err
	}
	return m.Reload()
}

// Customs lists the administrator's rules.
func (m *Manager) Customs() ([]CustomRule, error) {
	rows, err := m.db.Query(`SELECT id,domain,action,note FROM custom_rules ORDER BY domain`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CustomRule
	for rows.Next() {
		var c CustomRule
		rows.Scan(&c.ID, &c.Domain, &c.Action, &c.Note)
		out = append(out, c)
	}
	return out, rows.Err()
}

var _ = sql.ErrNoRows

// ListHit says whether one blocklist names a domain, whatever profiles use the list. It is how a
// topic (a list no profile uses) blocks only where a rule asks for it.
func (s *Server) ListHit(name string, listID int64) (string, bool) {
	e := s.eng.get()
	bit, ok := e.bits[listID]
	if !ok {
		return "", false
	}
	if i, rl, ok := e.ix.Lookup(name, bit); ok {
		return e.ix.ListName(i) + ": " + rl, true
	}
	return "", false
}

// NameRow is one name a list blocks.
type NameRow struct {
	Name string `json:"name"`
}

// Names reads the names a list blocks, optionally only those containing q, up to limit. total is
// how many names the list blocks in all (matching or not).
func (m *Manager) Names(id int64, q string, limit int) (rows []NameRow, total int, err error) {
	var format string
	if err = m.db.QueryRow(`SELECT format FROM blocklists WHERE id=?`, id).Scan(&format); err != nil {
		return nil, 0, err
	}
	f, err := os.Open(m.file(id))
	if err != nil {
		return nil, 0, nil // not downloaded yet
	}
	defer f.Close()
	q = strings.ToLower(strings.TrimSpace(q))
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	Parse(f, format, func(r Rule) {
		if r.Allow {
			return
		}
		total++
		if len(rows) < limit && (q == "" || strings.Contains(strings.ToLower(r.Domain), q)) {
			rows = append(rows, NameRow{r.Domain})
		}
	})
	return rows, total, nil
}

// nameList reads "A", "A and B", "A, B and C".
func nameList(l []string) string {
	switch len(l) {
	case 0:
		return ""
	case 1:
		return l[0]
	}
	return strings.Join(l[:len(l)-1], ", ") + " and " + l[len(l)-1]
}

// ExplainProfiles answers "why is this blocked?" for the profiles asked about: just one when only is
// not zero, every profile otherwise. A name is blocked if any of them blocks it, and the answer says
// which, so one profile's allowance never hides another's block. It never says no list contains a
// name when a list does: it says the profile does not use that list.
func (m *Manager) ExplainProfiles(domain string, only int64) Explanation {
	groups, _ := m.Groups()
	var pick []Group
	for _, g := range groups {
		if only == 0 || g.ID == only {
			pick = append(pick, g)
		}
	}
	d := NormalizeSite(domain)
	if d == "" {
		d = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(domain), "."))
	}
	ex := Explanation{Domain: d, Reason: "none", Lists: []string{}}
	// Which lists hold it at all, whatever the profile.
	ex.Lists = append(ex.Lists, m.Explain(d, 0).Lists...)
	if len(pick) == 0 {
		one := m.Explain(d, only)
		one.Summary = summaryFor(one, nil, 0)
		return one
	}
	var blocking, allowing, unfiltered []string
	var first *ProfileVerdict
	for _, g := range pick {
		e := m.Explain(d, g.ID)
		v := ProfileVerdict{ID: g.ID, Name: g.Name, Blocked: e.Blocked, Reason: e.Reason, Rule: e.Rule, List: e.List}
		ex.Profiles = append(ex.Profiles, v)
		switch {
		case e.Blocked:
			blocking = append(blocking, g.Name)
			if first == nil {
				cp := v
				first = &cp
			}
		case e.Reason == "custom-allow":
			allowing = append(allowing, g.Name)
		case e.Reason == "unfiltered":
			unfiltered = append(unfiltered, g.Name)
		}
	}
	switch {
	case first != nil:
		ex.Blocked, ex.Reason, ex.Rule, ex.List = true, first.Reason, first.Rule, first.List
	case len(allowing) > 0:
		ex.Reason = "custom-allow"
	case len(unfiltered) == len(pick):
		ex.Reason = "unfiltered"
	case len(ex.Lists) > 0:
		ex.Reason = "not-used"
	}
	ex.Summary = summaryFor(ex, blocking, len(pick))
	if len(pick) > 0 && len(blocking) == 0 {
		names := make([]string, len(pick))
		for i, g := range pick {
			names[i] = g.Name
		}
		ex.Summary = summaryFor(ex, names, len(pick))
	}
	return ex
}

// summaryFor words the answer. who is the profiles it is about (those that block, or all asked about).
func summaryFor(ex Explanation, who []string, asked int) string {
	scope := ""
	switch {
	case len(who) == 0:
	case len(who) == 1:
		scope = "profile (" + who[0] + ")"
	case asked > 1 && len(who) == asked:
		scope = "every profile"
	default:
		scope = "profiles (" + strings.Join(who, ", ") + ")"
	}
	switch ex.Reason {
	case "custom-block":
		if asked > 1 && len(who) == asked || scope == "" {
			return "Blocked for every profile by your own rule " + ex.Rule + "."
		}
		return "Blocked for " + scope + " by your own rule " + ex.Rule + "."
	case "list":
		return "Blocked for " + scope + " by " + ex.List + ": " + ex.Rule + "."
	case "custom-allow":
		return "Not blocked. Your own allow rule lets it through."
	case "unfiltered":
		return "Not blocked. Filtering is off for " + scope + "."
	case "not-used":
		if scope == "" {
			scope = "this profile"
		}
		names, they, those := nameList(ex.Lists), "lists it", "that list"
		if len(ex.Lists) > 1 {
			they, those = "list it", "those lists"
		}
		who2 := "that profile does"
		if len(who) > 1 {
			who2 = "those profiles do"
		}
		return "Not blocked for " + scope + ". The " + names + " " + they + ", but " + who2 + " not use " + those + "."
	}
	return "Not blocked. No list contains it."
}

// Preview is what a list would add, worked out without changing anything.
type Preview struct {
	Names  int    `json:"names"`  // distinct names the list blocks
	New    int    `json:"new"`    // of those, names nothing already blocks (a blocked parent counts)
	Format string `json:"format"` // the syntax found
	Bytes  int64  `json:"bytes"`
}

// Preview downloads a list and counts the names it would add beyond what the lists in use already
// block. Nothing is stored and nothing is switched on.
func (m *Manager) Preview(ctx context.Context, raw, format string) (Preview, error) {
	var p Preview
	if err := validListURL(raw, m.AllowPrivate); err != nil {
		return p, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return p, err
	}
	req.Header.Set("User-Agent", "NopeWarden/1.0")
	resp, err := m.http.Do(req)
	if err != nil {
		return p, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return p, fmt.Errorf("server answered %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxListBytes+1))
	if err != nil {
		return p, err
	}
	if len(body) > maxListBytes {
		return p, fmt.Errorf("list is larger than %d MB", maxListBytes>>20)
	}
	p.Bytes = int64(len(body))
	ix := m.eng.get().ix
	seen := map[string]bool{}
	stats, err := Parse(strings.NewReader(string(body)), format, func(r Rule) {
		if r.Allow || seen[r.Domain] {
			return
		}
		seen[r.Domain] = true
		if _, _, blocked := ix.Lookup(r.Domain, ^uint64(0)); !blocked {
			p.New++
		}
	})
	if err != nil {
		return p, err
	}
	p.Names, p.Format = len(seen), stats.Format
	if p.Names == 0 {
		return p, fmt.Errorf("no usable entries found (%d lines skipped)", stats.Skipped)
	}
	return p, nil
}

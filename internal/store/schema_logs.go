package store

var logMigrations = []string{`
CREATE TABLE dns_queries(
  id INTEGER PRIMARY KEY,
  ts INTEGER NOT NULL,
  client TEXT NOT NULL,
  client_name TEXT NOT NULL DEFAULT '',
  qname TEXT NOT NULL,
  qtype TEXT NOT NULL,
  result TEXT NOT NULL,
  rcode TEXT NOT NULL DEFAULT '',
  upstream TEXT NOT NULL DEFAULT '',
  latency_us INTEGER NOT NULL DEFAULT 0,
  rule TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_dnsq_ts ON dns_queries(ts);
CREATE INDEX idx_dnsq_client ON dns_queries(client, ts);
CREATE INDEX idx_dnsq_name ON dns_queries(qname, ts);
CREATE TABLE dns_daily(
  day INTEGER NOT NULL,
  key TEXT NOT NULL,
  kind TEXT NOT NULL,
  n INTEGER NOT NULL,
  PRIMARY KEY(day, kind, key)
);
CREATE TABLE fw_events(
  id INTEGER PRIMARY KEY,
  ts INTEGER NOT NULL,
  action TEXT NOT NULL,
  from_zone TEXT NOT NULL DEFAULT '',
  from_addr TEXT NOT NULL DEFAULT '',
  to_zone TEXT NOT NULL DEFAULT '',
  to_addr TEXT NOT NULL DEFAULT '',
  proto TEXT NOT NULL DEFAULT '',
  dport INTEGER NOT NULL DEFAULT 0,
  rule TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_fw_ts ON fw_events(ts);
CREATE TABLE events(
  id INTEGER PRIMARY KEY,
  ts INTEGER NOT NULL,
  area TEXT NOT NULL,
  severity TEXT NOT NULL DEFAULT 'info',
  actor TEXT NOT NULL DEFAULT '',
  title TEXT NOT NULL,
  detail TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_events_ts ON events(ts);
CREATE TABLE metrics(
  ts INTEGER NOT NULL,
  key TEXT NOT NULL,
  value REAL NOT NULL,
  PRIMARY KEY(key, ts)
);
`, `
ALTER TABLE fw_events ADD COLUMN sport INTEGER NOT NULL DEFAULT 0;
ALTER TABLE fw_events ADD COLUMN src_name TEXT NOT NULL DEFAULT '';
ALTER TABLE fw_events ADD COLUMN dst_name TEXT NOT NULL DEFAULT '';
ALTER TABLE fw_events ADD COLUMN reason TEXT NOT NULL DEFAULT '';
CREATE INDEX idx_fw_src ON fw_events(from_addr, ts);
CREATE INDEX idx_fw_dst ON fw_events(to_addr, ts);
`, `
-- Data used, in buckets. mac is empty for the whole internet connection (one-minute buckets);
-- devices are kept in five-minute buckets. up is from the device, down is to it.
CREATE TABLE traffic(
  ts INTEGER NOT NULL,
  mac TEXT NOT NULL,
  up INTEGER NOT NULL DEFAULT 0,
  down INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY(ts, mac)
);
CREATE INDEX idx_traffic_mac ON traffic(mac, ts);
`, `
-- Speed tests, one row per run. A test that could not finish is kept too, with the reason.
CREATE TABLE speedtests(
  id INTEGER PRIMARY KEY,
  ts INTEGER NOT NULL,
  link TEXT NOT NULL,
  source TEXT NOT NULL DEFAULT 'manual',
  quick INTEGER NOT NULL DEFAULT 0,
  server TEXT NOT NULL DEFAULT '',
  down_bps REAL NOT NULL DEFAULT 0,
  up_bps REAL NOT NULL DEFAULT 0,
  delay_ms REAL NOT NULL DEFAULT 0,
  jitter_ms REAL NOT NULL DEFAULT 0,
  loaded_ms REAL NOT NULL DEFAULT 0,
  grade TEXT NOT NULL DEFAULT '',
  bytes INTEGER NOT NULL DEFAULT 0,
  error TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_speed_link ON speedtests(link, ts);
`, `
-- Data sent to and received from each country, in five-minute buckets.
CREATE TABLE country_traffic(
  ts INTEGER NOT NULL,
  cc TEXT NOT NULL,
  up INTEGER NOT NULL DEFAULT 0,
  down INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY(ts, cc)
);
`, `
-- Times the internet was down, for the provider report. end is 0 while it still is.
CREATE TABLE outages(
  id INTEGER PRIMARY KEY,
  start INTEGER NOT NULL,
  end INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX idx_outages_start ON outages(start);
`, `
-- The port a new connection left through, so the log can say which connection it used.
ALTER TABLE fw_events ADD COLUMN out_if TEXT NOT NULL DEFAULT '';
`, `
-- The tunnel a lookup went out through (empty: the normal connection).
ALTER TABLE dns_queries ADD COLUMN out_if TEXT NOT NULL DEFAULT '';
`, `
-- Threat protection alerts, one row per alert the engine raised that was not let through.
CREATE TABLE threat_alerts(
  id INTEGER PRIMARY KEY,
  ts INTEGER NOT NULL,
  sid INTEGER NOT NULL,
  signature TEXT NOT NULL,
  plain TEXT NOT NULL,
  category TEXT NOT NULL DEFAULT '',
  severity INTEGER NOT NULL DEFAULT 3,
  src TEXT NOT NULL DEFAULT '',
  dst TEXT NOT NULL DEFAULT '',
  dport INTEGER NOT NULL DEFAULT 0,
  proto TEXT NOT NULL DEFAULT '',
  mac TEXT NOT NULL DEFAULT '',
  device TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_threat_ts ON threat_alerts(ts);
`, `
-- Which end started the connection the alert is about: out (a device of ours), in (the other end), or empty when the engine did not say.
ALTER TABLE threat_alerts ADD COLUMN dir TEXT NOT NULL DEFAULT '';
`, `
-- dns_daily was never filled in; it is removed.
DROP TABLE IF EXISTS dns_daily;
`, `
-- Speed tests (v0.9.4.18): was the line busy when the test started, and did the test go through
-- the smart queue. Only tests on a quiet line with the queue lifted say what the line can really do.
ALTER TABLE speedtests ADD COLUMN busy INTEGER NOT NULL DEFAULT 0;
ALTER TABLE speedtests ADD COLUMN shaped INTEGER NOT NULL DEFAULT 0;
`, `
-- Data use per internet connection (v0.9.4.20). link_traffic is the connection's own byte counters
-- by minute; link_dev_traffic is what each device sent and received through that connection. The
-- older traffic table keeps counting everything together, so earlier history stays whole.
CREATE TABLE link_traffic(
  ts INTEGER NOT NULL,
  link TEXT NOT NULL,
  up INTEGER NOT NULL DEFAULT 0,
  down INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY(ts, link)
);
CREATE TABLE link_dev_traffic(
  ts INTEGER NOT NULL,
  link TEXT NOT NULL,
  mac TEXT NOT NULL,
  up INTEGER NOT NULL DEFAULT 0,
  down INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY(ts, link, mac)
);
CREATE INDEX idx_link_dev ON link_dev_traffic(link, ts);
`, `
-- What became of a connection (v0.9.4.26): how it ended, the bytes each way and how long it lasted,
-- read from the kernel's connection list after the connection was logged. -1 means not known.
ALTER TABLE fw_events ADD COLUMN outcome TEXT NOT NULL DEFAULT '';
ALTER TABLE fw_events ADD COLUMN bytes_out INTEGER NOT NULL DEFAULT -1;
ALTER TABLE fw_events ADD COLUMN bytes_in INTEGER NOT NULL DEFAULT -1;
ALTER TABLE fw_events ADD COLUMN dur INTEGER NOT NULL DEFAULT -1;
`, `
-- Drive counters over time (v0.9.4.56): the numbers worth watching on a drive (moved sectors, sectors
-- waiting, cable errors, media errors, wear), noted when they change and at least every six hours.
CREATE TABLE disk_counters(
  ts INTEGER NOT NULL,
  drive TEXT NOT NULL,
  key TEXT NOT NULL,
  value INTEGER NOT NULL
);
CREATE INDEX idx_disk_counters ON disk_counters(drive, key, ts);
`, `
-- Power cuts seen by the UPS monitor (v0.9.4.56): when the power went, when it came back (0 while it
-- is still out), and whether it was a test played from the console.
CREATE TABLE power_outages(
  start INTEGER NOT NULL,
  end INTEGER NOT NULL DEFAULT 0,
  test INTEGER NOT NULL DEFAULT 0
);
`, `
-- What the engine did with the packet an alert is about (v0.9.4.76): allowed, or blocked when it ran
-- inline and dropped it.
ALTER TABLE threat_alerts ADD COLUMN action TEXT NOT NULL DEFAULT '';
`, `
-- Each time one internet connection was down, whatever the others were doing (end is 0 while it still is).
CREATE TABLE link_outages(
  id INTEGER PRIMARY KEY,
  link TEXT NOT NULL,
  start INTEGER NOT NULL,
  end INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX idx_link_outages_start ON link_outages(start);
`}

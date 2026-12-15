package store

// Each entry is one migration. Never edit an applied migration; append a new one.
var configMigrations = []string{`
CREATE TABLE users(
  id INTEGER PRIMARY KEY,
  username TEXT NOT NULL UNIQUE COLLATE NOCASE,
  pass_hash TEXT NOT NULL,
  role TEXT NOT NULL DEFAULT 'admin',
  totp_secret TEXT NOT NULL DEFAULT '',
  totp_enabled INTEGER NOT NULL DEFAULT 0,
  totp_last_step INTEGER NOT NULL DEFAULT 0,
  failed_count INTEGER NOT NULL DEFAULT 0,
  locked_until INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL,
  last_login INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE recovery_codes(
  id INTEGER PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  code_hash TEXT NOT NULL,
  used_at INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE sessions(
  id TEXT PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at INTEGER NOT NULL,
  last_seen INTEGER NOT NULL,
  expires_at INTEGER NOT NULL,
  ip TEXT NOT NULL DEFAULT '',
  ua TEXT NOT NULL DEFAULT '',
  mfa INTEGER NOT NULL DEFAULT 0,
  csrf TEXT NOT NULL DEFAULT ''
);
CREATE TABLE settings(key TEXT PRIMARY KEY, value TEXT NOT NULL);

CREATE TABLE zones(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  kind TEXT NOT NULL DEFAULT 'lan',
  gateway_mode TEXT NOT NULL DEFAULT 'gateway',
  default_action TEXT NOT NULL DEFAULT 'drop',
  intra_allow INTEGER NOT NULL DEFAULT 1,
  isolation INTEGER NOT NULL DEFAULT 0,
  management INTEGER NOT NULL DEFAULT 0,
  upnp INTEGER NOT NULL DEFAULT 0,
  internet INTEGER NOT NULL DEFAULT 1,
  ssh INTEGER NOT NULL DEFAULT 0,
  description TEXT NOT NULL DEFAULT ''
);
CREATE TABLE interfaces(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  kind TEXT NOT NULL DEFAULT 'phys',
  parent TEXT NOT NULL DEFAULT '',
  vlan_id INTEGER NOT NULL DEFAULT 0,
  zone_id INTEGER REFERENCES zones(id) ON DELETE SET NULL,
  ipv4_cidr TEXT NOT NULL DEFAULT '',
  ipv6_cidr TEXT NOT NULL DEFAULT '',
  ipv6_pd INTEGER NOT NULL DEFAULT 0,
  mtu INTEGER NOT NULL DEFAULT 0,
  enabled INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE wan_links(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  iface TEXT NOT NULL,
  type TEXT NOT NULL DEFAULT 'dhcp',
  vlan_id INTEGER NOT NULL DEFAULT 0,
  ipv4_addr TEXT NOT NULL DEFAULT '',
  ipv4_gw TEXT NOT NULL DEFAULT '',
  dns TEXT NOT NULL DEFAULT '',
  pppoe_user TEXT NOT NULL DEFAULT '',
  pppoe_pass TEXT NOT NULL DEFAULT '',
  ipv6_mode TEXT NOT NULL DEFAULT 'none',
  ipv6_addr TEXT NOT NULL DEFAULT '',
  ipv6_gw TEXT NOT NULL DEFAULT '',
  role TEXT NOT NULL DEFAULT 'primary',
  priority INTEGER NOT NULL DEFAULT 1,
  weight INTEGER NOT NULL DEFAULT 1,
  check_kind TEXT NOT NULL DEFAULT 'icmp',
  check_target TEXT NOT NULL DEFAULT '1.1.1.1',
  check_interval INTEGER NOT NULL DEFAULT 5,
  check_failures INTEGER NOT NULL DEFAULT 3,
  mtu INTEGER NOT NULL DEFAULT 0,
  nat INTEGER NOT NULL DEFAULT 1,
  upnp INTEGER NOT NULL DEFAULT 0,
  enabled INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE groups(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  filtering INTEGER NOT NULL DEFAULT 1,
  description TEXT NOT NULL DEFAULT ''
);
CREATE TABLE devices(
  id INTEGER PRIMARY KEY,
  mac TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL DEFAULT '',
  group_id INTEGER REFERENCES groups(id) ON DELETE SET NULL,
  policy TEXT NOT NULL DEFAULT 'filtered',
  internet INTEGER NOT NULL DEFAULT 1,
  schedule TEXT NOT NULL DEFAULT '',
  upnp_allowed INTEGER NOT NULL DEFAULT 0,
  notes TEXT NOT NULL DEFAULT '',
  first_seen INTEGER NOT NULL DEFAULT 0,
  last_seen INTEGER NOT NULL DEFAULT 0,
  last_ip TEXT NOT NULL DEFAULT ''
);

CREATE TABLE blocklists(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  url TEXT NOT NULL DEFAULT '',
  format TEXT NOT NULL DEFAULT 'auto',
  enabled INTEGER NOT NULL DEFAULT 1,
  interval_hours INTEGER NOT NULL DEFAULT 24,
  last_fetch INTEGER NOT NULL DEFAULT 0,
  last_ok INTEGER NOT NULL DEFAULT 0,
  entries INTEGER NOT NULL DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'new',
  error TEXT NOT NULL DEFAULT '',
  local INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE group_blocklists(
  group_id INTEGER NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
  blocklist_id INTEGER NOT NULL REFERENCES blocklists(id) ON DELETE CASCADE,
  PRIMARY KEY(group_id, blocklist_id)
);
CREATE TABLE custom_rules(
  id INTEGER PRIMARY KEY,
  domain TEXT NOT NULL,
  action TEXT NOT NULL,
  note TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL DEFAULT 0,
  UNIQUE(domain, action)
);
CREATE TABLE dns_records(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL,
  type TEXT NOT NULL,
  value TEXT NOT NULL,
  ttl INTEGER NOT NULL DEFAULT 300,
  UNIQUE(name, type, value)
);
CREATE TABLE dns_upstreams(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL DEFAULT '',
  address TEXT NOT NULL UNIQUE,
  proto TEXT NOT NULL DEFAULT 'udp',
  tls_name TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE dhcp_scopes(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  iface TEXT NOT NULL,
  mode TEXT NOT NULL DEFAULT 'serve',
  subnet TEXT NOT NULL,
  range_start TEXT NOT NULL DEFAULT '',
  range_end TEXT NOT NULL DEFAULT '',
  router TEXT NOT NULL DEFAULT '',
  dns TEXT NOT NULL DEFAULT '',
  domain TEXT NOT NULL DEFAULT '',
  ntp TEXT NOT NULL DEFAULT '',
  lease_seconds INTEGER NOT NULL DEFAULT 86400,
  relay_addr TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE dhcp_reservations(
  id INTEGER PRIMARY KEY,
  scope_id INTEGER NOT NULL REFERENCES dhcp_scopes(id) ON DELETE CASCADE,
  mac TEXT NOT NULL,
  ip TEXT NOT NULL,
  hostname TEXT NOT NULL DEFAULT '',
  UNIQUE(scope_id, mac),
  UNIQUE(scope_id, ip)
);
CREATE TABLE dhcp_leases(
  scope_id INTEGER NOT NULL REFERENCES dhcp_scopes(id) ON DELETE CASCADE,
  ip TEXT NOT NULL,
  mac TEXT NOT NULL,
  hostname TEXT NOT NULL DEFAULT '',
  client_id TEXT NOT NULL DEFAULT '',
  start INTEGER NOT NULL,
  expires INTEGER NOT NULL,
  state TEXT NOT NULL DEFAULT 'active',
  PRIMARY KEY(scope_id, ip)
);
CREATE INDEX idx_leases_mac ON dhcp_leases(mac);

CREATE TABLE fw_objects(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  kind TEXT NOT NULL,
  members TEXT NOT NULL DEFAULT '[]',
  source_url TEXT NOT NULL DEFAULT '',
  refresh_hours INTEGER NOT NULL DEFAULT 0,
  last_refresh INTEGER NOT NULL DEFAULT 0,
  protected INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE fw_rules(
  id INTEGER PRIMARY KEY,
  from_zone TEXT NOT NULL,
  to_zone TEXT NOT NULL,
  position INTEGER NOT NULL,
  name TEXT NOT NULL,
  src TEXT NOT NULL DEFAULT 'any',
  dst TEXT NOT NULL DEFAULT 'any',
  service TEXT NOT NULL DEFAULT 'any',
  action TEXT NOT NULL DEFAULT 'drop',
  limit_rate INTEGER NOT NULL DEFAULT 0,
  log INTEGER NOT NULL DEFAULT 0,
  enabled INTEGER NOT NULL DEFAULT 1,
  UNIQUE(from_zone, to_zone, name)
);
CREATE TABLE fw_revisions(
  version INTEGER PRIMARY KEY,
  created_at INTEGER NOT NULL,
  author TEXT NOT NULL DEFAULT '',
  summary TEXT NOT NULL DEFAULT '',
  ruleset TEXT NOT NULL,
  model TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'pending'
);
CREATE TABLE nat_forwards(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  wan TEXT NOT NULL DEFAULT '',
  proto TEXT NOT NULL DEFAULT 'tcp',
  ext_port TEXT NOT NULL,
  int_addr TEXT NOT NULL,
  int_port TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE upnp_allow(
  mac TEXT PRIMARY KEY,
  note TEXT NOT NULL DEFAULT ''
);
`, `
CREATE TABLE vpn_wg(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  mode TEXT NOT NULL DEFAULT 'server',
  listen_port INTEGER NOT NULL DEFAULT 51820,
  address TEXT NOT NULL,
  private_key TEXT NOT NULL,
  public_key TEXT NOT NULL,
  endpoint_host TEXT NOT NULL DEFAULT '',
  dns TEXT NOT NULL DEFAULT '',
  mtu INTEGER NOT NULL DEFAULT 0,
  enabled INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE vpn_wg_peers(
  id INTEGER PRIMARY KEY,
  wg_id INTEGER NOT NULL REFERENCES vpn_wg(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  public_key TEXT NOT NULL,
  psk TEXT NOT NULL DEFAULT '',
  address TEXT NOT NULL DEFAULT '',
  allowed_ips TEXT NOT NULL DEFAULT '',
  endpoint TEXT NOT NULL DEFAULT '',
  keepalive INTEGER NOT NULL DEFAULT 25,
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL DEFAULT 0,
  UNIQUE(wg_id, name),
  UNIQUE(wg_id, public_key)
);
`, `
ALTER TABLE zones ADD COLUMN dns_force INTEGER NOT NULL DEFAULT 1;
`, `
ALTER TABLE interfaces ADD COLUMN dhcp INTEGER NOT NULL DEFAULT 0;
ALTER TABLE interfaces ADD COLUMN gateway TEXT NOT NULL DEFAULT '';
ALTER TABLE interfaces ADD COLUMN dns TEXT NOT NULL DEFAULT '';
ALTER TABLE interfaces ADD COLUMN members TEXT NOT NULL DEFAULT '';
`, `
ALTER TABLE vpn_wg ADD COLUMN label TEXT NOT NULL DEFAULT '';
ALTER TABLE vpn_wg ADD COLUMN zone_id INTEGER;
ALTER TABLE vpn_wg ADD COLUMN route_all INTEGER NOT NULL DEFAULT 0;
ALTER TABLE vpn_wg ADD COLUMN killswitch INTEGER NOT NULL DEFAULT 1;
ALTER TABLE vpn_wg ADD COLUMN check_target TEXT NOT NULL DEFAULT '';
ALTER TABLE vpn_wg ADD COLUMN created_at INTEGER NOT NULL DEFAULT 0;
CREATE TABLE vpn_ovpn(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,            -- the device, tun0, tun1, ...
  label TEXT NOT NULL DEFAULT '',
  mode TEXT NOT NULL DEFAULT 'server',  -- server or client
  enabled INTEGER NOT NULL DEFAULT 1,
  proto TEXT NOT NULL DEFAULT 'udp',
  port INTEGER NOT NULL DEFAULT 1194,
  subnet TEXT NOT NULL DEFAULT '',
  endpoint_host TEXT NOT NULL DEFAULT '',
  route_all INTEGER NOT NULL DEFAULT 0,
  dns TEXT NOT NULL DEFAULT '',
  zone_id INTEGER,
  killswitch INTEGER NOT NULL DEFAULT 1,
  check_target TEXT NOT NULL DEFAULT '',
  ca_cert TEXT NOT NULL DEFAULT '',
  ca_key TEXT NOT NULL DEFAULT '',      -- sealed
  srv_cert TEXT NOT NULL DEFAULT '',
  srv_key TEXT NOT NULL DEFAULT '',     -- sealed
  tls_crypt TEXT NOT NULL DEFAULT '',   -- sealed
  crl TEXT NOT NULL DEFAULT '',
  crl_number INTEGER NOT NULL DEFAULT 0,
  profile TEXT NOT NULL DEFAULT '',     -- client mode: the imported file, sealed
  auth_user TEXT NOT NULL DEFAULT '',
  auth_pass TEXT NOT NULL DEFAULT '',   -- sealed
  created_at INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE vpn_ovpn_users(
  id INTEGER PRIMARY KEY,
  ovpn_id INTEGER NOT NULL REFERENCES vpn_ovpn(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  serial TEXT NOT NULL,
  cert TEXT NOT NULL,
  created_at INTEGER NOT NULL DEFAULT 0,
  revoked_at INTEGER NOT NULL DEFAULT 0,
  UNIQUE(ovpn_id, name)
);
-- What each outbound tunnel carries: a whole network, one device, or an address range.
CREATE TABLE vpn_routes(
  id INTEGER PRIMARY KEY,
  tunnel TEXT NOT NULL,                 -- wg1, tun1, ...
  kind TEXT NOT NULL,                   -- network, device, cidr
  value TEXT NOT NULL,                  -- zone name, MAC address, or prefix
  label TEXT NOT NULL DEFAULT '',
  UNIQUE(tunnel, kind, value)
);
`, `
-- Named sets of internet connections. The Default set is implicit: every connection, in the
-- order and shares kept on wan_links. These are the extra sets that chosen sources use instead.
CREATE TABLE wan_groups(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  mode TEXT NOT NULL DEFAULT 'failover',     -- failover or balance
  fallback TEXT NOT NULL DEFAULT 'default',  -- when nothing in the set works: default or block
  position INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE wan_group_members(
  group_id INTEGER NOT NULL REFERENCES wan_groups(id) ON DELETE CASCADE,
  wan_id INTEGER NOT NULL REFERENCES wan_links(id) ON DELETE CASCADE,
  position INTEGER NOT NULL DEFAULT 0,
  weight INTEGER NOT NULL DEFAULT 50,
  PRIMARY KEY(group_id, wan_id)
);
CREATE TABLE wan_group_routes(
  id INTEGER PRIMARY KEY,
  group_id INTEGER NOT NULL REFERENCES wan_groups(id) ON DELETE CASCADE,
  kind TEXT NOT NULL,   -- network, device, cidr
  value TEXT NOT NULL,
  label TEXT NOT NULL DEFAULT '',
  UNIQUE(group_id, kind, value)
);
`, `
-- Wireless cards: each one either joins a network (client) or broadcasts one (ap).
CREATE TABLE wifi_radios(
  iface TEXT PRIMARY KEY,
  mode TEXT NOT NULL DEFAULT 'client',
  ssid TEXT NOT NULL DEFAULT '',
  psk TEXT NOT NULL DEFAULT '',          -- sealed
  country TEXT NOT NULL DEFAULT '',
  band TEXT NOT NULL DEFAULT '5',
  channel INTEGER NOT NULL DEFAULT 0,
  hidden INTEGER NOT NULL DEFAULT 0,
  wpa3 INTEGER NOT NULL DEFAULT 0,
  fast INTEGER NOT NULL DEFAULT 0,
  enabled INTEGER NOT NULL DEFAULT 1
);
`, `
-- A WireGuard link between two sites: both ends route to each other's networks.
ALTER TABLE vpn_wg ADD COLUMN site INTEGER NOT NULL DEFAULT 0;
`, `
-- Firewall rules: who and what they cover, and when. Devices and groups are keyed by MAC.
ALTER TABLE fw_rules ADD COLUMN ipver TEXT NOT NULL DEFAULT '';      -- '', '4' or '6'
ALTER TABLE fw_rules ADD COLUMN ctstate TEXT NOT NULL DEFAULT '';    -- '' (any) or 'new'
ALTER TABLE fw_rules ADD COLUMN sched TEXT NOT NULL DEFAULT '';      -- JSON, empty for always
ALTER TABLE fw_rules ADD COLUMN descr TEXT NOT NULL DEFAULT '';
ALTER TABLE fw_rules ADD COLUMN also_mac INTEGER NOT NULL DEFAULT 0;
CREATE TABLE device_groups(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE COLLATE NOCASE,
  reserved_only INTEGER NOT NULL DEFAULT 0,
  description TEXT NOT NULL DEFAULT ''
);
CREATE TABLE device_group_members(
  group_id INTEGER NOT NULL REFERENCES device_groups(id) ON DELETE CASCADE,
  mac TEXT NOT NULL,
  PRIMARY KEY(group_id, mac)
);
-- How often each rule matched, kept across firewall reloads (which restart the kernel counters).
CREATE TABLE fw_hits(
  key TEXT PRIMARY KEY,
  hits INTEGER NOT NULL DEFAULT 0,
  bytes INTEGER NOT NULL DEFAULT 0,
  last_hit INTEGER NOT NULL DEFAULT 0
);
`, `
-- A device's icon: a built-in name, or an uploaded picture.
ALTER TABLE devices ADD COLUMN icon TEXT NOT NULL DEFAULT '';
ALTER TABLE devices ADD COLUMN icon_id INTEGER NOT NULL DEFAULT 0;
CREATE TABLE device_icons(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL DEFAULT '',
  mime TEXT NOT NULL,
  data BLOB NOT NULL,
  created_at INTEGER NOT NULL DEFAULT 0
);
`, `
-- The order the person wants DNS servers asked in (1 is first).
ALTER TABLE dns_upstreams ADD COLUMN position INTEGER NOT NULL DEFAULT 0;
UPDATE dns_upstreams SET position = id;
`, `
-- Forced DNS, finer than on or off. A network can send its lookups to its own server instead of
-- the router-wide one; a device or group can be left alone, forced to this router, or sent to a server.
CREATE TABLE dns_zone_targets(
  zone_id INTEGER PRIMARY KEY REFERENCES zones(id) ON DELETE CASCADE,
  target TEXT NOT NULL DEFAULT ''
);
CREATE TABLE dns_exceptions(
  id INTEGER PRIMARY KEY,
  who TEXT NOT NULL UNIQUE,            -- dev:aa:bb:cc:dd:ee:ff or grp:Name
  mode TEXT NOT NULL,                  -- off, nopewarden or server
  target TEXT NOT NULL DEFAULT ''
);
`, `
-- An OpenVPN device can be switched off without being deleted: the server's revocation list holds it
-- out while it is paused, and lets it back in when it is not.
ALTER TABLE vpn_ovpn_users ADD COLUMN paused INTEGER NOT NULL DEFAULT 0;
`, `
-- Blocklists: how many names a list blocks, how many exceptions ("allowed") it carries and how many
-- lines NopeWarden could not use; and when to try a failed download again. A failed download no
-- longer counts as a finished one.
ALTER TABLE blocklists ADD COLUMN allowed INTEGER NOT NULL DEFAULT 0;
ALTER TABLE blocklists ADD COLUMN skipped INTEGER NOT NULL DEFAULT 0;
ALTER TABLE blocklists ADD COLUMN failures INTEGER NOT NULL DEFAULT 0;
ALTER TABLE blocklists ADD COLUMN retry_at INTEGER NOT NULL DEFAULT 0;
`, `
-- Routes: send chosen devices or networks through a VPN tunnel or one internet connection, for
-- everything or only for chosen destinations (addresses, websites, countries). Each route has its
-- own kill switch. srcs and dests are JSON lists; an empty srcs means nobody uses it yet.
CREATE TABLE routes(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  enabled INTEGER NOT NULL DEFAULT 1,
  target_kind TEXT NOT NULL,           -- tunnel or wan
  target TEXT NOT NULL,                -- the tunnel device (wg1, tun1) or the connection's name
  kill INTEGER NOT NULL DEFAULT 1,
  srcs TEXT NOT NULL DEFAULT '[]',
  dests TEXT NOT NULL DEFAULT '[]',
  position INTEGER NOT NULL DEFAULT 0
);
`, `
-- Port forwards by app and device: grp ties the several rows of one app together, app names the
-- service they came from, mac keeps the forward pointing at the same device when its address
-- changes, and src / countries limit who may connect (comma-separated lists).
ALTER TABLE nat_forwards ADD COLUMN grp TEXT NOT NULL DEFAULT '';
ALTER TABLE nat_forwards ADD COLUMN app TEXT NOT NULL DEFAULT '';
ALTER TABLE nat_forwards ADD COLUMN mac TEXT NOT NULL DEFAULT '';
ALTER TABLE nat_forwards ADD COLUMN src TEXT NOT NULL DEFAULT '';
ALTER TABLE nat_forwards ADD COLUMN countries TEXT NOT NULL DEFAULT '';
`, `
-- Profiles (a group of devices with presets): a stricter-or-looser filtering level, safe search,
-- hours when the internet is off (JSON), and a pause that runs out by itself. A single device can
-- also be paused. paused_until is a Unix time; 0 means not paused.
ALTER TABLE groups ADD COLUMN preset TEXT NOT NULL DEFAULT '';
ALTER TABLE groups ADD COLUMN safe_search INTEGER NOT NULL DEFAULT 0;
ALTER TABLE groups ADD COLUMN hours TEXT NOT NULL DEFAULT '';
ALTER TABLE groups ADD COLUMN paused_until INTEGER NOT NULL DEFAULT 0;
ALTER TABLE devices ADD COLUMN paused_until INTEGER NOT NULL DEFAULT 0;
`, `
-- Package 6: Wi-Fi join cards for access points NopeWarden does not run, usage caps, ISP report data.
CREATE TABLE wifi_cards(
  id INTEGER PRIMARY KEY,
  title TEXT NOT NULL,
  ssid TEXT NOT NULL,
  psk TEXT NOT NULL DEFAULT '',          -- sealed
  hidden INTEGER NOT NULL DEFAULT 0
);
`, `
-- A network can carry a profile (a DNS group): devices on it with no profile of their own use it.
CREATE TABLE network_profiles(
  zone TEXT PRIMARY KEY,
  group_id INTEGER NOT NULL REFERENCES groups(id) ON DELETE CASCADE
);
`, `
-- Package 8: Virtual Network Override (a device is placed on a chosen VLAN network by its hardware
-- address) and new-device approval (ok, pending or blocked; existing devices stay ok).
ALTER TABLE devices ADD COLUMN override_iface TEXT NOT NULL DEFAULT '';
ALTER TABLE devices ADD COLUMN approval TEXT NOT NULL DEFAULT 'ok';
`, `
-- Package 9: the port a placed device is really plugged into, when that is not its VLAN's port.
ALTER TABLE devices ADD COLUMN override_home TEXT NOT NULL DEFAULT '';
`, `
-- Blocks by scope (v0.8.43): block an app, a topic or a name for everyone, a network, a profile or one
-- device. allow=1 makes an exception for that scope. method is fast (names), thorough (inspection) or
-- both. schedule is the same JSON the firewall uses; empty means always. A topic is one of the
-- category blocklists; a topic rule blocks its names only where the rule says.
CREATE TABLE scope_rules(
  id INTEGER PRIMARY KEY,
  kind TEXT NOT NULL,                  -- app, topic or name
  value TEXT NOT NULL,
  scope TEXT NOT NULL DEFAULT 'everyone', -- everyone, network, profile, device
  target TEXT NOT NULL DEFAULT '',     -- network name, profile id or device MAC
  allow INTEGER NOT NULL DEFAULT 0,
  method TEXT NOT NULL DEFAULT 'fast',
  schedule TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1,
  paused_until INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL DEFAULT 0
);
`, `
-- Threat protection tuning (v0.8.43): checks the person has let through (for one device or all,
-- optionally until a time) and devices that are never checked.
CREATE TABLE threat_allowed(
  id INTEGER PRIMARY KEY,
  sid INTEGER NOT NULL,
  mac TEXT NOT NULL DEFAULT '',
  until INTEGER NOT NULL DEFAULT 0,
  note TEXT NOT NULL DEFAULT '',
  auto INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE threat_trusted(
  mac TEXT PRIMARY KEY
);
`, `
-- Wireless support was removed (v0.8.53): the Wi-Fi tables and settings are no longer used.
DROP TABLE IF EXISTS wifi_radios;
DROP TABLE IF EXISTS wifi_cards;
DELETE FROM settings WHERE key LIKE 'wifi.%';
`, `
-- Routes can match one kind of traffic (v0.9.1): the same service words firewall rules use (names, lists, tcp/443); empty for all.
ALTER TABLE routes ADD COLUMN service TEXT NOT NULL DEFAULT '';
-- A route can pause for a while (paused_until, unix seconds) and follow a schedule (same JSON as firewall rules; empty means always).
ALTER TABLE routes ADD COLUMN paused_until INTEGER NOT NULL DEFAULT 0;
ALTER TABLE routes ADD COLUMN sched TEXT NOT NULL DEFAULT '';
-- A route can use several connections in an order (target_kind links, target a comma-separated list): failover or balance.
ALTER TABLE routes ADD COLUMN mode TEXT NOT NULL DEFAULT 'failover';
-- The same pause (and for port forwards, schedule) on firewall rules and port forwards.
ALTER TABLE fw_rules ADD COLUMN paused_until INTEGER NOT NULL DEFAULT 0;
ALTER TABLE nat_forwards ADD COLUMN paused_until INTEGER NOT NULL DEFAULT 0;
ALTER TABLE nat_forwards ADD COLUMN sched TEXT NOT NULL DEFAULT '';
`, `
-- Named blocks (v0.9.4.17): one block holds many apps, categories and websites and applies to many
-- networks, profiles and devices. items and targets are JSON lists. The rows in scope_rules are
-- made from them (set_id says which block a row belongs to) and are what the DNS hook reads.
CREATE TABLE block_sets(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL DEFAULT '',
  allow INTEGER NOT NULL DEFAULT 0,
  method TEXT NOT NULL DEFAULT 'fast',
  schedule TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1,
  paused_until INTEGER NOT NULL DEFAULT 0,
  items TEXT NOT NULL DEFAULT '[]',
  targets TEXT NOT NULL DEFAULT '[]',
  created_at INTEGER NOT NULL DEFAULT 0
);
ALTER TABLE scope_rules ADD COLUMN set_id INTEGER NOT NULL DEFAULT 0;
`, `
-- Speed control (v0.9.4.20): Give priority and Limit speed entries. who is a list of networks,
-- profiles and devices (like a block's targets); what is a list of apps, categories and websites
-- (empty means all traffic).
CREATE TABLE speed_rules(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL DEFAULT '',
  kind TEXT NOT NULL DEFAULT 'limit',
  prio TEXT NOT NULL DEFAULT 'normal',
  down_kbit INTEGER NOT NULL DEFAULT 0,
  up_kbit INTEGER NOT NULL DEFAULT 0,
  each INTEGER NOT NULL DEFAULT 0,
  schedule TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1,
  paused_until INTEGER NOT NULL DEFAULT 0,
  items TEXT NOT NULL DEFAULT '[]',
  targets TEXT NOT NULL DEFAULT '[]',
  created_at INTEGER NOT NULL DEFAULT 0
);
`, `
-- Rule sets and tags (v0.9.4.37). A set groups policies of any kind so they can be paused, turned off or
-- turned on together; a policy is in at most one set. A tag is only a label. kind is rule, route, block,
-- port, speed or device; ref is the item's id (a device's MAC address, an open port's group name).
CREATE TABLE policy_sets(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  off_refs TEXT NOT NULL DEFAULT '[]',
  created_at INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE policy_set_members(
  kind TEXT NOT NULL,
  ref TEXT NOT NULL,
  set_id INTEGER NOT NULL REFERENCES policy_sets(id) ON DELETE CASCADE,
  PRIMARY KEY(kind, ref)
);
CREATE TABLE item_tags(
  kind TEXT NOT NULL,
  ref TEXT NOT NULL,
  tag TEXT NOT NULL,
  PRIMARY KEY(kind, ref, tag)
);
CREATE INDEX idx_item_tags_tag ON item_tags(tag);
`, `
-- Reports a person saved to run again: a name and the choices that make the report.
CREATE TABLE saved_reports(
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  spec TEXT NOT NULL,
  created_at INTEGER NOT NULL DEFAULT 0,
  created_by TEXT NOT NULL DEFAULT ''
);
`, `
-- Where a named block or exception came from: empty when it was made on the Blocks page, "logs" when
-- it was made from a row in Logs.
ALTER TABLE block_sets ADD COLUMN source TEXT NOT NULL DEFAULT '';
`, `
-- abuse.ch stopped serving the URLhaus host file without a sign-in on 21 Oct 2026. The Malware category
-- list moves to an open one; the same row is kept so the profiles that use it keep it.
UPDATE blocklists SET url='https://raw.githubusercontent.com/DandelionSprout/adfilt/master/Alternate%20versions%20Anti-Malware%20List/AntiMalwareHosts.txt',
  status='', error='', failures=0, retry_at=0, last_ok=0
  WHERE url='https://urlhaus.abuse.ch/downloads/hostfile/';
`}

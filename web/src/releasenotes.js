// Plain-language release notes, newest first. Add an entry for every release.
export const RELEASES = [
  {
    version: '0.9.4.102',
    date: '2026-12-31',
    title: 'Outages for every connection, graphs you can read, and a clearer installer',
    added: [
      'Logs, Reports, Internet links now lists every outage of every connection, each with the day, the time it went down, the time it came back and how long it lasted, grouped by connection. It works for one connection or many. Outages are shaded on that connection\'s graphs, and the CSV, Excel and PDF exports carry the same list (Excel has a sheet of its own). Exact times are recorded from this version on; earlier drops still show as time down in the table, and the report says so.',
      'Report graphs show a reading when you point at them: the date and time, each line\'s value with its unit, and any outage at that moment.',
      'The installer shows one screen for both network ports, with each port\'s maker and driver where it can tell, a note when several ports sit on one card, and nothing chosen for you. The same port cannot be both the internet and your own network.',
      'The web installer now asks for the two ports and for NopeWarden\'s address too, and shows them in the summary before it erases anything.',
      'An installer started from the legacy (BIOS) entry of the boot menu stops before it erases anything. It says to restart from the UEFI: entry, mentions Secure Boot, and lets you carry on anyway on purpose.',
      'Release notes are now split into Added, Changed and Fixed, and show the date of the release.',
    ],
    changed: [
      'Your name and menu moved from the bottom of the sidebar to the top right of every page, with Help with this page just to its left. The menu opens downward, and the Help link no longer sits in each page heading.',
      'Alerts: under Tell me when, a line now says whether ntfy or email is set up to carry the alerts, and what is missing if not. Each switched-on alert says when nothing can be sent yet, and a link jumps to the switches for ntfy and email.',
      'Firewall, UPnP: the devices allowed to use UPnP sit in their own boxed list with a heading and a count, so it is clear there is a list. The whole-network choice shows its networks the same way.',
      'Threats, Overview: Who is probing you, Doors being tried and Aimed at are separate boxes, each with a heading and one line saying what it shows, and each bar says what a full bar means.',
    ],
    fixed: [
      'Report graphs line up with their axes: a line no longer starts over the axis or stops short of the right edge, each day\'s point sits in the middle of its day, dates or hours run along the bottom to suit the period (24 hours, 7 days, 30 days, and longer), and a tiny loss figure no longer reads 0.',
      'Alerts no longer shows a red error box just because an alert was switched on before a way of being told was set up.',
      'The installer no longer suggests a port for your own network because only one cable is plugged in, and its port list is not redrawn while you are typing an answer.',
    ],
  },
  {
    version: '0.9.4.100',
    title: 'Open a port for a device you type in',
    items: [
      'Open a port now lets you type the address of a device that is not in the list, such as a server or camera with a fixed address. Under the device list, enter it (for example 192.168.1.20) and press Use this address. NopeWarden checks that the address is on one of your networks and is not its own address, and says so plainly if not.',
    ],
  },
  {
    version: '0.9.4.99',
    title: 'Browse lists, a fix for the freezing console, simpler site links, and tidier screens',
    items: [
      'DNS, Blocking has a new Browse lists button. It opens a short catalog of lists that fill the gaps your starting lists leave: scams and malware, trackers and spying, and a little more for ads. Each says what it blocks, how big it is, where it comes from and carries Firebog\'s green tick. Preview shows how many new names it would add without turning anything on, and Add installs it. Nothing outside is contacted until you press one of them.',
      'The Malware and phishing list used by profiles stopped downloading because abuse.ch put its URLhaus file behind a sign-in on 21 October. It now uses an open malware list, in the same place, so the profiles that chose it keep it.',
      'The console no longer freezes or throws you back to the sign-in page by mistake. Every request has a time limit, a slow answer at startup shows Can\'t reach NopeWarden, retrying instead of the sign-in page, a session that really ended says You were signed out, and the live connection is watched: if it goes quiet it is reopened and the page refreshes. The page also refreshes when a tab or your Mac wakes up, and a small banner says when it has lost contact.',
      'Site-to-site links are simpler. While you type the other site\'s network, NopeWarden warns at once if it uses the same range as one here. Linked sites has a Test the link button that says in plain steps what works and what to look at. For a router from another maker, the values to enter come with that router\'s names and a Copy button on each. One link works in both directions, and it keeps itself alive so it resumes after an internet drop.',
      'The Another router sits in front of NopeWarden window no longer names a maker. It lists your port forwards when you have some, says so when you have none, and explains UPnP when it is on.',
      'Networks has a red Remove in the edit window and at the end of each row of the table, as the cards already had. The help page also says that an empty network can show a tiny blip when NopeWarden checks it.',
      'The UPnP card is laid out in order: the safety note first, the UPnP switch with a line that says its state, then 1. Who can use it and 2. Which internet connection. Add a device opens the picker only when you press it.',
      'A highlight after a link or a search result now stays until you move the mouse (after about two seconds) and then fades, instead of vanishing at once.',
    ],
  },
  {
    version: '0.9.4.97',
    title: 'A small badge instead of the big warning, and one place for each schedule',
    items: [
      'The big yellow Another router sits in front of NopeWarden box is gone from the top of the Internet page. Each connection that outside traffic cannot reach now has a small yellow badge on its row, Behind another router or Shared provider address. Click it to read why and what to do, once, for that connection.',
      'Port forwards and UPnP show one short note naming every connection affected, with a link to the Internet page, instead of one box per connection.',
      'Updates, Schedule now covers updates only. The Other recurring jobs card is gone, because block lists, threat rules and country data each already have their schedule on their own page (DNS, Blocking; Threats; Countries). DNS, Blocking gains the Run now button that card used to give it.',
    ],
  },
  {
    version: '0.9.4.96',
    title: 'System updates wait for your approval, a live graph, and fixes in Logs',
    items: [
      'System (Debian) updates no longer install together with a NopeWarden update. A NopeWarden update installs NopeWarden, plus only a package that version itself needs. Waiting system updates are listed by name on the Updates page and install when you press Install system updates.',
      'NopeWarden notes whether DNS, DHCP and the internet work just before an update and checks again just after it. If one that worked no longer does, the Updates page and the Logs say so loudly.',
      'Automatic mode installs NopeWarden\'s own updates only. A new switch on the Schedule tab, Also install system updates automatically, is off until you turn it on. This changes how Automatic worked before, which installed both.',
      'The Overview internet graph has a new Live range: the last minute, one reading each second, with a pulsing marker. The Overview opens on Live and then remembers the range you picked on that browser.',
      'In the Overview, each row under What happened now opens that event in Logs with the time range widened so it is there, and Open logs shows the last 24 hours of events. When a Logs search finds nothing, it offers the next longer range that has matches.',
      'In the disk pop-out, See the full breakdown now scrolls to What is using the disk and briefly highlights it.',
    ],
  },
  {
    version: '0.9.4.95',
    title: 'Fewer false fan failures, and fan events that show their evidence',
    items: [
      'A fan is now called failed only after about two minutes of reading zero while the board asks it to run (it was 20 seconds), and only at a speed where it has been seen turning before. Boards whose chip runs the fans itself, and may stop a fan on purpose, need ten minutes of zero.',
      'A fan that keeps dropping out is no longer logged each time. After a failed or slow warning it must read normally for ten minutes before the Logs can say it again, and once it has dropped out a third time the Logs say once that it keeps dropping out.',
      'Each fan event in the Logs now says what the chip reported, the speed the board asked for, whether the chip runs the fan itself, the processor temperature and the last few readings, so a false alarm can be told from a real one.',
    ],
  },
  {
    version: '0.9.4.94',
    title: 'DNS filtering says what it will actually do',
    items: [
      'In a device\'s window, DNS filtering now has two clear choices: Follow its profile and Never filter this device. The first says what it means right now, for example Follow its profile: Work laptops (No filtering). With no profile of its own it says it follows the network\'s profile, or the default.',
      'Changing the Profile above updates that text at once, so the two always agree. The old Allowed, ads and trackers filtered choice is gone; it never forced filtering on, it only followed the profile. Devices set that way now show Follow its profile, and nothing changes in what is filtered.',
      'Never filter this device blocks nothing for that device, but its lookups still go through NopeWarden\'s DNS and the servers you chose. Its profile still controls Safe search and Internet off at set hours, and the window says so.',
    ],
  },
  {
    version: '0.9.4.93',
    title: 'Release checks made steadier again',
    items: [
      'No change to what NopeWarden does. One automatic test of the fan test safety stop could occasionally read a half-written temperature file and fail on a build machine; it now swaps the file in one step.',
      'Includes everything in 0.9.4.90 to 0.9.4.92, including the Security check fix for UPnP limited to chosen devices.',
    ],
  },
  {
    version: '0.9.4.92',
    title: 'UPnP for chosen devices no longer shows as a fault',
    items: [
      'When UPnP is set to Specific devices (safer), the Security check no longer says devices on a guest network can open ports. It now shows a note naming the chosen devices, and says every other device is refused. The red Fix now still appears when a whole guest, isolated or custom network is allowed to use UPnP.',
      'The daily summary says On for chosen devices only in that mode, instead of listing every network.',
      'Includes 0.9.4.90 and 0.9.4.91.',
    ],
  },
  {
    version: '0.9.4.91',
    title: 'Release checks made steadier',
    items: [
      'No change to what NopeWarden does. The automatic test that checks the exact network counters against real traffic now keeps background IPv6 chatter out of its arithmetic, so it gives the same answer on any build machine.',
      'Everything in 0.9.4.90 (exact network speeds, the disk popout, changing an override in place) is included.',
    ],
  },
  {
    version: '0.9.4.90',
    title: 'Exact network speeds, a tidier disk popout, and changing an override',
    items: [
      'Each network now has its own exact traffic counter. Before, a network sharing a port with others showed a small leftover (for example 3 Mbps on Default while Home ran 80 Mbps). Now every network, port and VLAN is counted the same way, so a large download on one network leaves the others at their own level.',
      'The counting is done by a separate internal table that only counts and never allows or blocks anything. It does not appear in the Firewall rules table. If it cannot be read, the page falls back to the system counters.',
      'Diagnostics, Tools has Check the network counters, which compares the exact counters with the system port counters side by side for your own ports and VLANs.',
      'Overview, This machine: What\'s using it? is now a small popout beside the Disk gauge. It shows free space and the three biggest places, with a See the full breakdown link to Diagnostics. It opens on click and closes on Escape or a click elsewhere. Its text size now matches the rest of the card.',
      'A device\'s window has a Change button beside Remove the override, so you can move a device with an override to another network in place. A caution box explains what will happen and notes any reserved address.',
    ],
  },
  {
    version: '0.9.4.89',
    title: 'Import devices from a file',
    items: [
      'Devices & access has an Import devices button. Choose a CSV or Excel file (up to 5,000 devices), match its columns, check what would happen, then import. Devices are matched by hardware address, which can be written aa:bb:cc:dd:ee:ff, aa-bb-cc-dd-ee-ff, aabb.ccdd.eeff or aabbccddeeff.',
      'The file can hold the Name (the alias), the Network (placed like an override), Profile, Device groups, a Reserved address and Notes. Templates and a My current devices file in the same layout are offered, so you can export, edit in a spreadsheet and import back with nothing else changing.',
      'The check changes nothing and shows how many will be added or updated, which already match, and which rows have a problem and why (an unknown network, with a button to use the closest one, an address outside the pool, an address already reserved for another device, a repeated hardware address). Problem rows are never imported and can be downloaded to fix.',
      'Devices already in the list: update only what the file fills in (the default), let blank cells clear the value, or skip them. Everything is saved in one go and rolled back if it fails. Undo puts it back for 30 minutes, and each import is written to the Logs.',
      'Export devices: the Profile column now gives the profile name rather than the filtering setting, so an export imports back unchanged.',
    ],
  },
  {
    version: '0.9.4.88',
    title: 'Move many devices at once, and export the device list',
    items: [
      'Devices & access: every row has a tick box, the heading box ticks the page, and Select all matching takes every page the filters show. A bar then offers Move to a network, Remove override and Export selected.',
      'Move to a network checks first and changes nothing: how many will change, which are left alone, which are already there, and a before and after for each device. Devices that already have an override are left where you put them unless you choose Move them too. Everything is saved in one go and the rules are put in place once; if that fails, nothing is changed. A reserved address stays on its old network and the check says so.',
      'Undo this puts a move back for 30 minutes, leaving any device you changed again since. Download report saves what happened, and each bulk change is written to the Logs.',
      'New device approval has Select all, Allow selected, Block selected and Place selected on a network.',
      'There is an Override column and an override filter on the device list.',
      'Export devices saves Excel (a sheet for every device plus one per network), CSV, PDF or JSON, for all networks, chosen networks, the ticked devices or what the filters show, with the columns you choose or a preset. This is the all-networks export that is missing from many other routers.',
    ],
  },
  {
    version: '0.9.4.87',
    title: 'Every delete and remove button is red',
    items: [
      'Buttons that delete, remove or erase something are now red everywhere: Profiles, Backups, Copies off this machine, Threats (Remove all), Countries (Clear the list), DNS (Clear saved answers), the guest sign-in logo, the front panel buttons, Routes, Device mode, the network override, and Erase and install. Buttons that only throw away unsaved edits or clear a view (Discard, Clear filters, Cancel) stay plain.',
      'The build now fails if a button labelled Delete, Remove or Erase is not red, so a new one cannot be missed.',
    ],
  },
  {
    version: '0.9.4.86',
    title: 'Find traffic suggests devices and networks, and flags possible DNS-over-HTTPS',
    items: [
      'Diagnostics, Find traffic: the From and To boxes now offer a list of your networks and devices (and Internet for To) when you click them, narrow as you type, and take the arrow keys and Enter. Choosing a device fills in its address. Typing by hand still works.',
      'Find traffic and Logs: a web connection to a well-known public encrypted-DNS address (8.8.8.8, 1.1.1.1 and the rest of the list) is marked Possible DNS-over-HTTPS. The note says whether the encrypted-DNS block stopped it, whether it got through because the device is left out of Forced DNS, or what to switch on. It can be only an internet check, so it says possible.',
    ],
  },
  {
    version: '0.9.4.85',
    title: 'Each network counts only its own traffic',
    items: [
      'Networks and the Overview: a network on a whole port no longer counts the traffic of the VLANs on the same port. Streaming on a VLAN was also showing as Default. The list of VLANs was being read from a file only the root user may open, so nothing was taken off; it is now read from a place the console can open.',
      'A small amount of the VLAN traffic can still show on the port\'s own network, because the port counts each packet after the network card splits it up and the VLAN counts it before. It is a few percent of the VLAN speed, and an idle network shows none.',
    ],
  },
  {
    version: '0.9.4.84',
    title: 'Drive self-test reads properly',
    items: [
      'Drive health: a running self-test shows a bar that fills from 0 to 100 % complete, instead of counting down what is left. The refusal to start a second test says the same way.',
      'Drive health: the last self-test no longer says "0 hours of running time ago". A test from the last hour reads within the last hour the drive was on, and older ones read N hours of power-on time ago, because a drive only counts the hours it is switched on.',
    ],
  },
  {
    version: '0.9.4.83',
    title: 'Fan states and a fan test, the blocking check fixed, and a tidier Networks page',
    items: [
      'Fans: no speed in rpm is shown anywhere now, because the figure a board gives can be off by a factor. Each fan is Operational, Degraded or Failed, with how fast the board is running it (running at 51 %). A fan is judged against its own normal at the same speed, learned over the first ten minutes and kept across restarts. Degraded means well below its own normal for a couple of minutes; Failed means the board asks for speed and the fan reads zero. A fan that is not fitted is not shown, and nothing is decided in the first minutes after a restart. The Logs say so once when a fan slows or fails.',
      'Settings, General, Hardware: Test the fans runs every fan from the board\'s lowest speed up to full speed for about a minute, watching the processor every second (it stops by itself if the processor warms), then gives the fans back to the board. The result for each fan (responds normally, stalls at low speed, slower than last time) shows on the card and sets what is normal for that fan straight away. If the box restarts in the middle, the fans are put back on the next start.',
      'Temperatures can be shown in Celsius or Fahrenheit (Settings, General, Hardware). One setting for the whole box: the tile, the card and its limits, the front panel display and the Logs follow it. The card shows the processor and the hottest board sensor, the rest under Show all sensors, and the board sensors are numbered in order.',
      'The Overview tile and the Settings card now draw from the same words, so they always agree. The Processor reads 2 % · 2 cores, then 2 % when narrow (the cryptic 2c is gone).',
      'DNS, Why is this blocked?: it now checks every profile, says which profiles block the name and by which list (Blocked for profile (Default) by AdGuard DNS filter: wifelovers.com), can be pointed at one profile, and never says no list contains a name that a list holds: it says the profile does not use that list. Logs rows say the same.',
      'Removing a network: the box shows the network name in bold, how many devices are on it, and one line for each thing that goes with it.',
      'Firewall, Devices finding each other: Off, Auto or Custom. Off stays the default. Auto pairs your trusted and private networks with each other, leaves guest and isolated networks out, and follows networks as they are added or removed.',
      'Networks: a table of every network (link, name, VLAN, address, DHCP, addresses used, available, ports), sorted by VLAN, with a switch back to the cards. A row opens the edit dialog.',
      'Terminal: every open terminal is listed with who opened it, from where and how long ago, and any of them can be closed by hand (the Logs say who closed whose). A reload reconnects to your terminal; leaving the page or closing the tab closes it.',
      'Drive health: a self-test that is running is now shown, with how much is left, and the Run buttons wait. A refused start says what is wrong in plain words. The last self-test is dated by when NopeWarden saw it finish, and says running time when it did not (a drive only counts the hours it is powered on). A machine that was off at the chosen time now catches up on the schedule instead of skipping the test.',
    ],
  },
  {
    version: '0.9.4.82',
    title: 'Cooling on the This machine tile',
    items: [
      'Overview, This machine: a Cooling row shows each fan as a small fan that turns faster when the fan does, and stands still and red when a fan that was turning has stopped. The Temperature bar is now green, amber or red with ticks at the warm and hot limits, and a one-line summary says Cooling is fine or Check cooling. A box with no fan chip shows no fans.',
      'The values on the tile no longer wrap onto a second line, so the four bars always sit on the same line. When there is not room, a value shortens (7 % · 0.6/8.2 GB, then 7 %) instead of wrapping.',
    ],
  },
  {
    version: '0.9.4.81',
    title: 'Hardware temperatures and fans, and clearer boxes',
    items: [
      'Settings, General, Hardware (new): the processor and board temperatures against their limits, and each fan as turning or stopped. NopeWarden loads the sensor drivers your box has chips for, so nothing needs setting up by hand. You are told in the Logs if the processor runs hot or a fan that was turning stops. A box with no fan chip shows nothing about fans, and a box that reports nothing shows no card. The chips\' own alarms and voltages are left out because they are often unset defaults. On the front panel display, the This machine screen now includes the processor temperature.',
      'The 60-second safety box and the Applied successfully box now come up in the middle of the window over a dimmed page, so they are not missed. The page behind them does not take clicks while the timer runs.',
      'Overview, Networks and every other port list: a VLAN port now reads VLAN 2 on LAN (enp4s0) instead of enp4s0.2.',
      'Settings, Your place on the map: a green Configured tag beside the Change button once a place is set, and a grey Not set tag with a Set my place button before then.',
    ],
  },
  {
    version: '0.9.4.80',
    title: 'One edit dialog for networks, password rules, and the front panel display',
    items: [
      'Networks and Firewall: Edit now opens the same dialog from both places, in the Firewall look with the type cards. It holds the name, type, port or VLAN, address, DHCP, the internet, devices-talk and manage switches, IPv6, gateway, enforced DNS and SSH. Add a network uses the same type cards.',
      'Renaming a network now renames it everywhere it is used: firewall rules, DHCP, VPN routes, DNS profiles, blocks, speed control, routes, port-group routes, scope rules, the mDNS pairs and the speed history. If a name is already taken, nothing changes and the message says why. The build checks the whole database for the old name.',
      'Overview: the DHCP tile no longer shows the busiest-network sentence.',
      'Password rules (Settings, Account): the shortest password is 8 characters at setup too, can be set from 8 to 64, and can require a capital, a small letter, a number and a symbol (all off by default). Very common passwords are refused by default. Passwords do not expire. The same rules apply to the backup file and the off-site copies, and the message names the rule that was not met. Passwords already set keep working.',
      'Settings, Advanced, Front panel display: for the small text display and buttons on the front of many appliances. Detect looks at the machine, its USB, serial and I2C ports and says what it found, how sure it is, and how many buttons; Copy sends the whole report. Test draws on the display with the settings you are editing, without saving, and shows each button as you press it. You choose what each button does, what the display shows, how long each screen stays, and when the backlight goes off. A live picture of the display is shown. The display program (LCDproc) is installed only if you ask and can be removed.',
    ],
  },
  {
    version: '0.9.4.79',
    title: 'Each network counts only its own traffic',
    items: [
      'Networks, Overview and the graphs: a network on a port that also carries VLAN networks used to show that VLAN traffic as its own, so Home looked as busy as Streaming. A port\'s speed now leaves out the VLANs riding on it, so every network shows only its own traffic. This applies to the speeds on the Networks map, the network graphs and history on the Overview, the management port, and the internet connection counters when a connection shares a port with VLAN networks.',
    ],
  },
  {
    version: '0.9.4.78',
    title: 'Moving a device onto a VLAN network, and removing a network completely',
    items: [
      'Devices, Virtual Network Override (Move it): moving a device onto a VLAN network failed on a real machine with "Filter with specified priority/protocol not found". The kernel allows one kind of traffic for each rule priority, and the IPv4, IPv6 and ARP rules shared one. Each kind now has its own, and the move should go through. If it ever fails, the message now names the exact command that failed.',
      'Networks, Remove: removing a network that could manage NopeWarden used to leave its firewall network behind with no port, and then every new network failed with "management network 1 has no ports". Now the firewall network goes with it when another network can manage this device. If it is the only one, nothing is removed and the message says to make another network able to manage NopeWarden first.',
      'Firewall, Networks: a network that can manage NopeWarden now needs a port when you save it, and the message about a network with no port says what to do. A leftover network of that kind from an earlier version shows on the Overview, so you can remove it.',
    ],
  },
  {
    version: '0.9.4.77',
    title: 'Port names in Add a network',
    items: [
      'Networks, Add a network: the Port list now shows the names you gave your ports (LAN, T-Mobile, Management) with the port name beside them, the same as the Networks page. Bridge mode\'s port lists do too.',
      'The build now stops any screen that lists the box\'s ports from skipping the names again.',
    ],
  },
  {
    version: '0.9.4.76',
    title: 'Block as it happens',
    items: [
      'Threats, Settings: a fourth choice, Block as it happens. Traffic the firewall lets through between your networks and the internet is checked on its way, and a packet that matches a check set to Block is dropped before it arrives, instead of blocking the address after the first packets got through.',
      'Each group of checks is Off, Alert or Block. Only known malware, exploit attempts and exploit kits block to start with; scans, policy, peer-to-peer and the rest start on Alert, and address lists never block. On an alert, Stop blocking this and Never check this address undo a single choice, and Changes you made lists them with Undo.',
      'It fails open: if the checks stop or cannot keep up, traffic passes unchecked and your internet keeps working. The page says Keeping up or Falling behind, warns if the machine looks too small (under 2 cores or 4 GB, or a virtual machine), and the Overview shows a red notice with Back to Watch only if checking stops. A harmless Try it address proves blocking works.',
    ],
  },
  {
    version: '0.9.4.75',
    title: 'Backup copies to a USB drive, SFTP and SMB, and Both by default',
    items: [
      'Settings, Backup & recovery, Copies off this machine: a USB drive, an SFTP server and an SMB (Windows or Samba) share can now keep your encrypted backup copies. A USB drive is opened only while a copy is written. SFTP uses a key NopeWarden makes for this machine, shown for you to copy to the server.',
      'Overview, internet card: the chart now opens on Both (download and upload together), and the average and busiest numbers sit in a tidy two-row table instead of one long line.',
    ],
  },
  {
    version: '0.9.4.74',
    title: 'Backup copies to Dropbox, OneDrive and Google Drive',
    items: [
      'Settings, Backup & recovery, Copies off this machine: Dropbox, Microsoft OneDrive and Google Drive can now keep your encrypted backup copies. Each needs a small app of your own (the page shows the steps), and you sign in with a link and code. The app can only reach its own folder. Older copies there are removed beyond the number you keep.',
    ],
  },
  {
    version: '0.9.4.73',
    title: 'Download and upload on one chart',
    items: [
      'Overview, internet card: a new Both choice next to Download and Upload draws the green download line and the blue upload line together on the same chart, each the total of all your connections. The average and busiest lines under the big numbers show both as well.',
    ],
  },
  {
    version: '0.9.4.72',
    title: 'Backup copies that leave this machine',
    items: [
      'Settings, Backup & recovery, Copies off this machine: after every scheduled or hand-made backup, an encrypted copy is sent to cloud storage (Amazon S3, Backblaze B2, Wasabi, Cloudflare R2 and other S3-style services), a WebDAV server (Nextcloud, ownCloud, Synology) or by email as an attachment. You choose the copy password, so the place that keeps the copy cannot read it.',
      'Save and test tries a place with a small file. A copy that fails is tried again every hour and shows on the Overview. Older copies in each place are removed beyond the number you choose. Back up and send now does it on request.',
      'The Overview reminds you when no backup has left this machine for 30 days (you can change that or turn it off).',
    ],
  },
  {
    version: '0.9.4.71',
    title: 'One colour for download and upload, a better live DNS list, and Find traffic',
    items: [
      'Download is green with a down arrow and upload is blue with an up arrow, on every chart and number: Internet, Networks, Devices, Overview, the speed test and Logs. The build now stops a new chart from using any other colour for them.',
      'DNS, Overview, Live: the lookups list opens with the latest 50 so it matches the chart, scrolls about 15 rows and keeps 200, can be paused, folds repeats into one row with a count, shows the record type, and says how many lookups there were in the last minute. Select a row to see why it was blocked or allowed and to allow or block the site.',
      'Diagnostics, Find traffic: enter where a connection came from and where it went, choose a time (or Live) and a result, and see what became of each connection: allowed or blocked, which rule decided, whether the other side answered, the bytes each way and how long it lasted. Live shows new connections as they happen and updates them in place. Open now lists the connections the firewall is following and can end one. Trace this in Logs and on a device, and Test it live after applying a change, open it filled in.',
      'Diagnostics, Tools, DNS check: pick a device to see whether it also talks to a DNS server on its own. Each server is named by how it was recognised (known list, probably, confirmed), and Check this address asks it a real DNS question, only when you press it. A device that skips your DNS gets a Skipping your DNS line on its panel.',
    ],
  },
  {
    version: '0.9.4.70',
    title: 'Reports that follow your choices, and DNS switches where you expect them',
    items: [
      'Logs, Reports: the result now always matches the form. Changing the subject, period, grouping or a filter makes the report again by itself (for 24 hours, 7 days and 30 days); longer periods show an Update report button, and an out-of-date result fades and says what it shows. Filters are under Narrow it down with removable chips, charts are drawn at a normal text size and long values in the summary tiles fit. A DNS report that had no data no longer breaks the page.',
      'DNS, Servers, Forced DNS: Block encrypted DNS to other servers and Also block well-known encrypted-DNS websites moved here from the Firewall page, each with a count of what it has stopped. The second one matters for devices such as Android boxes that send their lookups to Google or Cloudflare inside ordinary web traffic, where Forced DNS cannot see them.',
      'Logs: connections to well-known public DNS services such as 8.8.8.8 and 1.1.1.1 are named for what they are (Google Public DNS, Cloudflare DNS), and an address that many different names point at no longer gets a guessed name. Rows already recorded keep the name they were given.',
    ],
  },
  {
    version: '0.9.4.69',
    title: 'A guest sign-in page you can see, and a block list that copes',
    items: [
      'Networks: the Guest sign-in page moved here from Settings, next to your guest network, with a phone beside the settings that shows the real page as you type. You can set a title, a welcome line, the button wording and colour, and a small logo. If you write terms, guests must tick I agree before Connect works.',
      'Stay signed in for is now a list (1, 2, 4, 8, 12, 24 hours or 7 days, 4 hours to start) and the page tells the guest how long it lasts. A guest whose address changes is not asked again, because the sign-in is remembered by the device. Guest networks you add start with a 2 hour address lease so addresses come back by themselves, and a guest network made from several of this device\u2019s own ports keeps its ports apart.',
      'Threats, Settings: the Blocked right now list groups addresses by the alert that caused them, shows the newest ten groups, has a search box and a count with Remove all, and the limit is now 4,096 with a note on the page and in the Logs if it ever fills.',
      'DNS, Your names: each name is shown in full, for example test.lan.',
    ],
  },
  {
    version: '0.9.4.68',
    title: 'Watch and block, and a tidier Management port',
    items: [
      'Threats, Settings: a third choice, Watch and block. When threat watching sees a serious alert from an outside address, it blocks that address for a while (60 minutes unless you change it) and releases it by itself. Blocked right now lists each address with its reason and time left, with Remove and Remove all. Your own devices, your DNS servers and this machine are never blocked, and if the engine stops nothing is blocked and traffic is untouched. It is off until you choose it.',
      'Networks: the Management Port tile now reads like your other networks: its name, Answers on and its address, then live speeds. It only adds a line when something is wrong (not answering, or the console closed on your other networks).',
    ],
  },
  {
    version: '0.9.4.67',
    title: 'A tidier Management port tile',
    items: [
      'Networks: the Management port tile now looks like your other networks: its name, its address, live speeds, and two small buttons for whether it is answering and whether the console is open on your other networks.',
    ],
  },
  {
    version: '0.9.4.66',
    title: 'Encrypted DNS for your devices',
    items: [
      'DNS, Servers: a new card, Encrypted DNS for your devices, lets phones and laptops ask this firewall over DNS-over-TLS (port 853) or DNS-over-HTTPS (port 8443). It is off until you turn it on, it opens only on the networks you pick and never on an internet port, and lookups still go through your lists, cache and logs. The card shows what to type on a device.',
      'It makes its own certificate, which devices accept only if you install it. To use Android\u2019s Private DNS without warnings, upload a certificate your devices already trust. If a change cannot be applied the firewall puts things back.',
    ],
  },
  {
    version: '0.9.4.65',
    title: 'Names that use a different server, and pattern rules',
    items: [
      'DNS, Servers: a new card, Names that use a different server, sends names ending in a domain you type (for example office.example) to a server you choose. Test says in words whether that server answers. Your own names and blocks still come first, and it waits for Review like other DNS changes.',
      'DNS, Blocking: Always allow or always block can now take a pattern such as ads*.example.com. Try a name shows whether it would be caught, and what it would have caught in the last day. Mistakes are explained in words, a pattern that would match almost everything is refused, and each block shows how many lookups it stopped. Regular expressions are under More options for people who want them.',
    ],
  },
  {
    version: '0.9.4.64',
    title: 'Pause blocking, Private Relay, newly registered domains',
    items: [
      'DNS, Overview: Pause blocking… lets every name through for 5 minutes, 30 minutes, 1 hour or until you resume, so you can tell whether blocking is why a page will not load. It starts again by itself, shows a banner and an Overview line while paused, is written to Admin activity and lasts through a restart.',
      'DNS, Settings: you can now choose how long devices remember a blocked answer (60 seconds as before). A new section, Apps that skip your DNS, holds the browser switch and a new Block iCloud Private Relay switch, off until you turn it on.',
      'DNS, Blocking: Add list now offers Newly registered domains (7 days) as a one-tap choice. It is off until you add it, and it says plainly that it is large and can catch honest new sites.',
    ],
  },
  {
    version: '0.9.4.63',
    title: 'Overview cards that line up, scales on more charts',
    items: [
      'Overview: the Devices, DNS, DHCP and Protection cards now line up. The numbers sit at the top and the chart, caption and Open link sit along the bottom, however much text a card has. The "new today" and "without a name" buttons on Devices are now links in the line under the number, and the DHCP address bar became a plain line ("7 of 151 addresses used on Home").',
      'DNS: the small charts on the five DNS cards now show a scale on the left and times along the bottom, and so does the 24-hour chart in a device\'s details on Devices & access.',
      'DNS, Overview: the Lookups, 24 hours card shows the real number again. 0.9.4.61 was published after 0.9.4.62 and put the old version of this card back, so this release carries the fix forward.',
    ],
  },
  {
    version: '0.9.4.62',
    title: 'DNS page lookups count fixed',
    items: [
      'DNS, Overview: the Lookups, 24 hours card showed a dash instead of the number of lookups. It now shows the real count and refreshes every 30 seconds.',
    ],
  },
  {
    version: '0.9.4.61',
    title: 'More pictures in the help',
    items: [
      'Help: the Overview daily summary, Diagnostics Tools, Settings Managing this device and Settings Storage pages now each show a picture, so you can see what you are being told about.',
    ],
  },
  {
    version: '0.9.4.60',
    title: 'Live device speeds, charts with scales, an easier way to set your place',
    items: [
      'Devices & access: the Activity column now updates every second while the page is open, so you can see what a device is really doing right now, which helps when you are tracking down a slow connection. Three readings are averaged so small numbers do not jump around. Nothing extra is read when the page is closed or the browser tab is hidden.',
      'Overview: the small charts on the Devices, DNS, DHCP and Protection cards now show a scale on the left and the time along the bottom, so you can tell how big the numbers are and when they happened.',
      'Settings, General: Your place on the map has four clear ways in (Search, Country, Coordinates, Click the map). After you press Find the matches show right under the box and the map shows where each one is. Pick one and a pin labelled Your place appears; the Save button tells you exactly what it will save. The place you saved earlier stays visible as a small grey ring so the two are never confused. United States is first in the country list.',
      'Help and screenshots: every help page was read again and reworded where it was stiff or out of date, and the screenshots were retaken to match the console as it is now.',
    ],
  },
  {
    version: '0.9.4.59',
    title: 'A tidier Overview, one place for tests, and the management port on the map',
    items: [
      'Overview: the Daily summary no longer has a card of its own. It sits at the right end of the status line, which already says whether anything needs you, and opens yesterday\'s sentences below it. You can still hide the toggle under Hide or show cards.',
      'Diagnostics: the Network tools tab is now Tools. It holds Test my internet, ping, traceroute, name lookups and Why can\'t it reach that?, the only copy of each. Internet, Troubleshoot now points there with one button.',
      'Network layout: when a management port is set, a dashed box beside your networks shows its name and address, whether it answers, its live speed and whether the console is closed on the other networks. Nothing is routed through it. Select it to open Settings, Managing this device.',
    ],
  },
  {
    version: '0.9.4.58',
    title: 'Power (UPS) setup looks right',
    items: [
      'Power (UPS): the USB or network choice is now a compact switch instead of a full-width bar, the address and name boxes line up, and the low-battery boxes line up the same way.',
    ],
  },
  {
    version: '0.9.4.57',
    title: 'Clearer names, and signposts between look-alike cards',
    items: [
      'The two kinds of lists now read differently. On DNS, Blocklists is now Ad, tracker and malware lists. On Protection, Lists used for blocking is now App and category lists. Each says which is which and where the other one is.',
      'Each pair of look-alike cards points to the other: Always allow or always block (DNS) and Exceptions (Protection, Blocks); Why is this blocked? (DNS) and Why can\'t it reach that? (Internet).',
      'The places that keep a history of changes each say what question they answer and where the others are: Change history (Firewall), Changes (Settings, Backup), Backup history, Review changes and Admin activity.',
      'Open ports: the Policies list already links to the Firewall, Open ports tab, so nothing moved.',
    ],
  },
  {
    version: '0.9.4.56',
    title: 'Closer drive watching, and a UPS',
    items: [
      'Drive health now reads each drive every 15 minutes and keeps its numbers: sectors moved to spare, sectors waiting, cable errors, media errors and wear. When one rises it says so in plain words, for example "3 more sectors moved to spare than a week ago", and the drive turns amber.',
      'A drive that starts reporting a problem, a drive that was there and has gone, or disk errors in the system log now raise an alert (the new alert A drive has a problem), show on the Overview list and turn the Diagnostics menu dot. When a drive has a problem and that alert is off, Drive health says so plainly.',
      'Drives run their own self-tests on a schedule you can change: a short test every Sunday at 03:00 and a long one on the first Sunday of the month at 03:30. The latest result shows beside the verdict, and Details can start a test now.',
      'Drive health also says whether a backup has been downloaded to somewhere other than this machine\'s own drive, and the Daily summary gets a line for each drive, "healthy, no change" when all is well.',
      'New card, Power (UPS), in Diagnostics: set up a UPS on USB (APC and most others) or on the network and see its model, charge, time left, load, input voltage and battery health.',
      'For each of Power cut, Battery low, Battery needs replacing, Power is back and UPS not responding you choose what happens: log it, send an alert, show it on the Overview and menu dot, and shut down cleanly. A low battery shuts the machine down after a wait you set (60 seconds), the shutdown is cancelled if the power returns first, and the UPS is told to cut its output and start the machine again when the power returns.',
      'Test power cut plays a power cut, a low battery and the power returning inside NopeWarden, with real alerts and log lines marked as a test. The machine is not shut down unless you tick a separate box.',
      'The Daily summary says how many times the power failed yesterday and for how long.',
    ],
  },
  {
    version: '0.9.4.55',
    title: 'A Storage tab, and more control over what is kept',
    items: [
      'Settings has a new Storage tab. One table lists everything NopeWarden keeps on its own disk in four groups (History you look at, Charts, Safety copies and Records), with how many entries, roughly how much space, where you see it, the oldest entry and when it is removed.',
      'The days to keep and the size limit now sit side by side on the Storage tab. Logs keeps only its on and off switches and links there.',
      'Speed tests are kept for a time you choose: 90 days, 1 year (the default), 2, 5 or 10 years, or everything. Speed tests are outside the size limit. Choosing a shorter time tells you how many tests it would remove before you save.',
      'Alerts & logs keeps Alerts, with Send data to other tools (logs, NetFlow, SNMP) folded under it.',
      'Logs: open a name lookup and press Allow this site (if it was blocked) or Block this site (if it was answered). A dialog asks what, this name or the whole site, and who: everyone, that device, its network or profile, or a choice of networks, profiles and devices. It tells you what stops the site now, warns when a threat list is the reason, and does not go ahead when a block you wrote on purpose covers the site. It is saved on the Blocks page, marked as added from Logs, waits on Review like other DNS changes and can be undone from the message.',
      'Internet, Connections: Pause a connection, or Pause all connections, for 30 minutes, an hour, two hours or until you resume. Nothing leaves through a paused connection, it shows as Paused instead of broken and raises no outage alert, and it starts again by itself. Traffic moves to another working connection; if there is none, the dialog says the internet stops and asks you to confirm, and it warns when you seem to be managing the box over the internet or a VPN. Your own networks, this console, DHCP and local names keep working. A pause is written to Admin activity.',
      'Overview: when everything is working, the Daily summary no longer takes a card of its own at the top. Its toggle sits at the right end of the status line and yesterday\'s sentences open from there. The full card returns when something needs a look or needs you.',
      'Exceptions for a website now work against block lists for just the devices, profiles or networks you choose. Before, an exception could only lift a block of the same kind. A block you wrote yourself is never overridden by one.',
    ],
  },
  {
    version: '0.9.4.54',
    title: 'One name for a port and its connection',
    items: [
      'A port and the internet connection on it now share one name. Rename the connection T-Mobile and the port shows as T-Mobile in Networks, Firewall, the pickers and the logs. Rename the port and the connection takes the name. The latest rename wins.',
      'After this update a port with no name takes its connection\'s name, and where the two were named differently the connection\'s name is used. One line in Admin activity says so.',
      'A port that carries several connections, one per VLAN, keeps its own name, and so do they. A name another connection already has is refused.',
      'The update result says "1 system package was updated" instead of "1 system packages were updated".',
    ],
  },
  {
    version: '0.9.4.53',
    title: 'Sharing the load between two connections',
    items: [
      'When two connections share the load, NopeWarden now picks a link using the ports of each connection as well as the addresses. Before, several big downloads from one computer to the same few servers all took one link and the second one stayed empty. The setting is written by NopeWarden and kept across reboots.',
      'Networks, Network layout no longer calls the second connection standing by when you share the load. Each working connection shows as in use with its share and its own live speed. It reads what the box is really doing, so a sharing setting that is saved but not applied yet says so. Standing by stays for failover.',
      'Internet says plainly that each connection goes down one link, so one big download uses one link and the split evens out over many connections.',
    ],
  },
  {
    version: '0.9.4.52',
    title: 'Managing this device',
    items: [
      'Settings has a new Managing this device tab. The management port, who may manage, the access test, the console address and remote login are together there instead of spread over Settings and Firewall.',
      'Who may manage this device moved off the Firewall page to sit with the management port. You can tick your networks and your VPNs by name (a VPN is followed if its range changes), type other ranges separated by commas, spaces or new lines, and add a VPN, the management port network or your own address with one press. Empty means anyone on a management network may. Saving a list that would lock you out is refused.',
      'Ping on the management port follows the same limit as the console, so a device that may not manage cannot ping it either.',
      'Bridge mode uses the same range editor for the networks on the other router\'s side that may manage.',
    ],
  },
  {
    version: '0.9.4.51',
    title: 'Daily summary, Forced DNS on DNS, and two new icons',
    items: [
      'Morning summary is now Daily summary, because it shows at any hour. The words are clearer too: "1 thing needs you now, and 1 more is worth a look". Amber says Worth a look and red says Needs you now.',
      'Forced DNS moved to DNS, Servers, with the other settings for where names are answered. Firewall, Protection keeps a note that points to it.',
      'Firewall has a brick wall icon and Internet has a cloud, so Firewall, Protection and Threats no longer all look like shields and Internet no longer looks like Wi-Fi.',
    ],
  },
  {
    version: '0.9.4.50',
    title: 'A calmer Overview, and advice you can dismiss',
    items: [
      'The attention box and the Morning summary at the top of Overview each fold on their own. Folded, each keeps a one-line verdict, and each remembers its state under your account.',
      '"Broken" is now only for things that have actually stopped, such as a failed service or a link that is down. Anything red that is just a decision waiting for you says "Needs you now".',
      'Advice in the Security check, such as turning on two-factor sign-in or setting up alerts, has a Dismiss button on Protection. A dismissed item stops counting on the Overview, the Morning summary and the menu dot, stays on Protection marked Dismissed, and has Bring it back. A real fault can never be dismissed.',
      'Threats has its own menu icon, an eye, so it no longer looks like Protection.',
    ],
  },
  {
    version: '0.9.4.49',
    title: 'Search no longer blanks the page',
    items: [
      'Typing a letter in Search turned the page black. A stray comma in the list of search entries left a hole in it, so the search crashed on the first letter. Fixed, and the build now refuses a list with a hole in it.',
    ],
  },
  {
    version: '0.9.4.48',
    title: 'Management port reachable from other subnets',
    items: [
      'A management port that gets its address by DHCP can now be reached from other subnets, such as over a VPN. Before, it answered only devices on its own subnet, because the router from the lease was thrown away. NopeWarden now keeps that router for answering and nothing else, and follows it when the lease changes. A fixed address with a gateway worked already.',
      'Settings, Management port says plainly what people on other subnets need.',
    ],
  },
  {
    version: '0.9.4.47',
    title: 'How it works: the technical reference begins',
    items: [
      'There is a new technical reference called How it works, next to the Help. It explains, page by page, how each page behaves and why: every timer, threshold and limit with its value and the reason for it, what the page reads and changes, and what happens when something goes wrong. It is reached from a new How it works link beside Help with this page, and from the top of the Help.',
      'The first chapter is Review changes, including why a change you apply is undone after 60 seconds if it is not kept. The Keep this change card has a Why this time? link to it. More chapters follow, a few pages at a time.',
      'The numbers in these chapters are read from NopeWarden\'s own code when the help is built, so a number cannot drift from what the box really does. Search finds the chapters too.',
    ],
  },
  {
    version: '0.9.4.46',
    title: 'Reports',
    items: [
      'Logs has a new Reports tab. Pick Internet links, DNS, Threats or Firewall connections, a period (24 hours to 1 year, or exact dates), how to group it and any filters, and you get a summary, a chart and the rows. DHCP, Devices, VPN, System and Backups & updates come in the next release.',
      'Save a report by name and run it again later. Print it, or download it as PDF, CSV, Excel or JSON. The PDF carries the NopeWarden shield, the period, the filters used, when and where it was made, and page numbers.',
      'ISP report: last 30 days makes the uptime, drops, delay and loss report to send your internet provider. In Diagnostics, Network tools, Report on this link opens it for one connection, and on Events, Make a report from this search carries your search into a report.',
      'The Morning summary on Overview can now be collapsed to its one-line verdict with the arrow on its corner; NopeWarden remembers your choice in that browser.',
      'If a report reaches back further than NopeWarden has been recording, it says from which date it has data and links to the Storage setting that decides how far back charts are kept.',
    ],
  },
  {
    version: '0.9.4.45',
    title: 'Threats: the numbers come first',
    items: [
      'On Threats, Overview, the status line, the number cards and Over time are back at the top. At your front door sits below Over time, above What was seen. Before threat watching is installed it still sits above the install page.',
    ],
  },
  {
    version: '0.9.4.44',
    title: 'Certificates, drive health and a morning summary',
    items: [
      'Certificates now have a countdown on Diagnostics: the days left on each VPN authority, server and user certificate and on the link between two machines in a pair. Blue about 60 days out, amber inside 30, red once one has run out, with what to do. They also appear in the Overview list and the menu dot.',
      'Drive health is new on Diagnostics: each drive gets one word (Healthy, Worn, Warning or Not reported) and a Details box with what it reported and what this hardware did not. A drive turns amber or red only when it reports a problem. Virtual disks say they are virtual. If the small SMART program is missing, one button installs it. Temperature and wear are also charted.',
      'Overview has a Morning summary: whether anything needs you, up to three things to open, and yesterday in a few plain sentences (internet drops, devices, lookups blocked, attempts from the internet blocked, threat alerts). It is built from fixed rules, and you can hide it under Hide or show cards.',
      'DNS, Your names now says that names end in your Home domain and links to where to change it, and the examples use your own ending instead of .lan.',
      'The DNS live feed says it shows the newest 8 lookups since you opened the page and links to Logs, and Devices over time says since when the box has been recording.',
    ],
  },
  {
    version: '0.9.4.43',
    title: 'Longer chart history, and who is knocking on your door',
    items: [
      'Charts can now remember years. A new Keep chart history for choice in Settings, Alerts & logs, Storage offers 90 days, 1 year (the default), 2, 5 or 10 years, or Everything. One point a day is kept for every chart, with that day\'s lowest and highest, and the size limit never trims it. The size of each extra year is shown beside the choice.',
      'Keep hourly chart detail for lets the hourly points last 31, 90 or 365 days, with the extra size shown.',
      'Threats opens with At your front door, even before threat watching is installed: how many attempts from the internet were blocked (1 h, 24 h or 7 d), Who is probing you with a plain reason and Copy address, Doors being tried, which of your networks they were aimed at, and a strip of the last 30 days showing each day\'s worst hour.',
      'Restore default settings puts the two new choices back to their defaults. Clearing the Overview charts or resetting the box clears the daily history too.',
    ],
  },
  {
    version: '0.9.4.42',
    title: 'Look and feel',
    items: [
      'Long lists now have pages instead of Show more: Previous, page numbers and Next, a count such as Showing 1 to 10 of 27 backups, and Rows per page (10, 25 or 50, remembered). Backups, Backup history, Changes, and What changed on Networks, DNS, DHCP and Threats all use it.',
      'Internet, Firewall and Updates now show the coloured dot on the tab that holds the reason, like the other pages.',
      'On Networks, the tags under each network are buttons that open the page explaining them, and What changed has its own 1 h, 24 h and 7 d choice.',
      'Your name at the bottom of the menu opens a small menu: Account & sign-in, Appearance (Light or Dark), Help, What\'s new or Update available, the version, and Sign out.',
      'Authenticator codes are typed into six boxes everywhere. Paste or auto-fill spreads across them, the phone shows the number keypad, the code is sent after the sixth digit, and a recovery code can still be used.',
      'The highlight behind the current page in the menu slides to the next page. It stays still if your device is set to reduce motion.',
    ],
  },
  {
    version: '0.9.4.41',
    title: 'Dots on tabs, and shorter backup lists',
    items: [
      'The coloured dots in the left menu now also show on the tab that holds the reason, in the same colour. Hover one to read why. For example, a Protection dot lands on Overview, and a backup that has not been test-checked lands on Backup & recovery.',
      'A backup that has not been checked by hand in 90 days, or no backup that has passed its check, now shows as a suggestion or a warning like any other item.',
      'Long lists show the newest 10 with a count (Showing 10 of 34 backups) and a button for ten more. Backups and Backup history both work this way.',
      'On Protection, both Open links under Also protecting you now look the same.',
    ],
  },
  {
    version: '0.9.4.40',
    title: 'A shorter DNS page, split into more tabs',
    items: [
      'DNS now has six tabs. Overview is short: the number cards, Lookups over time, How queries were answered, Answer time and What changed.',
      'Activity is new. Busiest devices, What blocked it, Most blocked and Most asked live there, for the last hour, 24 hours or 7 days.',
      'Servers is new. Forced DNS, Encrypted DNS, Resolve directly and Upstream DNS servers moved there from the bottom of the Overview. Search finds them in their new place.',
    ],
  },
  {
    version: '0.9.4.39',
    title: 'Livelier Networks, DNS, DHCP and Threats pages',
    items: [
      'Networks opens with a Network layout: the internet connection at the top, each of your networks below it with live speeds, devices online and tags such as DHCP, Guest and pool fullness. Select a network to open it.',
      'DNS shows lookups split by how they were answered, a live feed of the latest lookups, small trend lines in the number cards, answer time, a What blocked it list, plain messages when there is nothing to show, and a health dot for the DNS servers it asks.',
      'DHCP opens with addresses in use, devices online, reservations and leases ending soon, a chart of devices over time, a bar for each pool that warns past 80% full, a Last seen column, Lease ends instead of Until, and a Name button for devices without a name.',
      'Threats no longer says Watching while it is still waiting for the program. It says Starting until the first reading arrives, and the notice above no longer says the engine is missing when it is running.',
      'Threats, DNS, DHCP and Networks share the same layout and the same 1 h, 24 h or 7 d choice, which is remembered between pages. Each ends with What changed, and the numbers open the page that explains them.',
    ],
  },
  {
    version: '0.9.4.38',
    title: 'Fixes the Threats, Rules page',
    items: [
      'The Rules tab on Threats showed "This page could not be shown" when threat watching was installed. Allowed checks and Devices never checked, which had moved there, were missing from the page. They are back.',
      'The build now checks that every part of a page is defined, so a page that builds but fails in the browser like this one is caught before a release.',
    ],
  },
  {
    version: '0.9.4.37',
    title: 'Rule sets, tags, and a Danger zone tab',
    items: [
      'Policies can now be put in a rule set. A set can hold any kind of policy (rule, route, block, open port, speed), a policy is in at most one set, and the whole set can be paused, turned off or turned on. Turning a set back on only turns on the policies that were on before. Deleting a set keeps its policies. On each policy, Set & tags opens one small window for it.',
      'Tags are plain labels, up to five per policy or device, with no colours and no effect on behaviour. Policies and Devices can be filtered by tag, search finds tags and sets, and only administrators can change sets and tags.',
      'The Danger zone is now its own red tab in Settings, with the three resets unchanged.',
      'Longer pages are shorter: rarely used parts of Overview, Get started, Alerts, Storage, Services, Diagnostics and Forced DNS are folded.',
      'The help has a new How it works chapter and fresh screenshots, including Policies, Backups and the Danger zone.',
    ],
  },
  {
    version: '0.9.4.36',
    title: 'A Danger zone for resets, backup history, and clearer log keeping',
    items: [
      'Settings, Backup & recovery now ends with a Danger zone: three cards of rising severity. Restore default settings (yellow) puts only your preferences back; Reset network settings (orange) starts networks, firewall, DHCP, DNS and VPNs clean; Factory reset (red) erases everything. Each says what stays, saves a copy of your settings first, and asks for your password every time, plus your authenticator code if you use two-factor sign-in.',
      'Backups now has a folded Backup history: every backup, restore, upload, download and delete, failed ones too, and who did it. It is kept beside the backups, so a restore or reset cannot erase it. A new Include history (logs) switch, off by default, adds the logs to backups made by hand or on a schedule. The Keep this many backups box lines up properly.',
      'Storage now has three periods: traffic and events, alerts and outages, and admin activity (365 days unless you change it). It says what a clean-up would remove right now and what the last one removed. Clear by hand lets you tick the kinds to empty, or Select all, and asks for your password (and code). Admin activity and firewall change copies are not offered there, and the clear itself is recorded in admin activity.',
      'The size limit and the hourly clean-up no longer remove admin activity early. The old Delete all log entries button moved into Storage as Clear by hand.',
    ],
  },
  {
    version: '0.9.4.35',
    title: 'Services and Profiles move to where you use them, and rules that cover each other are flagged',
    items: [
      'Services is now a tab of Firewall, next to Rules and Open ports, because services are names for ports that rules use. Each service says how many rules and open ports use it, and the rule editor has Make a new service. Old links still open it.',
      'Profiles is now a tab of Devices & access, next to the devices they apply to. The device editor has Manage profiles, and the Profiles tab points to Firewall, Device groups for collections of devices to use in rules. Old links still open it.',
      'The Firewall tab Groups & lists is now called Device groups, which is all it holds. Policies moved to the Security group, next to Firewall.',
      'A rule that an earlier rule already covers now gets a warning line: it is the same, it adds nothing, or an earlier rule decides the opposite so it never applies. Nothing is changed for you.',
    ],
  },
  {
    version: '0.9.4.34',
    title: 'Console is a real service, a calmer Overview, Logs and Diagnostics, and a self-repairing update check',
    items: [
      'console is now a built-in service. It shows on the Services page, can be picked in a rule, and follows the console port if you move it. Built-in rows say Setup port or Management port in From, and the access check reads You are connected from <address> through <port name>.',
      'Overview: the world map is smaller, with the top countries beside it; the full map stays on Logs, Summary. A failed country download now says so in plain words, with the technical reason under Show details. This machine is lighter, and What\'s using it? opens Diagnostics. You can hide cards you do not use with Hide or show cards at the bottom.',
      'Logs tabs are now Events, Summary, Data use and Admin activity. Diagnostics shows one row per console visit (the latest 10, older behind Show older) below Services, with a new What is using the disk card. An empty Services list reads properly.',
      'If the update check finds a corrupted package cache, NopeWarden clears it and tries again by itself, and warns only if that fails.',
      'On Profiles the device count opens Devices already filtered to that profile, and Devices has a Profile filter. Updates and Threats end with a link to their Advanced tab.',
    ],
  },
  {
    version: '0.9.4.33',
    title: 'Wildcards in website names, and a cleaner update notice',
    items: [
      'Websites in a block, a speed rule or the DNS exceptions can now be typed with a leading *. (for example *.youtube.com). It means the same as youtube.com, because a website always covers everything under it. Before, a name with a star was refused.',
      'The notice that an update is ready no longer shows stray ** marks or a bare link. The release text is shown as plain lines.',
    ],
  },
  {
    version: '0.9.4.32',
    title: 'Profiles in one place, a cleaner Protection page, and Threats installs from its Overview',
    items: [
      'Profiles are now edited in one place. The DNS page no longer has a Profiles tab (an old link to it opens Profiles). A profile\'s edit window has a new Advanced: pick block lists choice, so a profile can use extra lists from DNS, Blocking on top of its filtering level.',
      'On Profiles, Pause is one drop-down, like on Policies, instead of four buttons on every profile. The device count is a link to Devices, and a Custom profile says how many categories it blocks instead of just Choose.',
      'Protection, Overview starts with the Security check, followed by Also protecting you (your blocks and threat watching). The repeated summary card is gone. Protection, Blocks starts with Where do I block things?, which says which page blocks what.',
      'Threats: when threat watching is not installed, Overview is the install page, with what it does, what it costs and the Install button. Allowed checks and Devices never checked moved from Advanced to Rules, next to the checks they relate to.',
    ],
  },
  {
    version: '0.9.4.31',
    title: 'No more waiting change after an update, Routes inside Policies, and DHCP opens on how it is doing',
    items: [
      'After an update, the console no longer shows a change waiting that you never made. NopeWarden now notes which settings every applied firewall change came from. If an update only changes how the rules are written, Review says so in words (NopeWarden was updated and writes its rules a little differently; what is allowed has not changed), the menu stops showing a dot, and NopeWarden puts the refreshed rules live by itself a short while after the update. It checks them like any change, keeps the old rules if a protected one would go missing, keeps the new ones only when the firewall answers with them loaded, and records it as Updated by NopeWarden. A change you made yourself is never put live this way. The first update after this release still needs one Verify and commit, because older changes did not record their settings.',
      'Routes is now a tab of Policies, next to All policies, so everything that decides where traffic goes is on one page. Old links to Routes still open it.',
      'DHCP opens on a new Overview tab: how many networks hand out addresses, how many devices have one, a warning when a pool is nearly full, a bar for each pool and the devices that asked for an address most lately. Address pools, Devices and Reservations follow it.',
      'On Internet, Connections now starts with the traffic flowing through each connection, above the list of connections.',
    ],
  },
  {
    version: '0.9.4.30',
    title: 'Firewall: who can reach whom first, and what is always on',
    items: [
      'On Firewall, Networks, the Who can reach whom grid is now the first card, above Your networks. Select a box to change it or see its rules.',
      'A new folded card at the bottom of Firewall, Rules, called Always on, lists the seven things NopeWarden does before any rule of yours: dropping broken connections, letting replies back in, limiting ping to this box, letting devices ask for an address and for names, letting network health messages through, refusing encrypted DNS sent to this box so apps fall back quickly, and dropping everything else. Each has a plain reason and a count of the packets it has handled. Nothing in it can be changed, and the firewall does the same as before.',
      'The Management port card moved from Firewall, Protection to Settings, General, beside Device mode, because it is a setting of the device. Firewall, Protection points to it, and search finds it.',
    ],
  },
  {
    version: '0.9.4.29',
    title: 'Search finds every setting',
    items: [
      'Search now reaches every card that holds a setting, not just pages: Management port, Hold new devices until you approve them, Monthly data limit, Speed test history and servers, Connection groups, DNS settings, Resolve directly, Filtering profiles, Add a profile, Your own services, VPN test addresses, threat limits, single threat checks and the threat program log, among others. Each opens its page and lights up the card.',
      'Things that moved in earlier releases still turn up under their old names: searching for blocking lists, traffic labels or how often to check finds where they live now.',
      'Behind the scenes, the build now fails if a new card with a setting on it cannot be found by search, so new pages cannot leave it behind.',
    ],
  },
  {
    version: '0.9.4.28',
    title: 'A shorter What\'s new, and block lists that say they update themselves',
    items: [
      'What\'s new shows the newest release open and every older one as a single line you can open. Older releases are grouped (0.9.4.x, 0.9.3.x and so on), there are Expand all and Collapse all buttons, and a search box that shows only the releases mentioning your words.',
      'The notes now go all the way back: the releases that had no entry are filled in, back to the first builds. Where an old build changed little, its entry says so.',
      'Protection, Lists and labels says the block lists update themselves, when they next will, and has a Change when link and a Run now button. A list nothing uses yet says Not in use yet and is downloaded the first time a block needs it.',
    ],
  },
  {
    version: '0.9.4.27',
    title: 'Updates get their own page',
    items: [
      'Updates are now a page of their own in the System group, with four tabs: Updates, Schedule, What\'s new and Advanced. The schedule for update checks is in one place, and the release page is under Advanced.',
      'A notice at the top of the Overview says when an update is ready, whichever way updating is set. Update now opens the Updates page, Remind me later hides it until tomorrow morning, and Dismiss hides it for that version only.',
      'The Updates entry in the menu shows a blue dot when an update is ready, yellow when a restart is needed and red when the last update did not work; the Overview shows a yellow or red notice for those two. The line at the bottom of the menu says Update available.',
      'Blocking lists and Traffic labels are now on Protection, under Lists and labels. My network (the printable summary) is under Diagnostics.',
      'Logs, Activity has one time picker, the speed charts say 30 min or 2 h instead of raw seconds, and slow speeds are drawn in kb/s.',
      'Bridge mode says Saved, not applied when it is set up but not yet live. A blocking list that could not be downloaded says so instead of showing an error. Signed-in browsers are named (Chrome on Linux) instead of raw text. The system log says why it is empty and offers Show everything. The data limit alert points to Internet, Usage.',
    ],
  },
  {
    version: '0.9.4.26',
    title: 'More detail when you open a log row',
    items: [
      'Logs: open a DNS lookup to see the response code (with what it means), how long the answer took and who answered, an upstream DNS server or NopeWarden itself.',
      'Open a connection to see how it ended (Completed, Reset, Timed out, Still open or Blocked), the bytes sent and received, how long it lasted, and the rule that decided it with how many connections that rule has matched so far. The count follows the firewall live while Live is on.',
      'Download as spreadsheet (CSV) now exports exactly what the log shows, lookups and connections together, with a column for each of these details, empty where they do not apply. The rule match count is the total when you download.',
      'The outcome, bytes and time are read from the router every few seconds, only for IPv4, and only for connections logged from now on; older rows say not known yet.',
    ],
  },
  {
    version: '0.9.4.25',
    title: 'Watch a change go live',
    items: [
      'When a change goes live you now see the steps, ticked off as they finish: checking it is safe, saving a way back, loading the new rules, filling in the device and country lists, starting the 60-second safety timer, checking you can still reach NopeWarden, and keeping the change or undoing it. Each step says in a line what is happening. Network changes show their own steps.',
      'The list is on the card at the bottom of the window, where the countdown is, and on the Review page. Keep this change, Undo now and the countdown stay on the card.',
      'When it worked the list says Applied successfully and stays until you close it. When a step fails it turns red, says why and stays until you close it, and the previous settings are still in use.',
      'Firewall, Rules: the Paused line is greyed out and says Standing by, nobody paused when no device is paused, with a note that pausing is done on the Profiles page. While someone is paused it shows as active with their names.',
    ],
  },
  {
    version: '0.9.4.24',
    title: 'See why a change was undone',
    items: [
      'A change that is on trial is no longer a red dot in the menu. Red now means something is broken; a change waiting for its check shows blue, and changes saved but not live yet stay yellow.',
      'Keep this change and Undo now can be pressed while a commit is still waiting. Before, both were greyed out during the trial, so a change could not be kept by hand.',
      'When NopeWarden cannot keep a change by itself, a message now says why, instead of the countdown running out in silence.',
      'The System log now records each firewall change applied, each confirmation received or refused, and each change that was not confirmed in time and was undone, with the address and port it came from. Search the log for firewall.',
      'Fixed: Firewall, History showed an undone change as Waiting for ever. It now says Undone, and an alert is raised.',
    ],
  },
  {
    version: '0.9.4.23',
    title: 'Applying changes through the management port',
    items: [
      'Fixed: when the console was opened through the management port, Review refused Verify and commit and said the connection would no longer be allowed to manage this device. The check now knows the management port keeps managing, unless the limit on who may manage leaves out your address.',
    ],
  },
  {
    version: '0.9.4.22',
    title: 'Firewall rules as lines, with live counters',
    items: [
      'Firewall, Rules now opens as rule lines: one row for each rule with its number, name, From, To, Service, Action, Matches and When, the way most firewalls list them. Long lists show the first two entries and +N. Plain cards is still there, narrow windows open on it, and the view you choose is remembered.',
      'Click a line to open it: the rule in a sentence, its counts, and the buttons. The built-in rules open for reading only, and so do the rules other pages make. Paused devices shows who is blocked right now, with a button to Profiles.',
      'A rule with a few services (up to 8) counts each one on its own, so you can see which of them is being used.',
      'The Live switch is on by default: counters update every second or two and a row flashes when it matches, so you can tell whether a rule is really being hit. With Live off the counters still refresh about every 20 seconds.',
      'Export what is shown (CSV) saves the rows on screen, after your search and filters, one row for each service, with the counts and when each last matched. The built-in console rules now count their matches too.',
    ],
  },
  {
    version: '0.9.4.21',
    title: 'One colour code, the names you gave your ports, and a better New service form',
    items: [
      'Status colours are now only red, yellow, green and blue everywhere, including the dots in the menu. The coral that was hard to tell from red is gone, and the build refuses a screen that brings it back.',
      'A port you renamed shows that name everywhere, written Name (enp2s0): in rules and the sentences about built-in rules, Policies, Review, the logs, Routes and Networks.',
      'Threats says Suricata, with its version, on The program card.',
      'Update rules now, Check now and Check again show the same ticked progress as System updates, so you can see that something is happening.',
      'Fixed: renaming a service now also updates the routes that use it. A service a route uses cannot be deleted, and the message names the route. A route whose service list has gone sends nothing, and shows Needs attention instead of sending everything.',
      'New service: choose TCP, UDP, TCP and UDP or ICMP, type a port or range, and press Add. Each entry is a line you can remove, mistakes are explained under the box, and known names and pasted lists still work.',
    ],
  },
  {
    version: '0.9.4.20',
    title: 'Speed control, a redesigned Usage page and controls that match',
    items: [
      'Internet has a new Speed control tab. Limit speed holds a network, profile or device to a download and upload speed in Mb/s, shared or for each device. Give priority puts traffic first (High), last (Low) or back to Normal when the connection is full. Either can cover everything or only chosen apps, categories and websites, always or at chosen hours. One switch, Speed control is on, pauses all entries at once. The same entries appear on the Policies page, and Create policy can start them.',
      'Priority works through the smart queue, so Keep delay low must be on for the connection. The queue now tells traffic classes apart when a priority entry exists, and says so in the console if this device can only do it for uploads, or not at all. A fault never slows anything.',
      'Usage is redesigned. Data use shows what each internet connection used, or all of them, for this billing period, this or last month, 30 or 7 days, or dates you choose, with the busiest devices per connection. Data limit is set per connection, with its own billing day and warning levels. A device is counted against the connection its traffic really used.',
      'Every date, time and drop-down in the console now looks and behaves the same: typed or picked times, a calendar for dates and ranges, and drop-downs you can use with the keyboard and type to find an item.',
      'Fixed: after Apply, the Review page could keep showing the change as on trial, or still waiting, after the countdown reached zero, and the automatic keep could start late. The page now follows NopeWarden every second while a change is on trial and asks again when the time is up.',
      'Fixed: the Overview page asked for a live feed that did not exist and showed an error in the browser log.',
    ],
  },
  {
    version: '0.9.4.19',
    title: 'A management port of its own',
    items: [
      'Firewall, Protection has a new Management port card. Set one spare port aside so the console and remote login answer there and nothing is routed through it. It takes an address from DHCP or a fixed one, and a fixed address that overlaps a network this device already serves is refused.',
      'A change waits for you to open the console on the new address. If nobody does within a minute it is undone on its own, and Undo now does it sooner.',
      'Close the console on the LAN while this port is healthy is off until you turn it on, and can only be turned on from the management address. The LAN console closes after the port has been healthy for half a minute and opens again if it stops answering for a minute.',
      'The port is listed under the protected rules, is kept when you restore a backup or reset the network, and is not used in bridge mode.',
    ],
  },
  {
    version: '0.9.4.18',
    title: 'Keep delay low follows what your line really delivers',
    items: [
      'Keep delay low used to hold a connection to 95 % of the speed the plan promises, which on a variable line (such as home internet) is above what it delivers, so it never did anything. It now shows three speeds per connection: Promised, Measured typical (a low figure, the 25th percentile, of the last 7 days of full tests on a quiet line) and the speed in use. Follow my measurements is the default once it is on; Use fixed numbers keeps the old way with speeds you type.',
      'It moves toward the measured speed a little each day (at most 10 % up and 20 % down), and says Learning, holding to 85 % of your best test, until there are about 8 good tests over at least 2 days.',
      'Measure the line automatically (off until you turn it on, and offered when you switch Keep delay low on) tests about every 4 hours, only after the line has been quiet for a minute. The queue is taken off for the length of each automatic test so it measures the line, not the queue. Failed tests, short tests, tests on a busy line, tests that went through the queue and tests during an outage are never counted.',
      'Check the difference measures the delay under load without and with the queue, and says in words whether it helped.',
    ],
  },
  {
    version: '0.9.4.17',
    title: 'Threats gets its own page, and blocks hold many things',
    items: [
      'Threats is now its own item in the menu, with the tabs Overview, Alerts, Settings, Rules and Advanced. The Overview opens with a one-line status and the numbers; the Off / Watch switch, the explanation and the install and remove buttons moved to Settings. The charts now have axes, a peak figure and a legend, like the DNS page. Old links to Protection, Threats still work.',
      'A block can now have a name and hold many apps, categories and websites at once, and apply to everyone or to any mix of networks, profiles and devices, with one How, one When and one on/off switch. Without a name it is named for you, such as "Block Facebook and 3 more". Your existing blocks became blocks of one automatically.',
      'Exceptions are their own list. The Blocks page has starting points (Social media, Streaming, Gaming, AI chat) and shows how many lookups each block refused in the last day.',
      'Removing a network, profile or device now takes it out of the blocks that used it, and the question tells you which blocks are affected. Blocks are part of backups and restores.',
    ],
  },
  {
    version: '0.9.4.16',
    title: 'Threat watching recovers after a failed start',
    items: [
      'Fixed threat watching staying stuck on \"keeps failing\" even after the settings fix in 0.9.4.15. When the engine failed to start it left a process-ID file behind, and it then refused every later start with \"pid file exists but appears stale\". NopeWarden no longer asks the engine for that file, clears the old one, and restarts the engine.',
      'The failure message now shows the engine\'s own words even when they do not contain a word like \"failed\".',
    ],
  },
  {
    version: '0.9.4.15',
    title: 'Threat watching starts properly',
    items: [
      'Fixed threat watching stopping again and again on a real install. NopeWarden\'s settings for the engine replaced its built-in list of address and port groups, so none of the real rules could load and it exited. It now keeps them, and the engine starts with the full rule set. An update fixes it by itself: NopeWarden rewrites the settings and restarts the engine.',
      'When the engine does fail, the message now shows its own reason (for example which rule could not load) instead of a general line from the system.',
    ],
  },
  {
    version: '0.9.4.14',
    title: 'Calmer DNS health, a Threats overview, and clearer installs',
    items: [
      'The red \"No DNS server is answering\" message now appears only when every DNS server is really down and none has answered for 30 seconds. A slow server is no longer treated as a dead one, a server needs several failed lookups over at least 10 seconds before it is marked down, and Resolve directly is never called slow just because a new name takes a moment to find. Servers are tested every 30 seconds.',
      'Installing or removing threat watching shows a ticked list of steps (checking the package list, downloading, installing, keeping it off until you turn it on, checking it is in place), and the install box now shows the real download size instead of 0 MB.',
      'The Off / Watch and tell switch moves the moment you click it and says what it is doing while the program starts or stops.',
      'The Overview box for the internet shows the name you gave the connection, for example T-Mobile (enp0s20f0).',
      'The Overview map opens on Both and the last 15 minutes.',
      'Threats opens on a new Overview, laid out like the DNS one: status, traffic watched, load on the machine, rules and alerts, charts, what was seen, which devices were involved, and what the program has been doing.',
      'The Protection tab "Apps & topics" is now called Blocks, and the screens say category instead of topic.',
    ],
  },
  {
    version: '0.9.4.12',
    title: 'Resolve directly tells you what it is doing',
    items: [
      'Choosing Resolve directly (or switching back) now shows what NopeWarden is doing while you wait: setting up Unbound, waiting for its first answer, then switching your devices over. The switch is locked until it finishes, and if it cannot be done the message says why and that your lookups are unchanged.',
      'This update also carries the corrected map (Both) colours and the help wording fix that 0.9.4.11 was rebuilt with.',
    ],
  },
  {
    version: '0.9.4.11',
    title: 'Resolve directly works on a new install, and a tidier console',
    items: [
      'Resolve directly now works on a fresh install. Unbound\'s DNSSEC key file was missing, so it refused to start; NopeWarden now puts it in place, and says so in plain words if it cannot.',
      'The Overview box was reworked. The status line says how many things need your attention and links to where. The box has two lists (needs your attention, and suggestions), a hide arrow, Dismiss for suggestions and Remind me later for amber items. Your choices are saved under your account, so they follow you to every browser. The dots in the left menu always stay.',
      'The Overview map has Both, with green lines for what your devices connect to and amber lines for attempts from the internet.',
      'A larger badge and name on sign-in, setup and the browser installer, and a larger header in the left menu. The box at the bottom of the menu is tidier, with a Sign out button.',
      'The text installer: grey notes use the normal text colour so they read on any terminal, and the DHCP check listens longer, asks again, and reads the address the live system already has. If a port has an address but no server answered, it says so and leaves DHCP off instead of claiming there is none.',
      'The installer image no longer flashes an Automatic boot countdown on older (BIOS) machines.',
      'Undo on a deleted DNS list cancels the waiting removal instead of adding a second waiting change.',
    ],
  },
  {
    version: '0.9.4.10',
    title: 'An installer that checks for other DHCP servers',
    items: [
      'The installer always asks which port is the internet (WAN) and which is your own network (LAN). Beside each connected port it says whether a DHCP server answers there.',
      'For your own network it asks for NopeWarden\'s address and whether NopeWarden should hand out addresses (DHCP). If another DHCP server already answers on that network, the default is off and the screen says why. Setup then starts with address handing-out off, with a note, and NopeWarden hands out no addresses while you finish setup.',
      'If both ports look like one network (a virtual machine with both adapters on the same bridge as your home network), the installer warns you. It still lets you continue, and it never suggests a LAN address inside the internet port\'s network.',
      'Installer screens are centred top to bottom as well as across, whatever the screen size. Over a serial console they show just the NopeWarden name, and the installer asks the terminal how big it is.',
      'The badge, favicon, console colours and boot pictures now come from one set of design tokens, so changing a colour changes them together.',
    ],
  },
  {
    version: '0.9.4',
    title: 'One update schedule, a resolver of its own, and staged DNS changes',
    items: [
      'The product is named NopeWarden. Hard on threats. Easy on humans. The console, installer image, program, services and folders all use the name. The shield icon stays until the logo is ready.',
      'One schedule for every recurring job: update checks, blocklist refreshes, country lists and threat rules each have a plain-English schedule (every N hours, daily at a time, weekly on a day, or off) in one place, and failed jobs retry after 5 minutes, 15, 30 and then every hour.',
      'DNS: a Resolve directly option turns on NopeWarden\'s own Unbound resolver, which asks the internet\'s root servers itself instead of a forwarder. It can check DNSSEC and explains failures in plain words. If direct lookups stop working, NopeWarden falls back to your encrypted forwarders and raises an alert. Unbound is off until you turn it on and only listens inside the box.',
      'DNS changes now wait on the Review page like firewall and network changes, so you can apply or discard them together. Review has a DNS area.',
      'DNS follows the route: a device sent through a VPN or a connection looks names up through that same path, and the Routes page shows the addresses learned for each website route.',
      'Threat alerts look up the name of the address behind them and retry when the first try finds nothing, with a Look up again button.',
      'Protection: View names shows what a topic blocks, per profile custom blocked names, and names you can allow from inside a category.',
      'Long pages show the first 15 rows and a Show more button.',
      'Security check: each fix button opens the exact window to change, not just the page.',
      'Overview: 5 and 15 minute map ranges, a hover popout beside the country, and a capped Your VPNs card. VPNs and networks have their own traffic graph and totals, and a quiet tunnel shows a grey Idle pill.',
      'VPN import accepts more real-world profile shapes (byte-order marks, Windows line endings, more harmless directives) and says clearly why a profile is refused.',
      'Forget device now waits on the Review page like other changes (the device shows Forgetting… until applied, and Discard keeps it). Countries and the add-network form have Save for later too, and adding a network now shows up on Review in plain words. Changes to blocks (apps, topics and names) wait with the DNS changes. Deleting a block or a downloaded blocklist no longer asks "Are you sure?": it is removed at once with an Undo button.',
      'Fixed: saving an edited route said invalid request body; the Updates are ready banner stayed after installing; the packages updated line and Checked time were missing; the Pause menu on Routes was out of proportion; logs refresh twice as fast.',
    ],
  },
  {
    version: '0.9.3.2',
    title: 'VPN tunnels set their own packet size',
    items: [
      'A VPN to a provider could show Working while secure web pages stalled, because the tunnel was set to a larger packet size than the connection under it carries. NopeWarden now measures the size that gets through and sets it itself, for every VPN that goes out to a provider or another site, and measures again after every reconnect, when big packets stop getting through, and every 30 minutes.',
      'Each provider VPN card shows the Packet size and where it came from (measured, from the profile, or default), and a Test packet size button measures it now and shows what each address answered.',
      'A new Test addresses card lists the addresses used for the test (1.1.1.1, 8.8.8.8, 1.0.0.1, 8.8.4.4, 9.9.9.9) and the services asked what address the internet sees (Google, Amazon, Cloudflare). You can add, change, remove and reorder them, and restore the built-in lists.',
      'Internet sees you as now fills in within about 20 seconds of a reconnect (a failed lookup used to wait ten minutes), and says why when it cannot be found.',
    ],
  },
  {
    version: '0.9.3.1',
    title: 'Private Internet Access profiles can be imported',
    items: [
      'VPN: a profile with the disable-occ line (Private Internet Access files have it) was refused. It is now accepted. The line only turns off an OpenVPN warning about mismatched settings. Anything that could run a program or read another file is still refused.',
    ],
  },
  {
    version: '0.9.3',
    title: 'Discard one change, Save for later in more places, and US time zones',
    items: [
      'Review changes: every waiting change now has its own Discard. It puts things back to just before that change. Because later changes can depend on earlier ones, it also drops the changes saved after it, and says so before it does. Discard all changes is still there.',
      'Save for later is now on more forms: the open-port editor, services, device groups, DHCP networks and reservations, connection groups, VPN settings, letting networks see each other, and who may manage NopeWarden. Each one also has Save and apply.',
      'Setup wizard: the time zone list starts with the United States (Eastern, Central, Mountain, Arizona, Pacific, Alaska, Hawaii) in plain words, followed by every other zone.',
      'The installer image is now named with its version (for example nopewarden-0.9.3-amd64.iso). The 0.9.2 image was called nopewarden-dev-amd64.iso by mistake.',
    ],
  },
  {
    version: '0.9.2',
    title: 'Save and it is live, a Policies page, and tidier alerts',
    items: [
      'Saving is now one click for a signed-in administrator. Save and apply puts a change live after a moment, keeps it once NopeWarden sees you can still reach it, and undoes it on its own if you cannot. Save for later keeps it on a new Review page instead.',
      'Review changes lists everything waiting in plain words, shows any warning or problem NopeWarden found, and one Verify and commit button puts it all live. Discard all changes puts everything back as it was running. A badge at the top of every page shows how many changes wait.',
      'If NopeWarden finds something worth a second look, or other changes are already waiting, nothing goes live on its own. It waits on the Review page with the reason.',
      'The authenticator code, when you asked for one before changing the firewall, is asked once and remembered for 15 minutes.',
      'New Policies page, next to Routes: every firewall rule, route, block and open port in one list, in plain words, with Pause, Turn off, Edit and Remove. Create policy moved there from the left menu.',
      'A sun and moon button by your name at the bottom of the menu switches between the dark and light look. The saved look now applies on every page and every visit (it used to apply only after opening Settings).',
      'Phones: the top bar is short (logo, Search, Menu) and the menu opens as a list instead of running off the edge. Rows in lists stack their buttons instead of squeezing the text.',
      'Threat alerts: each kind of alert on each device is one card with two lines of text, the website or name for each address, one Details link, and the buttons in a column on the right.',
      'Overview, What happened: one line per kind of alert per device, with how many different addresses were involved.',
      'Links are now the same size as the text around them everywhere, and the menu dots are all one size.',
    ],
  },
  {
    version: '0.9.1',
    title: 'One way to make every policy',
    items: [
      'Create policy: one button at the top of every page asks what you want to make (a route, a firewall rule, a block or a port forward) and opens the right form. They share the same pickers for who and where, the same list of services and ports, and the same wording.',
      'Routes can now match any mix of websites, addresses, ranges, countries and ports (for example NNTPS or NTP) for a network, a device, a group or an address, and send it through a VPN, a connection group, or one or several of your internet connections in the order you choose, to fail over or to share. A connection kept only as a backup can be used alone. Up to 16 routes.',
      'The same controls everywhere: every route, firewall rule, block and port forward can be turned on or off, paused (for a set time or until you resume), put on a schedule, edited and removed, and says in words what it does.',
      'Admin activity now lists every policy change, including pause, resume, schedule edits and reordering.',
      'Devices: Keep address and Release address on each row give a device a fixed DHCP address in one click.',
      'Overview: the networks table says how to read its charts and shows each network\u2019s peak. More cards have a helper line.',
      'Threat alerts are far less cluttered: each kind of alert on each device is now one card with a count and time range, one set of buttons, and its addresses folded under Show the addresses. Repeated identical rows are merged.',
      'On a phone, the Create policy choices and the route type selector now wrap instead of cutting words off.',
      'Backups, restore and reset include the new route, pause and schedule settings; old routes come back unchanged.',
      'Behind the scenes: tests now fill routes, connection groups, countries and firewall sets to their limits and one past, and every read-only page of the console is called on a fresh box.',
    ],
  },
  {
    version: '0.9.0',
    title: 'Find your place, and no silent failures',
    items: [
      'Your place on the map: a Find a place box takes a zip or postal code, a city or a street address and offers up to five matches. Pick one and the pin moves there. Only the words you type are sent, to OpenStreetMap, and only when you press Find. The place you save never leaves this machine.',
      'Failed saves are no longer silent: if the disk will not take a setting or a log line, Diagnostics now says how many saves failed in the last hour, when, and why.',
      'Behind the scenes: new checks call every page of the console as a stranger, as a read-only user and on an empty box, and an empty request to every route, to make sure each one refuses cleanly instead of crashing.',
    ],
  },
  {
    version: '0.8.57',
    title: 'Searchable links, clearer failures and tidier styles',
    items: [
      'Logs: the words you search for are highlighted in each row, a note says how far back the search reaches, and the search is part of the address (#/logs/log?q=word), so you can share or bookmark it. The same works on Admin activity.',
      'A firewall change that fails to apply now stays visible: the Firewall item in the menu gets a dot, Diagnostics says there is a problem, and the reason is shown until a change applies. It is also written to the activity log.',
      'The Security check buttons for SSH, UPnP and console access now open the edit window of the exact network that needs fixing, instead of the list.',
      'Remote login: an old Last attempt failed note from before a restart no longer lingers, and a note that is shown says when it happened.',
      'Behind the scenes: 70 repeated inline styles became shared named classes, and a slow-machine timing in one high-availability test was relaxed.',
    ],
  },
  {
    version: '0.8.56',
    title: 'Storage, and three clear kinds of log',
    items: [
      'Storage (Settings, Alerts & logs): a table of everything NopeWarden keeps, with entries, estimated size, the oldest entry and the rule that removes it. Every table that grows now has a rule: threat alerts and internet outages go after 365 days (you can change it), firewall change copies keep the newest 200 (you can change that too), and the total size limit now also trims the smaller histories if it is still exceeded. The limit is now applied every hour, not only when you pressed Clean up.',
      'An unused table that was never filled in was removed.',
      'Logs has a new Admin activity tab (administrators only): sign-ins, failed sign-ins and the changes people made, with who, what, when and from where. Search takes several words and a time range, and the count says how many match.',
      'Diagnostics now starts with Is NopeWarden itself working? One sentence, problems first, each with a Look button, then facts: how long NopeWarden and the machine have been up, when the firewall was last applied, disk and log space, the clock, and warnings in the last hour.',
      'Diagnostics has a System log tab: warnings and errors by default, Everything on request, search across up to 5000 lines with the words highlighted, a time range, and Follow. Known messages get a plain explanation.',
      'Console connections records every live connection your browser opens to NopeWarden: when, from where, how long, and why it closed, so the idle connection-error bursts can be told apart as the box or the network. Unusual endings also go to the system log.',
      'Logs and Diagnostics now open with one line saying what each is for, and point to the other.',
    ],
  },
  {
    version: '0.8.55',
    title: 'Faster console and a better Overview',
    items: [
      'The console loads much less up front: its main file is about a third of the size, and each page loads when you first open it.',
      'All live updates now share one connection instead of one per card. That frees the browser for ordinary requests and is the likely fix for the bursts of connection errors seen while the console sits idle.',
      'The speed feed that updates every second now sends only what is new after the first load, and cards that ask for the same thing at the same moment share one request.',
      'Overview speed chart windows: 5 minutes, 15 minutes, 1 hour, 24 hours, 7 days and 30 days.',
      'Your networks on the Overview is now a table showing each network\'s download and upload speed, updated every second, with its last-hour chart.',
      'The world map shows what was blocked in red, more strongly the larger the blocked share of a country; the hover note shows blocked and allowed counts for both directions.',
      'Your place on the map: you can now type latitude and longitude. The placement is within about a degree.',
    ],
  },
  {
    version: '0.8.54',
    title: 'Tidier layout and clearer wording',
    items: [
      'The sidebar is now in groups: Network (Internet, Networks, DNS, DHCP, Routes), Security (Firewall, Protection, Services, VPN), People and devices, and System. Every page keeps its address, so saved links still work.',
      'Backups: the setting that said Keep the newest now says Keep this many backups, and a line under it says it counts copies, not days.',
      'Cards that had no explanation now have one (Reserved addresses, DNS settings, Internet connections, Services search, Where you are signed in, Appearance).',
      'Threat alerts are grouped by kind, with how many times and on how many devices, and long lists show the first few with a Show all button.',
      'Add a device now lets you pick one that has already connected instead of typing its address.',
      'Help now explains sending logs elsewhere, traffic records, SNMP, high availability, bridge mode and UPnP.',
      'Behind the scenes: unused styles, colors and four unused routes were removed, and the build now fails if unused ones come back.',
    ],
  },
  {
    version: '0.8.53',
    title: 'Wireless removed: NopeWarden is wired only',
    items: [
      'Wi-Fi support is gone. The Wi-Fi page and its link in the sidebar, Wi-Fi join cards, the Wi-Fi internet option in the setup wizard, and the Wi-Fi columns and filters on Devices are removed. If you need Wi-Fi, plug in a separate access point or Wi-Fi router; NopeWarden still protects everything that connects through it.',
      'The installer no longer carries Wi-Fi software or wireless firmware (hostapd, wpa_supplicant, iw, regulatory data, and the Intel, Atheros, Broadcom and MediaTek Wi-Fi firmware), and wireless cards are blocked from loading, so a Wi-Fi card in the machine is ignored. Wired network card firmware is unchanged.',
      'Updating from an earlier version drops the saved Wi-Fi settings and join cards. Old backups still restore; their Wi-Fi part is skipped. The Help now says plainly that wireless is not included.',
      'The earlier Wi-Fi code is kept in the project archive folder for reference.',
    ],
  },
  {
    version: '0.8.52',
    title: 'Every link checked: Security check, search and Help',
    items: [
      'Every search result was opened in a real browser and checked: it lands on the right page and tab and finds its card. Four were wrong and are fixed (the DNS server settings and Who can reach whom). Search now lists top-level pages under Pages.',
      'The Help with this page link on Protection and Diagnostics opened nothing useful, because those two chapters were never built into the help. They are now, and a build check stops this happening again. All 110 help search results and every link inside the help pages were checked.',
      'The Diagnostics page could fail to draw when no services were listed. It now shows an empty list instead.',
      'The Security check no longer warns "SSH is on for Home" while remote login is switched off. Allowing a network to use SSH opens nothing until remote login itself is on, so the warning now appears only when both are true.',
      'The fix buttons in the Security check now open the exact tab that has the setting. SSH, console and UPnP warnings open Firewall, Networks (press Edit beside the network); the encrypted DNS warning opens Firewall, Protection; open ports open Firewall, Open ports; two-factor, backups, updates and alerts open the right Settings tab. The connection tester\'s buttons do the same. A test now checks every one of these.',
    ],
  },
  {
    version: '0.8.51',
    title: 'A livelier Overview, threat alerts you can read, search that works everywhere',
    items: [
      'The Overview is redone: a status line with a steady coloured dot, one box for what needs you, a large internet card, a world map with lines from your place to the busiest countries, and a What happened list that folds repeats together. The Suggestions card is gone; what needs you now shows as a small dot beside the page in the left menu.',
      'Settings, General has Your place on the map: click the map or pick a country so the lines start from your home. Common setups and the first-run checklist now live in Settings, General.',
      'Threat alerts are rewritten in plain words, name the device you gave a name to, say which way it started, and fold repeats into one row with a count. Harmless engine chatter is tucked into a folded section.',
      'Threat settings: a Custom choice appears when you change groups of checks, Restore defaults goes back to a setting, groups have plain descriptions and apply only when you press Apply, and Advanced has Reset all threat settings.',
      'The terminal asks for your password when you switch it on, and again only if 15 minutes have passed since the last check.',
      'A device asking this machine for encrypted DNS on port 853 is refused at once and shown in the Logs as Blocked, expected, so its software falls back to normal DNS quickly.',
      'Search now opens the exact tab and flashes the card it found, groups results into Pages, Settings, Devices, Networks and Help, finds help chapters, and opens a device straight on the Devices page. Every tab can be opened from its address. A build check stops a search result from pointing at something that no longer exists.',
    ],
  },
  {
    version: '0.8.50',
    title: 'Build fixes for 0.8.48',
    items: [
      'Fixes the automatic tests that stopped 0.8.48 and 0.8.49 from building. The terminal now also starts on machines where the home folder cannot be entered, and naming a port no longer depends on the real network cards of the computer running the tests. Everything in 0.8.48 is included.',
    ],
  },
  {
    version: '0.8.49',
    title: 'Build fix for 0.8.48 (build fix)',
    items: [
      "The terminal now starts reliably when the machine's working folder is not available to it.",
      'The port-name lookup uses the same list of ports as the rest of the console.',
    ],
  },
  {
    version: '0.8.48',
    title: 'Diagnostics page, terminal, Suricata reasons, SSH fix',
    items: [
      'A new Diagnostics page in the left menu: every part of NopeWarden with its state, why it is failing in plain words, its log, Restart, and Save a support bundle (passwords and keys hidden). The network tests are on it too.',
      'An optional Terminal on the Diagnostics page: a command line on the firewall from the console. It is off until you switch it on, asks for your password or code every time, closes by itself after 10 idle minutes, and each open and close is recorded in the Logs.',
      'Threat watching now says when the program keeps failing and restarting, shows the last thing it said, and has a Program log under Advanced. Its default memory limit is 2 GB.',
      'Remote login (SSH) could not be turned on because the machine had no SSH identity. NopeWarden now makes one when you turn it on, and once at first start.',
      'A new Protection page in the left menu. Overview gives a one-line verdict and the Security check; Apps & topics (moved from DNS) blocks apps, topics and websites; Threats is threat watching. Block lists for ads, trackers and adult sites stay under DNS.',
      'Threat watching is no longer installed behind your back. Press Install threat watching: NopeWarden shows the packages, the download size, the disk space needed and any worry about this machine, and installs only when you agree. Choose Light, Balanced or Strict, set a processor and memory limit, update the rules (and roll back to the previous ones), search and switch off single checks, and save or load your tuning. It only watches and tells you; blocking threats is not available yet. If it stops, nothing changes for your devices, and if it uses all of its processor share for ten minutes NopeWarden switches it off and says why.',
      'Add a network now offers five kinds: Trusted, Private, Guest, Isolated and Custom. Guest devices cannot see each other unless you turn that on. Choose the whole port or a VLAN on any port, and a VLAN with no address and no DHCP for a link to a switch or access point.',
      'If threat watching is on but the program is not running, the page now says why (for example it ran out of memory). Its default memory limit is now 2 GB, because the full rule set needs more than 1 GB.',
      'The Install window now shows the real download and disk size. The groups of checks sit in columns.',
      'Opening a port that the firewall itself uses (such as the console) now warns you instead of refusing.',
      'Choose how often NopeWarden looks for updates: 6 hours, 12 hours (the usual), a day, a week, or your own number of hours.',
      'More topics to block (scams, piracy, crypto mining, drugs, games, video, music, messaging, shopping, AI). Settings, Advanced shows which version of the lists is in use. Blocking also has a thorough choice, which is saved but does not act yet.',
      'If a block or threat watching ever goes wrong, your internet is not affected. This is now stated beside the setting, in the Logs when it happens, and in the Protection and Reference chapters.',
    ],
  },
  {
    version: '0.8.47',
    title: 'Threat watching says why it is not running',
    items: [
      'When threat watching is on but its program is not running, the page now says why: out of memory, still starting, or the last error.',
      'The memory limit now starts at 2 GB, because 1 GB was too small for the full rule set.',
    ],
  },
  {
    version: '0.8.46',
    title: 'Install window shows a real size',
    items: [
      'The install window showed 0 MB. The size is now worked out from the package list, and no size is shown when it cannot be worked out.',
      'Rule groups are shown in columns.',
    ],
  },
  {
    version: '0.8.45',
    title: 'Threat watching as an optional install, and more',
    items: [
      'Threat watching is an optional install. An Install button shows the packages, their sizes and any warnings for your machine. It runs watch-only, with processor and memory limits, and it never blocks anything.',
      'Presets Light, Balanced and Strict; rule updates that can be rolled back; rule search and groups; export and import; a watchdog that switches it off after ten minutes at its limit and says why.',
      'A new Protection page holds the security check and blocking by app and topic.',
      'Settings, Advanced shows which block list versions are in use, and the pages say that blocking fails open: if anything goes wrong, nothing is blocked because of it.',
      'Port forwards on a port the firewall itself uses now warn instead of refusing.',
      'Add a network offers five kinds (Trusted, Private, Guest, Isolated, Custom), and a VLAN can be made on any port.',
      'Update checks: choose how often to look (every 6 hours, every 12, daily, weekly or your own number of hours).',
      'Number boxes can be emptied to type a new value, and Help with this page is blue.',
    ],
  },
  {
    version: '0.8.44',
    title: 'First build of the 0.8.45 package (build fix)',
    items: [
      'Same content as 0.8.45. Its build failed on a test, so 0.8.45 replaced it.',
    ],
  },
  {
    version: '0.8.43',
    title: 'Open ports made simple, block apps and topics, threat watching',
    items: [
      'Open a port in three taps: pick the app, pick the device. NopeWarden says which port it used and lets you change it. It never picks a port for you; if one is taken it asks which one to use. Each device row also has an Open a port button. Open ports now show in the Rules list (under Show system rules) and in Services.',
      'You can give an app a different outside port and a different port on the device, which suits several copies of the same app. Renaming a service renames everything that uses it.',
      'Block an app, a topic (adult, gambling, social media, ads, malware) or a website for everyone, a network, a profile or one device, always or at set hours, with an exception for a device and a pause button. It blocks by name. Thorough checking of the traffic itself is shown but is not switched on yet. If anything goes wrong nothing is blocked.',
      'Each blocklist has View names, with a search and an Allow button.',
      'Threat protection (Firewall, Protection): reads what a detection engine notices and shows it in plain words in the Logs, with Allow for this device, Allow for all, Never check this device, and an Advanced tab. It watches and tells; it does not block. The engine itself is not installed by this version, so until it is the page says so.',
      'The Logs hide NopeWarden\'s own health checks. A checkbox shows them again.',
    ],
  },
  {
    version: '0.8.42',
    title: 'DNS lookups show their connection',
    items: [
      'In the Logs, a DNS lookup now shows which internet connection it left through (for example T-Mobile), the same way other connections do. A lookup sent through a VPN still shows the VPN. Lookups answered from memory leave nothing, so they stay blank, and lookups logged before this version stay blank too.',
    ],
  },
  {
    version: '0.8.41',
    title: 'Internet page in tabs',
    items: [
      'The Internet page is split into tabs: Connections (your connections and how they share the work), Speed, Troubleshoot (network tools and "Why can\'t it reach that?") and Usage (data use and the monthly provider report). Warnings stay above the tabs, and the tab you chose is remembered.',
      'Includes the 0.8.40 build fix for the help chapters.',
    ],
  },
  {
    version: '0.8.40',
    title: 'Build fix',
    items: [
      'Fixes the automatic build for 0.8.39, which stopped because a help chapter shared a name with an older document on case-insensitive disks. The help now lives in its own folder. Nothing changes in how NopeWarden works.'
    ],
  },
  {
    version: '0.8.39',
    title: 'Built-in help, and undo instead of "Are you sure?"',
    items: [
      'Every page now has a "Help with this page" link. The help is built into NopeWarden, so it works with no internet: one chapter per page with a picture, a Getting started guide, a guide for when you are locked out, and a reference. It is also at /help/ on your box.',
      'Deleting a firewall group or a route no longer asks "Are you sure?". It is removed at once and a message offers Undo for a few seconds, which puts it back exactly as it was.',
      'The first-run setup now offers Bridge as a third choice next to the router choices, and walks you into the bridge steps.',
      'A new help chapter, "How easy is it?", lists the everyday jobs and how many steps each takes. Opening a port by hand (6 steps) is the longest and is next to shorten.',
    ],
  },
  {
    version: '0.8.38',
    title: 'Build fix',
    items: [
      'Fixes an automatic test that failed only in the first hour of a new month (the monthly provider report test looked at a time that had not happened yet). Nothing changes in how NopeWarden works.',
    ],
  },
  {
    version: '0.8.37',
    title: 'Settings in tabs',
    items: [
      'Settings is split into five tabs like the Firewall page: General (Device mode, Updates, Power, Console address, Appearance), Account and sign-in (Two-factor, Password, where you are signed in, Remote login), Alerts and logs (Alerts, syslog, traffic records, SNMP), Backup and recovery (Backups, Changes, printable summary, Reset) and Advanced (High availability, Bridge mode, Traffic labels, Guest sign-in page).',
      'The page reopens on the tab you used last. Search takes you straight to the right tab, and "Set up a pair" on the Device mode card opens High availability.',
      'People who are not administrators see only their own sign-in settings and Appearance, with no tabs.',
    ],
  },
  {
    version: '0.8.36',
    title: 'Build fix',
    items: [
      'Fixes the automatic style check added in 0.8.35, which ran before the shared styles were generated on a clean build and wrongly stopped it. Nothing changes in how the console looks or works.',
    ],
  },
  {
    version: '0.8.35',
    title: 'Tidy-up: spacing, colours and automatic checks',
    items: [
      'Cards inside an opened "Advanced" section (Settings and Firewall) no longer touch each other; they have the same gap as cards everywhere else.',
      'Several small parts of the console used style names that did not exist, so they quietly used a guessed colour instead of your light or dark theme (the pickers, icon buttons, the world map, the file drop area and the QR code backdrop). They now follow the theme. Shadows and the dimmed background behind dialogs became proper shared styles.',
      'Spacing written directly into screens now uses the shared spacing scale. Nothing moves; the sizes are the same.',
      'Behind the scenes, three automatic checks now run on every build and stop it if something is wrong: a colour or size written outside the shared styles, a style name that is not defined, and a screen that calls a part of NopeWarden that does not exist.',
    ],
  },
  {
    version: '0.8.34',
    title: 'Logs: shorter rows, details on click',
    items: [
      'Every row in the Logs is now at most two lines: the name of the app or website on top, and the port and service (or the kind of entry) underneath. Long names are cut off with "..." on that one line only; the full name is in the details.',
      'Near-identical connections or lookups that follow each other, from the same device to the same place with the same result and exit, become one row with a count (for example "accounts.meta.com x6"). The individual times are in the details.',
      'Click a row (or press Enter on it) to see the rest: why it was allowed or blocked, the rule, the host and address, the country, the networks, and the Block this or Allow this button. Blocking something is now two steps: click the row, then Block.',
      'The Networks and Why columns are off by default because "Out through" and the details say the same. They are still under Columns and rows. Times no longer wrap onto two lines.',
      'On a phone each entry is a small card with the same two lines.',
    ],
  },
  {
    version: '0.8.33',
    title: 'Device mode: Router or Bridge, with cabling help',
    items: [
      'Settings now starts with a Device mode card. It says in one sentence how this box works and which port is which (using the names you gave your ports), with a Change button.',
      'Change opens a three-step walkthrough. Step 1: choose Router or Bridge. Step 2: plug in the cables and NopeWarden notices each port as it goes in (or pick the port from a list if the cable is already in). For a bridge you plug in the cable from your other router first, then your devices, and you can add a spare port for managing the box. Step 3: a plain cabling summary, then Apply.',
      'Safety: nothing is saved until the last step and Cancel changes nothing. The port you are connected through is named ("leave this cable plugged in") and can never be chosen as the internet port or the cable to your other router. Applying a bridge, or going back to routing, uses the same 60-second keep-or-undo as before. Moving the internet connection to another port is saved for you to apply from the usual bar, and is refused if that port carries one of your networks.',
      'Bridge mode keeps addresses (DHCP) with your other router and says so. Settings you had before bridge mode are kept and come back when you return to Router.',
      'While a box is in a high-availability pair its mode cannot be changed, with a message explaining why. The pair setup is one click away from the card.',
      'The countdown after a bridge change now appears in the Device mode card; the Bridge mode section under Advanced still holds every detailed setting.',
    ],
  },
  {
    version: '0.8.32',
    title: 'Name lookups go through the VPN too; the Check keeps itself current',
    items: [
      'Devices you send through a VPN now have their website-name lookups sent through it as well, using the DNS server you already chose, with its filtering. Before, the names were looked up over your normal connection even though the sites themselves went through the VPN. These devices also get a DNS memory of their own, so an answer fetched through the VPN is never mixed with one from the normal connection.',
      'If the VPN goes down and its kill switch is on, those devices\' lookups are held back with the rest of their traffic and never go out the normal way. With the kill switch off, lookups carry on the normal way so DNS keeps working, and the VPN card says so.',
      'The Logs show the VPN under "Out through" for lookups that went through it.',
      'The Check beside a device on the VPN card now updates itself every few seconds, shows when it last ran, looks at the last 15 minutes instead of the last hour, counts name lookups as well as connections, and uses the device\'s current address. If the device moved to a new address, it says so and tells you to press Review and apply.',
    ],
  },
  {
    version: '0.8.31',
    title: 'Port names, lists in the firewall box, tidier screens',
    items: [
      'Network ports can have a name you choose. On Networks, press Rename on a port (for example "T-Mobile gateway"). The original port name stays underneath, and the new name shows on the Networks, Internet, Devices, DHCP, Device map and Test my internet pages. Clearing the name puts the original back. Only the label is stored, so nothing about the port itself changes.',
      'The "What for" box in a firewall rule takes several entries at once. Type or paste tcp/80, tcp/443, udp/1000-2000 (commas or spaces) and each becomes its own entry. Anything that is not a real service or port stays in the box with a note saying which part is wrong. Help text under the box shows the format.',
      'The "Updated just now" label on Overview is gone. It now appears only when updates stop, as "Reconnecting".',
      'Removed the "Services and ports" card from the firewall rules page (your own services are on the Services page). On the UPnP card the headings are now "Time" and "Request from a device".',
    ],
  },
  {
    version: '0.8.30',
    title: 'See which connection a device really uses',
    items: [
      'The Logs page has a new "Out through" column that names the connection each new connection left by, such as ExpressVPN NL or T-Mobile. Turn it on under Columns & rows if you do not see it yet.',
      'The Devices page shows "Sent through" for any device you have sent through a VPN, with a warning if that VPN is not working. The column appears on its own when at least one device uses a VPN.',
      'On a VPN card, each device under "Used by" has a Check link. It looks at that device\'s new connections from the last hour and tells you plainly whether all of them went through the VPN, or lists the ones that went out the normal way.',
    ],
  },
  {
    version: '0.8.29',
    title: 'Quieter VPN card while connecting',
    items: [
      'While OpenVPN is starting or reconnecting, the VPN card now just says "Connecting", and "Connected. Testing the connection" for the moment after it comes up. The old "test failed" message and the long list of OpenVPN lines no longer flash up during a normal connect.',
      'The OpenVPN messages only appear when the tunnel is really failing, and they sit behind a closed "Show details" line. The reason in plain words stays at the top.',
    ],
  },
  {
    version: '0.8.28',
    title: 'VPN tunnel keeps its address',
    items: [
      'Fixed a likely cause of a provider VPN (such as ExpressVPN) that connected and then carried nothing: NopeWarden now tells the system network service to leave the address and route OpenVPN sets on its tunnel device alone. After updating, the Internet page shows changes waiting to be applied; press Review and apply once so the tunnel file is rewritten.',
      'When OpenVPN says the tunnel is up but the device has no address inside it, the VPN card now says exactly that, instead of saying the connection never finished.',
    ],
  },
  {
    version: '0.8.27',
    title: 'Test my internet with several connections; shorter pages',
    items: [
      'Test my internet now checks each connection on its own when you have more than one: cable, modem, provider, a website-name lookup sent out through that connection, and its last speed test. Above the rows it says how the connections share the work (failover or load balancing) and which one is in use. A backup that waits on purpose is shown as waiting, not as a fault, and "What to try" appears only under the connection that has the problem.',
      'The VPN page no longer shows a second "Add a VPN" button in its empty card; the one at the top right is the way in, like the Routes page.',
      'Long lists start short. The log, the devices list, firewall rules and the built-in services show 15 (or 10) at first, with a button to show more. The log and device row choices now include 10 and 15.',
    ],
  },
  {
    version: '0.8.26',
    title: 'VPN tunnels say what is wrong; Save says what it did',
    items: [
      'Provider VPN files (ExpressVPN and others) now keep the certificate check and the packet-format line exactly as the provider wrote them. NopeWarden used to change one and drop the other, which could stop the connection from ever starting.',
      'A VPN tunnel that is not working now says why in plain words (login refused, no answer from the server, certificate rejected, no address given), and shows the last lines OpenVPN wrote. A line is added to the event log when a tunnel drops or fails.',
      'Save now tells you what happened: "Saved. Press Review and apply at the bottom of the window to start using it", "No changes. These are already saved", or "No changes. This is already in use".',
    ],
  },
  {
    version: '0.8.25',
    title: 'Settings page fixed',
    items: [
      'Fixed: the Settings page would not load. The Updates card drew itself differently once its data arrived, which React refuses, and that took the whole page down. The build now checks every screen for this mistake so it cannot come back.',
    ],
  },
  {
    version: '0.8.24',
    title: 'Live updates no longer cut off',
    items: [
      'Fixed: the live-update connections that keep screens current were being cut by the console about every 15 seconds, so the browser showed a stream of protocol errors and pages kept reconnecting. They now stay open.',
    ],
  },
  {
    version: '0.8.23',
    title: 'Build fix',
    items: [
      'Fixed: the build for 0.8.21 and 0.8.22 failed on a test that was too strict about timing. Nothing about how NopeWarden runs changed, and 0.8.21 and 0.8.22 include nothing else that is different.',
    ],
  },
  {
    version: '0.8.22',
    title: 'Clearer Who can reach whom',
    items: [
      'Who can reach whom is easier to read: Open is green, Blocked is red and Replies only is amber, each with a symbol and its word, in both the dark and light looks. The explanation under the table is now a short colour key.',
    ],
  },
  {
    version: '0.8.21',
    title: 'Fail back when you choose',
    items: [
      'When the main unit comes back after the other unit took over, nothing moves by itself. A message appears on every screen: fail back to the main unit, keep the other unit as the main unit, or decide later (it comes back after a day). The network keeps running on the current unit until you choose.',
      'Failing back first sends the latest settings to the main unit, so changes made while the spare ran are not lost, then steps aside. If the main unit does not take over, the unit that was running the network carries on by itself. Going back is greyed out, with the reason, while the main unit is still copying settings, is on another version, or is updating.',
      'Keeping the other unit as the main unit swaps the roles on both units without moving anything. The change is refused, and nothing changes, if the other unit cannot be reached.',
      'Fixed: settings changed on the spare while it ran the network now fit the main unit\'s port names when they are copied back.',
      'If one part of a screen cannot be drawn, it now shows what went wrong in that spot and the rest of the page keeps working, instead of leaving a blank page. Also fixed a graph with a single point on it.',
    ],
  },
  {
    version: '0.8.20',
    title: 'Safer pair updates, any-port device placement, warm spare',
    items: [
      'Updating a pair: from the active unit, Update now updates the spare first, checks that it works, hands the role to it, then updates the other unit, with one progress list. If the spare cannot update, the active unit is never touched. The roles end up swapped; hand back whenever you like.',
      'Move a device to another network now works from any port or Wi-Fi: NopeWarden moves that one device across to the VLAN network, so the device does not have to be plugged into the VLAN\'s port.',
      'Cable between the two units (optional): choose a spare port on each and the pair talks over it (settings copy, updates, connection copy), falling back to the shared network if it is unplugged. An unplugged cable never makes a unit take over (Settings, Advanced, pair).',
      'Keep the spare\'s internet connection ready (optional): the spare keeps its internet port connected but silent, copies the active unit\'s hardware address, and takes over faster. Not for PPPoE or Wi-Fi connections.',
      'Fixed: a build could fail on a slow machine because a test did not wait long enough for the console to start.',
    ],
  },
  {
    version: '0.8.19',
    title: 'Device placement, approvals, undo and more',
    items: [
      'Move a device to another network (Devices, Details): like UniFi\'s Virtual Network Override. Pick a VLAN network and NopeWarden puts that one device on it, wired or wireless. The device must be plugged into the same port the VLAN is on, and takes the change when it next asks for an address.',
      'New-device approval: new devices wait on a holding network until you allow or block them. Off by default; devices you already have are never held (Devices).',
      'Fewer prompts, and Undo: everyday changes no longer ask for a code. Only serious ones do (reset, restore, going back to an earlier setup, turning on remote login, plain backup download), with your authenticator code or, if you have none, your password. Deleting a firewall rule or an unused service shows Undo.',
      'Add more ports to this network (Networks, edit): turn a one-port network into a shared-port network without losing anything.',
      'A map on My network: a printable picture of how your networks connect.',
      'Keep delay low when the line is busy (Internet, under Speed test): holds a connection just under its plan speed so calls and games stay smooth. Needs the speeds your plan promises. Off by default.',
      'Guest sign-in page (Settings, Advanced): guests tap Connect, with optional terms, before they get internet. It can never cover your management network or internet port.',
      'Send traffic records (NetFlow or IPFIX) to a traffic-analysis tool, and let a monitoring tool read this device over SNMP, read only (Settings, Advanced). Both off by default; SNMP is reachable only from your management networks.',
    ],
  },
  {
    version: '0.8.18',
    title: 'Pairs, bridge mode and traffic labels',
    items: [
      'High availability: pair two NopeWarden units so the second takes over by itself when the first fails. Settings are copied across, the spare is read-only and stays quiet, and connections carry over. Settings, Advanced. Needs a second unit with at least as many ports.',
      'Bridge mode: put NopeWarden between another router and your network and filter without routing. The console stays reachable on its own address, setup has a 60-second undo, and Reset to default always brings routing back. Settings, Advanced.',
      'Traffic labels: an optional small program names the application behind each connection by looking at the first packets (YouTube, Zoom, BitTorrent), and flags cautions such as self-signed certificates. Off by default. It is on fresh install images only.',
      'The top of Overview is tidier: suggestions, the security check and common setups now sit together in one collapsed card.',
    ],
  },
  {
    version: '0.8.17',
    title: 'Cards, reports and remote access',
    items: [
      'Wi-Fi join cards: a QR code that joins your Wi-Fi when scanned, and a card to print with the name and password. Works for Wi-Fi from NopeWarden and for any other access point (Wi-Fi page).',
      'My network: one printable page of your networks, addresses, devices, open ports and how to get back in. It never contains passwords or keys (Settings).',
      'Provider report card: a month of outages and speed against your plan, ready to print and show your provider. Data use shows this billing period and your heaviest devices, with an optional monthly limit and warnings (Internet page).',
      'Reach my home from anywhere: a web name that follows your home address (DuckDNS, No-IP and similar), then the VPN, then your phone (VPN page). It warns when your connection is shared by your provider and cannot work.',
      'Encrypted DNS is one switch: Off, Automatic, Pick a provider or Custom, with Undo (DNS page).',
      'Filtering per network: give a whole network a profile, such as Enhanced filtering and safe search for Guests (Profiles page).',
      'Send logs elsewhere: copy events, and optionally firewall decisions, to a syslog server (Settings, Advanced). Off by default.',
      'Fixed: adding a DNS server with Plain (TCP) always failed. That option is gone, and the usual port is added for you.',
    ],
  },
  {
    version: '0.8.16',
    title: 'Profiles, pause, and finding out why',
    items: [
      'Profiles: Kids, Guests, Smart home and Work, each with a filtering level (Off, Basic, Enhanced or your own categories), safe search for Google, Bing, DuckDuckGo and YouTube, and hours when the internet is off, such as a bedtime. Put a device in a profile on the Devices page.',
      'Pause: stop the internet for one device, or for everyone in a profile, for 30 minutes, an hour, two hours, or until you resume. It takes effect in seconds with nothing to apply and comes back by itself.',
      "Why can't it reach that? Pick a device and a website. NopeWarden checks pauses, DNS filtering and the firewall in order, says which one is in the way, and offers a fix such as Allow this site. It is on the Internet page and inside each device.",
      'Security check on the Overview: the things that most often leave a network exposed, each with a button that takes you to where it is fixed, and one plain sentence at the top.',
      'Undo: before every firewall or network change goes live, NopeWarden keeps a restore point. Settings, Changes lists them with a Revert button. A revert is reviewed and applied the usual way, with the usual 60 seconds to take it back.',
      'Common setups: guest Wi-Fi, cameras on their own network, Plex from outside, and UniFi access points, each as steps in order.',
      'Internet provider presets fill in the usual settings for some providers. None is tested yet, and each says so.',
      'Optional: also block the best-known public encrypted-DNS websites (Firewall, Protection). It cannot be complete, and it says so.',
    ],
  },
  {
    version: '0.8.15',
    title: 'Fewer surprises: tests, alerts and simpler ports',
    items: [
      'Test my internet: one button checks the cable, the modem, your provider and website names in turn, and says what to try. Ping, trace and name lookup are on the same page.',
      'NopeWarden now tells you when your connection is shared by your provider (CGNAT) or sits behind another router, what stops working because of it, and the exact ports to open on the other router.',
      'One card for UPnP, under Firewall, Open ports. Choose who may use it and through which connection. It cannot be switched on until you have chosen.',
      'Open a port by picking the app and the device. Plex, Jellyfin, Minecraft and more are built in; add your own. The forward follows the device if its address changes, and can be limited to certain countries or addresses.',
      'Discovery: let printers, Chromecast, AirPlay and Home Assistant find each other across networks you pair (Firewall, Discovery).',
      'Alerts by email or ntfy: a new device, the internet going down and back, a watched device going offline, or NopeWarden repairing something itself. Quiet hours hold them until morning, and a test button proves it works (Settings).',
    ],
  },
  {
    version: '0.8.14',
    title: 'Countries, Routes and spare ports',
    items: [
      'Countries: block or allow whole countries in one place, for traffic going out, coming in, or both. NopeWarden warns you before a choice could lock you out of your own country.',
      'Routes: send only the websites, addresses or countries you choose through a VPN, or through one internet connection, and leave everything else alone. A "stop if down" switch keeps traffic from leaking if the VPN drops. Routes carry IPv4 only.',
      'Spare ports: on a network that uses a bridge, tick the ports that should act as a switch for it. NopeWarden tells you why a port cannot be ticked, and nothing changes until you apply.',
      'Adding a VPN no longer forces you to choose who uses it: pick "Nobody yet" and decide later.',
      'After you apply a change, NopeWarden checks that you can still reach it and keeps the change by itself. If you cannot, it still undoes itself within 60 seconds. You can switch this off to confirm by hand.',
    ],
  },
  {
    version: '0.8.13',
    title: 'Tidy-ups and small features',
    items: [
      'Search: press / or Ctrl+K (⌘K on a Mac) to jump to any page, setting, device or network.',
      'Blocklists now download on a fresh install, retry sooner when the internet is not ready yet, and say in plain words what went wrong. Each list shows how many names it blocks and how many it allows.',
      'Removing a network now removes everything that belonged to it: its address pool, its rules and its firewall network. You see what will go before you confirm.',
      'The "This machine" card shows real amounts for memory, disk and processor, and what is using the disk.',
      'A clear warning when a network is nearly out of addresses.',
      'You can choose the name of this firewall on the Your names page.',
    ],
  },
  {
    version: '0.8.12',
    title: 'Friendlier imports and names',
    items: [
      'More VPN provider files (such as ExpressVPN) import without changes, and if one cannot, every reason is listed at once.',
      'Your own names are checked when you save them, so a pasted web address cannot break a name.',
      'Messages appear top right and go away when clicked.',
    ],
  },
  {
    version: '0.8.11',
    title: 'A Wi-Fi watchdog that restarted a working card',
    items: [
      'Fixed the watchdog restarting a working Wi-Fi card about once a minute.',
      'New switch on the Wi-Fi page: Restart the card automatically if it stops working (on by default).',
    ],
  },
  {
    version: '0.8.10',
    title: 'Wi-Fi "Check this card" table tidied',
    items: [
      'Columns are aligned and the headings read \'What the card says it can do\' and \'Listening test\'.',
    ],
  },
  {
    version: '0.8.9',
    title: 'Speed test schedule saves again',
    items: [
      'Saving the speed test schedule said \'invalid request body\'. Fixed.',
    ],
  },
  {
    version: '0.8.8',
    title: 'Build fix for 0.8.7 (build fix)',
    items: [
      'The new SSH firewall test needed administrator rights to run. Nothing changed on screen.',
    ],
  },
  {
    version: '0.8.7',
    title: 'Remote login (SSH) and a steadier Wi-Fi card',
    items: [
      'Remote login (SSH) in Settings: off by default, one switch. Sign in with an administrator name and the console password. It is reachable only from networks allowed to manage the device, never from the internet side, with a limit on wrong passwords, no root login, and every sign-in and failure in the log.',
      'Wi-Fi stall: the status is honest (Broadcasting only when the access point answers), the card is restarted automatically when it stops, a Keep the card awake switch turns power saving off, and a Wi-Fi report button gathers the details for troubleshooting.',
    ],
  },
  {
    version: '0.8.6',
    title: 'Switch a Wi-Fi card off and on',
    items: [
      'Each Wi-Fi card has a Switch off and Switch on button. Its settings and password are kept.',
    ],
  },
  {
    version: '0.8.5',
    title: 'Backups, forced DNS and many smaller things',
    items: [
      'Backups: on a schedule, keep the newest few, every backup checked when it is made. Check shows what is inside against what you have now, restore makes a safety backup first, download with a password, and upload a backup from elsewhere.',
      "Force DNS by network: devices must use NopeWarden's DNS, with exceptions for chosen devices or groups.",
      'Logs, Recording and storage shows the last clean-up and has Clean up now.',
      'Speed test: a list of test servers, a speed readout every second, and data used per country on the map.',
      "Change a network's port or VLAN after it is made, an extra ARP check before an address is handed out, pause for OpenVPN devices, and changes to a device group now reach the VPN.",
      'A new DNS Overview layout, and dotted gaps in the small charts where nothing was recorded.',
    ],
  },
  {
    version: '0.8.4',
    title: 'Services and a better address picker',
    items: [
      'A Services page: named services (a protocol and ports) you can use in firewall rules.',
      'Firewall rules got a better picker for who, where and what.',
    ],
  },
  {
    version: '0.8.3',
    title: 'DNS server checks',
    items: [
      'NopeWarden now checks that each DNS server answers, and shows the result.',
    ],
  },
  {
    version: '0.8.2',
    title: 'Chart fixes',
    items: [
      'Spacing and drawing fixes in the Overview charts.',
    ],
  },
  {
    version: '0.8.1',
    title: 'Overview and country fixes',
    items: [
      'Fixes to the Overview map and charts, and to country-based rules and the country lists.',
    ],
  },
  {
    version: '0.8.0',
    title: 'The Overview dashboard, speed test and device map',
    items: [
      'The Overview was rebuilt: what needs you first, an internet hero with a line per connection and history from 10 minutes to 30 days, tiles for devices, DNS, DHCP and security, a world map of where connections go, busiest devices, machine health and recent events.',
      'History is kept in three tiers: every 30 seconds for 2 hours, every 5 minutes for 25 hours and hourly for 31 days.',
      'Internet: a speed test with history. Devices: a List and a Map view.',
      'Recovery works over a serial console on machines without a screen.',
    ],
  },
  {
    version: '0.7.5',
    title: 'A small fix to how firewall changes are applied',
    items: [
      'A small fix to how firewall changes are applied.',
    ],
  },
  {
    version: '0.7.4',
    title: 'Boot menu look',
    items: [
      'Changes to the look of the boot menu.',
    ],
  },
  {
    version: '0.7.3',
    title: 'Boot menu look',
    items: [
      'Changes to the look of the boot menu.',
    ],
  },
  {
    version: '0.7.2',
    title: 'First-start setup fix',
    items: [
      "A fix in the first-start setup and the installer's management network step.",
    ],
  },
  {
    version: '0.7.1',
    title: 'Boot menu look',
    items: [
      'Changes to the look of the boot menu.',
    ],
  },
  {
    version: '0.7.0',
    title: 'Installer and boot screens reworked',
    items: [
      'The installer works out a plan for the ports and the management network, and the boot screen theme changed. The setup wizard follows the same plan.',
    ],
  },
  {
    version: '0.6.3',
    title: 'Installer screen tweaks',
    items: [
      'Small changes to the installer screens.',
    ],
  },
  {
    version: '0.6.2',
    title: 'Installer screen tweaks',
    items: [
      'Small changes to the installer screens.',
    ],
  },
  {
    version: '0.6.1',
    title: 'Wi-Fi in the setup wizard',
    items: [
      'The wizard can use a Wi-Fi network as the internet, and can set the LAN up as a bridge so Wi-Fi can join it later. (Wi-Fi was removed from NopeWarden in 0.8.53.)',
    ],
  },
  {
    version: '0.6.0',
    title: 'Setup wizard and checklist',
    items: [
      'The first-run wizard has the internet port as its own step: pick the port the modem plugs into and how the provider connects you.',
      'Your network step: the port, the address, and a DHCP switch.',
      'A Finish setting up checklist on the Overview, in any order, that goes away when done.',
      'Add a network asks what it is for (My own devices, Guests, Cameras and smart-home) and sets the switches for you.',
    ],
  },
  {
    version: '0.5.9',
    title: 'Add a network fix',
    items: [
      'A fix in Add a network.',
    ],
  },
  {
    version: '0.5.8',
    title: 'Recovery over a serial console',
    items: [
      'The setup and recovery screens work over a serial console on headless machines.',
    ],
  },
  {
    version: '0.5.7',
    title: 'Installer screen fixes',
    items: [
      'Fixes to the installer screens.',
    ],
  },
  {
    version: '0.5.6',
    title: 'Installer and boot screen fixes',
    items: [
      'Fixes to the installer and boot screens.',
    ],
  },
  {
    version: '0.5.5',
    title: 'Installer screen fixes',
    items: [
      'Fixes to the installer screens.',
    ],
  },
  {
    version: '0.5.4',
    title: 'Build and image changes only (build fix)',
    items: [
      'Changes to how the install image is built. Nothing you would see in the console.',
    ],
  },
  {
    version: '0.5.3',
    title: 'Build and image changes only (build fix)',
    items: [
      'Changes to how the install image is built. Nothing you would see in the console.',
    ],
  },
  {
    version: '0.5.2',
    title: 'A Networks page',
    items: [
      'Networks has its own page, and the DHCP, Firewall and Internet pages were tidied to match.',
    ],
  },
  {
    version: '0.5.1',
    title: 'Devices page tweaks',
    items: [
      'Small changes to the Devices page.',
    ],
  },
  {
    version: '0.1 to 0.5.0',
    title: 'The first builds',
    items: [
      'A console for networks, DHCP, DNS, firewall rules, VPN and logs, with a text installer, a recovery screen (Alt+F2), a watchdog that restarts the console if it stops, and lock-out protection with a way back.',
      'One update button for NopeWarden and the system together, signed and checked, with a restart-needed notice.',
      'Change the console port, restart or shut down from the console, and reset to default.',
      'Add a network as one form, with an address check and a check for another DHCP server.',
      'VPN: import a provider file, servers for your own devices, site-to-site over WireGuard.',
      'A Devices page with filters, vendor names, icons and per-device speed and data used.',
      'Logs with click-to-filter, a time range, CSV download, a summary and a world map.',
      'App names for about 70 well-known apps, and the first groundwork for a pair of boxes (high availability).',
    ],
  },
];

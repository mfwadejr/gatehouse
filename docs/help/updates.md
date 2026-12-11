# Updates

## What it is for
Keeping NopeWarden, and the system underneath it, up to date. Updates have their own page so you can see at a glance whether one is waiting, and what happened to the last one. It has four tabs: Updates, Schedule, What's new and Advanced.

## What is on the page
- **Updates**: the version you are running, when NopeWarden last looked, and what is ready: a new NopeWarden version, system updates, or both. **Check now** looks straight away. **Update NopeWarden** installs the new NopeWarden version only. System updates (Debian) are listed separately, by name, under a yellow box that says they are waiting for your approval, and nothing changes underneath the router until you press **Install system updates**. NopeWarden notes how DNS, DHCP and the internet were before the run and again after it, and says so loudly in the page and the Logs if one of them worked before and does not now. A NopeWarden update still installs any package that version itself needs, and nothing else. While it installs, the page shows a ticked list of steps; the console restarts near the end and the page reconnects by itself. If a restart is needed afterwards, **Restart now** appears here.
- **Schedule**: **Updating** is **Off** (only when you press **Check now**), **Notify** (NopeWarden looks as often as you choose and tells you) or **Automatic** (it installs NopeWarden by itself at the hour you choose in **Start automatic updates at**). Under Automatic, **Also install system updates automatically** lets the system updates go in by themselves too; it is off until you turn it on. **How often to check** sets how often it looks. The schedules for block lists, threat rules and country data are not here: each one is on the page it belongs to (DNS, Blocking; Threats; Countries).
- **What's new**: what changed in each version. The newest release is open; every older one is a single line you click to open, and older releases are grouped by line (0.9.4.x, 0.9.3.x and so on). **Expand all** and **Collapse all** open or close everything, and the **Search the release notes** box shows only the releases that mention every word you type. The notes go back to the first builds.
- **Advanced**: **Release page**, the place releases are fetched from. Only releases signed with this build's key are ever installed.

## Where you are told about an update
- A blue notice at the top of the Overview says an update is ready, whichever way **Updating** is set. **Update now** opens this page, where you pick what to install. **Remind me later** hides the notice until tomorrow morning; **Dismiss** hides it for that version only. A newer version shows it again.
- A yellow notice means the system was updated and a restart is needed. A red one means the last update did not work and was undone. These stay until the restart happens or the next update works.
- The Updates entry in the left menu shows a blue dot when an update is ready, yellow when a restart is needed and red when the last update failed. The line at the bottom of the menu says **Update available** too.

## Common tasks
1. Install an update: **Updates**, **Update NopeWarden**, and when system updates are waiting, read the list and press **Install system updates**. Leave the page open; it reconnects when the console restarts.
2. Have updates install at night: **Schedule**, **Automatic**, then pick the hour.
3. Be told but stay in charge: **Schedule**, **Notify**.

## If something goes wrong
If an update does not work, the old version is put back automatically and the page says so, with the reason. Nothing is lost. If this page cannot reach the machine during an update, look at the machine's own screen: it shows what is happening.

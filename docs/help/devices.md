# Devices & access

## What it is for
Every device that has joined your network. Rename it, give it an icon, put it in a profile, or pause its internet.

![The devices page, shown with example data](img/devices.png)

The picture uses made-up devices and numbers. Yours will show your own.

## What is on the page
- **Search devices** and a **List** or **Map** view. **Columns** chooses what the table shows, and you can change how many rows appear on a page.
- Each row shows the device, its network, how it is connected, its address and what it is doing right now. A button on the row pauses or resumes it. An offline device has **Forget**.
- **Activity** is the live speed, download and upload, and it updates every second while the page is open. That makes it handy for tracking down a slow connection: watch which device lights up when things drag. A device that is quiet shows "idle". Very small speeds show as "<1 kb/s". Each number is the average of the last three seconds, so it moves smoothly instead of jumping. The page stops asking when you leave it or switch to another browser tab.
- Open a device to change its **Name**, **Icon**, **Profile**, **DNS filtering**, **Notes** and **Fixed address**, or **Pause the internet** for a set time. **Allowed online** turns it off without losing its settings. For a device on a VPN there is also **Sent through** and a Check. The panel also lists **Firewall rules that mention it**.
- **DNS filtering** in a device's window has two choices. **Follow its profile** is the default and says what that means right now, for example "Follow its profile: Work laptops (No filtering)". With no profile of its own it follows the network's profile, then the default. **Never filter this device** blocks nothing for that device, but its lookups still go through NopeWarden's DNS and the servers you chose on the DNS page. Its profile still controls Safe search and **Internet off at set hours**. The device setting beats its profile, and the profile beats the network's.
- **Add a device** records one that has not joined yet.
- **Export devices** saves the list as a file, and **Import devices** reads one back (see Many devices at once, below).
- A box on every row ticks that device. The box in the heading ticks the whole page. The **Override** column shows which network a device was placed on by hand, and the **Any override** filter finds the ones that have one, or none, or one on a particular network.

## Many devices at once
Tick some devices (or tick the heading box for the page, then **Select all** matching to take every page that the filters show) and a bar appears with what you can do to them.
- **Move to a network** places every ticked device on the network you choose, the same as setting a device's Virtual Network Override one at a time. You see a check first: how many will change, which are left alone, which are already there, and a before and after for each. Nothing changes until you press the button. If some already have an override, **Leave them where you put them** is chosen for you; **Move them too** replaces it. Every change is saved together and the rules are put in place once, so a failure leaves everything as it was.
- **Change** (in a device's window, beside **Remove the override**) moves a device that already has an override to another network in place. Pick the network, press **Change**, and read the caution box before you confirm. Addresses reserved for the device are noted there. **Remove the override** is still the red button.
- **Remove override** takes the manual placement off, so each device goes back to the network it joins.
- A reserved address stays on the network it was made for. The check tells you which devices have one.
- **Undo this** puts everything back for 30 minutes after a move. A device you changed again in the meantime is left alone. **Download report** saves what happened as a file, and every bulk change is written to the Logs.
- **New device approval** has the same: **Select all**, **Allow selected**, **Block selected**, and **Place selected on a network**.

## Export devices
**Export devices** (or **Export selected**) saves the list as Excel, CSV, PDF or JSON. Choose which devices: **All networks**, **Chosen networks**, only the ones you ticked, or what the filters show. Choose the columns, grouped as Who, Where, Rules and Activity, or start from a preset: **Everything**, **Inventory**, **Same as Import** or **Name and address**. In Excel, one sheet holds every device and each network has a sheet of its own. CSV adds a Network column so one file holds every network. A PDF page fits eight columns, so use Excel or CSV for more.

## Tags
In a device's window, **Tags** gives it up to five labels, such as media or living room. Tags only help you find things: they show beside the device name, the **Any tag** filter narrows the list to one, Search finds them, and the search box on the list matches them too. They never change what the device is allowed to do; use profiles and Device groups for that.

## Common tasks
1. Pause a device: press its row button, or open it and choose a pause length. **Resume now** brings it back.
2. Rename a device: click it, type the name, press Enter.
3. Keep a device at the same address: open it, turn on **Fixed address**.
4. Let the internet reach an app on a device: press **Open a port** on its row, tap the app, done. Then **Review and apply** at the bottom.

## Example
Pause the games console for two hours at homework time. Open it and choose the two-hour pause. It comes back by itself.

## If something goes wrong
A device missing from the list has not joined yet, or has not asked NopeWarden for an address. Use **Add a device** to record it. If a name is wrong, rename it; the old name is only a guess from the network.

## Import devices
**Import devices** adds or updates many devices from a CSV or Excel file, up to 5,000 at a time. It has four steps: choose the file, match its columns, check, and done. Nothing changes until you press the import button on the check step.
- Only the **Hardware address** is required, in any of the usual forms. **Name** is the alias shown in the list. **Network** places the device on that VLAN network, **Profile** and **Device groups** set its rules, **Reserved address** gives it a fixed address inside that network's pool, and **Notes** is free text. The host name is not imported because the device reports it itself.
- **Template (Excel)**, **Template (CSV)** and **My current devices** give you a file in the right layout. **My current devices** is the export with the **Same as Import** columns, so you can edit it in a spreadsheet and import it back.
- Columns are matched by their heading and you can change any of them. A file laid out the same way matches itself next time.
- For devices already in the list you choose **Update only what the file fills in**, **Let blank cells clear the value**, or **Skip devices that already exist**.
- Rows with a problem are never imported and each says why: an unknown network (with a button to use the closest one), an address outside the pool, an address already reserved for another device, a repeated hardware address. **Download problem rows** saves them to fix and import on their own.
- **Undo this import** puts everything back for 30 minutes, **Download report** saves what happened, and every import is written to the Logs.

## Profiles (a tab of Devices & access)
**What it is for**
A profile decides which blocklists apply to a device and when the internet is off for it, such as a Kids profile.

![The Profiles tab, shown with example data](img/profiles.png)

The picture uses made-up devices and numbers. Yours will show your own.

**What is on the page**
- **Profiles**: each with a **Name**, **How much to filter**, **Safe search**, and **Internet off at set hours** (**Off from** and **Back on at**). **Pause…** is one drop-down on each profile: it stops the internet for that profile's devices for a while, and **Resume now** undoes it. The device count shows only that profile's devices on the Devices tab.
- **Advanced: pick block lists** (in the profile's edit window) lets a profile use extra block lists from the DNS Blocking tab, on top of its filtering level. This is where the DNS page's old Profiles tab went; there is now one place to edit a profile.
- **Add a profile**: start from **Blank profile**, **Basic** or **Enhanced**, then change anything.
- **Filtering per network**: choose a profile for a whole network. Devices that have a profile of their own keep theirs.

**Common tasks**
1. Pause a profile: open **Pause…** on the profile and choose how long.
2. Make a Kids profile: under **Add a profile**, choose the **Kids** preset, name it, set the hours, **Save**.
3. See the devices in a profile: choose the device count on the profile. **Devices & access** opens with only those devices.
4. Put a device in a profile: on **Devices & access**, open the device and choose its **Profile**.

**Example**
Kids: **Enhanced** filtering, **Safe search** on, internet off from 21:00 to 07:00.

**If something goes wrong**
Deleting a profile moves its devices back to the Default profile. Safe search works for browsers that use NopeWarden for DNS; turn on forced DNS for devices that do not.

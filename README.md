# Festive 0.1.4 — a little greeting on meaningful days

Private, offline, opt-in holiday greetings. One portable download, native
executables in separate subdirectories. This is a **preview release**, not
yet a fully verified desktop release on every operating system.

## Preview status and downloads

This project is under development. The Linux desktop path was tested on
Tres (Labwc, fallback dialogs) and Pop!_OS COSMIC (native notifications
and generated XDG startup service) with the 0.1.2 preview. Version 0.1.3
adds startup cache refresh and cross-desktop hook migration, covered by
host tests. Version 0.1.4 adds belated holiday greetings, initially a
seven-day catch-up window. Other Linux environments, Windows, macOS and BSD still need
interactive desktop testing.

The [Festive CI](https://github.com/Drmgiver/Festive/actions/workflows/ci.yml)
workflow compiles all targets and runs native host tests. Download the
preview ZIP from a completed workflow's **Artifacts** section (CI
downloads may require a GitHub account). Windows executables are unsigned
development builds; Smart App Control may reject them. Do not disable
security protections to run them. Trusted release signing is pending.
macOS distribution signing and notarization are also pending.

## License

Festive's own source, calendar data, and documentation are released under
the GNU General Public License, version 3 only (GPL-3.0-only).
Copyright (C) 2026 Festive contributors. See LICENSE for the complete
license. Distributed Go runtime and standard-library code retain their
own licenses and notices in THIRD-PARTY/.

## Get started

1. Extract the bundle somewhere permanent in your own user directory.
   Open a terminal in the matching `bin/OS-ARCH` folder. Do not move that
   folder after enabling startup. On Windows keep both EXE files together.
2. List and choose the holiday calendars you want. Nothing is enabled
   by default. More than one pack can be enabled.

   Linux, BSD and macOS:

       chmod +x festive
       ./festive packs
       ./festive enable christian-western civic-us
       ./festive preview 2027-12-25
       ./festive test
       ./festive install

   Windows PowerShell:

       .\festive.exe packs
       .\festive.exe enable christian-western civic-us
       .\festive.exe preview 2027-12-25
       .\festive.exe test
       .\festive.exe install

   Use `test` to confirm your desktop permits notifications before
   enabling startup. The greeting service starts automatically on the
   **next desktop login**. It checks the machine's local date approximately
   once a minute and delivers each enabled occasion at most once per
   original holiday date on that OS. It checks today first, then unsent
   greetings from the preceding seven local calendar days. Belated
   greetings mark their original date explicitly. Notification settings
   such as Do Not Disturb can suppress display even when delivery succeeds.

3. Use `disable PACK` to remove a calendar from your selected calendars.
   Use `uninstall` to stop automatic greetings while preserving settings.
   `status` displays the local data location and startup registration.
   `daemon` is a foreground option for desktops without autostart; stop
   with Ctrl+C. `check` checks today and recent missed holidays immediately.

## Belated greetings

Festive catches up on an enabled holiday if the computer was off or the
app was not running. For example, on January 1, an unsent Christmas
greeting from December 25 is delivered as **Belated: Merry Christmas!**
with its original date. An on-time greeting already recorded by an older
Festive build is not repeated. Even on a first installation, the current
opt-in calendars may have recent missed greetings.

The default is seven days before today (plus today). Older dates are
ignored, and tomorrow is never notified early. Change the window in days
with the command below (Windows: `.\festive.exe catch-up 7`):

    ./festive catch-up       # show current window
    ./festive catch-up 0     # on-time greetings only
    ./festive catch-up 7     # restore the default

A window of 0–30 is supported. Every occurrence keeps its original
per-OS-user delivery marker, so changing the window or relaunching does
not repeat greetings that were successfully delivered. If a previously
enabled pack has been disabled, it is no longer considered. Date-limited
packs are checked against the original year, not the current year.
`preview YYYY-MM-DD` remains an exact-date, read-only calendar preview.

No new Windows build inherits the trust decision for an earlier binary.
The previous Microsoft-cleared 0.1.3 Windows preview remains unchanged;
never disable protection to run a new binary.

## Debian/Ubuntu/Pop!_OS installation

Use the local `festive-greetings_0.1.4-1_amd64.deb` package for a stable system
binary path. For an existing installation:

    sudo apt install ./festive-greetings_0.1.4-1_amd64.deb
    festive install
    festive status

Run `festive install` as your desktop user, not root; this updates the
previous per-user startup path, including Tres' managed Labwc hook.
Log out and in to ensure the new binary is the running background process.
Calendar choices, sent history and catch-up preferences are retained.
Run `festive check` for an immediate check. Apt upgrades do not require
moving downloaded executable files. To remove the package, first run
`festive uninstall` as your desktop user and then `sudo apt remove
festive-greetings`. Preferences are deliberately preserved.
The package never modifies user home directories in root maintainer scripts.

Build a local package from the source checkout using
`sh packaging/debian/build-deb.sh amd64` (also supports arm64 and i386).
The resulting package includes the corresponding GPLv3 source archive.

## Labwc and Tres startup (Linux/BSD)

Festive 0.1.2 recognizes a Linux Labwc session using its desktop name and
the active compositor's LABWC_PID. It reads the actual -C/--config-dir
argument, including custom Tres locations, not an assumed default path.
The normal install command registers XDG startup and, when detected,
adds one marked hook to the existing user-owned Labwc autostart script.
The hook waits three seconds for the desktop to settle. An original
backup is saved beside the script before any change, and repeated installs
update only that marked block. Two simultaneous automatic launches in
the same session share a process lock. The per-day delivery record also
prevents duplicate greetings.

If detection is unavailable (including BSD), use an explicit existing
script, for example:

    ./festive install --labwc-autostart "$HOME/.config/tres/labwc/autostart"

Festive refuses to create a shadow Labwc script or modify a system-wide
script. If the desktop already executes standard XDG entries, choose
`./festive install --xdg`. Use `./festive uninstall` to remove Festive's
managed hook and XDG entry without altering other startup commands or
calendar preferences. On Linux, if an active systemd user manager is detected, install and uninstall refresh its generated startup entries without restarting applications. Upgrading from another desktop refreshes an already-registered Labwc hook too. `status` reports the registered hook path. No
root privileges are needed. See [Labwc configuration](https://labwc.github.io/labwc-config.5.html)
and [Labwc options](https://labwc.github.io/labwc.1.html).

## Desktop requirements

| OS family | Native notification & startup |
| --- | --- |
| Linux | A desktop with XDG autostart and either a working `notify-send` service (Debian/Ubuntu: libnotify-bin) or `zenity` for fallback dialogs. |
| BSD (FreeBSD, OpenBSD, NetBSD, DragonFly) | A graphical desktop with XDG autostart and a libnotify notification service or `zenity` fallback dialogs; on minimalist window managers use the normal session startup configuration or the foreground daemon. |
| macOS (Intel and Apple Silicon) | AppleScript notifications and a per-user LaunchAgent. Notifications may be listed under the script/host name in System Settings. Binaries are development builds, not signed/notarized for distribution. |
| Windows | Windows PowerShell + Windows Forms notification-area balloon and a per-user Startup shortcut. Keep festive-background.exe next to festive.exe. Unsigned development build; notification appearance is controlled by Windows. |

You do not need administrator privileges. No network access, telemetry,
account, Python, Go installation or other runtime is required by the
distributed executable. On Linux/BSD, a notification failure triggers an informational Zenity dialog that closes after 20 seconds or when dismissed. If neither mechanism works, the greeting is retried rather than silently marked delivered. The machine must be on and logged in to display greetings; missed dates can be caught up within the configured window.

## Calendars

- `christian-western`: Christmas Eve, Christmas, Palm Sunday, Good
  Friday, Easter and Pentecost; Western Gregorian Easter rules.
- `secular`: New Year, New Year's Eve and Valentine's Day.
- `civic-us`: eight actual US civic observance dates; not a payroll
  or substitute-day calendar.
- `jewish-diaspora`: selected Jewish holidays in **2027**, daytime of
  the first full day, not local sunset calculations.
- `muslim-sg`: two Eid dates on the Singapore **2027** calendar.
  Other communities may use different dates; moon-sighting can differ.
- `hindu-sg`: Deepavali on the Singapore **2027** calendar.
- `buddhist-sg`: Vesak on the Singapore **2027** calendar.

The last four are intentionally regional/year-bounded samples. They stop
matching outside 2027 rather than guessing. They are not comprehensive
religious calendars. Replace them with confirmed local dates as needed.
The first three are recurring calendars. Nothing is inferred from
identity or religion. All preferences are local. Each dual-boot OS has
its own local delivery history; this version does not synchronize them.

## Make a holiday pack

The included JSON files are editable examples. To create your own, use a
new lower-case pack ID and unique lower-case event IDs. The syntax:

    {
      "id": "my-family",
      "name": "Family occasions",
      "rules": [
        {
          "id": "birthday",
          "kind": "fixed",
          "month": 8,
          "day": 10,
          "title": "Happy birthday!",
          "message": "Wishing you a lovely day."
        }
      ]
    }

Use `festive import my-family.json`, then `festive enable my-family`.
Importing a matching ID replaces the local pack copy; it does not modify
the original source files. Supported rules: fixed month/day, weekday
(month, weekday 0=Sunday through 6=Saturday, nth 1–5 or -1=last),
easter (offset days from Western Easter), date (YYYY-MM-DD). Optional
valid_year limits a pack to that one calendar year. Pack IDs and event
IDs remain stable so repeated checks don't duplicate notifications.
Data stays under the current user's configuration directory.

## Design / future OS ports

The mainstream executable is written in Go, uses only its standard
library, and separates calendar calculation, persistent delivery records,
desktop notifications, startup registration and CLI. The separate
`portable/` folder (under `source/` in release archives) contains an ISO C90 freestanding calendar core,
portable tab-separated data reader, and baseline terminal preview host.
It has no OS APIs, dynamic allocations, compiler extensions or runtime
dependencies in the core. A future Haiku, DOS or KolibriOS adapter can
use that core and implement local date, state, notifications (or popup /
console) and startup conventions without rewriting the holiday rules.
The C and Go calendars are different implementations checked against
identical holiday data in the parity test. The C core is not a standalone
notification service, nor has a KolibriOS executable been built.

The preview records notification claims before calling the native
wrapper to prevent repeated greetings across concurrent checks. On an
explicit notification command failure the claim is removed for retry.
A crash after claiming and before displaying may lose that greeting.
Delivery is per OS user, pack, rule and original local calendar day; the marker is shared by on-time and belated delivery.

## Sources for holiday packs and integration

- Western Easter and Holy Week (2027 validation): [USCCB calendar](https://www.usccb.org/resources/2027cal.pdf)
- US civic dates: [US Office of Personnel Management](https://www.opm.gov/policy-data-oversight/pay-leave/federal-holidays/)
- Jewish diaspora 2027 dates: [Chabad calendar](https://www.chabad.org/holidays/default_cdo/year/2027/jewish/holidays-2027.htm)
- Singapore 2027 dates: [Ministry of Manpower](https://www.mom.gov.sg/newsroom/press-releases/2026/0618-public-holidays-for-2027)
- [XDG desktop autostart specification](https://specifications.freedesktop.org/autostart/latest/)
- [Apple notification scripting documentation](https://developer.apple.com/library/archive/documentation/LanguagesUtilities/Conceptual/MacAutomationScriptingGuide/DisplayNotifications.html)
- [Windows notification-area balloon reference](https://learn.microsoft.com/en-us/dotnet/api/system.windows.forms.notifyicon.showballoontip)

## Testing / build

Go 1.22+; C89-compatible compiler optional for the parity test. Source
build (in repository root or the release archive's source directory): `go build -buildvcs=false -o festive .` from source directory.
Windows background executable:
`go build -buildvcs=false -ldflags="-H=windowsgui" -o festive-background.exe .`.

`go test ./...` checks known dates, opt-in, expiry, malformed calendar
packs, retry, concurrency, preference persistence, belated cutoff, year rollover, DST, and 1,461 calendar
days across the C and Go engines, when a C compiler is present.

The 0.1.1 update adds the Linux/BSD fallback after testing on Tres. The 0.1.2 update adds native Labwc startup registration after a successful manual hook test. See the [Zenity manual](https://manpages.ubuntu.com/manpages/noble/man1/zenity.1.html) for its dialog options.

The published build notes distinguish compiled binaries from tested
runtime behavior. Do not interpret a cross-compiled binary as a
verified native desktop experience.

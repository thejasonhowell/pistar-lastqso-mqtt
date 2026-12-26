# Pi-Star LastQSO MQTT changelog

## Unreleased

- Added color-coded P25, NXDN, D-Star and DMR BM labels across classic, TUI and Go. A green background and `>` mark an on-air destination only in the matching mode.
- Show local P25 and NXDN static groups and the configured D-Star startup reflector. Optional `-p` polling uses the enabled BrandMeister network’s hotspot ID, including its suffix, and distinguishes static, dynamic and auto-static groups.
- Refreshed the [three-view comparison](README.md#reading-the-talkgroup-colors), font examples and palette galleries with synthetic data.

- Added opt-in Go desktop alerts over SSH for new QSOs. Use `--notify`, **N** to toggle and **T** to test. Supported terminals include Warp on macOS.

- Added a short animated LastQSO logo to classic, TUI and Go. All three support `--no-splash`.
- Added Go startup tab and palette selection, plus [demo screenshots of all four tabs and six palettes](README.md#go-dashboard-tabs).

- Added the optional [Go dashboard preview](go/README.md) with four tabs, six palettes, local MQTT monitoring and an offline demo. Python 0.6 and its installer are unchanged.

## 0.6 — 2026-12-26

- Updated the Original palette in classic and interactive modes with bold green, yellow, cyan and white lettering on black. The five alternate palettes are unchanged.
- Added a built-in drop shadow with `-f 4`. Press **F** in a color terminal to cycle built-in fonts for the current session.
- Added optional `--figlet` rendering with named fonts, width-based sizing and cached output. Built-in lettering remains the default.
- Added session runtime, completed contacts by mode and a count of contacts shorter than two seconds to the expanded panel when space permits.
- Added Page Up and Page Down in the interactive history and scrollable terminal help when `less` is available.
- Added font layout and cache tests. Refreshed the [color gallery](README.md#compare-the-six-presets) and added [side-by-side font examples](README.md#compare-fonts).

## 0.5.1 — 2026-12-26

### Fixed

- Classic and interactive monitors can now save history at the same time. Previously, two sessions could both write `history.tmp`. When one renamed it, the other could exit with `FileNotFoundError`.
- Each save now uses a unique temporary file. A shared lock lets each writer read the latest history, merge new contacts and replace the file atomically. Matching contacts with the same timestamp, mode, slot, callsign, destination and source are saved once.
- If a save fails, monitoring continues. LastQSO keeps up to 100 pending contacts in memory and retries on the next completed contact. Invalid JSON is left untouched.

### Tested

- Added a four-process regression test for overlapping saves, duplicate events, a failed rename, recovery and invalid JSON.

**Updating from an earlier version** — Follow the [update instructions](README.md#install-or-update), then restart every open LastQSO session so all writers use the fix. Existing history stays in place. No hotspot reboot is needed.

## 0.5 — 2026-12-26

- Added a hotspot panel to both views with five-second updates for temperature, load, memory, uptime, Wi-Fi signal, storage and available radio settings. Use `-i` for expanded details.
- Added Original, Phosphor, Amber, Ocean, Violet and Ice presets. Press **C** to cycle colors or use `--theme` at startup. Live sessions remember classic and TUI choices separately.
- Added telemetry and color tests plus a [side-by-side screenshot gallery](README.md#compare-the-six-presets) for all six presets.

## 0.4 — 2026-12-25

- Published the first public version for Alpine-based Pi-Star hotspots, with local MQTT monitoring for DMR, D-Star, NXDN and P25.
- Added classic and interactive views with large callsigns, recent contacts, demo and replay modes, and optional lookups.
- Made both views adapt to terminal resizing. Narrow windows show fewer columns, and short windows prioritize contact details.
- Included a per-user installer with backups, terminal tests and the GPL-3.0 license.

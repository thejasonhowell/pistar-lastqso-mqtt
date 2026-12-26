# Pi-Star LastQSO MQTT

Watch DMR, D-Star, NXDN and P25 activity from an SSH terminal. This Python monitor subscribes to the local MMDVM host/json MQTT feed on Alpine-based Pi-Star systems.

Inspired by [Ken Cormack’s pistar-lastqso](https://github.com/kencormack/pistar-lastqso), especially its large callsign display, recent contacts table and command-line options. This is an independent project. It uses MQTT instead of following MMDVM log files.

Created with [OpenAI Codex](https://openai.com/codex/).

**[Version 0.5.1 and changelog](CHANGELOG.md)** · Fixes a crash when multiple monitors save the same contact. After updating, restart each open LastQSO session.

## Classic and interactive modes

Both modes show hotspot telemetry and support six color presets. Press **C** to change colors without restarting the monitor.

| Action | Classic | Interactive TUI |
| --- | --- | --- |
| Start monitoring | `~/lastqso` | `~/lastqso -T` |
| Expand telemetry | `~/lastqso -i` | `~/lastqso -T -i` |
| Preview a preset offline | `~/lastqso --demo --theme phosphor` | `~/lastqso --demo -T --theme ocean` |
| Cycle presets | **C** | **C** |
| Exit | **Ctrl+C** | **Q** |

## Install or update

Use your normal hotspot account. You need Python 3.10 or newer and Git for these commands. You can also download the repository ZIP and run `sh install.sh` inside the extracted folder.

```sh
git clone https://github.com/thejasonhowell/pistar-lastqso-mqtt.git
cd pistar-lastqso-mqtt
sh install.sh
~/lastqso --demo
```

To update, run `git pull --ff-only` and then `sh install.sh` inside the repository. The installer backs up an existing `~/lastqso` before replacing it. It leaves history, system packages and radio settings alone. Live mode needs the Alpine package `mosquitto-clients`.

## Color presets

Press **C** in classic or interactive mode to cycle through Original, Phosphor, Amber, Ocean, Violet and Ice. The footer shows the current preset. Live sessions remember each view separately in `~/.lastqso/theme-classic` and `~/.lastqso/theme-tui`. Demo and replay leave preferences untouched.

| `--theme` value | Appearance |
| --- | --- |
| `original` | Classic multicolor palette |
| `phosphor` | Green on black |
| `amber` | Warm gold and orange |
| `ocean` | Cyan and deep blue |
| `violet` | Purple and pink |
| `ice` | Silver and cool blue |

The `--theme` option overrides the saved preference for startup. Press **C** during a live session to save a new selection. Use a 256-color terminal for the new presets. Monochrome mode (`-m`) disables color switching. Exit classic with Ctrl-C or interactive mode with Q.

### Compare the six presets

Classic puts recent contacts above the callsign. The interactive TUI puts the active contact first and the scrollable history below it. These terminal screenshots use sample contacts and simulated hotspot readings. Select an image to view it at full size.

| Classic | Interactive TUI |
| :---: | :---: |
| **Original**<br>[![LastQSO classic view in Original](docs/screenshots/original-classic.png)](docs/screenshots/original-classic.png) | **Original**<br>[![LastQSO interactive TUI in Original](docs/screenshots/original-tui.png)](docs/screenshots/original-tui.png) |
| **Phosphor**<br>[![LastQSO classic view in Phosphor](docs/screenshots/phosphor-classic.png)](docs/screenshots/phosphor-classic.png) | **Phosphor**<br>[![LastQSO interactive TUI in Phosphor](docs/screenshots/phosphor-tui.png)](docs/screenshots/phosphor-tui.png) |
| **Amber**<br>[![LastQSO classic view in Amber](docs/screenshots/amber-classic.png)](docs/screenshots/amber-classic.png) | **Amber**<br>[![LastQSO interactive TUI in Amber](docs/screenshots/amber-tui.png)](docs/screenshots/amber-tui.png) |
| **Ocean**<br>[![LastQSO classic view in Ocean](docs/screenshots/ocean-classic.png)](docs/screenshots/ocean-classic.png) | **Ocean**<br>[![LastQSO interactive TUI in Ocean](docs/screenshots/ocean-tui.png)](docs/screenshots/ocean-tui.png) |
| **Violet**<br>[![LastQSO classic view in Violet](docs/screenshots/violet-classic.png)](docs/screenshots/violet-classic.png) | **Violet**<br>[![LastQSO interactive TUI in Violet](docs/screenshots/violet-tui.png)](docs/screenshots/violet-tui.png) |
| **Ice**<br>[![LastQSO classic view in Ice](docs/screenshots/ice-classic.png)](docs/screenshots/ice-classic.png) | **Ice**<br>[![LastQSO interactive TUI in Ice](docs/screenshots/ice-tui.png)](docs/screenshots/ice-tui.png) |

## Hotspot telemetry

Both classic and interactive views sample the local machine every five seconds, including during demo and replay. At 80×24 the compact panel shows CPU temperature, one-minute load, RAM usage, system uptime, Wi-Fi signal, RX/TX frequency, simplex or duplex operation, DMR color code, disk usage, CPU clock and configured display when available. Enabled modes come from MMDVM-Host.ini.

Use `~/lastqso -i` or `~/lastqso -T -i` for the board model, Pi-Star and Alpine versions, five- and fifteen-minute loads, memory totals and configured RX/TX offsets. Taller windows expand automatically. Small windows prioritize contact details. The display setting describes configuration only. The panel reads local files without making network requests.

## Try the demo

With Python 3.10 or later, run these commands separately. Press Ctrl-C to exit classic mode or Q to leave the interactive dashboard.

```sh
~/lastqso --demo
~/lastqso --demo --tui
~/lastqso --help
```

## Monitor a hotspot

Run on the hotspot as an ordinary user. Live mode requires mosquitto_sub and a broker accepting local subscriptions on 127.0.0.1 port 1883 without credentials.

```sh
~/lastqso -12 -t 5
~/lastqso --tui
```

In the TUI, press V to switch views, J/K to scroll or G to return to the latest contact. Use --home-grid with your Maidenhead locator for distance estimates. The monitor saves up to 100 contacts in ~/.lastqso/history.json. Keep this directory private.

The optional -F and -g lookups send callsigns to Callook. Polling with -p sends the configured DMR ID to BrandMeister. Database downloads use RadioID and Country Files. Replay accepts MQTT JSON lines, not legacy text logs. Fonts are built in.

## Development hotspot

The station-specific build was tested on this setup. The public version leaves the home grid and station identity unset.

| Component | Details |
| --- | --- |
| Computer | Raspberry Pi Zero W Rev 1.1, ARMv6 |
| Modem | MMDVM_HS_Hat v1.5.2, ADF7021, 14.7456 MHz, simplex over UART |
| Display | Nextion NX4024K032_011R over USB serial |
| OS | Pi-Star OS 2026.12.22.1 on Alpine Linux 3.24.4 |

LastQSO runs in a terminal and reads MQTT. It does not drive the Nextion or access the modem directly.

## License

GNU General Public License version 3. See [LICENSE](LICENSE).

## Resizing the terminal

Both views adjust while running. Narrow windows use fewer history columns. The banner stacks when there is enough vertical space and disappears in short windows. Enlarge the window to bring it back. Use `-t 5` to limit history to five rows. To test resizing locally, install Python's pexpect package and run `python3 test_resize.py` from the repository.

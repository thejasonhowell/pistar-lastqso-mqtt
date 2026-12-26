# Pi-Star LastQSO MQTT

Watch DMR, D-Star, NXDN and P25 activity from an SSH terminal. This Python monitor subscribes to the local MMDVM host/json MQTT feed on Alpine-based Pi-Star systems.

Inspired by [Ken Cormack’s pistar-lastqso](https://github.com/kencormack/pistar-lastqso), especially its large callsign display, recent contacts table and command-line options. This is an independent project. It uses MQTT instead of following MMDVM log files.

Created with [OpenAI Codex](https://openai.com/codex/).

**[Version 0.6](CHANGELOG.md)** brings bolder default colors, built-in drop shadows and optional FIGlet lettering to both views. [Compare fonts](#compare-fonts) or [browse all six colors](#compare-the-six-presets).

### Startup animation

Python classic, Python TUI and Go reveal the LastQSO logo from left to right in under a second. Press a key to dismiss it or add `--no-splash` to skip it. The key still performs its usual action. Python replay skips the animation automatically.

### Reading the talkgroup colors

Look for the **green background and `>` marker** to find the destination currently on air. In these demo screenshots, `>91` means DMR talkgroup 91 is active. If another mode lists the same number, it stays white. Gray text identifies the subscription type.

| Badge | Color | What follows |
| --- | --- | --- |
| P25 | Cyan | Static talkgroups |
| NXDN | Pink | Static talkgroups |
| D-Star | Gold | Startup reflector |
| DMR BM | Blue | BrandMeister static, dynamic and auto-static groups |

[Enable BrandMeister lookups with `-p`](#talkgroups-and-reflectors). Compare the three layouts below. All screenshots use demo contacts and simulated telemetry.

| Classic | Interactive TUI | Go Radio |
| :---: | :---: | :---: |
| [![Classic with DMR TG 91 highlighted](docs/screenshots/original-classic.png)](docs/screenshots/original-classic.png) | [![TUI with DMR TG 91 highlighted](docs/screenshots/original-tui.png)](docs/screenshots/original-tui.png) | [![Go Radio with DMR TG 91 highlighted](docs/screenshots/go/signal.png)](docs/screenshots/go/signal.png) |

## Experimental Go dashboard

The [Go preview](go/README.md) adds a tabbed dashboard for live radio activity, recent contacts, gateway events and system health. It runs as `~/lastqso-go` alongside the Python monitor. The main installer still installs only Python LastQSO.

**[Desktop alerts over SSH](go/README.md#desktop-alerts-over-ssh)** are optional. Run `~/lastqso-go --notify` in Warp or another OSC 777 terminal. Press **N** to toggle alerts and **T** to test while enabled. Contact details may appear on your lock screen.

To try the preview with sample data on Linux with Go 1.26 or newer, run this from the repository root.

```sh
(cd go && go run . --demo)
```

### Go dashboard tabs

Press **1–4** or **Tab** to switch pages. These screenshots use only the built-in demo. Select an image to see it at full size.

| Radio | Heard |
| :---: | :---: |
| [![LastQSO Go Radio tab](docs/screenshots/go/signal.png)](docs/screenshots/go/signal.png) | [![LastQSO Go Heard tab](docs/screenshots/go/heard.png)](docs/screenshots/go/heard.png) |

| Links | System |
| :---: | :---: |
| [![LastQSO Go Links tab](docs/screenshots/go/links.png)](docs/screenshots/go/links.png) | [![LastQSO Go System tab](docs/screenshots/go/system.png)](docs/screenshots/go/system.png) |

### Go color presets

Press **C** to cycle palettes. To start on a specific tab and color, try `~/lastqso-go --demo --tab 4 --theme ocean`. The same Radio demo is shown below in all six palettes.

| Signal | Amber | Ocean |
| :---: | :---: | :---: |
| [![LastQSO Go Signal palette](docs/screenshots/go/signal.png)](docs/screenshots/go/signal.png) | [![LastQSO Go Amber palette](docs/screenshots/go/amber.png)](docs/screenshots/go/amber.png) | [![LastQSO Go Ocean palette](docs/screenshots/go/ocean.png)](docs/screenshots/go/ocean.png) |

| Violet | Ice | Phosphor |
| :---: | :---: | :---: |
| [![LastQSO Go Violet palette](docs/screenshots/go/violet.png)](docs/screenshots/go/violet.png) | [![LastQSO Go Ice palette](docs/screenshots/go/ice.png)](docs/screenshots/go/ice.png) | [![LastQSO Go Phosphor palette](docs/screenshots/go/phosphor.png)](docs/screenshots/go/phosphor.png) |

## Classic and interactive modes

Both modes show hotspot telemetry and support six color presets. Press **C** to change colors without restarting the monitor.

| Action | Classic | Interactive TUI |
| --- | --- | --- |
| Start monitoring | `~/lastqso` | `~/lastqso -T` |
| Expand telemetry | `~/lastqso -i` | `~/lastqso -T -i` |
| Preview a preset offline | `~/lastqso --demo --theme phosphor` | `~/lastqso --demo -T --theme ocean` |
| Cycle presets | **C** | **C** |
| Cycle built-in fonts | **F** | **F** |
| Exit | **Ctrl+C** | **Q** |

## Install or update

Use your normal hotspot account. You need Python 3.10 or newer and Git for these commands. You can also download the repository ZIP and run `sh install.sh` inside the extracted folder.

```sh
git clone https://github.com/thejasonhowell/pistar-lastqso-mqtt.git
cd pistar-lastqso-mqtt
sh install.sh
~/lastqso --demo
```

To update, run `git pull --ff-only` and then `sh install.sh` inside the repository. Restart each running LastQSO session after installation. The installer backs up an existing `~/lastqso` before replacing it. It leaves history, system packages and radio settings alone. Live mode needs the Alpine package `mosquitto-clients`.

## Fonts and session details

The default renderer uses built-in lettering. In a color terminal, press **F** to cycle Auto, Small, Standard, Big, Shadow and Square. This changes the current session only. The command-line flag `-F` still enables FCC lookups.

| Example | Effect |
| --- | --- |
| `~/lastqso -f 4` | Built-in block letters with a drop shadow |
| `~/lastqso --figlet shadow` | Optional FIGlet shadow lettering |
| `~/lastqso --figlet smshadow` | Compact FIGlet shadow lettering |
| `~/lastqso -T --figlet` | Interactive dashboard with width-based FIGlet sizing |
| `~/lastqso -i` | Expanded telemetry, session runtime, completed contacts by mode and calls under two seconds |

### Choose a font

Use `-f 1` for Small, `-f 2` for Standard, `-f 3` for Big, `-f 4` for Shadow or `-f 5` for Square. Omit the flag for automatic sizing. Use `-n` to hide banners.

FIGlet is optional. Install the `figlet` package with its fonts to use `--figlet`. Run `~/lastqso --demo --figlet shadow` to try it offline. Add `-T` for the interactive dashboard. Named fonts include `small`, `standard`, `big`, `shadow`, `smshadow`, `slant` and `block`.

With no font name, `--figlet` requests Small below 80 columns, Standard through 120, and Big above 120. If lettering cannot fit, LastQSO can stack the two banners, use smaller or built-in letters, or hide the banner in a short window.

### Compare fonts

Each pair uses the Original palette with expanded telemetry and sample contacts. Select an image to see it at full size.

| Classic | Interactive TUI |
| :---: | :---: |
| **Built-in Shadow** · `-f 4`<br>[![Built-in Shadow in classic mode](docs/screenshots/block-shadow-classic.png)](docs/screenshots/block-shadow-classic.png) | **Built-in Shadow** · `-f 4`<br>[![Built-in Shadow in tui mode](docs/screenshots/block-shadow-tui.png)](docs/screenshots/block-shadow-tui.png) |
| **FIGlet Shadow** · `--figlet shadow`<br>[![FIGlet Shadow in classic mode](docs/screenshots/shadow-classic.png)](docs/screenshots/shadow-classic.png) | **FIGlet Shadow** · `--figlet shadow`<br>[![FIGlet Shadow in tui mode](docs/screenshots/shadow-tui.png)](docs/screenshots/shadow-tui.png) |
| **FIGlet Small Shadow** · `--figlet smshadow`<br>[![FIGlet Small Shadow in classic mode](docs/screenshots/smshadow-classic.png)](docs/screenshots/smshadow-classic.png) | **FIGlet Small Shadow** · `--figlet smshadow`<br>[![FIGlet Small Shadow in tui mode](docs/screenshots/smshadow-tui.png)](docs/screenshots/smshadow-tui.png) |
| **FIGlet Slant** · `--figlet slant`<br>[![FIGlet Slant in classic mode](docs/screenshots/slant-classic.png)](docs/screenshots/slant-classic.png) | **FIGlet Slant** · `--figlet slant`<br>[![FIGlet Slant in tui mode](docs/screenshots/slant-tui.png)](docs/screenshots/slant-tui.png) |

## Color presets

Press **C** in classic or interactive mode to cycle through Original, Phosphor, Amber, Ocean, Violet and Ice. The footer shows the current preset. Live sessions remember each view separately in `~/.lastqso/theme-classic` and `~/.lastqso/theme-tui`. Demo and replay leave preferences untouched.

| `--theme` value | Appearance |
| --- | --- |
| `original` | Bold green, yellow, cyan and white on black |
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

## Talkgroups and reflectors

Classic, TUI and Go show P25 and NXDN static groups and the enabled D-Star startup reflector when configured. These local settings refresh every five seconds. They describe configuration, not a live connection. Go also shows retained events separately on **3 Links**.

Add `-p` to any live view (`~/lastqso -p`, `~/lastqso -T -p` or `~/lastqso-go -p`) to poll BrandMeister once a minute. The monitor uses the first enabled BM network’s hotspot ID, including its suffix, before falling back to the gateway or host ID. Static, dynamic and auto-static groups are labeled separately. A group may appear in more than one category. Scheduled subscriptions are not shown. Enlarge the terminal for longer lists.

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

In the TUI, press V to switch views, J/K to scroll one row, Page Up or Page Down to scroll a page or G to return to the latest contact. Use --home-grid with your Maidenhead locator for distance estimates. The monitor saves up to 100 contacts in ~/.lastqso/history.json. Keep this directory private.

Run `~/lastqso --help` for all options. When the help opens in `less`, use the arrow keys or Page Up and Page Down to scroll and Q to exit.

The optional -F and -g lookups send callsigns to Callook. Polling with -p sends the configured DMR ID to BrandMeister. Database downloads use RadioID and Country Files. Replay accepts MQTT JSON lines, not legacy text logs. The default fonts are built in.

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

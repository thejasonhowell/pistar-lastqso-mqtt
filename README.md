# Pi-Star LastQSO MQTT

Watch DMR, D-Star, NXDN and P25 activity from an SSH terminal. This Python monitor subscribes to the local MMDVM host/json MQTT feed on Alpine-based Pi-Star systems.

Inspired by [Ken Cormack’s pistar-lastqso](https://github.com/kencormack/pistar-lastqso), especially its large callsign display, recent contacts table and command-line options. This is an independent project. It uses MQTT instead of following MMDVM log files.

Created with [OpenAI Codex](https://openai.com/codex/).

## Install or update

Use your normal hotspot account. You need Python 3.10 or newer and Git for these commands. You can also download the repository ZIP and run `sh install.sh` inside the extracted folder.

```sh
git clone https://github.com/thejasonhowell/pistar-lastqso-mqtt.git
cd pistar-lastqso-mqtt
sh install.sh
~/lastqso --demo
```

To update, run `git pull --ff-only` and then `sh install.sh` inside the repository. The installer backs up an existing `~/lastqso` before replacing it. It leaves history, system packages and radio settings alone. Live mode needs the Alpine package `mosquitto-clients`.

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

Press V to switch views, J/K to scroll or G to return to the latest contact. Use --home-grid with your Maidenhead locator for distance estimates. The monitor saves up to 100 contacts in ~/.lastqso/history.json. Keep this directory private.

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

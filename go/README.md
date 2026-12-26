# LastQSO Go

An experimental terminal dashboard for Alpine-based Pi-Star hotspots. Built with OpenAI Codex using Go, Bubble Tea and Lip Gloss. Runs alongside [LastQSO MQTT](https://github.com/thejasonhowell/pistar-lastqso-mqtt) in a regular SSH session. No extra SSH server, listener or daemon.

[View all four tabs](../README.md#go-dashboard-tabs) · [Compare all six palettes](../README.md#go-color-presets)

Use `--tab 1` through `--tab 4` to choose a page. Select a startup palette with `--theme signal`, `amber`, `ocean`, `violet`, `ice` or `phosphor`. Add `--no-splash` or `-l` to skip the animated logo.

## Run

Start in the repository root and run `cd go`. The [main installer](../install.sh) is for the Python version only.

With Go 1.26 or later on Linux, run `go test ./...` and `go run . --demo` for synthetic data. For a Pi Zero W, build on a Linux workstation from this directory.

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=6 go build -trimpath -ldflags="-s -w" -o bin/lastqso-go .
```

Copy `bin/lastqso-go` to `~/lastqso-go` on the hotspot, run `chmod 700 ~/lastqso-go`, then launch `~/lastqso-go` in a UTF-8 terminal (80×24 recommended). For live use, install mosquitto-clients if missing. The program reads /run/pistar/activity.json at startup and subscribes to host/json and four gateway topics on loopback using mosquitto_sub. It does not publish radio commands. Run with --demo to skip MQTT and system readings.

| Key | Action |
| --- | --- |
| 1–4 or Tab | Radio, Heard, Links, System |
| J/K, G | Scroll contacts, jump to newest |
| C | Change palette for this session |
| ? / Esc | Toggle or close help |
| Q | Exit |

## Scope

The newest active call is shown on Radio. Heard keeps up to 100 recent contacts in memory. Live parsing covers DMR, D-Star, P25 and NXDN. A missed start may leave a contact out of the session. Links shows retained events, which can be stale. System samples local Linux readings every five seconds. Restart the dashboard if the MQTT client exits.

This preview has no persistent preferences, classic mode or FIGlet integration. It leaves Python LastQSO history and configuration untouched. Quit and remove the standalone executable to uninstall.

## Desktop alerts over SSH

Start with `~/lastqso-go --notify` or press **N** to toggle notifications for this session. With alerts enabled, **T** sends a labeled test. Each new live transmission or late entry sends the callsign, mode, slot if available, destination and source to the terminal. These details may appear on your lock screen. History and retained gateway events do not trigger alerts.

Desktop pop-ups require a terminal that supports OSC 777 notifications, such as [Warp](https://docs.warp.dev/terminal/more-features/notifications/) or WezTerm, and permission to display notifications. A five-second banner also appears inside the dashboard. Keep the SSH session open. The monitor does not install a background service.

## Talkgroups

Radio and Links show static P25 and NXDN groups and the D-Star startup reflector. Add `-p` to query the BrandMeister profile with the configured hotspot ID every minute. [Data sources and limits](../README.md#talkgroups-and-reflectors).

[Talkgroup color guide](../README.md#reading-the-talkgroup-colors) · A green `>` highlights an on-air destination on Radio and Links. A retained gateway event alone does not trigger the highlight.

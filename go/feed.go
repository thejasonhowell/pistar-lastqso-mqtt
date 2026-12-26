package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type contact struct {
	Callsign, Mode, Target, Source string
	Slot                           string `json:"-"`
	Timestamp                      time.Time
	Duration                       float64
	BER, RSSI                      *float64
}
type packet struct {
	topic string
	body  []byte
}

func safe(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 || r > 126 {
			return -1
		}
		return r
	}, s)
}
func str(x any) string {
	if x == nil {
		return ""
	}
	return safe(fmt.Sprint(x))
}
func read(path string) string { b, _ := os.ReadFile(path); return strings.TrimSpace(string(b)) }
func history() []contact {
	var list []contact
	if json.Unmarshal([]byte(read("/run/pistar/activity.json")), &list) != nil {
		return nil
	}
	var out []contact
	for i := len(list) - 1; i >= 0 && len(out) < 100; i-- {
		r := list[i]
		if r.Callsign == "" || r.Timestamp.IsZero() {
			continue
		}
		r.Callsign = safe(r.Callsign)
		r.Mode = safe(r.Mode)
		r.Target = safe(r.Target)
		r.Source = safe(r.Source)
		out = append(out, r)
	}
	return out
}
func subscribe(ctx context.Context, ch chan packet) {
	defer close(ch)
	args := []string{"-h", "127.0.0.1", "-F", "%r %t %p", "-t", "host/json"}
	for _, n := range gateways {
		args = append(args, "-t", n+"-gateway/json")
	}
	cmd := exec.CommandContext(ctx, "mosquitto_sub", args...)
	pipe, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return
	}
	scan := bufio.NewScanner(pipe)
	scan.Buffer(nil, 1024*1024)
	for scan.Scan() {
		retained, line, _ := strings.Cut(scan.Text(), " ")
		t, s, ok := strings.Cut(line, " ")
		if t == "host/json" && retained != "0" {
			continue
		}
		if ok {
			select {
			case ch <- packet{t, []byte(s)}:
			case <-ctx.Done():
				cmd.Wait()
				return
			}
		}
	}
	if scan.Err() != nil {
		cmd.Process.Kill()
	}
	cmd.Wait()
}

var gateways = []string{"dmr", "dstar", "p25", "nxdn"}

func (m *model) feed(p packet) (started *contact) {
	var data map[string]map[string]any
	if json.Unmarshal(p.body, &data) != nil {
		return
	}
	if p.topic != "host/json" {
		d := data["link"]
		if d == nil {
			return
		}
		name, _, _ := strings.Cut(p.topic, "-gateway")
		m.links[name] = strings.TrimSpace(strings.Join([]string{str(d["network"]), str(d["reflector"]), str(d["talkgroup"]), str(d["action"]), str(d["reason"]), str(d["timestamp"])}, " "))
		return
	}
	for kind, d := range data {
		mode := kind
		if kind == "BER" || kind == "RSSI" {
			mode = str(d["mode"])
		}
		if mode != "DMR" && mode != "D-Star" && mode != "NXDN" && mode != "P25" {
			continue
		}
		slot := ""
		if mode == "DMR" {
			slot = str(d["slot"])
		}
		key := mode + slot
		if kind == "BER" || kind == "RSSI" {
			if r := m.active[key]; r != nil {
				if v, ok := d["value"].(float64); ok {
					if kind == "BER" {
						r.BER = &v
					} else {
						if v > 0 {
							v = -v
						}
						r.RSSI = &v
					}
				}
			}
			continue
		}
		switch d["action"] {
		case "start", "late_entry":
			call := str(d["src_callsign"])
			if call == "" {
				call, _, _ = strings.Cut(str(d["src_info"]), " ")
			}
			if call == "" {
				call = str(d["src_id"])
			}
			dest := str(d["dst_id"])
			if mode == "D-Star" {
				dest = str(d["reflector"])
				if dest == "" {
					dest = str(d["dst_callsign"])
				}
			} else if g := str(d["group"]); g == "yes" || g == "true" || g == "1" {
				dest = "TG " + dest
			}
			if prev := m.active[key]; prev != nil && prev.Callsign == call && prev.Target == dest && prev.Source == str(d["source"]) {
				continue
			}
			m.active[key] = &contact{Callsign: call, Target: dest, Mode: mode, Slot: slot, Source: str(d["source"]), Timestamp: time.Now()}
			if call != "" {
				started = m.active[key]
			}
		case "end", "lost":
			if r := m.active[key]; r != nil {
				r.Duration = time.Since(r.Timestamp).Seconds()
				m.rows = append([]contact{*r}, m.rows...)[:min(100, len(m.rows)+1)]
				delete(m.active, key)
			}
		}
	}
	return started
}

type health struct {
	temp, load, ram, wifi, up, board, os, root, data string
	mem                                              float64
}

func disk(path string) string {
	var s syscall.Statfs_t
	if syscall.Statfs(path, &s) != nil || s.Blocks == 0 {
		return "—"
	}
	return fmt.Sprintf("%.2f%% used", 100*float64(s.Blocks-s.Bfree)/float64(s.Blocks))
}
func sample() health {
	h := health{temp: "—", ram: "—", wifi: "—", up: "—", root: disk("/"), data: disk("/data"), board: safe(read("/proc/device-tree/model")), os: safe(read("/etc/alpine-release"))}
	if v, e := strconv.Atoi(read("/sys/class/thermal/thermal_zone0/temp")); e == nil {
		h.temp = fmt.Sprintf("%.1f°F", float64(v)*.0018+32)
	}
	if a := strings.Fields(read("/proc/loadavg")); len(a) >= 3 {
		h.load = strings.Join(a[:3], "  ")
	}
	var sec float64
	if n, _ := fmt.Sscan(read("/proc/uptime"), &sec); n == 1 {
		h.up = (time.Duration(sec) * time.Second).Truncate(time.Minute).String()
	}
	var total, free float64
	for _, line := range strings.Split(read("/proc/meminfo"), "\n") {
		if strings.HasPrefix(line, "MemTotal:") {
			fmt.Sscan(line[9:], &total)
		}
		if strings.HasPrefix(line, "MemAvailable:") {
			fmt.Sscan(line[13:], &free)
		}
	}
	if total > 0 && free > 0 {
		h.mem = 1 - free/total
		h.ram = fmt.Sprintf("%.0f%%", 100*h.mem)
	}
	for _, l := range strings.Split(read("/proc/net/wireless"), "\n") {
		f := strings.Fields(l)
		if len(f) > 4 && f[0] == "wlan0:" {
			h.wifi = strings.TrimSuffix(f[3], ".") + " dBm"
		}
	}
	for _, l := range strings.Split(read("/etc/pistar-os-release"), "\n") {
		if strings.HasPrefix(l, "Version: ") {
			h.os += "   Pi-Star " + safe(l[9:])
		}
	}
	return h
}

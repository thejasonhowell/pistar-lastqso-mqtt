package main

import (
	tea "charm.land/bubbletea/v2"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

type section map[string]string

func sections(text string) map[string]section {
	out := map[string]section{}
	var curr section
	for _, s := range strings.Split(text, "\n") {
		s, _, _ = strings.Cut(s, "#")
		s = strings.TrimSpace(s)
		if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
			curr = section{}
			out[s[1:len(s)-1]] = curr
			continue
		}
		if k, v, ok := strings.Cut(s, "="); ok && curr != nil {
			curr[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return out
}

var digits = regexp.MustCompile("^[0-9]{1,10}$")

func localGroups(load func(string) string) ([]string, string) {
	host := sections(load("/etc/mmdvmhost/MMDVM-Host.ini"))
	var rows []string
	for _, mode := range []string{"P25", "NXDN"} {
		if host[mode]["Enable"] != "1" {
			continue
		}
		cfg := sections(load("/etc/" + strings.ToLower(mode) + "clients/" + mode + "Gateway.ini"))
		var ids []string
		for _, id := range strings.Split(cfg["Network"]["Static"], ",") {
			id = strings.TrimSpace(id)
			if digits.MatchString(id) {
				ids = append(ids, id)
			}
		}
		if len(ids) > 0 {
			rows = append(rows, mode+" static "+strings.Join(ids, ","))
		}
	}
	if host["D-Star"]["Enable"] == "1" {
		for name, s := range sections(load("/etc/dstarclients/DStarGateway.ini")) {
			if strings.HasPrefix(name, "Repeater ") && s["Enabled"] == "1" && s["ReflectorAtStartup"] == "1" && s["Reflector"] != "" {
				rows = append(rows, "D-Star startup "+safe(s["Reflector"]))
			}
		}
	}
	if host["DMR"]["Enable"] == "1" {
		cfg := sections(load("/etc/dmrclients/DMRGateway.ini"))
		for i := 1; i <= 99; i++ {
			s := cfg[fmt.Sprintf("DMR Network %d", i)]
			if s["Enabled"] == "1" && strings.HasPrefix(s["Name"], "BM_") {
				for _, id := range []string{s["Id"], cfg["General"]["Id"], host["General"]["Id"]} {
					if digits.MatchString(id) && id != "0" {
						return rows, id
					}
				}
			}
		}
	}
	return rows, ""
}

type bmResult string

func profile(data []byte) bmResult {
	var obj map[string]json.RawMessage
	bad := bmResult("DMR BM unavailable")
	if json.Unmarshal(data, &obj) != nil {
		return bad
	}
	var parts []string
	for _, key := range []string{"staticSubscriptions", "dynamicSubscriptions", "autoStatic"} {
		raw, ok := obj[key]
		if !ok && key != "autoStatic" {
			return bad
		}
		if !ok || string(raw) == "null" {
			continue
		}
		if key == "autoStatic" {
			raw = []byte("[" + string(raw) + "]")
		}
		var entries []struct{ Talkgroup any }
		if json.Unmarshal(raw, &entries) != nil {
			return bad
		}
		var ids []string
		for _, e := range entries {
			id := fmt.Sprint(e.Talkgroup)
			if !digits.MatchString(id) {
				return bad
			}
			ids = append(ids, id)
		}
		if len(ids) > 0 {
			parts = append(parts, strings.TrimSuffix(key, "Subscriptions")+" "+strings.Join(ids, " "))
		}
	}
	if len(parts) == 0 {
		return "DMR BM no static or dynamic groups"
	}
	return bmResult("DMR BM " + strings.Join(parts, "  "))
}

type reply struct {
	id     string
	result bmResult
}

func query(id string) tea.Cmd { return func() tea.Msg { return reply{id, lookup(id)} } }
func lookup(id string) bmResult {
	c := http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, e := c.Get("https://api.brandmeister.network/v2/device/" + id + "/profile")
	if e != nil {
		return bmResult("DMR BM unavailable")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return bmResult("DMR BM unavailable")
	}
	data, e := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if e != nil {
		return bmResult("DMR BM unavailable")
	}
	return profile(data)
}

package main

import (
	tea "charm.land/bubbletea/v2"
	"strings"
	"time"
)

func (m *model) announce(r *contact, test bool) tea.Cmd {
	title := "LastQSO"
	if test {
		title += " TEST"
	}
	mode := r.Mode
	if r.Slot != "" {
		mode += " TS" + r.Slot
	}
	body := strings.Join([]string{r.Callsign, mode, r.Target, strings.ToUpper(r.Source)}, "  ")
	body = strings.TrimSpace(strings.ReplaceAll(safe(body), ";", " "))
	body = body[:min(len(body), 120)]
	m.alert = title + "  " + body
	m.until = time.Now().Add(5 * time.Second)
	return tea.Raw("\x1b]777;notify;" + title + ";" + body + "\x07")
}

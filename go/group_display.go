package main

import (
	l "charm.land/lipgloss/v2"
	"strings"
)

func (m model) groupDisplay(bm string, width int) []string {
	badges := map[string]string{"P25": "51", "NXDN": "213", "D-Star": "220", "DMR": "39"}
	badge := func(bg string) l.Style {
		return l.NewStyle().Bold(true).Background(l.Color(bg)).Foreground(l.Color("16"))
	}
	muted := l.NewStyle().Foreground(l.Color("250"))
	number := l.NewStyle().Bold(true).Foreground(l.Color("231"))
	var rows []string
	line := ""
	used := 0
	flush := func() {
		if used > 0 {
			rows = append(rows, line)
			line = ""
			used = 0
		}
	}
	token := func(value string, style l.Style, gap int) {
		if used+gap+len(value) > width {
			flush()
		}
		if used == 0 {
			gap = 1
		}
		line += strings.Repeat(" ", gap) + style.Render(value)
		used += gap + len(value)
	}
	for i, section := range append(append([]string{}, m.groups...), bm) {
		if section == "" {
			continue
		}
		if i == len(m.groups) {
			flush()
		}
		mode, rest, _ := strings.Cut(section, " ")
		label := mode
		if mode == "DMR" {
			label = "DMR BM"
			rest = strings.TrimPrefix(rest, "BM ")
		}
		token(label, badge(badges[mode]), 2)
		words := strings.Fields(strings.ReplaceAll(rest, ",", " "))
		if mode == "D-Star" && len(words) > 1 {
			words = []string{words[0], strings.Join(words[1:], " ")}
		}
		for j, v := range words {
			if !digits.MatchString(v) && !(mode == "D-Star" && j == 1) {
				token(v, muted, 1)
				continue
			}
			style := number
			for _, r := range m.active {
				if r.Mode == mode && (r.Target == "TG "+v || (mode == "D-Star" && r.Target == v)) {
					style = badge("46")
					v = ">" + v
					break
				}
			}
			token(v, style, 1)
		}
	}
	flush()
	return rows
}

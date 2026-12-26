package main

import (
	tea "charm.land/bubbletea/v2"
	l "charm.land/lipgloss/v2"
	"context"
	"flag"
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"os"
	"strings"
	"time"
)

type model struct {
	groups                          []string
	bmID, bm                        string
	poll                            bool
	notify                          bool
	alert                           string
	until                           time.Time
	intro                           int
	w, h, tab, theme, offset, ticks int
	demo, help                      bool
	status                          string
	ch                              chan packet
	active                          map[string]*contact
	rows                            []contact
	links                           map[string]string
	health                          health
	trend                           string
}
type tick time.Time
type offline struct{}

func pulse() tea.Cmd { return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tick(t) }) }
func (m model) wait() tea.Msg {
	p, ok := <-m.ch
	if !ok {
		return offline{}
	}
	return p
}
func (m model) Init() tea.Cmd {
	cmds := []tea.Cmd{pulse()}
	if m.poll && m.bmID != "" {
		cmds = append(cmds, query(m.bmID))
	}
	if !m.demo {
		cmds = append(cmds, m.wait)
	}
	if m.intro > 0 {
		cmds = append(cmds, advance)
	}
	return tea.Batch(cmds...)
}

type frame struct{}

func advance() tea.Msg { time.Sleep(60 * time.Millisecond); return frame{} }

var logo = []string{"#       ###    ####  #####   ###    ####   ### ", "#      #   #  #        #    #   #  #      #   #", "#      #   #  #        #    #   #  #      #   #", "#      #####   ###     #    #   #   ###   #   #", "#      #   #      #    #    # # #      #  #   #", "#      #   #      #    #    #  #       #  #   #", "#####  #   #  ####     #     ## #  ####    ### "}

func (m *model) simulate() {
	m.trend = "▁▂▂▃▄▆▅▃▂▃▅▄▃▂▁▂"
	names := []string{"K9ABC", "W9XYZ", "K0QSO", "N0TEST"}
	for i := 0; i < 4; i++ {
		mode := []string{"DMR", "D-Star", "NXDN", "P25"}[i]
		m.links[gateways[i]] = []string{"Example master   linking", "REF030 C   established", "TG 10200   linking", "TG 65000   linking"}[i]
		m.rows = append(m.rows, contact{Callsign: names[i], Mode: mode, Target: []string{"TG 91", "REF030 C", "TG 65000", "TG 10200"}[i], Source: "network", Timestamp: time.Now().Add(-time.Duration(1+i) * time.Minute), Duration: 11.3})
	}
	m.active["DMR2"] = &contact{Callsign: "K9ABC", Mode: "DMR", Slot: "2", Target: "TG 91", Source: "RF", Timestamp: time.Now()}
	m.health = health{"104°F", "0.35  0.21  0.18", "38%", "-45 dBm", "2h15m", "Demo Raspberry Pi", "Demo", "25% used", "1% used", .38}
}
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case reply:
		if v.id == m.bmID {
			m.bm = string(v.result)
		}
	case frame:
		if m.intro > 0 {
			m.intro++
			if m.intro <= 14 {
				return m, advance
			}
			m.intro = 0
		}
	case tea.WindowSizeMsg:
		m.w = v.Width
		m.h = v.Height
	case packet:
		started := m.feed(v)
		if m.notify && started != nil {
			m.status = "MQTT"
			cmd := m.announce(started, false)
			return m, tea.Batch(cmd, m.wait)
		}
		m.status = "MQTT"
		return m, m.wait
	case offline:
		m.status = "FEED CLOSED"
		clear(m.active)
	case tick:
		m.ticks++
		oldID := m.bmID
		if m.demo {
			r := m.active["DMR2"]
			level := float64(-72 - m.ticks%8)
			r.RSSI = &level
		}
		for k, r := range m.active {
			if !m.demo && time.Since(r.Timestamp) > 10*time.Minute {
				delete(m.active, k)
			}
		}
		if m.ticks%5 == 0 && !m.demo {
			m.health = sample()
			m.groups, m.bmID = localGroups(read)
		}
		if m.ticks%5 == 0 {
			var load float64
			if n, _ := fmt.Sscan(m.health.load, &load); n == 1 {
				a := []rune(m.trend)
				a = append(a, []rune("▁▂▃▄▅▆▇█")[max(0, min(7, int(load*2)))])
				m.trend = string(a[max(0, len(a)-28):])
			}
		}
		if m.bmID != oldID {
			m.bm = ""
		}
		if m.poll && m.bmID != "" && (m.ticks%60 == 0 || m.bmID != oldID) {
			return m, tea.Batch(pulse(), query(m.bmID))
		}
		return m, pulse()
	case tea.KeyPressMsg:
		m.intro = 0
		switch v.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "?":
			m.help = !m.help
		case "esc":
			m.help = false
		case "n":
			m.notify = !m.notify
			m.alert = ""
		case "t":
			if m.notify {
				cmd := m.announce(&contact{Callsign: "K9ABC", Mode: "DMR", Slot: "2", Target: "TG 91"}, true)
				return m, cmd
			}
		case "c":
			m.theme = (m.theme + 1) % len(themes)
		case "tab", "right":
			m.tab = (m.tab + 1) % 4
			m.offset = 0
		case "shift+tab", "left":
			m.tab = (m.tab + 3) % 4
			m.offset = 0
		case "1", "2", "3", "4":
			m.tab = int(v.String()[0] - '1')
			m.offset = 0
		case "down", "j":
			m.tab = 1
			m.offset = min(max(0, len(m.rows)-1), m.offset+1)
		case "up", "k":
			m.offset = max(0, m.offset-1)
		case "g", "home":
			m.offset = 0
		}
	}
	return m, nil
}

var themes = [][3]string{{"Signal", "51", "46"}, {"Amber", "214", "226"}, {"Ocean", "39", "117"}, {"Violet", "207", "183"}, {"Ice", "153", "231"}, {"Phosphor", "46", "120"}}

func (m model) View() tea.View {
	w := min(m.w, 116)
	h := m.h
	view := func(s string) tea.View { v := tea.NewView(s); v.AltScreen = true; return v }
	if w < 36 || h < 10 {
		return view("Resize to 36×10   q quit")
	}
	th := themes[m.theme]
	style := func(c string) l.Style { return l.NewStyle().Foreground(l.Color(c)).Bold(true) }
	a, b, dim := style(th[1]), style(th[2]), style("245")
	badge := l.NewStyle().Background(l.Color(th[1])).Foreground(l.Color("16")).Bold(true)
	if m.intro > 0 && w >= len(logo[0])+2 && h >= 12 {
		width := len(logo[0])
		edge := min(width, m.intro*4)
		cut := max(0, edge-4)
		left := strings.Repeat(" ", (w-width)/2)
		var rows []string
		for _, r := range logo {
			rows = append(rows, left+a.Render(strings.ReplaceAll(r[:cut], "#", "█"))+b.Render(strings.ReplaceAll(r[cut:edge], "#", "█")))
		}
		rows = append(rows, "", left+b.Render(strings.Repeat("─", edge)), left+a.Render(l.PlaceHorizontal(width, l.Center, "PI-STAR   /   GO DASHBOARD")))
		return view(strings.Repeat("\n", (h-len(rows))/2) + strings.Join(rows, "\n"))
	}
	lines := []string{}
	add := func(s string) { lines = append(lines, ansi.Truncate(s, w-1, "…")) }
	add(badge.Render(" LASTQSO ") + b.Render("  "+m.status) + "   " + dim.Render(time.Now().Format("15:04:05")+"   "+th[0]))
	tabs := ""
	for i, name := range []string{"Radio", "Heard", "Links", "System"} {
		t := fmt.Sprintf(" %d %s ", i+1, name)
		if w < 45 {
			t = " " + name + " "
		}
		if i == m.tab {
			tabs += badge.Render(t)
		} else {
			tabs += dim.Render(t)
		}
	}
	add(tabs)
	rule := func() { add(dim.Render(strings.Repeat("─", w-1))) }
	rule()
	field := func(k, s string) { add(dim.Render(fmt.Sprintf(" %-12s", k)) + a.Render(s)) }
	z := m.health
	groupRows := func() {

		bm := m.bm
		if !m.demo && m.bmID == "" {
			bm = ""
		} else if bm == "" {
			bm = "DMR BM use -p"
			if m.poll {
				bm = "DMR BM loading"
			}
		}
		for _, line := range m.groupDisplay(bm, w-1) {
			add(line)
		}
	}
	if m.help {
		for _, s := range []string{"KEYBOARD", "Tab / arrows    Change page", "1–4             Jump to page", "J / K           Scroll contacts", "G               Newest contact", "C               Change palette", "? / Esc         Close help", "N               Toggle alerts", "T               Test enabled alerts", "Q               Exit"} {
			add(a.Render(s))
		}
	} else {
		switch m.tab {
		case 0, 1:
			if m.tab == 0 {
				var r *contact
				state := "LAST HEARD"
				for _, c := range m.active {
					if r == nil || c.Timestamp.After(r.Timestamp) {
						r = c
						state = "ON AIR"
					}
				}
				if r == nil && len(m.rows) > 0 {
					r = &m.rows[0]
				}
				if r == nil {
					add(a.Render(" Waiting for radio activity"))
				} else {
					dur := r.Duration
					if state == "ON AIR" {
						dur = time.Since(r.Timestamp).Seconds()
					}
					slot := ""
					if r.Slot != "" {
						slot = " TS" + r.Slot
					}
					add(b.Render(" "+state) + "   " + a.Render(r.Mode+slot) + "   " + strings.ToUpper(r.Source) + fmt.Sprintf("   %.1fs", dur))
					add(badge.Render(" "+r.Callsign+" ") + "  →  " + b.Render(r.Target))
					stats := r.Timestamp.Local().Format(" 15:04:05")
					if r.BER != nil {
						stats += fmt.Sprintf("   BER %.1f%%", *r.BER)
					}
					if r.RSSI != nil {
						stats += fmt.Sprintf("   RSSI %.0f dBm", *r.RSSI)
					}
					add(stats)
				}
				if h >= 17 {
					groupRows()
				}
				if h >= 14 {
					rule()
					add(a.Render(" CPU " + z.temp + "   RAM " + z.ram + "   Wi-Fi " + z.wifi))
					if w >= 58 {
						add(" Load " + z.load + "   Up " + z.up)
					}
					rule()
				}
			}
			add(dim.Render(" TIME      FROM        MODE    TARGET"))
			for _, r := range m.rows[min(m.offset, len(m.rows)):] {
				if len(lines) >= h-2 {
					break
				}
				add(" " + r.Timestamp.Local().Format("15:04:05") + "  " + b.Render(fmt.Sprintf("%-11.11s ", r.Callsign)) + fmt.Sprintf("%-7s ", r.Mode) + r.Target)
			}
		case 2:
			groupRows()
			rule()
			add(a.Render(" GATEWAY EVENTS"))
			add(dim.Render(" Retained events may be stale."))
			for _, n := range gateways {
				s := m.links[n]
				if s == "" {
					s = "No event"
				}
				field(strings.ToUpper(n), s)
			}
		case 3:
			field("Board", z.board)
			field("Alpine", z.os)
			field("Uptime", z.up)
			field("CPU", z.temp)
			field("Load", z.load)
			field("1m trend", m.trend)
			n := int(z.mem * 16)
			field("Memory", z.ram+" "+strings.Repeat("█", n)+strings.Repeat("░", 16-n))
			field("Root", z.root)
			field("Data", z.data)
			field("Wi-Fi", z.wifi)
		}
	}
	lines = lines[:min(len(lines), h-1)]
	for len(lines) < h-1 {
		lines = append(lines, "")
	}
	hint := "N off"
	if m.notify {
		hint = "N on"
	}
	if m.alert != "" && time.Now().Before(m.until) {
		add(badge.Render(" " + m.alert + " "))
	} else {
		add(a.Render(" " + hint + "  Q quit  Tab next  C color  ? help"))
	}
	return view(strings.Join(lines, "\n"))
}
func main() {
	poll := flag.Bool("p", false, "query BrandMeister device profile every minute")
	notify := flag.Bool("notify", false, "enable desktop QSO alerts via OSC 777")
	demo := flag.Bool("demo", false, "sample data only")
	skip := flag.Bool("no-splash", false, "skip startup animation")
	flag.BoolVar(skip, "l", false, "skip startup animation")
	tab := flag.Int("tab", 1, "starting page (1–4)")
	theme := flag.String("theme", "signal", "signal, amber, ocean, violet, ice or phosphor")
	flag.Parse()
	if *tab < 1 || *tab > 4 {
		flag.Usage()
		os.Exit(2)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := model{notify: *notify, demo: *demo, active: map[string]*contact{}, links: map[string]string{}, ch: make(chan packet, 128)}
	m.tab = *tab - 1
	m.theme = -1
	for i, p := range themes {
		if strings.EqualFold(*theme, p[0]) {
			m.theme = i
		}
	}
	if m.theme < 0 {
		flag.Usage()
		os.Exit(2)
	}
	if !*skip && os.Getenv("TERM") != "dumb" {
		m.intro = 1
	}
	if *demo {
		m.status = "DEMO"
		m.simulate()
		m.groups = []string{"P25 static 10200", "NXDN static 65000", "D-Star startup REF030 C"}
		m.bm = "DMR BM static 91 93  dynamic 3100"
	} else {
		m.status = "WAITING"
		m.health = sample()
		m.groups, m.bmID = localGroups(read)
		m.rows = history()
		m.poll = *poll
		go subscribe(ctx, m.ch)
	}
	if _, e := tea.NewProgram(m).Run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
	}
}

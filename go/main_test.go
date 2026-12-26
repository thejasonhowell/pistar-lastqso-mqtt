package main

import (
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestFeed(t *testing.T) {
	m := model{active: map[string]*contact{}, links: map[string]string{}}
	for _, s := range []string{`{"DMR":{"action":"start","slot":2,"src_info":"K9ABC Demo","dst_id":91,"group":"yes"}}`, `{"RSSI":{"mode":"DMR","slot":2,"value":73}}`, `{"DMR":{"action":"end","slot":2}}`} {
		m.feed(packet{"host/json", []byte(s)})
	}
	if len(m.rows) != 1 || m.rows[0].Target != "TG 91" || *m.rows[0].RSSI != -73 || len(m.active) != 0 {
		t.Fatal(m.rows)
	}
	m.feed(packet{"dmr-gateway/json", []byte(`{"link":{"action":"linking","network":"Example"}}`)})
	if !strings.Contains(m.links["dmr"], "Example") {
		t.Fatal(m.links)
	}
}
func TestSize(t *testing.T) {
	m := model{active: map[string]*contact{}, links: map[string]string{}}
	m.simulate()
	for _, m.w = range []int{36, 60, 80, 120} {
		for _, m.h = range []int{10, 24, 36} {
			for m.tab = 0; m.tab < 4; m.tab++ {
				rows := strings.Split(m.View().Content, "\n")
				if len(rows) != m.h {
					t.Fatal(m.h)
				}
				for _, r := range rows {
					if ansi.StringWidth(r) >= m.w {
						t.Fatal(r)
					}
				}
			}
		}
	}
}

func TestIntro(t *testing.T) {
	m := model{intro: 1, w: 80, h: 24}
	first := m.View().Content
	for i := 0; i < 13; i++ {
		next, _ := m.Update(frame{})
		m = next.(model)
	}
	if m.View().Content == first || !strings.Contains(first, "GO DASHBOARD") {
		t.Fatal("missing animation")
	}
	next, _ := m.Update(frame{})
	if next.(model).intro != 0 {
		t.Fatal("splash did not end")
	}
}

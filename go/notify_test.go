package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestAlert(t *testing.T) {
	m := model{active: map[string]*contact{}}
	start := packet{"host/json", []byte(`{"DMR":{"action":"start","slot":2,"src_callsign":"K9ABC","dst_id":91,"group":"yes"}}`)}
	r := m.feed(start)
	if r == nil || m.feed(start) != nil {
		t.Fatal("start detection")
	}
	if m.feed(packet{"host/json", []byte(`{"DMR":{"action":"end","slot":2}}`)}) != nil || m.feed(start) == nil {
		t.Fatal("next call")
	}
	r.Target = "TG 91;\x1b\x07"
	msg := fmt.Sprint(m.announce(r, false)())
	if !strings.Contains(msg, "K9ABC  DMR TS2  TG 91") || strings.Count(msg, "\x1b") != 1 || strings.Count(msg, ";") != 3 || strings.Count(msg, "\x07") != 1 || !strings.Contains(msg, "TG 91\x07") {
		t.Fatal(msg)
	}
}

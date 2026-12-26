package main

import (
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestGroupDisplay(t *testing.T) {
	m := model{groups: []string{"P25 static 10,91", "NXDN static 10,91", "D-Star startup REF030 C"}, active: map[string]*contact{"P25": {Mode: "P25", Target: "TG 91"}}}
	for _, width := range []int{79, 115} {
		rows := m.groupDisplay("DMR BM static 91 911  dynamic 10", width)
		text := ansi.Strip(strings.Join(rows, "\n"))
		if strings.Count(text, ">91") != 1 || !strings.Contains(text, "P25 static 10 >91") {
			t.Fatal(text)
		}
		for _, s := range rows {
			if ansi.StringWidth(s) > width {
				t.Fatal(s)
			}
		}
	}
}

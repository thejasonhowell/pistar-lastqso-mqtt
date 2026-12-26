package main

import "testing"

func TestSubscriptions(t *testing.T) {
	files := map[string]string{"/etc/mmdvmhost/MMDVM-Host.ini": "[General]\nId=123\n[DMR]\nEnable=1\n[P25]\nEnable=1", "/etc/dmrclients/DMRGateway.ini": "[DMR Network 1]\nEnabled=1\nName=BM_test\nId=12345", "/etc/p25clients/P25Gateway.ini": "[Network]\nStatic=91, 93"}
	rows, id := localGroups(func(path string) string { return files[path] })
	if len(rows) != 1 || rows[0] != "P25 static 91,93" || id != "12345" {
		t.Fatal(rows, id)
	}
	if profile([]byte(`{"staticSubscriptions":[{"talkgroup":"91"}],"dynamicSubscriptions":[{"talkgroup":93}],"autoStatic":{"talkgroup":9}}`)) != "DMR BM static 91  dynamic 93  autoStatic 9" {
		t.Fatal("profile")
	}
}

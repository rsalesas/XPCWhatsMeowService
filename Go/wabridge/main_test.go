package main

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"go.mau.fi/whatsmeow/store"
)

func TestParseOSVersion(t *testing.T) {
	for release, want := range map[string][3]uint32{
		"15.6.1":  {15, 6, 1},
		"27.2":    {27, 2, 0},
		"26":      {26, 0, 0},
		"14.5\n":  {14, 5, 0},
		"":        {14, 0, 0},
		"beta":    {14, 0, 0},
		"1.2.3.4": {14, 0, 0},
	} {
		if got := parseOSVersion(release); got != want {
			t.Errorf("parseOSVersion(%q) = %v, want %v", release, got, want)
		}
	}
}

// Both places WhatsApp reads a version from carry the Mac's own.
func TestDevicePropsCarryThisMacsVersion(t *testing.T) {
	out, err := exec.Command("/usr/bin/sw_vers", "-productVersion").Output()
	if err != nil {
		t.Fatal(err)
	}
	want := parseOSVersion(string(out))

	configureDeviceProps(startOptions{DeviceName: "macOS"})

	if got := store.DeviceProps.GetOs(); got != "macOS" {
		t.Errorf("Os = %q", got)
	}
	v := store.DeviceProps.GetVersion()
	if got := [3]uint32{v.GetPrimary(), v.GetSecondary(), v.GetTertiary()}; got != want {
		t.Errorf("DeviceProps.Version = %v, want %v", got, want)
	}
	dotted := strings.Trim(fmt.Sprint(want), "[]")
	dotted = strings.ReplaceAll(dotted, " ", ".")
	if got := store.BaseClientPayload.GetUserAgent().GetOsVersion(); got != dotted {
		t.Errorf("UserAgent.OsVersion = %q, want %q", got, dotted)
	}
}

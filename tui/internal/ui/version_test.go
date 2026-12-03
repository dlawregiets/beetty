package ui

import (
	"runtime/debug"
	"testing"
)

func TestBuildVersion(t *testing.T) {
	dev := debug.Module{Version: "(devel)"}
	rev := []debug.BuildSetting{{Key: "vcs.revision", Value: "0123456789abcdef"}}
	dirty := &debug.BuildInfo{
		Main:     dev,
		Settings: append(rev, debug.BuildSetting{Key: "vcs.modified", Value: "true"}),
	}
	clean := &debug.BuildInfo{Main: dev, Settings: rev}

	cases := []struct {
		name    string
		stamped string
		info    *debug.BuildInfo
		want    string
	}{
		{"a stamped release keeps its version", "1.8.3", dirty, "1.8.3"},
		{"an installed module reports its version", "dev", &debug.BuildInfo{Main: debug.Module{Version: "v1.8.3"}}, "1.8.3"},
		{"a checkout reports its commit", "dev", clean, "dev-0123456"},
		{"a checkout with uncommitted changes is dirty", "dev", dirty, "dev-0123456-dirty"},
		{"an empty stamp counts as unstamped", "", dirty, "dev-0123456-dirty"},
		{"no vcs and no version", "dev", &debug.BuildInfo{Main: dev}, "dev"},
		{"no build info at all", "dev", nil, "dev"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := buildVersion(c.stamped, c.info); got != c.want {
				t.Errorf("buildVersion(%q, ...) = %q, want %q", c.stamped, got, c.want)
			}
		})
	}
}

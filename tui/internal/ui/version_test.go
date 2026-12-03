package ui

import (
	"runtime/debug"
	"testing"
)

func TestBuildVersion(t *testing.T) {
	dirty := &debug.BuildInfo{
		Main:     debug.Module{Version: "(devel)"},
		Settings: []debug.BuildSetting{{Key: "vcs.modified", Value: "true"}},
	}
	clean := &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}

	cases := []struct {
		name    string
		stamped string
		info    *debug.BuildInfo
		want    string
	}{
		{"a stamped release keeps its version", "1.8.3", dirty, "1.8.3"},
		{"an installed module reports its version", "dev", &debug.BuildInfo{Main: debug.Module{Version: "v1.8.3"}}, "1.8.3"},
		{"a local build is dev", "dev", clean, "dev"},
		{"a local build with uncommitted changes is dirty", "dev", dirty, "dev-dirty"},
		{"an empty stamp counts as unstamped", "", dirty, "dev-dirty"},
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

package links

import (
	"strings"
	"testing"

	"alert_monitor/internal/timerange"
)

var fixedWindow = timerange.Window{From: 1700000000, To: 1700003600, Live: true}

func TestPageDashboardWindow(t *testing.T) {
	u := Page("dashboard/abc-123/x", map[string]string{"tpl_var_env": "production"}, fixedWindow)
	for _, want := range []string{
		"https://app.datadoghq.com/dashboard/abc-123/x?",
		"from_ts=1700000000000",
		"to_ts=1700003600000",
		"live=true",
		"tpl_var_env=production",
	} {
		if !strings.Contains(u, want) {
			t.Errorf("url missing %q: %s", want, u)
		}
	}
}

func TestPageApmWindow(t *testing.T) {
	u := Page("apm/services/orders", map[string]string{"env": "qa"}, fixedWindow)
	for _, want := range []string{"start=1700000000000", "end=1700003600000", "paused=false", "env=qa"} {
		if !strings.Contains(u, want) {
			t.Errorf("url missing %q: %s", want, u)
		}
	}
	if strings.Contains(u, "from_ts") {
		t.Errorf("apm path should not get dashboard window params: %s", u)
	}
}

func TestPageNoWindow(t *testing.T) {
	u := Page("dashboard/abc-123/x", map[string]string{"tpl_var_env": "test"}, timerange.Window{})
	if strings.Contains(u, "from_ts") || strings.Contains(u, "live=") {
		t.Errorf("zero window should add no time params: %s", u)
	}
}

func TestEnvTag(t *testing.T) {
	cases := map[string]string{"production": "prod", "qa": "qa", "test": "test"}
	for in, want := range cases {
		if got := EnvTag(in); got != want {
			t.Errorf("EnvTag(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHostAlias(t *testing.T) {
	if got := HostAlias("10.0.0.1"); got != "ip-10-0-0-1.ec2.internal" {
		t.Errorf("HostAlias = %q", got)
	}
}

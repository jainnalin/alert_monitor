package links

import (
	"strings"
	"testing"

	"alert_monitor/internal/timerange"
)

func TestSearchNoWindow(t *testing.T) {
	u := Search([]string{"index=production", "source=prod-orders*"}, timerange.Window{})
	want := "https://splunk.example.com/en-US/app/search/search?q=search+index%3Dproduction+source%3Dprod-orders%2A"
	if u != want {
		t.Errorf("got  %s\nwant %s", u, want)
	}
}

func TestSearchWithWindow(t *testing.T) {
	u := Search([]string{"index=aws"}, timerange.Window{From: 1700000000, To: 1700003600})
	for _, want := range []string{"earliest=1700000000", "latest=1700003600", "q=search+index%3Daws"} {
		if !strings.Contains(u, want) {
			t.Errorf("url missing %q: %s", want, u)
		}
	}
}

func TestAppURL(t *testing.T) {
	form := map[string][]string{
		"form.env":      {"production"},
		"form.service":  {"orders"},
		"form.pathFrag": {"*"},
	}
	u := App("search/service_caller_id", form)
	wantPrefix := "https://splunk.example.com/en-US/app/search/service_caller_id?"
	if !strings.HasPrefix(u, wantPrefix) {
		t.Fatalf("bad prefix: %s", u)
	}
	for _, want := range []string{"form.env=production", "form.service=orders", "form.pathFrag=%2A"} {
		if !strings.Contains(u, want) {
			t.Errorf("url missing %q: %s", want, u)
		}
	}
}

func TestStatic(t *testing.T) {
	u := Static("search/servicemesh_server_logs")
	want := "https://splunk.example.com/en-US/app/search/servicemesh_server_logs"
	if u != want {
		t.Errorf("got %q want %q", u, want)
	}
}

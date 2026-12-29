package links

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"alert_monitor/internal/timerange"
)

const splunkHost = "splunk.example.com"

// EnvTag maps a CLI environment name onto the abbreviated tag used in Splunk
// source paths and ECS cluster names.
func EnvTag(env string) string {
	if env == "production" {
		return "prod"
	}
	return env
}

// HostAlias converts an IPv4 address into the EC2-style hostname Splunk
// records for it, e.g. 10.0.0.1 -> ip-10-0-0-1.ec2.internal.
func HostAlias(ip string) string {
	return fmt.Sprintf("ip-%s.ec2.internal", strings.ReplaceAll(ip, ".", "-"))
}

// Search builds a Splunk search URL. terms are "key=value" SPL filters and w
// optionally contributes earliest/latest epoch bounds.
func Search(terms []string, w timerange.Window) string {
	q := url.Values{}
	q.Set("q", "search "+strings.Join(terms, " "))
	if w.From > 0 {
		q.Set("earliest", strconv.FormatInt(w.From, 10))
		q.Set("latest", strconv.FormatInt(w.To, 10))
	}
	return "https://" + splunkHost + "/en-US/app/search/search?" + q.Encode()
}

// App builds a URL for a Splunk app view, e.g. App("search/service_caller_id", form).
func App(path string, form url.Values) string {
	return Static(path) + "?" + form.Encode()
}

// Static returns a bare Splunk app URL with no query string.
func Static(path string) string {
	return "https://" + splunkHost + "/en-US/app/" + path
}

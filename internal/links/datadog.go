// Package links builds Datadog and Splunk URLs.
package links

import (
	"net/url"
	"strconv"
	"strings"

	"alert_monitor/internal/timerange"
)

const datadogHost = "app.datadoghq.com"

// Page returns a Datadog URL for path with the given template variables and
// the active time window appended as query parameters.
func Page(path string, vars map[string]string, w timerange.Window) string {
	q := url.Values{}
	for k, v := range vars {
		q.Set(k, v)
	}
	addWindow(q, path, w)
	return (&url.URL{
		Scheme:   "https",
		Host:     datadogHost,
		Path:     path,
		RawQuery: q.Encode(),
	}).String()
}

func addWindow(q url.Values, path string, w timerange.Window) {
	if w.From <= 0 {
		return
	}
	if strings.Contains(path, "apm") {
		q.Set("start", strconv.FormatInt(w.From*1000, 10))
		q.Set("end", strconv.FormatInt(w.To*1000, 10))
		q.Set("paused", strconv.FormatBool(!w.Live))
		return
	}
	q.Set("from_ts", strconv.FormatInt(w.From*1000, 10))
	q.Set("to_ts", strconv.FormatInt(w.To*1000, 10))
	q.Set("live", strconv.FormatBool(w.Live))
}

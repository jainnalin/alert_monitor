// Package timerange parses user-supplied time windows into unix epoch bounds.
package timerange

import (
	"log/slog"
	"strconv"
	"strings"
	"time"
)

// Window is a half-open-ish time range: From/To are unix seconds, Live marks
// a still-updating window (relative offsets) versus a fixed historical range.
type Window struct {
	From int64
	To   int64
	Live bool
}

var relativeUnits = []struct {
	suffix string
	secs   int64
}{
	{"mo", 2629743},
	{"m", 60},
	{"h", 3600},
	{"d", 86400},
}

var months = map[string]time.Month{
	"jan": time.January, "january": time.January,
	"feb": time.February, "february": time.February,
	"mar": time.March, "march": time.March,
	"apr": time.April, "april": time.April,
	"may": time.May,
	"jun": time.June, "june": time.June,
	"jul": time.July, "july": time.July,
	"aug": time.August, "august": time.August,
	"sep": time.September, "sept": time.September, "september": time.September,
	"oct": time.October, "october": time.October,
	"nov": time.November, "november": time.November,
	"dec": time.December, "december": time.December,
}

// Parse converts input like "30m", "2h", "1d", "3mo" or
// "Feb 15, 12:00 am – Feb 16, 11:59 pm" into a Window. Unparseable or empty
// input yields a zero Window so callers fall back to dashboard defaults.
func Parse(input string) Window {
	s := strings.TrimSpace(input)
	if s == "" {
		slog.Warn("no time window provided; using each dashboard's default range")
		return Window{}
	}
	if w, ok := parseRelative(s); ok {
		return w
	}
	if w, ok := parseAbsolute(s); ok {
		return w
	}
	slog.Warn("unrecognized time window; using each dashboard's default range", "input", s)
	return Window{}
}

func parseRelative(s string) (Window, bool) {
	for _, u := range relativeUnits {
		if !strings.HasSuffix(s, u.suffix) {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSuffix(s, u.suffix))
		if err != nil {
			return Window{}, false
		}
		return Window{
			From: time.Now().Unix() - int64(n)*u.secs,
			To:   time.Now().Unix(),
			Live: true,
		}, true
	}
	return Window{}, false
}

type endpoint struct {
	month time.Month
	day   int
	hour  int
	min   int
}

func (e endpoint) at(year int) time.Time {
	return time.Date(year, e.month, e.day, e.hour, e.min, 0, 0, time.Local)
}

func parseAbsolute(s string) (Window, bool) {
	halves := strings.Split(s, "–")
	if len(halves) != 2 {
		return Window{}, false
	}
	from, okFrom := parseEndpoint(strings.TrimSpace(halves[0]))
	to, okTo := parseEndpoint(strings.TrimSpace(halves[1]))
	if !okFrom || !okTo {
		return Window{}, false
	}
	year := time.Now().Year()
	start, end := from.at(year), to.at(year)
	if end.Before(start) {
		end = to.at(year + 1)
	}
	if !end.After(start) {
		return Window{}, false
	}
	return Window{From: start.Unix(), To: end.Unix()}, true
}

func parseEndpoint(s string) (endpoint, bool) {
	f := strings.Fields(s)
	if len(f) != 4 {
		return endpoint{}, false
	}
	month, ok := months[strings.ToLower(f[0])]
	if !ok {
		return endpoint{}, false
	}
	day, err := strconv.Atoi(strings.TrimSuffix(f[1], ","))
	if err != nil {
		return endpoint{}, false
	}
	hour, min, ok := parseClock(f[2], strings.ToLower(f[3]))
	if !ok {
		return endpoint{}, false
	}
	return endpoint{month: month, day: day, hour: hour, min: min}, true
}

func parseClock(clock, meridiem string) (int, int, bool) {
	if meridiem != "am" && meridiem != "pm" {
		return 0, 0, false
	}
	parts := strings.Split(clock, ":")
	if len(parts) != 2 {
		return 0, 0, false
	}
	hour, errH := strconv.Atoi(parts[0])
	min, errM := strconv.Atoi(parts[1])
	if errH != nil || errM != nil || hour < 1 || hour > 12 || min < 0 || min > 59 {
		return 0, 0, false
	}
	switch {
	case meridiem == "pm" && hour != 12:
		hour += 12
	case meridiem == "am" && hour == 12:
		hour = 0
	}
	return hour, min, true
}

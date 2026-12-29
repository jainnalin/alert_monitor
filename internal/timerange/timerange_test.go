package timerange

import (
	"testing"
	"time"
)

func TestParseRelative(t *testing.T) {
	cases := []struct {
		in   string
		secs int64
	}{
		{"30m", 30 * 60},
		{"10m", 10 * 60},
		{"2h", 2 * 3600},
		{"1d", 86400},
		{"3mo", 3 * 2629743},
	}
	for _, c := range cases {
		w := Parse(c.in)
		if !w.Live {
			t.Errorf("Parse(%q): expected Live window", c.in)
		}
		if w.From >= w.To {
			t.Errorf("Parse(%q): From %d should be before To %d", c.in, w.From, w.To)
		}
		want := time.Now().Unix() - c.secs
		if diff := w.From - want; diff < -2 || diff > 2 {
			t.Errorf("Parse(%q): From off by %ds, want ~%d got %d", c.in, diff, want, w.From)
		}
	}
}

func TestParseAbsolute(t *testing.T) {
	w := Parse("Feb 15, 12:00 am – Feb 16, 11:59 pm")
	if w.From <= 0 || w.To <= w.From {
		t.Fatalf("expected valid range, got %+v", w)
	}
	if w.Live {
		t.Error("absolute range should not be Live")
	}
	from := time.Unix(w.From, 0)
	to := time.Unix(w.To, 0)
	if from.Month() != time.February || from.Day() != 15 || from.Hour() != 0 {
		t.Errorf("unexpected From: %v", from)
	}
	if to.Month() != time.February || to.Day() != 16 || to.Hour() != 23 || to.Minute() != 59 {
		t.Errorf("unexpected To: %v", to)
	}
}

func TestParseAbsoluteYearRollover(t *testing.T) {
	w := Parse("Dec 30, 10:00 am – Jan 2, 10:00 am")
	if w.From <= 0 || w.To <= w.From {
		t.Fatalf("expected valid range, got %+v", w)
	}
	from := time.Unix(w.From, 0)
	to := time.Unix(w.To, 0)
	if to.Year() != from.Year()+1 {
		t.Errorf("end year should roll forward: from %v to %v", from, to)
	}
}

func TestParseInvalid(t *testing.T) {
	for _, in := range []string{
		"",
		"garbage",
		"1w",
		"Feb 15, 12:00 am", // single endpoint, no range dash
		"Feb 15, 25:00 am – Feb 16, 11:59 pm",
		"Feb 15, 12:60 am – Feb 16, 11:59 pm",
		"Feb 15, 12:00 xx – Feb 16, 11:59 pm",
		"Feb 15, 12:00 am – Feb 16, 11:59 pm – Mar 1, 1:00 am",
	} {
		if w := Parse(in); w.From != 0 || w.To != 0 || w.Live {
			t.Errorf("Parse(%q) should yield zero Window, got %+v", in, w)
		}
	}
}

func TestParseMeridiem(t *testing.T) {
	w := Parse("Mar 3, 9:00 am – Mar 3, 5:00 pm")
	from := time.Unix(w.From, 0)
	to := time.Unix(w.To, 0)
	if from.Hour() != 9 || to.Hour() != 17 {
		t.Errorf("meridiem conversion wrong: from %v to %v", from, to)
	}
}

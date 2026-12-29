// Package views defines the named link collections alert_monitor can open.
package views

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"slices"
	"strings"

	"alert_monitor/internal/timerange"
)

var (
	ErrInvalidEnv      = errors.New("invalid environment — expected one of: production, qa, test")
	ErrServiceRequired = errors.New("this view requires -service to be set")
	ErrInvalidHost     = errors.New("invalid host — expected an IPv4 address like 10.0.0.1")
	ErrPublicHost      = errors.New("host must be a private IPv4 address")
)

var validEnvs = []string{"production", "qa", "test"}

// Context carries the CLI flags for one run. Window is filled in by Execute.
type Context struct {
	Env     string
	Service string
	Host    string
	Time    string
	Window  timerange.Window
}

// View is a named bundle of links that share one investigation purpose.
// NeedsSvc marks views that operate on a single service (and therefore run
// under the "all" selector). Check is an optional extra validation hook.
type View struct {
	Name     string
	About    string
	NeedsSvc bool
	Gather   func(Context) []string
	Check    func(Context) error
}

// Execute resolves name ("all" expands to every service-scoped view),
// validates the inputs, then hands each gathered URL to emit.
func Execute(name string, c Context, emit func(string) error) error {
	if c.Env == "" {
		c.Env = "production"
	}

	targets, err := resolve(name)
	if err != nil {
		return err
	}
	c.Window = timerange.Parse(c.Time)
	for _, v := range targets {
		if err := validate(v, c); err != nil {
			return err
		}
	}
	for _, v := range targets {
		for _, u := range v.Gather(c) {
			if err := emit(u); err != nil {
				slog.Warn("could not open link", "view", v.Name, "error", err)
			}
		}
	}
	return nil
}

// Names lists every selectable view, "all" first.
func Names() []string {
	out := []string{"all"}
	for _, v := range Catalog {
		out = append(out, v.Name)
	}
	return out
}

func resolve(name string) ([]View, error) {
	if name == "all" {
		var out []View
		for _, v := range Catalog {
			if v.NeedsSvc {
				out = append(out, v)
			}
		}
		return out, nil
	}
	for _, v := range Catalog {
		if v.Name == name {
			return []View{v}, nil
		}
	}
	return nil, fmt.Errorf("unknown view %q — valid values are: %s", name, strings.Join(Names(), ", "))
}

func validate(v View, c Context) error {
	if !slices.Contains(validEnvs, c.Env) {
		return ErrInvalidEnv
	}
	if v.NeedsSvc && c.Service == "" {
		return ErrServiceRequired
	}
	if v.Check != nil {
		return v.Check(c)
	}
	return nil
}

func checkHost(c Context) error {
	if c.Host == "" {
		return nil
	}
	ip := net.ParseIP(c.Host)
	if ip == nil || ip.To4() == nil {
		return ErrInvalidHost
	}
	if !ip.IsPrivate() {
		return ErrPublicHost
	}
	return nil
}

package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"text/tabwriter"

	"alert_monitor/internal/appinfo"
	"alert_monitor/internal/console"
	"alert_monitor/internal/openurl"
	"alert_monitor/internal/views"
)

const helpText = `alert_monitor opens investigation links for common production
questions. Choose a view and every relevant dashboard or log search
opens in your browser at once.

Views:
  all         datadog and splunk for the given -service
  datadog     service metrics, APM and edge-proxy dashboards
  splunk      app logs, stdout logs and caller id for a service
  status      the standard production status dashboard set
  servicemesh servicemesh dashboards and log apps
  webapp      webapp APM, cluster dashboard and endpoint stats
  infra       host, container and overview infrastructure views
  payment     payments service dashboards and log searches`

type options struct {
	plugin  string
	env     string
	service string
	host    string
	window  string
	verbose bool
}

func main() {
	var o options
	fs := flag.NewFlagSet(appinfo.Name, flag.ExitOnError)
	fs.SetOutput(os.Stdout)

	fs.StringVar(&o.plugin, "plugin", "", "view to open: "+strings.Join(views.Names(), ", "))
	fs.StringVar(&o.env, "env", "", "environment to target: production, qa, test")
	fs.StringVar(&o.service, "service", "", "service name (required by service-scoped views)")
	fs.StringVar(&o.host, "host", "", "optional private IPv4 host to narrow splunk results")
	fs.StringVar(&o.window, "time", "", `lookback like "30m"/"2h"/"1d"/"3mo" or "Mar 3, 9:00 am – Mar 4, 5:00 pm"`)
	fs.BoolVar(&o.verbose, "v", false, "print debug diagnostics")
	fs.Usage = func() { printUsage(fs) }

	fs.Parse(os.Args[1:])
	console.Setup(o.verbose, appinfo.Name)

	ctx := views.Context{
		Env:     envOr(o.env, "ENV"),
		Service: envOr(o.service, "SERVICE"),
		Host:    envOr(o.host, "HOST"),
		Time:    envOr(o.window, "TIME"),
	}
	if err := views.Execute(envOr(o.plugin, "PLUGIN"), ctx, openurl.Open); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}

func envOr(flagValue, key string) string {
	if flagValue != "" {
		return flagValue
	}
	return os.Getenv(appinfo.EnvPrefix() + "_" + key)
}

func printUsage(fs *flag.FlagSet) {
	fmt.Fprintln(fs.Output(), helpText)
	fmt.Fprintln(fs.Output())
	fmt.Fprintln(fs.Output(), "Options:")
	w := tabwriter.NewWriter(fs.Output(), 0, 4, 2, ' ', 0)
	fs.VisitAll(func(f *flag.Flag) {
		fmt.Fprintf(w, "  -%s\t%s", f.Name, f.Usage)
		if f.DefValue != "" && f.DefValue != "false" {
			fmt.Fprintf(w, " (default %s)", f.DefValue)
		}
		fmt.Fprintln(w)
	})
	w.Flush()
	if p := appinfo.EnvPrefix(); p != "" {
		fmt.Fprintf(fs.Output(), "\nAny option can also be set via an %s_<OPTION> environment variable.\n", p)
	}
}

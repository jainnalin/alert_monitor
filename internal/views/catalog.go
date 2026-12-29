package views

import (
	"fmt"
	"net/url"
	"time"

	"alert_monitor/internal/links"
	"alert_monitor/internal/timerange"
)

// Catalog is the ordered list of views. Order determines the order links
// open for the "all" selector.
var Catalog = []View{
	{Name: "datadog", About: "service metrics, APM and edge-proxy dashboards for one service", NeedsSvc: true, Gather: gatherDatadog},
	{Name: "splunk", About: "app, stdout and caller-id log searches for one service", NeedsSvc: true, Check: checkHost, Gather: gatherSplunk},
	{Name: "status", About: "the production status-review dashboard set", Gather: gatherStatus},
	{Name: "servicemesh", About: "servicemesh dashboards and log apps", Gather: gatherServiceMesh},
	{Name: "webapp", About: "webapp APM, cluster dashboard and endpoint stats", Gather: gatherWebapp},
	{Name: "infra", About: "host, container and overview infrastructure dashboards", Gather: gatherInfra},
	{Name: "payment", About: "payments service dashboards and log searches", Gather: gatherPayment},
}

type dashSpec struct {
	path string
	key  string
}

func dashURLs(specs []dashSpec, env string, w timerange.Window) []string {
	out := make([]string, 0, len(specs))
	for _, s := range specs {
		out = append(out, links.Page(s.path, map[string]string{s.key: env}, w))
	}
	return out
}

func callerID(env, service string) string {
	return links.App("search/service_caller_id", url.Values{
		"form.timeRange.earliest": {"-4h@m"},
		"form.timeRange.latest":   {"now"},
		"form.env":                {env},
		"form.service":            {service},
		"form.pathFrag":           {"*"},
	})
}

func appLogTerms(env, service, host string) []string {
	terms := []string{
		"index=" + env,
		"source=" + links.EnvTag(env) + "-" + service + "*",
	}
	if host != "" {
		terms = append(terms, "host="+host)
	}
	return terms
}

// --- service-scoped views -------------------------------------------------

func ddMetrics(env, service string, w timerange.Window) string {
	if service == "all" {
		service = "*"
	}
	return links.Page("dashboard/ggg-000-hhh/service-metrics-overview", map[string]string{
		"tpl_var_docker_name":      "monitor-" + service,
		"tpl_var_ecs_service_name": service,
		"tpl_var_gateway_zone":     service,
		"tpl_var_service":          service,
		"tpl_var_env":              env,
	}, w)
}

func ddApm(env, service string, w timerange.Window) string {
	path := "apm/services"
	if service != "all" {
		path += "/" + service
	}
	return links.Page(path, map[string]string{"env": env}, w)
}

func ddEdgeProxy(env, service string, w timerange.Window) string {
	deploy := "egress_" + service + "*"
	if service == "all" {
		deploy = "egress_*"
		service = "*"
	}
	return links.Page("dashboard/hhh-111-iii/edge-proxy-sidecar-metrics", map[string]string{
		"tpl_var_my_deploy":       deploy,
		"tpl_var_my_service_name": service,
		"tpl_var_environment":     env,
	}, w)
}

func gatherDatadog(c Context) []string {
	return []string{
		ddMetrics(c.Env, c.Service, c.Window),
		ddApm(c.Env, c.Service, c.Window),
		ddEdgeProxy(c.Env, c.Service, c.Window),
	}
}

func gatherSplunk(c Context) []string {
	host := ""
	if c.Host != "" {
		host = links.HostAlias(c.Host)
	}
	stdoutSource := fmt.Sprintf("%s-logfilter:/monitor/%s/%s-%s*/%s-%s*",
		c.Env, c.Env, links.EnvTag(c.Env), c.Service, links.EnvTag(c.Env), c.Service)
	return []string{
		links.Search(appLogTerms(c.Env, c.Service, host), c.Window),
		links.Search([]string{"index=aws", "source=" + stdoutSource}, c.Window),
		callerID(c.Env, c.Service),
	}
}

// --- environment-scoped views ----------------------------------------------

var statusPages = []dashSpec{
	{"dashboard/ggg-000-hhh/service-metrics-overview", "tpl_var_env"},
	{"dashboard/iii-222-jjj/platform-overview", "tpl_var_env"},
	{"dashboard/jjj-333-kkk/webapp", "tpl_var_env"},
	{"dashboard/kkk-444-lll/autoscaling-health", "tpl_var_environment"},
	{"dashboard/lll-555-mmm/ops-database-table-utilization", "tpl_var_environment"},
	{"dashboard/nnn-666-ooo/edge-proxy-metrics", "tpl_var_environment"},
	{"dashboard/def-456-uvw/ops-servicemesh", "tpl_var_env"},
}

func gatherStatus(c Context) []string {
	return dashURLs(statusPages, c.Env, c.Window)
}

var infraPages = []dashSpec{
	{"dashboard/aaa-111-bbb/infra-overview", "tpl_var_env"},
	{"dashboard/ccc-222-ddd/host-metrics", "tpl_var_environment"},
	{"dashboard/eee-333-fff/container-health", "tpl_var_env"},
}

func gatherInfra(c Context) []string {
	return dashURLs(infraPages, c.Env, c.Window)
}

func gatherServiceMesh(c Context) []string {
	tag := links.EnvTag(c.Env)
	cluster := tag + "-servicemesh-c1-use1"
	meshVars := map[string]string{"tpl_var_cluster": cluster, "tpl_var_env": c.Env}
	noWindow := timerange.Window{}
	return []string{
		links.Page("dashboard/abc-123-xyz/servicemesh", meshVars, noWindow),
		links.Page("dashboard/def-456-uvw/ops-servicemesh", meshVars, noWindow),
		links.Search([]string{"index=" + c.Env + "_servicemesh"}, noWindow),
		links.Static("search/servicemesh_server_logs"),
		links.Static("search/servicemesh_subscription_stats"),
	}
}

func gatherWebapp(c Context) []string {
	tag := links.EnvTag(c.Env)
	w := c.Window
	if w.From == 0 {
		now := time.Now()
		w = timerange.Window{From: now.Add(-5 * time.Minute).Unix(), To: now.Unix()}
	}
	return []string{
		ddApm(c.Env, "webapp", c.Window),
		links.Page("dashboard/jjj-333-kkk/webapp", map[string]string{
			"tpl_var_web_ecs_cluster":    tag + "-webapp-2-0",
			"tpl_var_nonweb_ecs_cluster": tag + "-webapp-nonweb-2-0",
			"tpl_var_env":                c.Env,
		}, c.Window),
		links.Search([]string{"index=" + c.Env + "_webapp"}, w),
		links.Static("search/webapp_web_endpoint_stats"),
	}
}

func gatherPayment(c Context) []string {
	return []string{
		ddApm(c.Env, "payments", c.Window),
		ddMetrics(c.Env, "payments", c.Window),
		ddEdgeProxy(c.Env, "payments", c.Window),
		links.Page("dashboard/mmm-444-nnn/payments-overview", map[string]string{
			"tpl_var_env": c.Env,
		}, c.Window),
		links.Search(appLogTerms(c.Env, "payments", ""), c.Window),
		callerID(c.Env, "payments"),
	}
}

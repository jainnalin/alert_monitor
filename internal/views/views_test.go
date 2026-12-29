package views

import (
	"errors"
	"strings"
	"testing"
)

func viewByName(t *testing.T, name string) View {
	t.Helper()
	for _, v := range Catalog {
		if v.Name == name {
			return v
		}
	}
	t.Fatalf("no view named %q", name)
	return View{}
}

func gather(t *testing.T, name string, c Context) []string {
	t.Helper()
	return viewByName(t, name).Gather(c)
}

func assertURLs(t *testing.T, got []string, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d urls, want %d:\n%s", len(got), len(want), strings.Join(got, "\n"))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("url %d:\n got %s\nwant %s", i, got[i], want[i])
		}
	}
}

var prodOrders = Context{Env: "production", Service: "orders"}

func TestDatadogView(t *testing.T) {
	assertURLs(t, gather(t, "datadog", prodOrders),
		"https://app.datadoghq.com/dashboard/ggg-000-hhh/service-metrics-overview?tpl_var_docker_name=monitor-orders&tpl_var_ecs_service_name=orders&tpl_var_env=production&tpl_var_gateway_zone=orders&tpl_var_service=orders",
		"https://app.datadoghq.com/apm/services/orders?env=production",
		"https://app.datadoghq.com/dashboard/hhh-111-iii/edge-proxy-sidecar-metrics?tpl_var_environment=production&tpl_var_my_deploy=egress_orders%2A&tpl_var_my_service_name=orders",
	)
}

func TestDatadogViewWildcardService(t *testing.T) {
	urls := gather(t, "datadog", Context{Env: "qa", Service: "all"})
	assertURLs(t, urls,
		"https://app.datadoghq.com/dashboard/ggg-000-hhh/service-metrics-overview?tpl_var_docker_name=monitor-%2A&tpl_var_ecs_service_name=%2A&tpl_var_env=qa&tpl_var_gateway_zone=%2A&tpl_var_service=%2A",
		"https://app.datadoghq.com/apm/services?env=qa",
		"https://app.datadoghq.com/dashboard/hhh-111-iii/edge-proxy-sidecar-metrics?tpl_var_environment=qa&tpl_var_my_deploy=egress_%2A&tpl_var_my_service_name=%2A",
	)
}

func TestSplunkView(t *testing.T) {
	c := prodOrders
	c.Host = "10.0.0.1"
	assertURLs(t, gather(t, "splunk", c),
		"https://splunk.example.com/en-US/app/search/search?q=search+index%3Dproduction+source%3Dprod-orders%2A+host%3Dip-10-0-0-1.ec2.internal",
		"https://splunk.example.com/en-US/app/search/search?q=search+index%3Daws+source%3Dproduction-logfilter%3A%2Fmonitor%2Fproduction%2Fprod-orders%2A%2Fprod-orders%2A",
		"https://splunk.example.com/en-US/app/search/service_caller_id?form.env=production&form.pathFrag=%2A&form.service=orders&form.timeRange.earliest=-4h%40m&form.timeRange.latest=now",
	)
}

func TestStatusView(t *testing.T) {
	urls := gather(t, "status", Context{Env: "production"})
	want := []string{
		"https://app.datadoghq.com/dashboard/ggg-000-hhh/service-metrics-overview?tpl_var_env=production",
		"https://app.datadoghq.com/dashboard/iii-222-jjj/platform-overview?tpl_var_env=production",
		"https://app.datadoghq.com/dashboard/jjj-333-kkk/webapp?tpl_var_env=production",
		"https://app.datadoghq.com/dashboard/kkk-444-lll/autoscaling-health?tpl_var_environment=production",
		"https://app.datadoghq.com/dashboard/lll-555-mmm/ops-database-table-utilization?tpl_var_environment=production",
		"https://app.datadoghq.com/dashboard/nnn-666-ooo/edge-proxy-metrics?tpl_var_environment=production",
		"https://app.datadoghq.com/dashboard/def-456-uvw/ops-servicemesh?tpl_var_env=production",
	}
	assertURLs(t, urls, want...)
}

func TestServiceMeshView(t *testing.T) {
	assertURLs(t, gather(t, "servicemesh", Context{Env: "production"}),
		"https://app.datadoghq.com/dashboard/abc-123-xyz/servicemesh?tpl_var_cluster=prod-servicemesh-c1-use1&tpl_var_env=production",
		"https://app.datadoghq.com/dashboard/def-456-uvw/ops-servicemesh?tpl_var_cluster=prod-servicemesh-c1-use1&tpl_var_env=production",
		"https://splunk.example.com/en-US/app/search/search?q=search+index%3Dproduction_servicemesh",
		"https://splunk.example.com/en-US/app/search/servicemesh_server_logs",
		"https://splunk.example.com/en-US/app/search/servicemesh_subscription_stats",
	)
}

func TestWebappView(t *testing.T) {
	urls := gather(t, "webapp", Context{Env: "production"})
	if len(urls) != 4 {
		t.Fatalf("got %d urls, want 4", len(urls))
	}
	assertURLs(t, []string{urls[0], urls[1], urls[3]},
		"https://app.datadoghq.com/apm/services/webapp?env=production",
		"https://app.datadoghq.com/dashboard/jjj-333-kkk/webapp?tpl_var_env=production&tpl_var_nonweb_ecs_cluster=prod-webapp-nonweb-2-0&tpl_var_web_ecs_cluster=prod-webapp-2-0",
		"https://splunk.example.com/en-US/app/search/webapp_web_endpoint_stats",
	)
	// the splunk search carries a default 5m window so only its stable
	// prefix can be asserted.
	if !strings.Contains(urls[2], "q=search+index%3Dproduction_webapp") || !strings.Contains(urls[2], "earliest=") {
		t.Errorf("unexpected webapp splunk url: %s", urls[2])
	}
}

func TestInfraView(t *testing.T) {
	assertURLs(t, gather(t, "infra", Context{Env: "test"}),
		"https://app.datadoghq.com/dashboard/aaa-111-bbb/infra-overview?tpl_var_env=test",
		"https://app.datadoghq.com/dashboard/ccc-222-ddd/host-metrics?tpl_var_environment=test",
		"https://app.datadoghq.com/dashboard/eee-333-fff/container-health?tpl_var_env=test",
	)
}

func TestPaymentView(t *testing.T) {
	assertURLs(t, gather(t, "payment", Context{Env: "production"}),
		"https://app.datadoghq.com/apm/services/payments?env=production",
		"https://app.datadoghq.com/dashboard/ggg-000-hhh/service-metrics-overview?tpl_var_docker_name=monitor-payments&tpl_var_ecs_service_name=payments&tpl_var_env=production&tpl_var_gateway_zone=payments&tpl_var_service=payments",
		"https://app.datadoghq.com/dashboard/hhh-111-iii/edge-proxy-sidecar-metrics?tpl_var_environment=production&tpl_var_my_deploy=egress_payments%2A&tpl_var_my_service_name=payments",
		"https://app.datadoghq.com/dashboard/mmm-444-nnn/payments-overview?tpl_var_env=production",
		"https://splunk.example.com/en-US/app/search/search?q=search+index%3Dproduction+source%3Dprod-payments%2A",
		"https://splunk.example.com/en-US/app/search/service_caller_id?form.env=production&form.pathFrag=%2A&form.service=payments&form.timeRange.earliest=-4h%40m&form.timeRange.latest=now",
	)
}

func collect(t *testing.T, name string, c Context) []string {
	t.Helper()
	var got []string
	err := Execute(name, c, func(u string) error {
		got = append(got, u)
		return nil
	})
	if err != nil {
		t.Fatalf("Execute(%q): %v", name, err)
	}
	return got
}

func TestExecuteAllRunsServiceViewsOnly(t *testing.T) {
	urls := collect(t, "all", prodOrders)
	if len(urls) != 6 {
		t.Fatalf("expected 6 urls from datadog+splunk, got %d", len(urls))
	}
	for _, u := range urls {
		if strings.Contains(u, "ops-servicemesh") || strings.Contains(u, "infra-overview") {
			t.Errorf("non-service view leaked into all: %s", u)
		}
	}
}

func TestExecuteUnknownView(t *testing.T) {
	err := Execute("bogus", prodOrders, func(string) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "unknown view") {
		t.Fatalf("expected unknown view error, got %v", err)
	}
}

func TestExecuteInvalidEnv(t *testing.T) {
	err := Execute("status", Context{Env: "staging"}, func(string) error { return nil })
	if !errors.Is(err, ErrInvalidEnv) {
		t.Fatalf("expected ErrInvalidEnv, got %v", err)
	}
}

func TestExecuteDefaultEnv(t *testing.T) {
	urls := collect(t, "status", Context{})
	if len(urls) == 0 || !strings.Contains(urls[0], "tpl_var_env=production") {
		t.Fatalf("expected production default, got %v", urls)
	}
}

func TestExecuteServiceRequired(t *testing.T) {
	for _, name := range []string{"datadog", "splunk", "all"} {
		err := Execute(name, Context{Env: "production"}, func(string) error { return nil })
		if !errors.Is(err, ErrServiceRequired) {
			t.Errorf("%s: expected ErrServiceRequired, got %v", name, err)
		}
	}
}

func TestExecuteHostValidation(t *testing.T) {
	base := Context{Env: "production", Service: "orders"}

	bad := base
	bad.Host = "not-an-ip"
	if err := Execute("splunk", bad, func(string) error { return nil }); !errors.Is(err, ErrInvalidHost) {
		t.Errorf("expected ErrInvalidHost, got %v", err)
	}

	public := base
	public.Host = "8.8.8.8"
	if err := Execute("splunk", public, func(string) error { return nil }); !errors.Is(err, ErrPublicHost) {
		t.Errorf("expected ErrPublicHost, got %v", err)
	}

	ok := base
	ok.Host = "192.168.1.10"
	if err := Execute("splunk", ok, func(string) error { return nil }); err != nil {
		t.Errorf("private host should pass, got %v", err)
	}
}

func TestNames(t *testing.T) {
	names := Names()
	if names[0] != "all" {
		t.Errorf("first name should be all, got %v", names)
	}
	for _, want := range []string{"datadog", "splunk", "status", "servicemesh", "webapp", "infra", "payment"} {
		found := false
		for _, n := range names {
			if n == want {
				found = true
			}
		}
		if !found {
			t.Errorf("Names() missing %q", want)
		}
	}
}

# alert_monitor

A Go CLI that opens the observability links needed to start an
investigation. Pick a view, and the matching Datadog dashboards and
Splunk searches open in browser tabs — no hunting through dropdowns,
no copying timestamps by hand.

## Quick start

```sh
go install ./cmd/alert_monitor
# or
make build && ./bin/alert_monitor -plugin status
```

Every flag can also be supplied as an environment variable named
`ALERT_MONITOR_<FLAG>` (e.g. `ALERT_MONITOR_SERVICE=orders`).

## Usage

```
alert_monitor -plugin <view> [options]
```

| Flag       | Description                                                        |
|------------|--------------------------------------------------------------------|
| `-plugin`  | Which view to open (see below)                                     |
| `-env`     | `production` (default), `qa`, or `test`                            |
| `-service` | Service name — required by `datadog`, `splunk`, and `all`          |
| `-host`    | Private IPv4 host to narrow `splunk` results                       |
| `-time`    | Lookback window or absolute range                                  |
| `-v`       | Verbose diagnostics on stderr                                      |

`-time` accepts relative windows — `30m`, `2h`, `1d`, `3mo` — or an
absolute range such as `"Mar 3, 9:00 am – Mar 4, 5:00 pm"`.

### Views

- `all` — `datadog` + `splunk` for the given `-service`
- `datadog` — service metrics, APM, and edge-proxy dashboards
- `splunk` — app logs, stdout logs, and caller id
- `status` — the standard production status-review dashboards
- `servicemesh` — servicemesh dashboards and log apps
- `webapp` — webapp APM, cluster dashboard, endpoint stats
- `infra` — host, container, and overview infrastructure dashboards
- `payment` — payments-scoped Datadog and Splunk links

### Examples

```sh
alert_monitor -plugin status
alert_monitor -plugin datadog -service checkout-api -env qa
alert_monitor -plugin splunk -service inventory-sync -host 10.0.0.1
alert_monitor -plugin webapp -time 2mo
alert_monitor -plugin infra -time 7d
alert_monitor -plugin all -service notifications-worker
```

## Development

```sh
make test      # go test ./...
make lint      # golangci-lint (fetched via go run)
make build     # bin/alert_monitor for the current platform
make build-all # cross-compile common targets into bin/
make run ARGS="-plugin status"   # build then run
```

Version and build timestamp are injected at compile time via `-ldflags`
into `internal/appinfo`; `make build` fills them in automatically.

## Project layout

- `cmd/alert_monitor` — flag parsing and process wiring
- `internal/views` — the view registry: what each `-plugin` value opens
- `internal/links` — Datadog and Splunk URL builders
- `internal/timerange` — `-time` window parsing
- `internal/console` — slog handler and logging setup
- `internal/openurl` — hands URLs to the OS browser opener
- `internal/appinfo` — build-time name/version metadata

## Adding a view

1. Add an entry to `Catalog` in `internal/views/catalog.go` with a
   `Gather` function returning the URLs to open. Set `NeedsSvc` if the
   view requires `-service` (this also includes it in `all`), and `Check`
   for extra validation.
2. Add coverage in `internal/views/views_test.go`.
3. Document it under "Views" above.
4. `make test` and `make lint` should stay green.

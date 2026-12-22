# Monitoring and Metrics

This document lists the Prometheus metrics exposed by the backend and how to
scrape and visualize them (issue #479).

## Scrape endpoint

The backend exposes Prometheus metrics in text exposition format at:

```
GET /metrics
```

The endpoint is registered in both `backend/main.go` and
`backend/router/router.go` with `promhttp.Handler()`. It returns 200 with
`Content-Type: text/plain; version=0.0.4; charset=utf-8`.

Example Prometheus scrape configuration:

```yaml
scrape_configs:
  - job_name: kor-assetforge
    metrics_path: /metrics
    static_configs:
      - targets: ["backend:8080"]
```

`/metrics/cache` remains a separate JSON endpoint for cache diagnostics and is
not scraped by Prometheus.

## Metric reference

### HTTP metrics

Defined in `backend/handlers/metrics.go` (existing) and
`backend/metrics/metrics.go` + `backend/middleware/metrics.go` (new).

| Metric | Type | Labels | Meaning |
| --- | --- | --- | --- |
| `http_requests_total` | Counter | `method`, `path`, `status` | Requests served, using route templates for `path`. |
| `http_request_duration_seconds` | Histogram | `method`, `path` | Request latency. |
| `assetforge_http_requests_total` | Counter | `method`, `path`, `status` | Requests served by the new middleware. |
| `assetforge_http_request_duration_seconds` | Histogram | `method`, `path`, `status` | Request latency with status code. |
| `assetforge_http_requests_in_flight` | Gauge | — | Requests currently being handled. |

`middleware.PrometheusMetrics()` skips `/metrics` scrapes to avoid feedback.

### Database metrics

Query metrics are recorded by GORM callbacks registered with
`database.RegisterQueryMetrics(db)` in `backend/database/metrics.go`.

| Metric | Type | Labels | Meaning |
| --- | --- | --- | --- |
| `assetforge_db_query_duration_seconds` | Histogram | `operation`, `table` | Duration of create/query/update/delete/row/raw calls. |
| `assetforge_db_query_errors_total` | Counter | `operation`, `table` | Failed GORM calls. |
| `db_pool_open_connections` | Gauge | — | Open `database/sql` connections. |
| `db_pool_in_use_connections` | Gauge | — | Connections in use. |
| `db_pool_idle_connections` | Gauge | — | Idle connections. |
| `db_pool_max_open_connections` | Gauge | — | Configured maximum open connections. |
| `db_pool_wait_count` | Gauge | — | Cumulative connection waits. |
| `db_pool_wait_duration_seconds` | Gauge | — | Cumulative wait time. |
| `db_pool_idle_closed_total` | Gauge | — | Connections closed by idle limits. |
| `db_pool_lifetime_closed_total` | Gauge | — | Connections closed by lifetime limits. |

Pool gauges are collected by `backend/monitoring/db_metrics.go` every 15
seconds.

### Stellar metrics

Defined in `backend/metrics/metrics.go` and `backend/services/stellar/metrics.go`.
`utils.StellarClient` records `get_account_balance` and `invoke_contract`
operations.

| Metric | Type | Labels | Meaning |
| --- | --- | --- | --- |
| `stellar_operations_total` | Counter | `operation`, `status` | Stellar calls by success/error. |
| `stellar_operation_duration_seconds` | Histogram | `operation` | Stellar call latency. |
| `stellar_operation_errors_total` | Counter | `operation`, `error_type` | Errors grouped into timeout, configuration, invalid_request, simulation, submission, or error. |

### Business metrics

Defined in `backend/metrics/business.go` and `backend/metrics/metrics.go`.

| Metric | Type | Labels | Meaning |
| --- | --- | --- | --- |
| `business_assets_created_total` | Counter | `asset_type` | Assets created. |
| `business_transfers_executed_total` | Counter | `status` | Transfers executed. |
| `assets_tokenized_total` | Counter | `asset_type` | Assets tokenized (existing KPI). |
| `marketplace_orders_total` | Counter | `side`, `status` | Marketplace/P2P orders. |
| `transaction_volume_xlm_total` | Counter | `kind` | Cumulative traded volume in XLM. |
| `fees_collected_xlm_total` | Counter | `source` | Cumulative revenue in XLM. |
| `kyc_verifications_total` | Counter | `result` | KYC outcomes. |
| `webhook_deliveries_total` | Counter | `status` | Outgoing webhook attempts. |
| `active_users` | Gauge | `window` | Active users by window. |

Additional error-budget and search/oracle metrics live in `backend/metrics/`.

## Grafana dashboard

Import `monitoring/grafana/dashboard.json` into Grafana. The dashboard includes
panels for:

- HTTP requests by status, P95 latency, and in-flight requests.
- Database query P95 latency, query errors, and connection pool state.
- Stellar operation throughput, latency, and errors by type.
- Business assets created and transfers executed.

Select a Prometheus data source when prompted (`DS_PROMETHEUS` variable).

## Alerting

Existing alert rules in `monitoring/alerts/` and
`monitoring/prometheus-rules.yml` can reference the new metrics. Suggested
exprs:

```promql
# Database query error rate
sum(rate(assetforge_db_query_errors_total[5m])) > 0

# Stellar failure ratio
sum(rate(stellar_operations_total{status="error"}[5m]))
  / sum(rate(stellar_operations_total[5m])) > 0.05

# Requests stuck in flight
assetforge_http_requests_in_flight > 100
```

## Verification

1. Start the backend and call `curl -s localhost:8080/metrics | grep assetforge_`.
2. Confirm `http_requests_total`, `assetforge_http_requests_total`,
   `assetforge_http_request_duration_seconds`, `stellar_operations_total`, and
   the `business_*` families appear.
3. Run a query and confirm `assetforge_db_query_duration_seconds` increases.

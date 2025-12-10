---
canonical: https://grafana.com/docs/alloy/latest/reference/components/otelcol/otelcol.exporter.clickhouse/
description: Learn about otelcol.exporter.clickhouse
labels:
  products:
    - oss
  tags:
    - text: Community
      tooltip: This component is developed, maintained, and supported by the Alloy user community.
title: otelcol.exporter.clickhouse
---

# `otelcol.exporter.clickhouse`

{{< docs/shared lookup="stability/community.md" source="alloy" version="<ALLOY_VERSION>" >}}

`otelcol.exporter.clickhouse` accepts metrics, traces, and logs from other `otelcol` components and sends them to ClickHouse.

{{< admonition type="note" >}}
`otelcol.exporter.clickhouse` is a wrapper over the upstream OpenTelemetry Collector [`clickhouse`][] exporter.
Bug reports or feature requests will be redirected to the upstream repository, if necessary.

[`clickhouse`]: https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/{{< param "OTEL_VERSION" >}}/exporter/clickhouseexporter
{{< /admonition >}}

You can specify multiple `otelcol.exporter.clickhouse` components by giving them different labels.

## Usage

```alloy
otelcol.exporter.clickhouse "<LABEL>" {
  endpoint = "<CLICKHOUSE_ENDPOINT>"
}
```

## Arguments

You can use the following arguments with `otelcol.exporter.clickhouse`:

| Name                 | Type              | Description                                                                   | Default       | Required |
|----------------------|-------------------|-------------------------------------------------------------------------------|---------------|----------|
| `endpoint`           | `string`          | ClickHouse server endpoint. Supports TCP, HTTP, and ClickHouse protocols.     |               | yes      |
| `timeout`            | `duration`        | Timeout for sending data to ClickHouse.                                       | `"5s"`        | no       |
| `username`           | `string`          | Authentication username.                                                      | `""`          | no       |
| `password`           | `string`          | Authentication password.                                                      | `""`          | no       |
| `database`           | `string`          | Database name to export data to.                                              | `"default"`   | no       |
| `logs_table_name`    | `string`          | Table name for logs.                                                          | `"otel_logs"` | no       |
| `traces_table_name`  | `string`          | Table name for traces.                                                        | `"otel_traces"` | no       |
| `metrics_table_name` | `string`          | Table name for metrics (deprecated, use `metrics_tables` block instead).      | `""`          | no       |
| `ttl`                | `duration`        | Data time-to-live. 0 means no expiration.                                    | `"0s"`        | no       |
| `cluster_name`       | `string`          | ClickHouse cluster name. Appends `ON CLUSTER` when creating tables.          | `""`          | no       |
| `create_schema`      | `bool`            | Automatically create database and tables.                                     | `true`        | no       |
| `compress`           | `string`          | Compression algorithm. Options: `none`, `zstd`, `lz4`, `gzip`, `deflate`, `br`. | `"lz4"`     | no       |
| `async_insert`       | `bool`            | Enable asynchronous inserts.                                                  | `true`        | no       |
| `connection_params`  | `map(string)`     | Extra connection parameters (for example, `dial_timeout`, `compression`).     | `{}`          | no       |

## Blocks

You can use the following blocks with `otelcol.exporter.clickhouse`:

| Block                            | Description                                                                    | Required |
|----------------------------------|--------------------------------------------------------------------------------|----------|
| [`debug_metrics`][debug_metrics] | Configures the metrics that this component generates to monitor its state.    | no       |
| [`metrics_tables`][metrics_tables] | Configuration for metric table names by type.                                | no       |
| [`retry_on_failure`][retry_on_failure] | Configuration for retry behavior on failure.                            | no       |
| [`sending_queue`][sending_queue] | Configures batching of data before sending.                                    | no       |
| `sending_queue` > [`batch`][batch] | Configures batching requests based on a timeout and a minimum number of items. | no       |
| [`table_engine`][table_engine]   | Configuration for the ClickHouse table engine.                                 | no       |
| [`tls`][tls]                     | TLS configuration for the ClickHouse connection.                               | no       |

The > symbol indicates deeper levels of nesting.
For example, `sending_queue` > `batch` refers to a `batch` block defined inside a `sending_queue` block.

[debug_metrics]: #debug_metrics
[metrics_tables]: #metrics_tables
[retry_on_failure]: #retry_on_failure
[sending_queue]: #sending_queue
[batch]: #batch
[table_engine]: #table_engine
[tls]: #tls

### `debug_metrics`

{{< docs/shared lookup="reference/components/otelcol-debug-metrics-block.md" source="alloy" version="<ALLOY_VERSION>" >}}

### `metrics_tables`

The `metrics_tables` block configures table names for different metric types.

You can use the following blocks with `metrics_tables`:

| Block                                         | Description                                     | Required |
|-----------------------------------------------|-------------------------------------------------|----------|
| [`gauge`][gauge]                              | Table name configuration for gauge metrics.     | no       |
| [`sum`][sum]                                  | Table name configuration for sum metrics.       | no       |
| [`summary`][summary]                          | Table name configuration for summary metrics.   | no       |
| [`histogram`][histogram]                      | Table name configuration for histogram metrics. | no       |
| [`exponential_histogram`][exponential_histogram] | Table name configuration for exponential histogram metrics. | no |

[gauge]: #gauge
[sum]: #sum
[summary]: #summary
[histogram]: #histogram
[exponential_histogram]: #exponential_histogram

#### `gauge`

The following arguments are supported:

| Name   | Type     | Description                  | Default                 | Required |
|--------|----------|------------------------------|-------------------------|----------|
| `name` | `string` | Table name for gauge metrics. | `"otel_metrics_gauge"` | no       |

#### `sum`

The following arguments are supported:

| Name   | Type     | Description                | Default               | Required |
|--------|----------|----------------------------|-----------------------|----------|
| `name` | `string` | Table name for sum metrics. | `"otel_metrics_sum"` | no       |

#### `summary`

The following arguments are supported:

| Name   | Type     | Description                    | Default                   | Required |
|--------|----------|--------------------------------|---------------------------|----------|
| `name` | `string` | Table name for summary metrics. | `"otel_metrics_summary"` | no       |

#### `histogram`

The following arguments are supported:

| Name   | Type     | Description                      | Default                     | Required |
|--------|----------|----------------------------------|-----------------------------|----------|
| `name` | `string` | Table name for histogram metrics. | `"otel_metrics_histogram"` | no       |

#### `exponential_histogram`

The following arguments are supported:

| Name   | Type     | Description                                  | Default                                     | Required |
|--------|----------|----------------------------------------------|---------------------------------------------|----------|
| `name` | `string` | Table name for exponential histogram metrics. | `"otel_metrics_exponential_histogram"` | no       |

### `retry_on_failure`

The `retry_on_failure` block configures retry behavior for failed requests.

{{< docs/shared lookup="reference/components/otelcol-retry-block.md" source="alloy" version="<ALLOY_VERSION>" >}}

### `sending_queue`

The `sending_queue` block configures queueing and batching for the exporter.

{{< docs/shared lookup="reference/components/otelcol-queue-block.md" source="alloy" version="<ALLOY_VERSION>" >}}

### `batch`

The `batch` block configures batching requests based on a timeout and a minimum number of items.

{{< docs/shared lookup="reference/components/otelcol-queue-batch-block.md" source="alloy" version="<ALLOY_VERSION>" >}}

### `table_engine`

The `table_engine` block configures the ClickHouse table engine.

The following arguments are supported:

| Name     | Type     | Description                          | Default       | Required |
|----------|----------|--------------------------------------|---------------|----------|
| `name`   | `string` | Table engine name.                   | `"MergeTree"` | no       |
| `params` | `string` | Parameters for the table engine.     | `""`          | no       |

### `tls`

The `tls` block configures TLS settings for the ClickHouse connection.

{{< docs/shared lookup="reference/components/otelcol-tls.md" source="alloy" version="<ALLOY_VERSION>" >}}

## Exported fields

The following fields are exported and can be referenced by other components:

| Name    | Type               | Description                                                 |
|---------|--------------------|-------------------------------------------------------------|
| `input` | `otelcol.Consumer` | A value other components can use to send telemetry data to. |

`input` accepts `otelcol.Consumer` data for any telemetry signal (metrics, logs, or traces).

## Component health

`otelcol.exporter.clickhouse` is only reported as unhealthy if given an invalid configuration.

## Debug information

`otelcol.exporter.clickhouse` doesn't expose any component-specific debug information.

## Examples

### Basic configuration

This example shows a basic configuration for exporting metrics, logs, and traces to ClickHouse:

```alloy
otelcol.exporter.clickhouse "default" {
  endpoint = "clickhouse://localhost:9000"
  database = "otel"
  username = "default"
  password = "clickhouse123"
}
```

### Advanced configuration with clustering

This example shows an advanced configuration using a ClickHouse cluster with custom table engines and TTL:

```alloy
otelcol.exporter.clickhouse "clustered" {
  endpoint     = "clickhouse://clickhouse-node1:9000,clickhouse-node2:9000"
  database     = "observability"
  username     = "otel_user"
  password     = "secure_password"
  cluster_name = "production_cluster"
  ttl          = "720h" // 30 days
  compress     = "zstd"

  table_engine {
    name   = "ReplicatedMergeTree"
    params = "'/clickhouse/tables/{shard}/otel', '{replica}'"
  }

  metrics_tables {
    gauge {
      name = "metrics_gauge"
    }
    sum {
      name = "metrics_sum"
    }
    histogram {
      name = "metrics_histogram"
    }
  }

  sending_queue {
    enabled      = true
    num_consumers = 10
    queue_size   = 1000
  }

  retry_on_failure {
    enabled         = true
    initial_interval = "5s"
    max_interval    = "30s"
    max_elapsed_time = "5m"
  }
}
```

### HTTPS with TLS

This example shows how to connect to ClickHouse using HTTPS with TLS:

```alloy
otelcol.exporter.clickhouse "secure" {
  endpoint = "https://clickhouse.example.com:8443"
  database = "telemetry"
  username = "exporter"
  password = "secret"

  tls {
    ca_file   = "/etc/ssl/certs/ca.pem"
    cert_file = "/etc/ssl/certs/client.pem"
    key_file  = "/etc/ssl/private/client-key.pem"
  }
}
```

## Technical reference

For more information about the ClickHouse exporter configuration and behavior, refer to the [ClickHouse Exporter README][readme].

[readme]: https://github.com/open-telemetry/opentelemetry-collector-contrib/blob/main/exporter/clickhouseexporter/README.md

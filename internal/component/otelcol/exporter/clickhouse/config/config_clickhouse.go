// Package clickhouseconfig contains configuration arguments specific to the ClickHouse exporter.
// See https://github.com/open-telemetry/opentelemetry-collector-contrib/blob/main/exporter/clickhouseexporter/README.md
// for documentation.
package clickhouseconfig

import (
	"time"

	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/clickhouseexporter"
	"go.opentelemetry.io/collector/config/configopaque"
	"go.opentelemetry.io/collector/config/configtls"

	"github.com/grafana/alloy/internal/component/otelcol"
)

// TableEngineArguments defines the ENGINE string value when creating the table.
type TableEngineArguments struct {
	Name   string `alloy:"name,attr,optional"`
	Params string `alloy:"params,attr,optional"`
}

func (args *TableEngineArguments) SetToDefault() {
	*args = TableEngineArguments{
		Name:   "MergeTree",
		Params: "",
	}
}

func (args *TableEngineArguments) Convert() clickhouseexporter.TableEngine {
	return clickhouseexporter.TableEngine{
		Name:   args.Name,
		Params: args.Params,
	}
}

// MetricTypeConfigArguments defines the table name for a specific metric type.
type MetricTypeConfigArguments struct {
	Name string `alloy:"name,attr,optional"`
}

func (args *MetricTypeConfigArguments) SetToDefault() {
	*args = MetricTypeConfigArguments{}
}

// MetricTypeConfig matches the structure from clickhouseexporter/internal/metrics.
// We define it here to avoid importing internal packages.
type MetricTypeConfig struct {
	Name string `mapstructure:"name"`
}

func (args *MetricTypeConfigArguments) Convert() MetricTypeConfig {
	return MetricTypeConfig{
		Name: args.Name,
	}
}

// MetricsTablesArguments defines the table names for metric types.
type MetricsTablesArguments struct {
	Gauge                MetricTypeConfigArguments `alloy:"gauge,block,optional"`
	Sum                  MetricTypeConfigArguments `alloy:"sum,block,optional"`
	Summary              MetricTypeConfigArguments `alloy:"summary,block,optional"`
	Histogram            MetricTypeConfigArguments `alloy:"histogram,block,optional"`
	ExponentialHistogram MetricTypeConfigArguments `alloy:"exponential_histogram,block,optional"`
}

func (args *MetricsTablesArguments) SetToDefault() {
	*args = MetricsTablesArguments{
		Gauge:                MetricTypeConfigArguments{Name: "otel_metrics_gauge"},
		Sum:                  MetricTypeConfigArguments{Name: "otel_metrics_sum"},
		Summary:              MetricTypeConfigArguments{Name: "otel_metrics_summary"},
		Histogram:            MetricTypeConfigArguments{Name: "otel_metrics_histogram"},
		ExponentialHistogram: MetricTypeConfigArguments{Name: "otel_metrics_exponential_histogram"},
	}
}

// MetricTablesConfig matches the structure from clickhouseexporter.
// We need to use the internal MetricTypeConfig, so we use unsafe conversion.
type MetricTablesConfig struct {
	Gauge                MetricTypeConfig
	Sum                  MetricTypeConfig
	Summary              MetricTypeConfig
	Histogram            MetricTypeConfig
	ExponentialHistogram MetricTypeConfig
}

func (args *MetricsTablesArguments) Convert() MetricTablesConfig {
	return MetricTablesConfig{
		Gauge:                args.Gauge.Convert(),
		Sum:                  args.Sum.Convert(),
		Summary:              args.Summary.Convert(),
		Histogram:            args.Histogram.Convert(),
		ExponentialHistogram: args.ExponentialHistogram.Convert(),
	}
}

// TLSClientArguments configures TLS settings for ClickHouse connection.
type TLSClientArguments struct {
	otelcol.TLSClientArguments `alloy:",squash"`
}

func (args *TLSClientArguments) SetToDefault() {
	// TLSClientArguments defaults are empty
}

func (args *TLSClientArguments) Convert() configtls.ClientConfig {
	return *args.TLSClientArguments.Convert()
}

// ClickHouseArguments contains all ClickHouse-specific configuration settings.
type ClickHouseArguments struct {
	// Endpoint is the ClickHouse server endpoint.
	Endpoint string `alloy:"endpoint,attr"`

	// Username is the authentication username.
	Username string `alloy:"username,attr,optional"`

	// Password is the authentication password.
	Password configopaque.String `alloy:"password,attr,optional"`

	// Database is the database name to export to.
	Database string `alloy:"database,attr,optional"`

	// TLS configures TLS settings for the ClickHouse connection.
	TLS TLSClientArguments `alloy:"tls,block,optional"`

	// ConnectionParams is a map of extra connection parameters (e.g., compression, dial_timeout).
	ConnectionParams map[string]string `alloy:"connection_params,attr,optional"`

	// LogsTableName is the table name for logs.
	LogsTableName string `alloy:"logs_table_name,attr,optional"`

	// TracesTableName is the table name for traces.
	TracesTableName string `alloy:"traces_table_name,attr,optional"`

	// MetricsTableName is the table name for metrics (deprecated).
	// Deprecated: Use MetricsTables instead.
	MetricsTableName string `alloy:"metrics_table_name,attr,optional"`

	// TTL is the data time-to-live (e.g., "30m", "48h"). 0 means no TTL.
	TTL time.Duration `alloy:"ttl,attr,optional"`

	// TableEngine defines the table engine configuration.
	TableEngine TableEngineArguments `alloy:"table_engine,block,optional"`

	// ClusterName appends `ON CLUSTER` with the provided name when creating tables.
	ClusterName string `alloy:"cluster_name,attr,optional"`

	// CreateSchema determines if the exporter should create the database and tables.
	CreateSchema bool `alloy:"create_schema,attr,optional"`

	// Compress controls the compression algorithm.
	// Valid options: "none", "zstd", "lz4", "gzip", "deflate", "br".
	Compress string `alloy:"compress,attr,optional"`

	// AsyncInsert enables async inserts.
	AsyncInsert bool `alloy:"async_insert,attr,optional"`

	// MetricsTables defines the table names for different metric types.
	MetricsTables MetricsTablesArguments `alloy:"metrics_tables,block,optional"`
}

func (args *ClickHouseArguments) SetToDefault() {
	*args = ClickHouseArguments{
		Database:        "default",
		LogsTableName:   "otel_logs",
		TracesTableName: "otel_traces",
		TTL:             0,
		CreateSchema:    true,
		AsyncInsert:     true,
		ConnectionParams: map[string]string{},
	}
	args.TableEngine.SetToDefault()
	args.MetricsTables.SetToDefault()
	args.TLS.SetToDefault()
}

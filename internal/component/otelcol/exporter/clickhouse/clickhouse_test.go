package clickhouse_test

import (
	"testing"
	"time"
	"unsafe"

	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/clickhouseexporter"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/config/configopaque"
	"go.opentelemetry.io/collector/config/configretry"
	"go.opentelemetry.io/collector/exporter/exporterhelper"

	"github.com/grafana/alloy/internal/component/otelcol/exporter/clickhouse"
	"github.com/grafana/alloy/syntax"
)

// metricTypeConfig matches the internal structure.
type metricTypeConfig struct {
	Name string
}

func newMetricTablesConfig(gauge, sum, summary, histogram, expHistogram string) clickhouseexporter.MetricTablesConfig {
	// Create our local structure
	type localMetricTablesConfig struct {
		Gauge                metricTypeConfig
		Sum                  metricTypeConfig
		Summary              metricTypeConfig
		Histogram            metricTypeConfig
		ExponentialHistogram metricTypeConfig
	}

	local := localMetricTablesConfig{
		Gauge:                metricTypeConfig{Name: gauge},
		Sum:                  metricTypeConfig{Name: sum},
		Summary:              metricTypeConfig{Name: summary},
		Histogram:            metricTypeConfig{Name: histogram},
		ExponentialHistogram: metricTypeConfig{Name: expHistogram},
	}

	// Unsafe conversion to the upstream type
	return *(*clickhouseexporter.MetricTablesConfig)(unsafe.Pointer(&local))
}

func TestConfigConversion(t *testing.T) {
	tests := []struct {
		testName string
		agentCfg string
		expected clickhouseexporter.Config
	}{
		{
			testName: "default",
			agentCfg: `
				endpoint = "clickhouse://localhost:9000"
			`,
			expected: clickhouseexporter.Config{
				TimeoutSettings: exporterhelper.TimeoutConfig{
					Timeout: 5 * time.Second,
				},
				QueueSettings:    exporterhelper.NewDefaultQueueConfig(),
				BackOffConfig:    configretry.NewDefaultBackOffConfig(),
				Endpoint:         "clickhouse://localhost:9000",
				Database:         "default",
				LogsTableName:    "otel_logs",
				TracesTableName:  "otel_traces",
				TTL:              0,
				CreateSchema:     true,
				AsyncInsert:      true,
				ConnectionParams: map[string]string{},
				TableEngine: clickhouseexporter.TableEngine{
					Name:   "MergeTree",
					Params: "",
				},
				MetricsTables: newMetricTablesConfig(
					"otel_metrics_gauge",
					"otel_metrics_sum",
					"otel_metrics_summary",
					"otel_metrics_histogram",
					"otel_metrics_exponential_histogram",
				),
			},
		},
		{
			testName: "customized",
			agentCfg: `
				timeout = "10s"
				endpoint = "clickhouse://custom-host:9000"
				username = "default"
				password = "secret"
				database = "otel"
				logs_table_name = "custom_logs"
				traces_table_name = "custom_traces"
				ttl = "72h"
				cluster_name = "my_cluster"
				create_schema = false
				compress = "zstd"
				async_insert = false
				connection_params = {
					dial_timeout = "10s"
				}

				table_engine {
					name   = "ReplicatedMergeTree"
					params = "'/clickhouse/tables/{shard}/otel', '{replica}'"
				}

				metrics_tables {
					gauge {
						name = "custom_gauge"
					}
					sum {
						name = "custom_sum"
					}
				}

				sending_queue {
					enabled = false
					num_consumers = 10
					queue_size = 500
				}

				retry_on_failure {
					enabled = true
					initial_interval = "10s"
					max_interval = "1m"
					max_elapsed_time = "10m"
				}
			`,
			expected: clickhouseexporter.Config{
				TimeoutSettings: exporterhelper.TimeoutConfig{
					Timeout: 10 * time.Second,
				},
				QueueSettings: exporterhelper.QueueBatchConfig{
					Enabled:      false,
					NumConsumers: 10,
					QueueSize:    500,
					Sizer:        exporterhelper.RequestSizerTypeRequests,
					Batch:        exporterhelper.NewDefaultQueueConfig().Batch,
				},
				BackOffConfig: configretry.BackOffConfig{
					Enabled:             true,
					InitialInterval:     10 * time.Second,
					RandomizationFactor: configretry.NewDefaultBackOffConfig().RandomizationFactor,
					Multiplier:          configretry.NewDefaultBackOffConfig().Multiplier,
					MaxInterval:         1 * time.Minute,
					MaxElapsedTime:      10 * time.Minute,
				},
				Endpoint:         "clickhouse://custom-host:9000",
				Username:         "default",
				Password:         configopaque.String("secret"),
				Database:         "otel",
				LogsTableName:    "custom_logs",
				TracesTableName:  "custom_traces",
				TTL:              72 * time.Hour,
				ClusterName:      "my_cluster",
				CreateSchema:     false,
				Compress:         "zstd",
				AsyncInsert:      false,
				ConnectionParams: map[string]string{"dial_timeout": "10s"},
				TableEngine: clickhouseexporter.TableEngine{
					Name:   "ReplicatedMergeTree",
					Params: "'/clickhouse/tables/{shard}/otel', '{replica}'",
				},
				MetricsTables: newMetricTablesConfig(
					"custom_gauge",
					"custom_sum",
					"otel_metrics_summary",
					"otel_metrics_histogram",
					"otel_metrics_exponential_histogram",
				),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.testName, func(t *testing.T) {
			var args clickhouse.Arguments
			require.NoError(t, syntax.Unmarshal([]byte(tc.agentCfg), &args))
			actual, err := args.Convert()
			require.NoError(t, err)
			actualCfg := actual.(*clickhouseexporter.Config)
			require.Equal(t, &tc.expected, actualCfg)
		})
	}
}

func TestValidate(t *testing.T) {
	for _, tt := range []struct {
		name      string
		cfg       string
		parseErr  bool
		expectErr bool
	}{
		{
			name: "missing endpoint",
			cfg: `
			`,
			parseErr:  true, // endpoint is required
			expectErr: false,
		},
		{
			name: "invalid endpoint format",
			cfg: `
				endpoint = "not-a-url"
			`,
			parseErr:  false,
			expectErr: true,
		},
		{
			name: "valid config with https",
			cfg: `
				endpoint = "https://localhost:8123"
			`,
			parseErr:  false,
			expectErr: false,
		},
		{
			name: "valid config with clickhouse protocol",
			cfg: `
				endpoint = "clickhouse://localhost:9000"
			`,
			parseErr:  false,
			expectErr: false,
		},
	} {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var args clickhouse.Arguments
			err := syntax.Unmarshal([]byte(tt.cfg), &args)
			if tt.parseErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			err = args.Validate()
			if tt.expectErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

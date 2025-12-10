// Package clickhouse provides an otelcol.exporter.clickhouse component.
package clickhouse

import (
	"time"
	"unsafe"

	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/clickhouseexporter"
	otelcomponent "go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/config/configopaque"
	"go.opentelemetry.io/collector/config/configretry"
	"go.opentelemetry.io/collector/exporter/exporterhelper"
	"go.opentelemetry.io/collector/pipeline"

	"github.com/grafana/alloy/internal/component"
	"github.com/grafana/alloy/internal/component/otelcol"
	otelcolCfg "github.com/grafana/alloy/internal/component/otelcol/config"
	"github.com/grafana/alloy/internal/component/otelcol/exporter"
	clickhouseconfig "github.com/grafana/alloy/internal/component/otelcol/exporter/clickhouse/config"
)

func init() {
	component.Register(component.Registration{
		Name:      "otelcol.exporter.clickhouse",
		Community: true,
		Args:      Arguments{},
		Exports:   otelcol.ConsumerExports{},

		Build: func(opts component.Options, args component.Arguments) (component.Component, error) {
			fact := clickhouseexporter.NewFactory()
			return exporter.New(opts, fact, args.(Arguments), exporter.TypeSignalConstFunc(exporter.TypeAll))
		},
	})
}

// Arguments configures the otelcol.exporter.clickhouse component.
type Arguments struct {
	Timeout        time.Duration          `alloy:"timeout,attr,optional"`
	Queue          otelcol.QueueArguments `alloy:"sending_queue,block,optional"`
	RetryOnFailure otelcol.RetryArguments `alloy:"retry_on_failure,block,optional"`

	// ClickHouse specific configuration settings
	ClickHouse clickhouseconfig.ClickHouseArguments `alloy:",squash"`

	// DebugMetrics configures component internal metrics. Optional.
	DebugMetrics otelcolCfg.DebugMetricsArguments `alloy:"debug_metrics,block,optional"`
}

var _ exporter.Arguments = Arguments{}

// SetToDefault implements syntax.Defaulter.
func (args *Arguments) SetToDefault() {
	*args = Arguments{
		Timeout: 5 * time.Second,
	}
	args.Queue.SetToDefault()
	args.RetryOnFailure.SetToDefault()
	args.ClickHouse.SetToDefault()
	args.DebugMetrics.SetToDefault()
}

// Convert implements exporter.Arguments.
func (args Arguments) Convert() (otelcomponent.Config, error) {
	metricsTables := args.ClickHouse.MetricsTables.Convert()

	result := clickhouseexporter.Config{
		TimeoutSettings: exporterhelper.TimeoutConfig{
			Timeout: args.Timeout,
		},
		Endpoint:         args.ClickHouse.Endpoint,
		Username:         args.ClickHouse.Username,
		Password:         configopaque.String(args.ClickHouse.Password),
		Database:         args.ClickHouse.Database,
		TLS:              args.ClickHouse.TLS.Convert(),
		ConnectionParams: args.ClickHouse.ConnectionParams,
		LogsTableName:    args.ClickHouse.LogsTableName,
		TracesTableName:  args.ClickHouse.TracesTableName,
		MetricsTableName: args.ClickHouse.MetricsTableName,
		TTL:              args.ClickHouse.TTL,
		TableEngine:      args.ClickHouse.TableEngine.Convert(),
		ClusterName:      args.ClickHouse.ClusterName,
		CreateSchema:     args.ClickHouse.CreateSchema,
		Compress:         args.ClickHouse.Compress,
		AsyncInsert:      args.ClickHouse.AsyncInsert,
		// Use unsafe conversion because our MetricTablesConfig is structurally identical
		// to clickhouseexporter.MetricTablesConfig, but we can't import the internal package.
		MetricsTables: *(*clickhouseexporter.MetricTablesConfig)(unsafe.Pointer(&metricsTables)),
	}

	// Convert queue settings
	q, err := args.Queue.Convert()
	if err != nil {
		return nil, err
	}
	result.QueueSettings = *q

	// Convert retry settings
	result.BackOffConfig = configretry.BackOffConfig{
		Enabled:             args.RetryOnFailure.Enabled,
		InitialInterval:     args.RetryOnFailure.InitialInterval,
		RandomizationFactor: args.RetryOnFailure.RandomizationFactor,
		Multiplier:          args.RetryOnFailure.Multiplier,
		MaxInterval:         args.RetryOnFailure.MaxInterval,
		MaxElapsedTime:      args.RetryOnFailure.MaxElapsedTime,
	}

	return &result, nil
}

// Extensions implements exporter.Arguments.
func (args Arguments) Extensions() map[otelcomponent.ID]otelcomponent.Component {
	return nil
}

// Exporters implements exporter.Arguments.
func (args Arguments) Exporters() map[pipeline.Signal]map[otelcomponent.ID]otelcomponent.Component {
	return nil
}

// DebugMetricsConfig implements exporter.Arguments.
func (args Arguments) DebugMetricsConfig() otelcolCfg.DebugMetricsArguments {
	return args.DebugMetrics
}

// Validate implements syntax.Validator.
func (args *Arguments) Validate() error {
	otelCfg, err := args.Convert()
	if err != nil {
		return err
	}
	clickhouseCfg := otelCfg.(*clickhouseexporter.Config)
	return clickhouseCfg.Validate()
}

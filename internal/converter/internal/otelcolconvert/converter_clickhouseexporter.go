package otelcolconvert

import (
	"fmt"
	"unsafe"

	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/clickhouseexporter"
	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/component/componentstatus"
	"go.opentelemetry.io/collector/config/configopaque"
	"go.opentelemetry.io/collector/config/configtls"

	"github.com/grafana/alloy/internal/component/otelcol"
	"github.com/grafana/alloy/internal/component/otelcol/exporter/clickhouse"
	clickhouseconfig "github.com/grafana/alloy/internal/component/otelcol/exporter/clickhouse/config"
	"github.com/grafana/alloy/internal/converter/diag"
	"github.com/grafana/alloy/internal/converter/internal/common"
	"github.com/grafana/alloy/syntax/alloytypes"
)

func init() {
	converters = append(converters, clickhouseExporterConverter{})
}

type clickhouseExporterConverter struct{}

func (clickhouseExporterConverter) Factory() component.Factory {
	return clickhouseexporter.NewFactory()
}

func (clickhouseExporterConverter) InputComponentName() string {
	return "otelcol.exporter.clickhouse"
}

func (clickhouseExporterConverter) ConvertAndAppend(state *State, id componentstatus.InstanceID, cfg component.Config) diag.Diagnostics {
	var diags diag.Diagnostics

	label := state.AlloyComponentLabel()

	args := toClickHouseExporter(cfg.(*clickhouseexporter.Config))
	block := common.NewBlockWithOverride([]string{"otelcol", "exporter", "clickhouse"}, label, args)

	diags.Add(
		diag.SeverityLevelInfo,
		fmt.Sprintf("Converted %s into %s", StringifyInstanceID(id), StringifyBlock(block)),
	)

	state.Body().AppendBlock(block)
	return diags
}

func toClickHouseExporter(cfg *clickhouseexporter.Config) *clickhouse.Arguments {
	return &clickhouse.Arguments{
		Timeout:        cfg.TimeoutSettings.Timeout,
		Queue:          toQueueArguments(cfg.QueueSettings),
		RetryOnFailure: toRetryArguments(cfg.BackOffConfig),
		ClickHouse:     toClickHouseArguments(cfg),
		DebugMetrics:   common.DefaultValue[clickhouse.Arguments]().DebugMetrics,
	}
}

func toClickHouseArguments(cfg *clickhouseexporter.Config) clickhouseconfig.ClickHouseArguments {
	return clickhouseconfig.ClickHouseArguments{
		Endpoint:         cfg.Endpoint,
		Username:         cfg.Username,
		Password:         cfg.Password,
		Database:         cfg.Database,
		TLS:              toClickHouseTLSArguments(cfg.TLS),
		ConnectionParams: cfg.ConnectionParams,
		LogsTableName:    cfg.LogsTableName,
		TracesTableName:  cfg.TracesTableName,
		MetricsTableName: cfg.MetricsTableName,
		TTL:              cfg.TTL,
		TableEngine:      toTableEngineArguments(cfg.TableEngine),
		ClusterName:      cfg.ClusterName,
		CreateSchema:     cfg.CreateSchema,
		Compress:         cfg.Compress,
		AsyncInsert:      cfg.AsyncInsert,
		MetricsTables:    toMetricsTablesArguments(cfg.MetricsTables),
	}
}

func toClickHouseTLSArguments(cfg configtls.ClientConfig) clickhouseconfig.TLSClientArguments {
	return clickhouseconfig.TLSClientArguments{
		TLSClientArguments: otelcol.TLSClientArguments{
			TLSSetting: otelcol.TLSSetting{
				CA:                       string(cfg.CAPem),
				CAFile:                   cfg.CAFile,
				Cert:                     string(cfg.CertPem),
				CertFile:                 cfg.CertFile,
				Key:                      alloytypes.Secret(cfg.KeyPem),
				KeyFile:                  cfg.KeyFile,
				MinVersion:               cfg.MinVersion,
				MaxVersion:               cfg.MaxVersion,
				ReloadInterval:           cfg.ReloadInterval,
				IncludeSystemCACertsPool: cfg.Config.IncludeSystemCACertsPool,
			},
			Insecure:           cfg.Insecure,
			InsecureSkipVerify: cfg.InsecureSkipVerify,
			ServerName:         cfg.ServerName,
		},
	}
}

func toTableEngineArguments(cfg clickhouseexporter.TableEngine) clickhouseconfig.TableEngineArguments {
	return clickhouseconfig.TableEngineArguments{
		Name:   cfg.Name,
		Params: cfg.Params,
	}
}

func toMetricsTablesArguments(cfg clickhouseexporter.MetricTablesConfig) clickhouseconfig.MetricsTablesArguments {
	// Use unsafe conversion to extract the Name field from the internal MetricTypeConfig
	type metricTypeConfig struct {
		Name string
	}

	gaugeConfig := (*metricTypeConfig)(unsafe.Pointer(&cfg.Gauge))
	sumConfig := (*metricTypeConfig)(unsafe.Pointer(&cfg.Sum))
	summaryConfig := (*metricTypeConfig)(unsafe.Pointer(&cfg.Summary))
	histogramConfig := (*metricTypeConfig)(unsafe.Pointer(&cfg.Histogram))
	expHistogramConfig := (*metricTypeConfig)(unsafe.Pointer(&cfg.ExponentialHistogram))

	return clickhouseconfig.MetricsTablesArguments{
		Gauge: clickhouseconfig.MetricTypeConfigArguments{
			Name: gaugeConfig.Name,
		},
		Sum: clickhouseconfig.MetricTypeConfigArguments{
			Name: sumConfig.Name,
		},
		Summary: clickhouseconfig.MetricTypeConfigArguments{
			Name: summaryConfig.Name,
		},
		Histogram: clickhouseconfig.MetricTypeConfigArguments{
			Name: histogramConfig.Name,
		},
		ExponentialHistogram: clickhouseconfig.MetricTypeConfigArguments{
			Name: expHistogramConfig.Name,
		},
	}
}

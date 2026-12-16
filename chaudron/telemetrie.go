// Mise en place d'OpenTelemetry : à lire une fois, à ne pas modifier.
//
// La destination est lue dans les variables d'environnement standard :
//
//	OTEL_EXPORTER_OTLP_ENDPOINT  (ex. http://collecteur:4318)
//	OTEL_SERVICE_NAME            (ex. chaudron)
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/log/global"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func demarrerTelemetrie(ctx context.Context) (func(context.Context) error, error) {
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" {
		slog.Warn("OTEL_EXPORTER_OTLP_ENDPOINT absent : aucune télémétrie ne sera envoyée")
		return func(context.Context) error { return nil }, nil
	}

	// Propage le contexte de trace reçu du comptoir (en-tête traceparent).
	otel.SetTextMapPropagator(propagation.TraceContext{})

	// Chaque réplica doit se présenter sous un nom unique (ici le nom du pod) :
	// sans cela, deux réplicas écrivent dans la même série et leurs compteurs s'écrasent.
	nomHote, _ := os.Hostname()
	ressource, err := resource.New(ctx,
		resource.WithFromEnv(), // lit OTEL_SERVICE_NAME et OTEL_RESOURCE_ATTRIBUTES
		resource.WithTelemetrySDK(),
		resource.WithAttributes(attribute.String("service.instance.id", nomHote)),
	)
	if err != nil {
		return nil, err
	}

	exportTraces, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, err
	}
	traces := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exportTraces), sdktrace.WithResource(ressource))
	otel.SetTracerProvider(traces)

	exportMetriques, err := otlpmetrichttp.New(ctx)
	if err != nil {
		return nil, err
	}
	metriques := sdkmetric.NewMeterProvider(sdkmetric.WithResource(ressource),
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(exportMetriques)))
	otel.SetMeterProvider(metriques)

	exportLogs, err := otlploghttp.New(ctx)
	if err != nil {
		return nil, err
	}
	logs := sdklog.NewLoggerProvider(sdklog.WithResource(ressource), sdklog.WithProcessor(sdklog.NewBatchProcessor(exportLogs)))
	global.SetLoggerProvider(logs)

	// Les logs slog partent à la fois sur la console et vers OpenTelemetry.
	slog.SetDefault(slog.New(&doubleSortie{
		console: slog.NewTextHandler(os.Stdout, nil),
		otel:    otelslog.NewHandler("chaudron"),
	}))

	return func(ctx context.Context) error {
		return errors.Join(traces.Shutdown(ctx), metriques.Shutdown(ctx), logs.Shutdown(ctx))
	}, nil
}

// doubleSortie envoie chaque log vers deux destinations.
type doubleSortie struct{ console, otel slog.Handler }

func (d *doubleSortie) Enabled(ctx context.Context, l slog.Level) bool {
	return d.console.Enabled(ctx, l) || d.otel.Enabled(ctx, l)
}
func (d *doubleSortie) Handle(ctx context.Context, r slog.Record) error {
	return errors.Join(d.console.Handle(ctx, r.Clone()), d.otel.Handle(ctx, r))
}
func (d *doubleSortie) WithAttrs(a []slog.Attr) slog.Handler {
	return &doubleSortie{d.console.WithAttrs(a), d.otel.WithAttrs(a)}
}
func (d *doubleSortie) WithGroup(n string) slog.Handler {
	return &doubleSortie{d.console.WithGroup(n), d.otel.WithGroup(n)}
}

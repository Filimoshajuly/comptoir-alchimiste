// Mise en place d'OpenTelemetry : chargé AVANT le serveur (voir "start"
// dans package.json), pour instrumenter express, fetch et pino.
//
// La destination est lue dans les variables d'environnement standard :
//   OTEL_EXPORTER_OTLP_ENDPOINT  (ex. http://collecteur:4318)
//   OTEL_SERVICE_NAME            (ex. vitrine)
const { NodeSDK } = require("@opentelemetry/sdk-node");
const { getNodeAutoInstrumentations } = require("@opentelemetry/auto-instrumentations-node");

if (!process.env.OTEL_EXPORTER_OTLP_ENDPOINT) {
  console.warn("OTEL_EXPORTER_OTLP_ENDPOINT absent : aucune télémétrie ne sera envoyée");
} else {
  // Les exporteurs (traces, métriques, logs) sont choisis par les variables OTEL_*.
  process.env.OTEL_EXPORTER_OTLP_PROTOCOL ??= "http/protobuf";
  process.env.OTEL_METRICS_EXPORTER ??= "otlp";
  process.env.OTEL_LOGS_EXPORTER ??= "otlp";
  const sdk = new NodeSDK({
    instrumentations: [
      getNodeAutoInstrumentations({
        // Trop bavard pour un cours : on coupe l'instrumentation du disque.
        "@opentelemetry/instrumentation-fs": { enabled: false },
      }),
    ],
  });
  sdk.start();
  process.on("SIGTERM", () => sdk.shutdown().finally(() => process.exit(0)));
}

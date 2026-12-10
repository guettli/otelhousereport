# otelhousereport

**Retired.** This CLI turned the OpenTelemetry **traces** in ClickHouse (the
`otel_traces` table written by the Collector's
[`clickhouseexporter`](https://github.com/open-telemetry/opentelemetry-collector-contrib/tree/main/exporter/clickhouseexporter))
into a Markdown *"where did latency and errors go"* report.

Traces are no longer collected and `otel_traces` has been dropped, so every
query the tool ran is gone — including the `--logs` section, which only showed
`otel_logs` lines joined to error spans. The trace-reading code was removed;
the binary now prints a retirement notice and exits non-zero.

The last working version is commit
[`f65de88`](https://github.com/guettli/otelhousereport/tree/f65de88)
(`go install github.com/guettli/otelhousereport@f65de88`).

## License

Apache-2.0

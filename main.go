// Command otelhousereport used to turn the OpenTelemetry traces stored in
// ClickHouse (the Collector's clickhouseexporter otel_traces table) into a
// Markdown "where did latency and errors go" report.
//
// Traces are no longer collected and otel_traces has been dropped, so every
// query this tool ran is gone. It is retired: running it only explains that
// and exits non-zero, so a stale invocation fails loudly instead of reporting
// an empty window.
package main

import (
	"fmt"
	"os"
)

const retired = `otelhousereport is retired: OpenTelemetry traces are no longer collected
and the ClickHouse otel_traces table it read has been dropped.`

func main() {
	fmt.Fprintln(os.Stderr, retired)
	os.Exit(1)
}

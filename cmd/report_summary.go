package cmd

import (
	"encoding/json"
	"os"
	"time"

	resolver "github.com/helviojunior/gopathresolver"
	"github.com/helviojunior/intelparser/pkg/runner"
	"github.com/helviojunior/intelparser/pkg/writers"
)

// executionStats mirrors the "Execution statistics" table printed at the end
// of a parse run, in a structured form for downstream tooling.
type executionStats struct {
	ElapsedTime     string  `json:"elapsed_time"`
	ElapsedSeconds  float64 `json:"elapsed_seconds"`
	FilesParsed     int     `json:"files_parsed"`
	Skipped         int     `json:"skipped"`
	ExecutionErrors int     `json:"execution_errors"`
	Credentials     int     `json:"credentials"`
	Urls            int     `json:"urls"`
	Emails          int     `json:"emails"`
	Phones          int     `json:"phones"`
	Documents       int     `json:"documents"`
}

// reportSummary is the top-level document written by --report-summary-json. It
// keeps each end-of-run table as its own clearly separated section so another
// tool can parse the numbers without scraping the terminal output.
type reportSummary struct {
	Tool                string              `json:"tool"`
	Command             string              `json:"command"`
	GeneratedAt         string              `json:"generated_at"`
	ExecutionStatistics executionStats      `json:"execution_statistics"`
	ElkIngestion        *writers.ElkMetrics `json:"elk_ingestion,omitempty"`
}

// writeReportSummary assembles the combined execution/ELK summary and writes it
// as indented JSON to path. The ELK section is included only when an Elastic
// writer took part in the run. It returns the resolved path on success.
func writeReportSummary(path string, command string, status runner.Status, elapsed time.Duration, scanWriters []writers.Writer) (string, error) {
	fullPath, err := resolver.ResolveFullPath(path)
	if err != nil {
		return "", err
	}

	out := time.Time{}.Add(elapsed)

	summary := reportSummary{
		Tool:        "intelparser",
		Command:     command,
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		ExecutionStatistics: executionStats{
			ElapsedTime:     out.Format("15:04:05"),
			ElapsedSeconds:  elapsed.Seconds(),
			FilesParsed:     status.Parsed,
			Skipped:         status.Skipped,
			ExecutionErrors: status.Error,
			Credentials:     status.Credential,
			Urls:            status.Url,
			Emails:          status.Email,
			Phones:          status.Phone,
			Documents:       status.Document,
		},
	}

	// Attach the ELK ingestion metrics from the first Elastic writer that can
	// report them (there is normally at most one per run).
	for _, w := range scanWriters {
		if sw, ok := w.(writers.SummarizableWriter); ok {
			m := sw.MetricsSummary()
			summary.ElkIngestion = &m
			break
		}
	}

	data, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return "", err
	}

	data = append(data, '\n')
	if err := os.WriteFile(fullPath, data, 0644); err != nil {
		return "", err
	}

	return fullPath, nil
}

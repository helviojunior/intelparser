package writers

import "time"

// ElkMetrics is the structured, machine-readable form of the "ELK ingestion
// summary" table rendered by the Elastic writers at the end of a run. It
// carries the raw aggregated counters together with the derived rates so an
// external tool can consume the numbers directly, without having to re-parse
// the box-drawing table printed to stdout.
type ElkMetrics struct {
	ElapsedSeconds     float64 `json:"elapsed_seconds"`
	FilesProcessed     int64   `json:"files_processed"`
	FilesPerSecond     float64 `json:"files_per_second"`
	BulksSent          int64   `json:"bulks_sent"`
	BulkRetries        int64   `json:"bulk_retries"`
	DocumentsIndexed   int64   `json:"documents_indexed"`
	DocumentsPerSecond float64 `json:"documents_per_second"`
	BytesSent          int64   `json:"bytes_sent"`
	BytesPerSecond     float64 `json:"bytes_per_second"`
	BulkLatencyAvgMs   float64 `json:"bulk_latency_avg_ms"`
	BulkLatencyMaxMs   float64 `json:"bulk_latency_max_ms"`
	FileWriteAvgMs     float64 `json:"file_write_time_avg_ms"`
	QueueWaitAvgMs     float64 `json:"queue_wait_avg_ms"`
	Failures           int64   `json:"failures"`
}

// SummarizableWriter is optionally implemented by writers that can expose their
// end-of-run statistics in a structured form (in addition to the rendered
// table emitted by Finalize). The parse commands use it to assemble the
// --report-summary-json output.
type SummarizableWriter interface {
	MetricsSummary() ElkMetrics
}

// buildElkMetrics turns the raw atomic counters shared by both Elastic writers
// into an ElkMetrics value, computing the same derived rates and averages used
// by the Finalize tables.
func buildElkMetrics(bulks, retries, docs, sizeBytes, latSum, latMax, files, ftime, qwait, errs int64, elapsed time.Duration) ElkMetrics {
	elapsedSecs := elapsed.Seconds()
	if elapsedSecs < 0.001 {
		elapsedSecs = 0.001
	}

	var avgBulk, avgFile, avgQWait time.Duration
	if bulks > 0 {
		avgBulk = time.Duration(latSum / bulks)
	}
	if files > 0 {
		avgFile = time.Duration(ftime / files)
		avgQWait = time.Duration(qwait / files)
	}

	ms := func(d time.Duration) float64 {
		return float64(d) / float64(time.Millisecond)
	}

	return ElkMetrics{
		ElapsedSeconds:     elapsedSecs,
		FilesProcessed:     files,
		FilesPerSecond:     float64(files) / elapsedSecs,
		BulksSent:          bulks,
		BulkRetries:        retries,
		DocumentsIndexed:   docs,
		DocumentsPerSecond: float64(docs) / elapsedSecs,
		BytesSent:          sizeBytes,
		BytesPerSecond:     float64(sizeBytes) / elapsedSecs,
		BulkLatencyAvgMs:   ms(avgBulk),
		BulkLatencyMaxMs:   ms(time.Duration(latMax)),
		FileWriteAvgMs:     ms(avgFile),
		QueueWaitAvgMs:     ms(avgQWait),
		Failures:           errs,
	}
}

// MetricsSummary returns the structured ingestion statistics for the modern
// Elastic writer. Safe to call after Flush, alongside Finalize.
func (ew *ElasticWriter) MetricsSummary() ElkMetrics {
	return buildElkMetrics(
		ew.metBulks.Load(),
		ew.metBulkRetries.Load(),
		ew.metDocs.Load(),
		ew.metBytes.Load(),
		ew.metLatencyNs.Load(),
		ew.metLatencyMax.Load(),
		ew.metFiles.Load(),
		ew.metFileTimeNs.Load(),
		ew.metQueueWaitNs.Load(),
		ew.failures.Load(),
		time.Since(ew.startedAt),
	)
}

// MetricsSummary returns the structured ingestion statistics for the legacy
// Elastic writer. Safe to call after Flush, alongside Finalize.
func (ew *ElasticLegacyWriter) MetricsSummary() ElkMetrics {
	return buildElkMetrics(
		ew.metBulks.Load(),
		ew.metBulkRetries.Load(),
		ew.metDocs.Load(),
		ew.metBytes.Load(),
		ew.metLatencyNs.Load(),
		ew.metLatencyMax.Load(),
		ew.metFiles.Load(),
		ew.metFileTimeNs.Load(),
		ew.metQueueWaitNs.Load(),
		ew.failures.Load(),
		time.Since(ew.startedAt),
	)
}

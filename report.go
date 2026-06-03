package main

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"time"
)

// stats holds the aggregate numbers printed after the table.
type stats struct {
	Targets int
	OK      int
	Failed  int
	Min     time.Duration
	Avg     time.Duration
	Max     time.Duration
}

func summarize(results []Result) stats {
	s := stats{Targets: len(results)}
	var total time.Duration
	for _, r := range results {
		if r.Err != nil {
			s.Failed++
			continue
		}
		s.OK++
		total += r.Latency
		if s.Min == 0 || r.Latency < s.Min {
			s.Min = r.Latency
		}
		if r.Latency > s.Max {
			s.Max = r.Latency
		}
	}
	if s.OK > 0 {
		s.Avg = total / time.Duration(s.OK)
	}
	return s
}

func countFailures(results []Result) int {
	failed := 0
	for _, r := range results {
		if r.Err != nil {
			failed++
		}
	}
	return failed
}

// sortedResults puts fast successes first and failures last.
func sortedResults(results []Result) []Result {
	ordered := make([]Result, len(results))
	copy(ordered, results)
	sort.SliceStable(ordered, func(i, j int) bool {
		a, b := ordered[i], ordered[j]
		if (a.Err == nil) != (b.Err == nil) {
			return a.Err == nil
		}
		if a.Err == nil {
			return a.Latency < b.Latency
		}
		return a.Target < b.Target
	})
	return ordered
}

func writeTable(w io.Writer, results []Result) error {
	if _, err := fmt.Fprintf(w, "%-30s %-24s %10s  %s\n", "TARGET", "ADDR", "LATENCY", "STATUS"); err != nil {
		return err
	}
	for _, r := range sortedResults(results) {
		latency, status := formatLatency(r.Latency), "ok"
		if r.Err != nil {
			latency, status = "-", "fail: "+shortError(r.Err)
		}
		if _, err := fmt.Fprintf(w, "%-30s %-24s %10s  %s\n", r.Target, r.Addr, latency, status); err != nil {
			return err
		}
	}
	s := summarize(results)
	_, err := fmt.Fprintf(w, "\n%d targets, %d ok, %d failed, min %s, avg %s, max %s\n",
		s.Targets, s.OK, s.Failed,
		formatLatency(s.Min), formatLatency(s.Avg), formatLatency(s.Max))
	return err
}

type jsonResult struct {
	Target  string  `json:"target"`
	Addr    string  `json:"addr"`
	Latency float64 `json:"latency_ms"`
	Error   string  `json:"error,omitempty"`
}

type jsonReport struct {
	Results []jsonResult `json:"results"`
	Targets int          `json:"targets"`
	OK      int          `json:"ok"`
	Failed  int          `json:"failed"`
	MinMS   float64      `json:"min_ms"`
	AvgMS   float64      `json:"avg_ms"`
	MaxMS   float64      `json:"max_ms"`
}

func writeJSON(w io.Writer, results []Result) error {
	s := summarize(results)
	report := jsonReport{
		Results: make([]jsonResult, 0, len(results)),
		Targets: s.Targets,
		OK:      s.OK,
		Failed:  s.Failed,
		MinMS:   milliseconds(s.Min),
		AvgMS:   milliseconds(s.Avg),
		MaxMS:   milliseconds(s.Max),
	}
	for _, r := range results {
		item := jsonResult{Target: r.Target, Addr: r.Addr, Latency: milliseconds(r.Latency)}
		if r.Err != nil {
			item.Error = r.Err.Error()
		}
		report.Results = append(report.Results, item)
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(report)
}

func formatLatency(d time.Duration) string {
	if d <= 0 {
		return "-"
	}
	return fmt.Sprintf("%.2fms", milliseconds(d))
}

func milliseconds(d time.Duration) float64 {
	return float64(d.Microseconds()) / 1000
}

func shortError(err error) string {
	text := err.Error()
	if len(text) > 72 {
		return text[:69] + "..."
	}
	return text
}

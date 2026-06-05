// Command tcpprobe measures TCP connect latency for a list of targets.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

type config struct {
	workers int
	timeout time.Duration
	port    string
	asJSON  bool
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "tcpprobe:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	cfg, path, err := parseFlags(args, stderr)
	if err != nil {
		return err
	}
	targets, err := readTargets(path)
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return fmt.Errorf("no targets in %s", path)
	}
	prober := NewProber(cfg.timeout, cfg.port)
	results := probeAll(context.Background(), prober, targets, cfg.workers)
	if cfg.asJSON {
		err = writeJSON(stdout, results)
	} else {
		err = writeTable(stdout, results)
	}
	if err != nil {
		return err
	}
	if failed := countFailures(results); failed > 0 {
		return fmt.Errorf("%d of %d targets failed", failed, len(results))
	}
	return nil
}

func parseFlags(args []string, stderr io.Writer) (config, string, error) {
	var cfg config
	fs := flag.NewFlagSet("tcpprobe", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.IntVar(&cfg.workers, "workers", 16, "number of concurrent probes")
	fs.DurationVar(&cfg.timeout, "timeout", 2*time.Second, "per-target connect timeout")
	fs.StringVar(&cfg.port, "port", "80", "port used when a target has none")
	fs.BoolVar(&cfg.asJSON, "json", false, "emit a JSON report instead of a table")
	if err := fs.Parse(args); err != nil {
		return cfg, "", err
	}
	if cfg.workers < 1 {
		return cfg, "", fmt.Errorf("workers must be at least 1, got %d", cfg.workers)
	}
	if cfg.timeout <= 0 {
		return cfg, "", fmt.Errorf("timeout must be positive")
	}
	if fs.NArg() != 1 {
		return cfg, "", fmt.Errorf("usage: tcpprobe [flags] targets.txt")
	}
	return cfg, fs.Arg(0), nil
}

// readTargets scans the targets file, skipping blanks and comment lines.
func readTargets(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var targets []string
	scanner := bufio.NewScanner(f)
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		if strings.ContainsAny(text, " \t") {
			return nil, fmt.Errorf("%s:%d: target must not contain whitespace", path, line)
		}
		targets = append(targets, text)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return targets, nil
}

type job struct {
	index  int
	target string
}

// probeAll runs the probes with a fixed worker pool and keeps input order.
func probeAll(ctx context.Context, prober *Prober, targets []string, workers int) []Result {
	if workers > len(targets) {
		workers = len(targets)
	}
	results := make([]Result, len(targets))
	jobs := make(chan job)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				results[j.index] = prober.Probe(ctx, j.target)
			}
		}()
	}
	for i, target := range targets {
		jobs <- job{index: i, target: target}
	}
	close(jobs)
	wg.Wait()
	return results
}

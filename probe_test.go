package main

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNormalizeAddr(t *testing.T) {
	cases := []struct {
		target string
		port   string
		want   string
	}{
		{"db.internal", "5432", "db.internal:5432"},
		{"db.internal:9000", "5432", "db.internal:9000"},
		{"127.0.0.1", "80", "127.0.0.1:80"},
	}
	for _, tc := range cases {
		got, err := normalizeAddr(tc.target, tc.port)
		if err != nil {
			t.Fatalf("normalizeAddr(%q): %v", tc.target, err)
		}
		if got != tc.want {
			t.Errorf("normalizeAddr(%q) = %q, want %q", tc.target, got, tc.want)
		}
	}
}

func TestNormalizeAddrRejectsBadInput(t *testing.T) {
	if _, err := normalizeAddr("", "80"); err == nil {
		t.Fatal("expected an error for an empty target")
	}
	if _, err := normalizeAddr("host", ""); err == nil {
		t.Fatal("expected an error when no port is available")
	}
}

func TestReadTargetsSkipsCommentsAndBlanks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "targets.txt")
	body := "# probe list\n\napi.local:443\nsearch.local\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write targets: %v", err)
	}
	got, err := readTargets(path)
	if err != nil {
		t.Fatalf("readTargets: %v", err)
	}
	want := []string{"api.local:443", "search.local"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("readTargets = %v, want %v", got, want)
	}
}

func TestReadTargetsRejectsWhitespace(t *testing.T) {
	path := filepath.Join(t.TempDir(), "targets.txt")
	if err := os.WriteFile(path, []byte("api.local 443\n"), 0o644); err != nil {
		t.Fatalf("write targets: %v", err)
	}
	if _, err := readTargets(path); err == nil {
		t.Fatal("expected whitespace inside a line to be rejected")
	}
}

func TestProbeAgainstLocalListener(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			_ = conn.Close()
		}
	}()

	prober := NewProber(time.Second, "80")
	res := prober.Probe(context.Background(), ln.Addr().String())
	if res.Err != nil {
		t.Fatalf("probe failed: %v", res.Err)
	}
	if res.Latency <= 0 {
		t.Fatalf("latency = %v, want a positive duration", res.Latency)
	}
}

func TestProbeAllKeepsInputOrder(t *testing.T) {
	targets := []string{"127.0.0.1:1", "127.0.0.1:2", "127.0.0.1:3"}
	prober := NewProber(200*time.Millisecond, "80")
	results := probeAll(context.Background(), prober, targets, 2)
	if len(results) != len(targets) {
		t.Fatalf("got %d results, want %d", len(results), len(targets))
	}
	for i, r := range results {
		if r.Target != targets[i] {
			t.Errorf("results[%d].Target = %q, want %q", i, r.Target, targets[i])
		}
	}
}

func TestSummarize(t *testing.T) {
	results := []Result{
		{Target: "a", Latency: 10 * time.Millisecond},
		{Target: "b", Latency: 30 * time.Millisecond},
		{Target: "c", Err: context.DeadlineExceeded},
	}
	s := summarize(results)
	if s.Targets != 3 || s.OK != 2 || s.Failed != 1 {
		t.Fatalf("unexpected counts: %+v", s)
	}
	if s.Min != 10*time.Millisecond || s.Max != 30*time.Millisecond || s.Avg != 20*time.Millisecond {
		t.Fatalf("unexpected latency stats: %+v", s)
	}
}

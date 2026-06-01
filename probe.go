package main

import (
	"context"
	"fmt"
	"net"
	"time"
)

// Result is the outcome of a single connect attempt.
type Result struct {
	Target  string
	Addr    string
	Latency time.Duration
	Err     error
}

// Prober opens TCP connections and times the handshake.
type Prober struct {
	Timeout     time.Duration
	DefaultPort string
	Dialer      *net.Dialer
}

// NewProber builds a Prober with the given timeout and fallback port.
func NewProber(timeout time.Duration, defaultPort string) *Prober {
	return &Prober{
		Timeout:     timeout,
		DefaultPort: defaultPort,
		Dialer:      &net.Dialer{Timeout: timeout},
	}
}

// Probe dials target once and closes the socket straight away.
func (p *Prober) Probe(ctx context.Context, target string) Result {
	addr, err := normalizeAddr(target, p.DefaultPort)
	if err != nil {
		return Result{Target: target, Err: err}
	}
	res := Result{Target: target, Addr: addr}
	start := time.Now()
	conn, err := p.Dialer.DialContext(ctx, "tcp", addr)
	res.Latency = time.Since(start)
	if err != nil {
		res.Err = err
		return res
	}
	_ = conn.Close()
	return res
}

// normalizeAddr appends the default port when target has none.
func normalizeAddr(target, defaultPort string) (string, error) {
	if target == "" {
		return "", fmt.Errorf("empty target")
	}
	if host, port, err := net.SplitHostPort(target); err == nil {
		if host == "" || port == "" {
			return "", fmt.Errorf("incomplete address %q", target)
		}
		return target, nil
	}
	if defaultPort == "" {
		return "", fmt.Errorf("no port in %q and no default port set", target)
	}
	return net.JoinHostPort(target, defaultPort), nil
}

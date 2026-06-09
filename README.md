# tcpprobe-cli

TCP connect latency probe. Reads one host or host:port per line, dials each
target with a bounded worker pool, and prints the handshake time.

    go run . targets.txt --workers 16 --timeout 2s

Blank lines and `#` comments in the targets file are skipped. A bare host
gets its port from `--port` (80 by default). `--json` prints a machine
readable report instead of the table.

Tests:

    go test ./...

Source: https://github.com/olstov-s-n/tcpprobe-cli

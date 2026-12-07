// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"bytes"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
)

func TestTrafficWriterCountsForwardedBytes(t *testing.T) {
	var total atomic.Uint64
	var destination bytes.Buffer
	payload := []byte("forwarded data")

	written, err := (trafficWriter{target: &destination, total: &total}).Write(payload)
	if err != nil {
		t.Fatalf("write forwarded data: %v", err)
	}
	if written != len(payload) || total.Load() != uint64(written) {
		t.Fatalf("written=%d, total=%d, want %d", written, total.Load(), len(payload))
	}
}

func TestActiveTunnelValuesIncludeMetricsSnapshot(t *testing.T) {
	startedAt := time.Now().Add(-time.Minute)
	connection := &ConnectionInfo{
		Config:      configmanager.Entry{Name: "metrics", Server: "example.test"},
		Connections: []net.Conn{nil, nil},
		startedAt:   startedAt,
	}
	connection.bytesSent.Store(128)
	connection.bytesReceived.Store(256)

	active := activeTunnelValues(connectionSnapshots(SSHConnections{443: connection}))
	if len(active) != 1 {
		t.Fatalf("got %d active tunnels, want 1", len(active))
	}
	metrics := active[0].Metrics
	if metrics.OpenConnections != 2 || metrics.BytesSent != 128 || metrics.BytesReceived != 256 {
		t.Fatalf("unexpected tunnel metrics: %+v", metrics)
	}
	if !metrics.StartedAt.Equal(startedAt) {
		t.Fatalf("started at %v, want %v", metrics.StartedAt, startedAt)
	}
}

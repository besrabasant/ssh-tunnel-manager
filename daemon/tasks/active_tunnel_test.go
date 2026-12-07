// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tasks

import (
	"testing"
	"time"

	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
)

func TestActiveTunnelProtoMapsMetrics(t *testing.T) {
	startedAt := time.Now()
	tunnel := domain.ActiveTunnel{
		ConfigName: "metrics",
		LocalPort:  8443,
		Metrics: domain.TunnelMetrics{
			OpenConnections: 3,
			BytesSent:       128,
			BytesReceived:   256,
			StartedAt:       startedAt,
		},
	}

	got := activeTunnelProto(tunnel)
	if got.GetOpenConnections() != 3 || got.GetBytesSent() != 128 || got.GetBytesReceived() != 256 {
		t.Fatalf("unexpected metrics in RPC model: %+v", got)
	}
	if got.GetStartedAtUnixNano() != startedAt.UnixNano() {
		t.Fatalf("started_at_unix_nano=%d, want %d", got.GetStartedAtUnixNano(), startedAt.UnixNano())
	}
}

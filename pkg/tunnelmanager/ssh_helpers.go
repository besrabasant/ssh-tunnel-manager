// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package tunnelmanager manages SSH connections and local tunnel listeners.
package tunnelmanager

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"sync/atomic"
)

// tunnelCopyResultCapacity permits both forwarding goroutines to report completion.
const tunnelCopyResultCapacity = 2

// readPrivateKeyFile reads a user's SSH private key without exposing its contents.
func readPrivateKeyFile(file string) ([]byte, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return []byte{}, fmt.Errorf("couldn't read private key file %s: %v", file, err)
	}
	return data, nil
}

// runTunnel runs a tunnel between two connections; as soon as one connection
// reaches EOF or reports an error, both connections are closed and this
// function returns.
func runTunnel(local, remote net.Conn, connection *ConnectionInfo) {
	// Clean up
	defer local.Close()
	defer remote.Close()

	done := make(chan struct{}, tunnelCopyResultCapacity)
	go func() {
		_, _ = io.Copy(trafficWriter{target: local, total: &connection.bytesReceived}, remote)
		done <- struct{}{}
	}()

	go func() {
		_, _ = io.Copy(trafficWriter{target: remote, total: &connection.bytesSent}, local)
		done <- struct{}{}
	}()

	<-done
	log.Printf("Connection closed: %s", local.RemoteAddr())
}

// trafficWriter counts bytes only after the destination accepts them.
type trafficWriter struct {
	target io.Writer
	total  *atomic.Uint64
}

// Write forwards bytes and adds the successfully written count to the session total.
func (w trafficWriter) Write(buffer []byte) (int, error) {
	written, err := w.target.Write(buffer)
	if written > 0 {
		w.total.Add(uint64(written))
	}
	return written, err
}

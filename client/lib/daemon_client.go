// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package lib provides clients for the local sshtmd daemon.
package lib

import (
	"fmt"

	"github.com/besrabasant/ssh-tunnel-manager/config"
	pb "github.com/besrabasant/ssh-tunnel-manager/rpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// CreateDaemonServiceClient connects to sshtmd through its private Unix socket.
func CreateDaemonServiceClient() (pb.DaemonServiceClient, func(), error) {
	socketPath, err := config.ResolveDaemonSocketPath()
	if err != nil {
		return nil, nil, fmt.Errorf("resolve daemon socket: %w", err)
	}
	conn, err := grpc.Dial("unix://"+socketPath, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		return nil, nil, fmt.Errorf("did not connect to daemon socket: %w", err)
	}

	cleanup := func() { conn.Close() }
	c := pb.NewDaemonServiceClient(conn)
	return c, cleanup, nil
}

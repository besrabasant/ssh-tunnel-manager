// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package lib provides clients for the local sshtmd daemon.
package lib

import (
	"context"
	"fmt"
	"net"
	"strconv"

	"github.com/besrabasant/ssh-tunnel-manager/config"
	pb "github.com/besrabasant/ssh-tunnel-manager/rpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// CreateDaemonServiceClient connects to the authenticated loopback sshtmd endpoint.
func CreateDaemonServiceClient() (pb.DaemonServiceClient, func(), error) {
	settings, err := config.LoadDaemonSettings()
	if err != nil {
		return nil, nil, fmt.Errorf("load daemon settings: %w", err)
	}
	token, err := config.LoadOrCreateDaemonToken()
	if err != nil {
		return nil, nil, fmt.Errorf("load daemon token: %w", err)
	}
	address := net.JoinHostPort(settings.Daemon.Host, strconv.Itoa(settings.Daemon.Port))
	ctx, cancel := context.WithTimeout(context.Background(), config.DaemonConnectTimeout)
	defer cancel()
	conn, err := grpc.DialContext(ctx, address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithPerRPCCredentials(daemonTokenCredentials{token: token}),
		grpc.WithBlock(),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("did not connect to daemon at %s: %w", address, err)
	}

	cleanup := func() { conn.Close() }
	c := pb.NewDaemonServiceClient(conn)
	return c, cleanup, nil
}

type daemonTokenCredentials struct {
	token string
}

func (c daemonTokenCredentials) GetRequestMetadata(context.Context, ...string) (map[string]string, error) {
	return map[string]string{config.DaemonAuthorizationHeader: config.DaemonBearerTokenPrefix + c.token}, nil
}

func (daemonTokenCredentials) RequireTransportSecurity() bool {
	return false
}

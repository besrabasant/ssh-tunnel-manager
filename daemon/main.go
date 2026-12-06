// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package main starts the user-scoped sshtmd gRPC daemon.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/tunnelmanager"
	"github.com/besrabasant/ssh-tunnel-manager/rpc"
	"google.golang.org/grpc"
)

// main runs the daemon and reports startup or serving failures.
func main() {
	if err := runDaemon(); err != nil {
		log.Fatal(err)
	}
}

// runDaemon binds the configured authenticated loopback endpoint and serves the daemon API.
func runDaemon() error {
	settings, err := config.LoadDaemonSettings()
	if err != nil {
		return err
	}
	token, err := config.LoadOrCreateDaemonToken()
	if err != nil {
		return err
	}
	grpcServer, service := newDaemonServer(token)
	address := net.JoinHostPort(settings.Daemon.Host, strconv.Itoa(settings.Daemon.Port))
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("listen on daemon address %q: %w", address, err)
	}
	defer listener.Close()
	stopOnSignal(grpcServer, service)
	log.Printf("server listening at %s", address)
	if err := grpcServer.Serve(listener); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
		if persistErr := service.PersistTunnels(); persistErr != nil {
			log.Printf("failed to persist tunnels during error: %v", persistErr)
		}
		return fmt.Errorf("failed to serve daemon: %w", err)
	}
	return nil
}

// newDaemonServer constructs and registers the daemon's services.
func newDaemonServer(token string) (*grpc.Server, tunnelmanager.TunnelService) {
	manager := tunnelmanager.NewTunnelManager()
	configs := configmanager.NewManager(config.DefaultConfigDir)
	service := tunnelmanager.NewTunnelService(manager, configs, config.DefaultConfigDir)
	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(daemonAuthInterceptor(token)))
	rpc.RegisterDaemonServiceServer(grpcServer, &server{service: service})
	if err := service.RestoreTunnels(context.Background()); err != nil {
		log.Printf("failed to restore tunnels: %v", err)
	}
	return grpcServer, service
}

// stopOnSignal persists active tunnels and gracefully stops the gRPC server.
func stopOnSignal(grpcServer *grpc.Server, service tunnelmanager.TunnelService) {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-signals
		if err := service.PersistTunnels(); err != nil {
			log.Printf("failed to persist tunnels during shutdown: %v", err)
		}
		grpcServer.GracefulStop()
	}()
}

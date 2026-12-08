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
	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	"github.com/besrabasant/ssh-tunnel-manager/internal/pluginhost"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/tunnelmanager"
	"github.com/besrabasant/ssh-tunnel-manager/rpc"
	"google.golang.org/grpc"
)

// signalChannelCapacity allows one shutdown signal to be queued for the daemon.
const signalChannelCapacity = 1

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
	grpcServer, service, err := newDaemonServer(token)
	if err != nil {
		return err
	}
	defer service.Shutdown()
	address := net.JoinHostPort(settings.Daemon.Host, strconv.Itoa(settings.Daemon.Port))
	listener, err := net.Listen(config.DaemonNetwork, address)
	if err != nil {
		return fmt.Errorf("listen on daemon address %q: %w", address, err)
	}
	defer listener.Close()
	stopOnSignal(grpcServer, service)
	log.Printf("server listening at %s", address)
	if err := grpcServer.Serve(listener); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
		if persistErr := service.PersistTunnels(context.Background()); persistErr != nil {
			log.Printf("failed to persist tunnels during error: %v", persistErr)
		}
		return fmt.Errorf("failed to serve daemon: %w", err)
	}
	return nil
}

// newDaemonServer constructs and registers the daemon's services.
func newDaemonServer(token string) (*grpc.Server, application.TunnelApplication, error) {
	configDir := configuredConfigDir()
	manager := tunnelmanager.NewTunnelManagerWithConfigDir(configDir)
	profileManager, err := configmanager.NewManagerWithError(configDir)
	if err != nil {
		return nil, nil, fmt.Errorf("initialize configuration directory: %w", err)
	}
	profiles := configmanager.NewProfileRepository(profileManager)
	state, err := tunnelmanager.NewActiveTunnelFileStore(configDir)
	if err != nil {
		return nil, nil, fmt.Errorf("initialize tunnel state store: %w", err)
	}
	plugins, err := pluginhost.Load(configDir)
	if err != nil {
		return nil, nil, fmt.Errorf("load tunnel plugins: %w", err)
	}
	service := application.NewTunnelApplicationWithPlugins(profiles, tunnelmanager.NewTunnelRuntime(manager), state,
		func(err error) { log.Printf("failed to restore tunnel: %v", err) }, plugins)
	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(daemonAuthInterceptor(token)))
	rpc.RegisterDaemonServiceServer(grpcServer, &server{service: service})
	if err := service.RestoreTunnels(context.Background()); err != nil {
		log.Printf("failed to restore tunnels: %v", err)
	}
	return grpcServer, service, nil
}

func configuredConfigDir() string {
	return config.ConfigDirectory()
}

// stopOnSignal persists active tunnels and gracefully stops the gRPC server.
func stopOnSignal(grpcServer *grpc.Server, service application.TunnelApplication) {
	signals := make(chan os.Signal, signalChannelCapacity)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-signals
		if err := service.PersistTunnels(context.Background()); err != nil {
			log.Printf("failed to persist tunnels during shutdown: %v", err)
		}
		grpcServer.GracefulStop()
	}()
}

package tasks

import (
	"context"

	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	pb "github.com/besrabasant/ssh-tunnel-manager/rpc"
)

func ListActiveTunnelsJSONTask(ctx context.Context, _ *pb.ListActiveTunnelsJSONRequest, service application.TunnelApplication) (*pb.ListActiveTunnelsJSONResponse, error) {
	tunnels, err := service.ListActiveTunnels(ctx)
	if err != nil {
		return nil, err
	}
	resp := &pb.ListActiveTunnelsJSONResponse{Tunnels: make([]*pb.ActiveTunnel, 0, len(tunnels))}
	for _, tunnel := range tunnels {
		resp.Tunnels = append(resp.Tunnels, &pb.ActiveTunnel{
			Name:       tunnel.ConfigName,
			LocalPort:  int32(tunnel.LocalPort),
			RemoteAddr: tunnel.RemoteAddr,
			LocalAddr:  tunnel.LocalAddr,
			Server:     tunnel.Server,
		})
	}
	return resp, nil
}

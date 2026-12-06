package tasks

import (
	"context"
	"strings"

	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	"github.com/besrabasant/ssh-tunnel-manager/rpc"
)

func KillTunnelTask(ctx context.Context, req *rpc.KillTunnelRequest, service application.TunnelApplication) (*rpc.KillTunnelResponse, error) {
	if req == nil {
		return nil, ErrMissingTunnelRequest
	}
	result, err := service.StopTunnel(ctx, req.ConfigName, req.LocalPort)
	if err != nil {
		return nil, err
	}
	return &rpc.KillTunnelResponse{Result: result, Status: rpc.ResponseStatus_Success, Message: strings.TrimSpace(result)}, nil
}

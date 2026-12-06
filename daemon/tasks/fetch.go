package tasks

import (
	"context"
	"errors"
	"fmt"

	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	"github.com/besrabasant/ssh-tunnel-manager/rpc"
)

func FetchTunnelConfigTask(ctx context.Context, req *rpc.FetchConfigurationRequest, app application.TunnelApplication) (*rpc.FetchConfigurationResponse, error) {
	if req == nil {
		return &rpc.FetchConfigurationResponse{Status: rpc.ResponseStatus_Error, Message: "missing configuration name"}, nil
	}
	profile, err := app.GetProfile(ctx, req.Name)
	if err != nil {
		if !errors.Is(err, application.ErrProfileNotFound) {
			return &rpc.FetchConfigurationResponse{Status: rpc.ResponseStatus_Error, Message: "\nError while reading configurations found\n"}, nil
		}
		return &rpc.FetchConfigurationResponse{Status: rpc.ResponseStatus_Error, Message: fmt.Sprintf("\nNo configurations found with name %s \n", req.Name)}, nil
	}
	return &rpc.FetchConfigurationResponse{Status: rpc.ResponseStatus_Success, Message: "", Data: profileToRPC(profile)}, nil
}

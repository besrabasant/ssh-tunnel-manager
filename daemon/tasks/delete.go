// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tasks

import (
	"context"
	"errors"
	"fmt"

	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	"github.com/besrabasant/ssh-tunnel-manager/rpc"
)

// ErrMissingConfigurationName reports an RPC mutation without a profile name.
var ErrMissingConfigurationName = errors.New("missing configuration name")

func DeleteTunnelConfigTask(ctx context.Context, req *rpc.DeleteConfigurationRequest, app application.TunnelApplication) (*rpc.DeleteConfigurationResponse, error) {
	if req == nil || req.GetName() == "" {
		return nil, ErrMissingConfigurationName
	}
	err := app.DeleteProfile(ctx, req.GetName())
	if errors.Is(err, application.ErrProfileActive) {
		return nil, fmt.Errorf("cannot delete configuration %q: %w", req.GetName(), err)
	}
	if err != nil {
		return &rpc.DeleteConfigurationResponse{Result: "\nCannot delete configuration: " + err.Error(), Status: rpc.ResponseStatus_Error, Message: err.Error()}, nil
	}
	message := fmt.Sprintf("Successfully deleted configuration %s", req.GetName())
	return &rpc.DeleteConfigurationResponse{Result: "\n" + message, Status: rpc.ResponseStatus_Success, Message: message}, nil
}

func DeleteConfigurationJSON(ctx context.Context, req *rpc.DeleteConfigurationRequest, app application.TunnelApplication) (*rpc.MutationResponse, error) {
	if req == nil || req.Name == "" {
		return &rpc.MutationResponse{Status: rpc.ResponseStatus_Error, Message: "missing config name"}, nil
	}
	if err := app.DeleteProfile(ctx, req.Name); err != nil {
		return &rpc.MutationResponse{Status: rpc.ResponseStatus_Error, Message: fmt.Sprintf("Cannot delete configuration %s: %v", req.Name, err)}, nil
	}
	return &rpc.MutationResponse{Status: rpc.ResponseStatus_Success, Message: fmt.Sprintf("Successfully deleted configuration %s", req.Name)}, nil
}

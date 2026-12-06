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
	if port, active := activeProfilePort(err); active {
		return nil, fmt.Errorf("cannot delete configuration %q as a connection is open on port %d", req.GetName(), port)
	}
	if err != nil {
		message := fmt.Sprintf("Cannot delete configuration %s: %v", req.Name, err)
		return &rpc.DeleteConfigurationResponse{Result: "\n" + message, Status: rpc.ResponseStatus_Error, Message: message}, nil
	}
	message := fmt.Sprintf("Successfully deleted configuration %s", req.GetName())
	return &rpc.DeleteConfigurationResponse{Result: "\n" + message, Status: rpc.ResponseStatus_Success, Message: message}, nil
}

func DeleteConfigurationJSON(ctx context.Context, req *rpc.DeleteConfigurationRequest, app application.TunnelApplication) (*rpc.MutationResponse, error) {
	if req == nil || req.Name == "" {
		return &rpc.MutationResponse{Status: rpc.ResponseStatus_Error, Message: "missing config name"}, nil
	}
	err := app.DeleteProfile(ctx, req.Name)
	if port, active := activeProfilePort(err); active {
		return mutationError(fmt.Sprintf("Cannot delete configuration: connection open on port %d", port)), nil
	}
	if err != nil {
		return &rpc.MutationResponse{Status: rpc.ResponseStatus_Error, Message: fmt.Sprintf("Cannot delete configuration %s: %v", req.Name, err)}, nil
	}
	return &rpc.MutationResponse{Status: rpc.ResponseStatus_Success, Message: fmt.Sprintf("Successfully deleted configuration %s", req.Name)}, nil
}

// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tasks

import (
	"context"
	"fmt"

	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	"github.com/besrabasant/ssh-tunnel-manager/rpc"
)

func UpdateConfiguration(ctx context.Context, req *rpc.AddOrUpdateConfigurationRequest, app application.TunnelApplication) (*rpc.AddOrUpdateConfigurationResponse, error) {
	if req == nil || req.Data == nil || req.Name == "" || req.Name != req.Data.Name {
		return mutationResponse("Invalid configuration request", rpc.ResponseStatus_Error, invalidConfigurationRequest), nil
	}
	err := app.UpdateProfile(ctx, profileFromRPC(req.Data))
	if port, active := activeProfilePort(err); active {
		message := fmt.Sprintf("Cannot update configuration as connection is open on port %d", port)
		return mutationResponse("\n"+message+"\n", rpc.ResponseStatus_Error, message), nil
	}
	if err != nil {
		message := fmt.Sprintf("Cannot update configuration %s: %v", req.Name, err)
		return mutationResponse("\n"+message, rpc.ResponseStatus_Error, message), nil
	}
	message := fmt.Sprintf("Successfully updated configuration %s", req.Name)
	return &rpc.AddOrUpdateConfigurationResponse{Result: "\n" + message, Status: rpc.ResponseStatus_Success, Message: message, Data: req.Data}, nil
}

func UpdateConfigurationJSON(ctx context.Context, req *rpc.AddOrUpdateConfigurationRequest, app application.TunnelApplication) (*rpc.MutationResponse, error) {
	if req == nil || req.Data == nil || req.Name == "" || req.Name != req.Data.Name {
		return &rpc.MutationResponse{Status: rpc.ResponseStatus_Error, Message: invalidConfigurationRequest}, nil
	}
	err := app.UpdateProfile(ctx, profileFromRPC(req.Data))
	if port, active := activeProfilePort(err); active {
		return mutationError(fmt.Sprintf("Cannot update configuration: connection open on port %d", port)), nil
	}
	if err != nil {
		return &rpc.MutationResponse{Status: rpc.ResponseStatus_Error, Message: fmt.Sprintf("Cannot update configuration %s: %v", req.Name, err)}, nil
	}
	return &rpc.MutationResponse{Status: rpc.ResponseStatus_Success, Message: fmt.Sprintf("Successfully updated configuration %s", req.Name), Data: req.Data}, nil
}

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

func UpdateConfiguration(ctx context.Context, req *rpc.AddOrUpdateConfigurationRequest, app application.TunnelApplication) (*rpc.AddOrUpdateConfigurationResponse, error) {
	if req == nil || req.Data == nil || req.Name == "" || req.Name != req.Data.Name {
		return mutationResponse("Invalid configuration request", rpc.ResponseStatus_Error, invalidConfigurationRequest), nil
	}
	err := app.UpdateProfile(ctx, profileFromRPC(req.Data))
	if errors.Is(err, application.ErrProfileActive) {
		return mutationResponse("\n"+err.Error()+"\n", rpc.ResponseStatus_Error, err.Error()), nil
	}
	if err != nil {
		return mutationResponse("\nCannot update configuration: "+err.Error(), rpc.ResponseStatus_Error, err.Error()), nil
	}
	message := fmt.Sprintf("Successfully updated configuration %s", req.Name)
	return &rpc.AddOrUpdateConfigurationResponse{Result: "\n" + message, Status: rpc.ResponseStatus_Success, Message: message, Data: req.Data}, nil
}

func UpdateConfigurationJSON(ctx context.Context, req *rpc.AddOrUpdateConfigurationRequest, app application.TunnelApplication) (*rpc.MutationResponse, error) {
	if req == nil || req.Data == nil || req.Name == "" || req.Name != req.Data.Name {
		return &rpc.MutationResponse{Status: rpc.ResponseStatus_Error, Message: invalidConfigurationRequest}, nil
	}
	err := app.UpdateProfile(ctx, profileFromRPC(req.Data))
	if err != nil {
		return &rpc.MutationResponse{Status: rpc.ResponseStatus_Error, Message: fmt.Sprintf("Cannot update configuration %s: %v", req.Name, err)}, nil
	}
	return &rpc.MutationResponse{Status: rpc.ResponseStatus_Success, Message: fmt.Sprintf("Successfully updated configuration %s", req.Name), Data: req.Data}, nil
}

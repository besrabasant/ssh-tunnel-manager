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

const (
	invalidConfigurationRequest = "configuration name must match data.name"
	configurationAlreadyExists  = "A configuration already exists with name %s"
)

func AddConfiguration(ctx context.Context, req *rpc.AddOrUpdateConfigurationRequest, app application.TunnelApplication) (*rpc.AddOrUpdateConfigurationResponse, error) {
	if req == nil || req.Data == nil || req.Name == "" || req.Name != req.Data.Name {
		return mutationResponse("Invalid configuration request", rpc.ResponseStatus_Error, invalidConfigurationRequest), nil
	}
	err := app.AddProfile(ctx, profileFromRPC(req.Data))
	if errors.Is(err, application.ErrProfileAlreadyExists) {
		return mutationResponse(fmt.Sprintf("\nA congiguration already exits with name %s \n", req.Name), rpc.ResponseStatus_Error, fmt.Sprintf(configurationAlreadyExists, req.Name)), nil
	}
	if err != nil {
		message := fmt.Sprintf("Cannot add configuration %s: %v", req.Name, err)
		return mutationResponse("\n"+message, rpc.ResponseStatus_Error, message), nil
	}
	message := fmt.Sprintf("Successfully added new configuration %s", req.Name)
	return &rpc.AddOrUpdateConfigurationResponse{Result: "\nSuccessfully add new configuration " + req.Name, Status: rpc.ResponseStatus_Success, Message: message, Data: req.Data}, nil
}

func AddConfigurationJSON(ctx context.Context, req *rpc.AddOrUpdateConfigurationRequest, app application.TunnelApplication) (*rpc.MutationResponse, error) {
	if req == nil || req.Data == nil || req.Name == "" || req.Name != req.Data.Name {
		return &rpc.MutationResponse{Status: rpc.ResponseStatus_Error, Message: invalidConfigurationRequest}, nil
	}
	err := app.AddProfile(ctx, profileFromRPC(req.Data))
	if errors.Is(err, application.ErrProfileAlreadyExists) {
		return mutationError(fmt.Sprintf("A configuration already exists with name %q", req.Name)), nil
	}
	if err != nil {
		return mutationError(fmt.Sprintf("Cannot add configuration %s: %v", req.Name, err)), nil
	}
	return &rpc.MutationResponse{Status: rpc.ResponseStatus_Success, Message: fmt.Sprintf("Successfully added configuration %s", req.Name), Data: req.Data}, nil
}

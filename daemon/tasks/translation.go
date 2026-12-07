// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tasks

import (
	"errors"
	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	"github.com/besrabasant/ssh-tunnel-manager/rpc"
)

// ErrMissingTunnelRequest reports an RPC tunnel operation without a request.
var ErrMissingTunnelRequest = errors.New("missing tunnel request")

func profileFromRPC(cfg *rpc.TunnelConfig) domain.Profile {
	return domain.Profile{Name: cfg.Name, Description: cfg.Description, Server: cfg.Server, User: cfg.User,
		KeyFile: cfg.KeyFile, KeyPassphraseRef: cfg.KeyPassphraseRef, RemoteHost: cfg.RemoteHost,
		RemotePort: int(cfg.RemotePort), LocalPort: int(cfg.LocalPort)}
}

func profileToRPC(profile domain.Profile) *rpc.TunnelConfig {
	return &rpc.TunnelConfig{Name: profile.Name, Description: profile.Description, Server: profile.Server,
		User: profile.User, KeyFile: profile.KeyFile, KeyPassphraseRef: profile.KeyPassphraseRef, RemoteHost: profile.RemoteHost,
		RemotePort: int32(profile.RemotePort), LocalPort: int32(profile.LocalPort)}
}

func activeProfilePort(err error) (int, bool) {
	var activeErr *application.ProfileActiveError
	if !errors.As(err, &activeErr) {
		return 0, false
	}
	return activeErr.Port, true
}

func mutationError(message string) *rpc.MutationResponse {
	return &rpc.MutationResponse{Status: rpc.ResponseStatus_Error, Message: message}
}

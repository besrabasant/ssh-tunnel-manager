// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tasks

import (
	"testing"

	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/tunnelmanager"
)

func newTestApplication(t *testing.T, dir string, manager tunnelmanager.TunnelManager) application.TunnelApplication {
	t.Helper()
	state, err := tunnelmanager.NewActiveTunnelFileStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	profiles := configmanager.NewProfileRepository(configmanager.NewManager(dir))
	return application.NewTunnelApplication(profiles, tunnelmanager.NewTunnelRuntime(manager), state, nil)
}

// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tui

import (
	"context"
	"fmt"

	"github.com/besrabasant/ssh-tunnel-manager/client/lib"
	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
	pb "github.com/besrabasant/ssh-tunnel-manager/rpc"
)

// LoadConfigs gets saved profiles from the daemon rather than reading files directly.
func LoadConfigs(_ string) ([]configmanager.Entry, error) {
	client, cleanup, err := lib.CreateDaemonServiceClient()
	if err != nil {
		return nil, fmt.Errorf("rpc connect: %w", err)
	}
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), config.DashboardRequestTimeout)
	defer cancel()
	response, err := client.ListConfigurationsJSON(ctx, &pb.ListConfigurationsJSONRequest{})
	if err != nil {
		return nil, fmt.Errorf("list configurations (json) rpc: %w", err)
	}
	return profilesFromRPC(response.GetConfigs()), nil
}

// profilesFromRPC converts daemon wire profiles into client profile values.
func profilesFromRPC(configs []*pb.TunnelConfig) []configmanager.Entry {
	profiles := make([]configmanager.Entry, 0, len(configs))
	for _, item := range configs {
		profiles = append(profiles, profileFromRPC(item))
	}
	return profiles
}

// profileFromRPC maps one daemon wire profile into the client model.
func profileFromRPC(item *pb.TunnelConfig) configmanager.Entry {
	return configmanager.Entry{Name: item.GetName(), Description: item.GetDescription(), Server: item.GetServer(),
		User: item.GetUser(), KeyFile: item.GetKeyFile(), KeyPassphraseRef: item.GetKeyPassphraseRef(),
		RemoteHost: item.GetRemoteHost(), RemotePort: int(item.GetRemotePort()), LocalPort: int(item.GetLocalPort())}
}

// LoadConfig retrieves one saved profile by name.
func LoadConfig(name string) (configmanager.Entry, error) {
	profiles, err := LoadConfigs("")
	if err != nil {
		return configmanager.Entry{}, err
	}
	return findProfile(name, profiles)
}

// findProfile retrieves a profile from an already loaded profile list.
func findProfile(name string, profiles []configmanager.Entry) (configmanager.Entry, error) {
	for _, profile := range profiles {
		if profile.Name == name {
			return profile, nil
		}
	}
	return configmanager.Entry{}, fmt.Errorf("configuration %q not found", name)
}

// AddConfig adds a profile without changing its keyring credential.
func AddConfig(_ string, entry configmanager.Entry) error { return persistConfig(entry, false) }

// SaveConfigForm saves a profile and its transient keyring passphrase together.
func SaveConfigForm(result ProfileFormResult, editing bool) error {
	err := lib.SaveProfileWithPassphrase(result.Entry, result.KeyPassphrase, result.RemoveKeyPassphrase,
		func(entry configmanager.Entry) error { return persistConfig(entry, editing) })
	if err != nil || !result.RemoveKeyPassphrase {
		return err
	}
	return cleanupUnusedPassphrase(result.Entry.KeyPassphraseRef)
}

// UpdateConfig updates a profile without changing its keyring credential.
func UpdateConfig(_ string, entry configmanager.Entry) error { return persistConfig(entry, true) }

// persistConfig validates one profile before calling the daemon.
func persistConfig(entry configmanager.Entry, editing bool) error {
	if err := entry.Validate(); err != nil {
		return err
	}
	return persistConfigRPC(entry, editing)
}

// persistConfigRPC sends the profile mutation through the authenticated daemon client.
func persistConfigRPC(entry configmanager.Entry, editing bool) error {
	client, cleanup, err := lib.CreateDaemonServiceClient()
	if err != nil {
		return fmt.Errorf("rpc connect: %w", err)
	}
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), config.DashboardRequestTimeout)
	defer cancel()
	request := &pb.AddOrUpdateConfigurationRequest{Name: entry.Name, Data: profileMessage(entry)}
	response, err := configurationMutation(ctx, client, request, editing)
	if err != nil {
		return err
	}
	return profileMutationError(response)
}

// configurationMutation selects the daemon RPC for adding or updating a profile.
func configurationMutation(ctx context.Context, client pb.DaemonServiceClient, request *pb.AddOrUpdateConfigurationRequest, editing bool) (*pb.MutationResponse, error) {
	if editing {
		return client.UpdateConfigurationJSON(ctx, request)
	}
	return client.AddConfigurationJSON(ctx, request)
}

// profileMessage converts a client profile to its daemon wire representation.
func profileMessage(entry configmanager.Entry) *pb.TunnelConfig {
	return &pb.TunnelConfig{Name: entry.Name, Description: entry.Description, Server: entry.Server, User: entry.User,
		KeyFile: entry.KeyFile, KeyPassphraseRef: entry.KeyPassphraseRef, RemoteHost: entry.RemoteHost,
		RemotePort: int32(entry.RemotePort), LocalPort: int32(entry.LocalPort)}
}

// profileMutationError turns a daemon mutation status into a Go error.
func profileMutationError(response *pb.MutationResponse) error {
	if response.GetStatus() == pb.ResponseStatus_Error {
		return fmt.Errorf("%s", response.GetMessage())
	}
	return nil
}

// DeleteConfig deletes a profile and cleans up its passphrase when unshared.
func DeleteConfig(_ string, name string) error {
	entry, err := LoadConfig(name)
	if err != nil {
		return err
	}
	if err := deleteConfigRPC(name); err != nil {
		return err
	}
	return cleanupUnusedPassphrase(entry.KeyPassphraseRef)
}

// deleteConfigRPC removes a profile through the authenticated daemon client.
func deleteConfigRPC(name string) error {
	client, cleanup, err := lib.CreateDaemonServiceClient()
	if err != nil {
		return fmt.Errorf("rpc connect: %w", err)
	}
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), config.DashboardRequestTimeout)
	defer cancel()
	response, err := client.DeleteConfigurationJSON(ctx, &pb.DeleteConfigurationRequest{Name: name})
	if err != nil {
		return fmt.Errorf("delete config (json) rpc: %w", err)
	}
	return profileMutationError(response)
}

// cleanupUnusedPassphrase deletes a keyring value after its last profile reference is gone.
func cleanupUnusedPassphrase(ref string) error {
	if ref == "" {
		return nil
	}
	profiles, err := LoadConfigs("")
	if err != nil {
		return fmt.Errorf("profile changed but could not check keyring reference use: %w", err)
	}
	return lib.DeleteUnusedPassphrase(ref, profiles)
}

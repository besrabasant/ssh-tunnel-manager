// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build desktop

package desktop

import (
	"context"
	"errors"
	"fmt"

	"github.com/besrabasant/ssh-tunnel-manager/client/lib"
	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
	pb "github.com/besrabasant/ssh-tunnel-manager/rpc"
)

// loadProfiles reads all saved profiles from the daemon.
func loadProfiles() ([]configmanager.Entry, error) {
	client, cleanup, ctx, cancel, err := daemonRequest(config.DashboardRequestTimeout)
	if err != nil {
		return nil, err
	}
	defer cleanup()
	defer cancel()
	response, err := client.ListConfigurationsJSON(ctx, &pb.ListConfigurationsJSONRequest{})
	if err != nil {
		return nil, fmt.Errorf("list profiles: %w", err)
	}
	return mapProfiles(response.GetConfigs()), nil
}

// mapProfiles converts daemon wire profiles into desktop model values.
func mapProfiles(configs []*pb.TunnelConfig) []configmanager.Entry {
	entries := make([]configmanager.Entry, 0, len(configs))
	for _, item := range configs {
		entries = append(entries, configmanager.Entry{Name: item.GetName(), Description: item.GetDescription(),
			Server: item.GetServer(), User: item.GetUser(), KeyFile: item.GetKeyFile(),
			KeyPassphraseRef: item.GetKeyPassphraseRef(), RemoteHost: item.GetRemoteHost(),
			RemotePort: int(item.GetRemotePort()), LocalPort: int(item.GetLocalPort())})
	}
	return entries
}

// saveProfile updates a profile and its transient keyring passphrase.
func saveProfile(entry configmanager.Entry, passphrase string, removePassphrase, editing bool) error {
	err := lib.SaveProfileWithPassphrase(entry, passphrase, removePassphrase,
		func(profile domain.Profile) error { return persistProfile(profile, editing) })
	if err != nil || !removePassphrase {
		return err
	}
	return cleanupProfilePassphrase(entry.KeyPassphraseRef)
}

// persistProfile validates a profile and persists it through the daemon.
func persistProfile(entry configmanager.Entry, editing bool) error {
	if err := entry.Validate(); err != nil {
		return err
	}
	client, cleanup, ctx, cancel, err := daemonRequest(config.DashboardRequestTimeout)
	if err != nil {
		return err
	}
	defer cleanup()
	defer cancel()
	request := &pb.AddOrUpdateConfigurationRequest{Name: entry.Name, Data: profileMessage(entry)}
	return mutateProfile(ctx, client, request, editing)
}

// profileMessage converts a desktop profile to its daemon wire representation.
func profileMessage(entry configmanager.Entry) *pb.TunnelConfig {
	return &pb.TunnelConfig{Name: entry.Name, Description: entry.Description, Server: entry.Server, User: entry.User,
		KeyFile: entry.KeyFile, KeyPassphraseRef: entry.KeyPassphraseRef, RemoteHost: entry.RemoteHost,
		RemotePort: int32(entry.RemotePort), LocalPort: int32(entry.LocalPort)}
}

// mutateProfile applies a profile mutation and maps daemon errors.
func mutateProfile(ctx context.Context, client pb.DaemonServiceClient, request *pb.AddOrUpdateConfigurationRequest, editing bool) error {
	response, err := updateProfile(ctx, client, request, editing)
	if err != nil {
		return fmt.Errorf("save profile: %w", err)
	}
	return mutationError(response.GetMessage(), response.GetStatus())
}

// updateProfile selects the daemon RPC for adding or updating a profile.
func updateProfile(ctx context.Context, client pb.DaemonServiceClient, request *pb.AddOrUpdateConfigurationRequest, editing bool) (*pb.MutationResponse, error) {
	if editing {
		return client.UpdateConfigurationJSON(ctx, request)
	}
	return client.AddConfigurationJSON(ctx, request)
}

// mutationError maps a daemon mutation status to a Go error.
func mutationError(message string, status pb.ResponseStatus) error {
	if status == pb.ResponseStatus_Error {
		return errors.New(message)
	}
	return nil
}

func deleteProfile(name string) error {
	profiles, err := loadProfiles()
	if err != nil {
		return err
	}
	ref := profilePassphraseRef(name, profiles)
	if err := deleteProfileRPC(name); err != nil {
		return err
	}
	return cleanupProfilePassphrase(ref)
}

// deleteProfileRPC removes a profile through the authenticated daemon client.
func deleteProfileRPC(name string) error {
	client, cleanup, ctx, cancel, err := daemonRequest(config.DashboardRequestTimeout)
	if err != nil {
		return err
	}
	defer cleanup()
	defer cancel()
	response, err := client.DeleteConfigurationJSON(ctx, &pb.DeleteConfigurationRequest{Name: name})
	if err != nil {
		return fmt.Errorf("delete profile: %w", err)
	}
	return mutationError(response.GetMessage(), response.GetStatus())
}

// profilePassphraseRef finds the credential reference associated with a profile.
func profilePassphraseRef(name string, profiles []configmanager.Entry) string {
	for _, profile := range profiles {
		if profile.Name == name {
			return profile.KeyPassphraseRef
		}
	}
	return ""
}

// cleanupProfilePassphrase deletes a keyring value after its last profile reference is gone.
func cleanupProfilePassphrase(ref string) error {
	if ref == "" {
		return nil
	}
	profiles, err := loadProfiles()
	if err != nil {
		return fmt.Errorf("profile changed but could not check keyring reference use: %w", err)
	}
	return lib.DeleteUnusedPassphrase(ref, profiles)
}
